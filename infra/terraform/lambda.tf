locals {
  curated_prefix = "nflverse_csv/"
}

resource "aws_lambda_function" "nflverse_curator" {
  function_name = "nflverse-curator"
  role          = aws_iam_role.nflverse_curator_role.arn
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  filename      = "${path.root}/../../artifacts/nflverse-curator.zip"
  timeout       = 300
  memory_size   = 512

  environment {
    variables = {
      CURATED_BUCKET = aws_s3_bucket.curated.bucket
      CURATED_PREFIX = local.curated_prefix
      SEASON         = var.season_default
    }
  }
}

resource "aws_lambda_function" "athena_materializer" {
  function_name = "athena-materializer"
  role          = aws_iam_role.athena_materializer_role.arn
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  filename      = "${path.root}/../../artifacts/athena-materializer.zip"
  timeout       = 300
  memory_size   = 512

  environment {
    variables = {
      ATHENA_DB        = aws_glue_catalog_database.curated.name
      ATHENA_WORKGROUP = aws_athena_workgroup.wg.name
      SEASON           = var.season_default
    }
  }
}