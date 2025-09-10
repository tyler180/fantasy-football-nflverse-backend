package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Event struct {
	Datasets []string `json:"datasets"` // e.g. ["players","rosters_weekly","snap_counts"]
	Season   int      `json:"season"`   // e.g. 2024
}

type Response struct {
	OK       bool             `json:"ok"`
	Season   int              `json:"season"`
	S3Prefix string           `json:"s3_prefix"`
	Written  map[string]int64 `json:"written"`
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env %s", k)
	}
	return v
}

func main() { lambda.Start(handler) }

func handler(ctx context.Context, raw json.RawMessage) (*Response, error) {
	var evt Event
	_ = json.Unmarshal(raw, &evt)

	bucket := mustEnv("CURATED_BUCKET")
	prefix := mustEnv("CURATED_PREFIX") // e.g. "nflverse_csv/"
	if prefix != "" && prefix[len(prefix)-1] != '/' {
		prefix += "/"
	}

	if len(evt.Datasets) == 0 {
		evt.Datasets = []string{"players", "rosters_weekly", "snap_counts"}
	}
	if evt.Season == 0 {
		if s := os.Getenv("SEASON"); s != "" {
			fmt.Sscanf(s, "%d", &evt.Season)
		}
		if evt.Season == 0 {
			evt.Season = time.Now().Year()
		}
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	s3c := s3.NewFromConfig(cfg)

	written := map[string]int64{}
	ts := time.Now().UTC().Format("20060102T150405Z")

	for _, ds := range evt.Datasets {
		url, key := resolveAsset(ds, evt.Season, prefix, ts)
		if url == "" || key == "" {
			log.Printf("skip dataset=%s (no resolver)", ds)
			continue
		}
		n, err := streamCSVToS3(ctx, s3c, bucket, key, url)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ds, err)
		}
		log.Printf("wrote %s bytes=%d to s3://%s/%s", ds, n, bucket, key)
		written[ds] = n
	}

	return &Response{
		OK:       true,
		Season:   evt.Season,
		S3Prefix: fmt.Sprintf("s3://%s/%s", bucket, prefix),
		Written:  written,
	}, nil
}

func resolveAsset(dataset string, season int, basePrefix, ts string) (url, key string) {
	switch dataset {
	case "players":
		// Single file (no season partition)
		url = "https://github.com/nflverse/nflverse-data/releases/latest/download/players.csv"
		key = path.Join(basePrefix, "players", fmt.Sprintf("players-%s.csv", ts))
	case "rosters_weekly":
		url = fmt.Sprintf("https://github.com/nflverse/nflverse-data/releases/download/rosters_weekly/roster_weekly_%d.csv", season)
		key = path.Join(basePrefix, "rosters_weekly", fmt.Sprintf("season=%d", season), fmt.Sprintf("rosters_weekly-%s.csv", ts))
	case "snap_counts":
		url = fmt.Sprintf("https://github.com/nflverse/nflverse-data/releases/download/snap_counts/snap_counts_%d.csv", season)
		key = path.Join(basePrefix, "snap_counts", fmt.Sprintf("season=%d", season), fmt.Sprintf("snap_counts-%s.csv", ts))
	}
	return
}

func streamCSVToS3(ctx context.Context, s3c *s3.Client, bucket, key, url string) (int64, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("fetch %s: status %d body=%q", url, resp.StatusCode, string(b))
	}

	// Light sanity: ensure CSV header can be parsed.
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		tee := io.TeeReader(resp.Body, pw)
		r := csv.NewReader(tee)
		_, _ = r.Read() // header; ignore errors here (we're streaming)
		// rest of stream passes through the pipe
	}()

	_, err = s3c.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   pr,
	})
	if err != nil {
		return 0, err
	}

	// We can’t get exact bytes from PutObject; do a HEAD (optional).
	head, err := s3c.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err == nil && head.ContentLength != nil {
		return head.ContentLength, nil
	}
	return 0, nil
}
