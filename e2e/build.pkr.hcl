packer {
  required_plugins {
    cbws = {
      version = ">= 0.1.0"
      source  = "github.com/marlinc/cbws"
    }
  }
}

variable "machine_name" {
  type = string
}

variable "image_name" {
  type = string
}

variable "machine_type" {
  type    = string
  default = "zones/nl-ein-1/types/g4.1"
}

data "cbws-image" "ubuntu" {
  family       = "projects/undercloud/families/ubuntu-2404-lts"
  machine_type = var.machine_type
}

source "cbws-machine" "e2e" {
  machine_name = var.machine_name
  machine_type = var.machine_type
  source_image = data.cbws-image.ubuntu.name
  ssh_username = "ubuntu"
  image_name   = var.image_name
}

build {
  sources = ["source.cbws-machine.e2e"]

  provisioner "shell" {
    inline = [
      "cloud-init status --wait",
      "uname -a",
      # Checked by verify/ on a machine booted from the image.
      "echo '${var.image_name}' | sudo tee /etc/packer-e2e",
      "sync",
      "echo e2e-provisioner-ran",
    ]
  }
}
