resource "aws_s3_bucket" "curated" {
  bucket = "nflverse-curated-datasets"
}

resource "aws_s3_bucket" "athena_out" {
  bucket = "nflverse-athena-query-results"
}

resource "aws_s3_bucket_policy" "athena_out" {
  bucket = aws_s3_bucket.athena_out.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = "AllowSSLRequestsOnly"
      Effect    = "Deny"
      Principal = "*"
      Action    = "s3:*"
      Resource = [
        aws_s3_bucket.athena_out.arn,
        "${aws_s3_bucket.athena_out.arn}/*"
      ]
      Condition = { Bool = { "aws:SecureTransport" = "false" } }
    }]
  })
}