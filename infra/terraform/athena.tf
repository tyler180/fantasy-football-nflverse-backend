resource "aws_athena_workgroup" "wg" {
  name = "nflverse-wg"
  configuration {
    enforce_workgroup_configuration = true
    result_configuration {
      output_location = "s3://${aws_s3_bucket.athena_out.bucket}/results/"
    }
  }
}