package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/athena"
	"github.com/aws/aws-sdk-go-v2/service/athena/types"

	m "github.com/tyler180/fantasy-football-nflverse-backend/tools/athena-materializer/internal/materializer"
)

type Event struct {
	Season int `json:"season"`
}

type Resp struct {
	OK       bool     `json:"ok"`
	Season   int      `json:"season"`
	Table    string   `json:"table"`
	QueryIDs []string `json:"query_ids"`
	Count    int64    `json:"row_count"`
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env %s", k)
	}
	return v
}

func main() { lambda.Start(handler) }

func handler(ctx context.Context, raw json.RawMessage) (*Resp, error) {
	var evt Event
	_ = json.Unmarshal(raw, &evt)

	db := mustEnv("ATHENA_DB")
	wg := mustEnv("ATHENA_WORKGROUP")

	season := evt.Season
	if season == 0 {
		if s := os.Getenv("SEASON"); s != "" {
			fmt.Sscanf(s, "%d", &season)
		} else {
			season = time.Now().Year()
		}
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	ac := athena.NewFromConfig(cfg)

	qids := []string{}

	// DROP (best effort)
	if qid, err := runAthena(ctx, ac, wg, db, m.BuildDrop(db)); err != nil {
		log.Printf("WARN drop: %v", err)
	} else {
		qids = append(qids, qid)
	}

	// CTAS
	ctas := m.BuildCTAS(db, season)
	qid, err := runAthena(ctx, ac, wg, db, ctas)
	if err != nil {
		return nil, fmt.Errorf("ctas: %w", err)
	}
	qids = append(qids, qid)

	// COUNT
	countSQL := m.BuildCount(db, season)
	count, cqid, err := fetchSingleInt(ctx, ac, wg, db, countSQL)
	if err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}
	qids = append(qids, cqid)

	return &Resp{
		OK:       true,
		Season:   season,
		Table:    fmt.Sprintf("%s.%s", db, m.TableName),
		QueryIDs: qids,
		Count:    count,
	}, nil
}

func runAthena(ctx context.Context, c *athena.Client, wg, db, sql string) (string, error) {
	start, err := c.StartQueryExecution(ctx, &athena.StartQueryExecutionInput{
		QueryString: aws.String(sql),
		QueryExecutionContext: &types.QueryExecutionContext{
			Database: aws.String(db),
		},
		WorkGroup: aws.String(wg),
	})
	if err != nil {
		return "", err
	}
	qid := aws.ToString(start.QueryExecutionId)

	for {
		time.Sleep(800 * time.Millisecond)
		ge, err := c.GetQueryExecution(ctx, &athena.GetQueryExecutionInput{QueryExecutionId: aws.String(qid)})
		if err != nil {
			return qid, err
		}
		switch ge.QueryExecution.Status.State {
		case types.QueryExecutionStateSucceeded:
			return qid, nil
		case types.QueryExecutionStateFailed, types.QueryExecutionStateCancelled:
			msg := "query failed"
			if ge.QueryExecution.Status.StateChangeReason != nil {
				msg = aws.ToString(ge.QueryExecution.Status.StateChangeReason)
			}
			return qid, fmt.Errorf("athena failed: %s", msg)
		}
	}
}

func fetchSingleInt(ctx context.Context, c *athena.Client, wg, db, sql string) (int64, string, error) {
	qid, err := runAthena(ctx, c, wg, db, sql)
	if err != nil {
		return 0, qid, err
	}

	out, err := c.GetQueryResults(ctx, &athena.GetQueryResultsInput{QueryExecutionId: aws.String(qid)})
	if err != nil {
		return 0, qid, err
	}
	if len(out.ResultSet.Rows) < 2 || len(out.ResultSet.Rows[1].Data) < 1 {
		return 0, qid, fmt.Errorf("no rows")
	}
	var n int64
	if _, err := fmt.Sscan(aws.ToString(out.ResultSet.Rows[1].Data[0].VarCharValue), &n); err != nil {
		return 0, qid, err
	}
	return n, qid, nil
}
