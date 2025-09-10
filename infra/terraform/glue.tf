resource "aws_glue_catalog_database" "curated" {
  name = "nflverse_curated"
}

# Crawl only the CSV prefix (keeps it clean and repeatable)
resource "aws_glue_crawler" "curated" {
  name          = "nflverse-curated-csv-crawler"
  database_name = aws_glue_catalog_database.curated.name
  role          = aws_iam_role.glue_crawler.arn

  s3_target {
    path = "s3://${aws_s3_bucket.curated.bucket}/nflverse_csv/"
  }

  configuration = jsonencode({
    Version = 1,
    CrawlerOutput = {
      Partitions = { AddOrUpdateBehavior = "InheritFromTable" }
    }
    Grouping = { TableLevelConfiguration = [{ TableGroupingPolicy = "CombineCompatibleSchemas" }] }
  })
}

resource "aws_iam_role" "glue_crawler" {
  name               = "nflverse-glue-crawler-role"
  assume_role_policy = data.aws_iam_policy_document.glue_assume.json
}

data "aws_iam_policy_document" "glue_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["glue.amazonaws.com"]
    }
  }
}

resource "aws_iam_role_policy" "glue_crawler" {
  role = aws_iam_role.glue_crawler.id
  policy = jsonencode({
    Version = "2012-10-17",
    Statement = [
      { Effect = "Allow", Action = [
        "s3:GetObject", "s3:ListBucket"
        ],
        Resource = [
          aws_s3_bucket.curated.arn,
          "${aws_s3_bucket.curated.arn}/*"
        ]
      },
      { Effect = "Allow", Action = [
        "glue:*"
        ], Resource = "*"
      }
    ]
  })
}