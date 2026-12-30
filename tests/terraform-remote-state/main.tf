# The smoke test serves the state under this address and changes it between two
# calls. The address is replaced with the one of its web server.
terraform {
  backend "http" {
    address = "http://STATE_SERVER/state.json"
  }
}
