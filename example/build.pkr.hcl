packer {
  required_plugins {
    cbws = {
      version = ">= 0.1.0"
      source  = "github.com/marlinc/cbws"
    }
  }
}

variable "project" {
  type    = string
  default = env("CBWS_PROJECT")
}

variable "machine_type" {
  type    = string
  default = "zones/nl-ein-1/types/g4.2"
}

data "cbws-image" "ubuntu" {
  project      = var.project
  family       = "projects/undercloud/families/ubuntu-2404-lts"
  machine_type = var.machine_type
}

source "cbws-machine" "ubuntu" {
  project      = var.project
  machine_type = var.machine_type
  source_image = data.cbws-image.ubuntu.name
  ssh_username = "ubuntu"
  image_name   = "example-{{timestamp}}"
}

build {
  sources = ["source.cbws-machine.ubuntu"]

  provisioner "shell" {
    inline = [
      "cloud-init status --wait",
      "sudo apt-get update",
      "sudo apt-get -y upgrade",
    ]
  }
}
