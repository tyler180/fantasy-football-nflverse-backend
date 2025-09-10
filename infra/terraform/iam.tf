data "aws_iam_policy_document" "lambda_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "nflverse_curator_role" {
  name               = "nflverse-curator-role"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role" "athena_materializer_role" {
  name               = "athena-materializer-role"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy" "curator" {
  role = aws_iam_role.nflverse_curator_role.id
  policy = jsonencode({
    Version = "2012-10-17",
    Statement = [
      { Effect = "Allow", Action = [
        "logs:CreateLogGroup", "logs:CreateLogStream", "logs:PutLogEvents"
      ], Resource = "*" },
      { Effect = "Allow", Action = [
        "s3:PutObject", "s3:PutObjectAcl", "s3:GetObject", "s3:ListBucket"
        ], Resource = [
        aws_s3_bucket.curated.arn,
        "${aws_s3_bucket.curated.arn}/*"
      ] }
    ]
  })
}

resource "aws_iam_role_policy" "materializer" {
  role = aws_iam_role.athena_materializer_role.id
  policy = jsonencode({
    Version = "2012-10-17",
    Statement = [
      { Effect = "Allow", Action = [
        "logs:CreateLogGroup", "logs:CreateLogStream", "logs:PutLogEvents"
      ], Resource = "*" },
      { Effect = "Allow", Action = [
        "athena:StartQueryExecution", "athena:GetQueryExecution", "athena:GetQueryResults"
      ], Resource = "*" },
      { Effect = "Allow", Action = [
        "glue:GetDatabase", "glue:GetTable", "glue:CreateTable", "glue:UpdateTable", "glue:DeleteTable"
      ], Resource = "*" },
      { Effect = "Allow", Action = [
        "s3:GetObject", "s3:ListBucket", "s3:PutObject"
        ], Resource = [
        aws_s3_bucket.athena_out.arn,
        "${aws_s3_bucket.athena_out.arn}/*"
      ] }
    ]
  })
}