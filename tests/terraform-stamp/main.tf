# Every apply writes another value, so two equal values mean that the second
# apply came from the cache.
resource "terraform_data" "stamp" {
  input = timestamp()
}

output "stamp" {
  value = terraform_data.stamp.output
}
