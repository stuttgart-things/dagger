source "null" "fail" {
  communicator = "none"
}

build {
  sources = ["source.null.fail"]

  provisioner "shell-local" {
    inline = ["exit 3"]
  }
}
