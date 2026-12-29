packer {
  required_plugins {
    ansible = {
      source  = "github.com/hashicorp/ansible"
      version = "~> 1.1"
    }
  }
}

variable "host" {
  type = string
}

variable "password" {
  type      = string
  sensitive = true
}

source "null" "ssh" {
  communicator = "ssh"
  ssh_host     = var.host
  ssh_username = "root"
  ssh_password = var.password
}

build {
  sources = ["source.null.ssh"]

  # Needed for cd_files, which the source "null" does not have.
  provisioner "shell-local" {
    inline = ["mkisofs -quiet -V cidata -J -r -o /tmp/cidata.iso playbook.yaml"]
  }

  # The same arguments as in real builds.
  provisioner "ansible" {
    playbook_file   = "./playbook.yaml"
    user            = "root"
    extra_arguments = ["--scp-extra-args", "'-O'", "-e", "ansible_ssh_pass=${var.password}"]
  }
}
