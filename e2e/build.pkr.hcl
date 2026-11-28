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

  # Remove the build's SSH key from authorized_keys before the image is made.
  ssh_clear_authorized_keys = true
}

build {
  sources = ["source.cbws-machine.e2e"]

  provisioner "shell" {
    inline = [
      "cloud-init status --wait",
      "uname -a",
      # Checked by verify/ on a machine booted from the image.
      "echo '${var.image_name}' | sudo tee /etc/packer-e2e",
      # The build's keys, which verify/ checks are gone from the image.
      "sudo cat ~/.ssh/authorized_keys /root/.ssh/authorized_keys 2>/dev/null | grep -E '^(ssh-|ecdsa-)|packer_' | sudo tee /etc/packer-e2e-build-keys",
      "sync",
      "echo e2e-provisioner-ran",
    ]
  }
}
