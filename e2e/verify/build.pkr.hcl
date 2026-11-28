// Boots a machine from the image built by ../build.pkr.hcl and checks that it
// contains what the provisioner wrote.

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

variable "image" {
  type        = string
  description = "Full name of the image to verify, e.g. projects/my-project/images/my-image."
}

variable "marker" {
  type        = string
  description = "Expected contents of /etc/packer-e2e."
}

variable "machine_type" {
  type    = string
  default = "zones/nl-ein-1/types/g4.1"
}

source "cbws-machine" "verify" {
  machine_name      = var.machine_name
  machine_type      = var.machine_type
  source_image      = var.image
  ssh_username      = "ubuntu"
  skip_create_image = true
}

build {
  sources = ["source.cbws-machine.verify"]

  provisioner "shell" {
    inline = [
      "test \"$(cat /etc/packer-e2e)\" = '${var.marker}'",
      # The build machine's SSH keys must not be in the image.
      "test -s /etc/packer-e2e-build-keys",
      "grep -q packer_ /etc/packer-e2e-build-keys",
      # Not "! grep": sh -e ignores the exit status of a command starting with "!".
      "if sudo grep -hF -f /etc/packer-e2e-build-keys ~/.ssh/authorized_keys /root/.ssh/authorized_keys 2>/dev/null; then echo 'build key found in image'; exit 1; fi",
      "echo e2e-image-verified",
    ]
  }
}
