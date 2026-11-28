# Packer Plugin for CBWS

Packer plugin for building machine images on CBWS compute.

- `cbws-machine` builder: starts a machine, runs your provisioners over SSH, stops the machine, creates an
  image from its disk and removes the machine afterwards.
- `cbws-image` data source: looks up an image, or the current image of an image family.

Not every machine type supports creating images.

## Installation

```hcl
packer {
  required_plugins {
    cbws = {
      version = ">= 0.1.0"
      source  = "github.com/marlinc/cbws"
    }
  }
}
```

Then run `packer init`.

## Authentication

Set the project with `project` or `CBWS_PROJECT`. Credentials are picked up the same way as the `cbws` CLI:

- `CBWS_ACCESS_TOKEN`
- `CBWS_CREDENTIALS`, pointing to a credentials file: a service account key, or a workload identity
  federation config such as the one written by [CBWS auth](https://github.com/marketplace/actions/cbws-auth)
- `~/.config/cbws/credentials.json`
- your `cbws` CLI login

You can also set `credentials_file` or `access_token` in the template.

### GitHub Actions

With [CBWS auth](https://github.com/marketplace/actions/cbws-auth), a workflow authenticates through
GitHub OIDC, so no service account key is stored in GitHub. The action sets `CBWS_CREDENTIALS` and
`CBWS_PROJECT`, and the plugin picks both up without anything in the template:

```yaml
jobs:
  image:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v7
      - uses: hashicorp/setup-packer@v3

      - uses: Marlinc/cbws-auth-action@v0
        with:
          workload-identity-provider: ${{ vars.CBWS_PROVIDER }}
          service-account: ${{ vars.CBWS_SERVICE_ACCOUNT }}
          project: ${{ vars.CBWS_PROJECT }}

      - run: packer init .
      - run: packer build .
```

See the [CBWS auth README](https://github.com/Marlinc/cbws-auth-action#setting-up-cbws) for setting up
the workload identity pool and service account.

## Usage

```hcl
data "cbws-image" "ubuntu" {
  family       = "projects/undercloud/families/ubuntu-2404-lts"
  machine_type = "zones/nl-ein-1/types/g4.2"
}

source "cbws-machine" "ubuntu" {
  machine_type = "zones/nl-ein-1/types/g4.2"
  source_image = data.cbws-image.ubuntu.name
  ssh_username = "ubuntu"
  image_name   = "my-app-{{timestamp}}"
  image_family = "projects/my-project/families/my-app"

  # Remove the build's SSH key before the image is made.
  ssh_clear_authorized_keys = true
}

build {
  sources = ["source.cbws-machine.ubuntu"]

  provisioner "shell" {
    inline = ["cloud-init status --wait", "sudo apt-get update"]
  }
}
```

See [`example/`](example) for a complete template.

### `cbws-machine`

| Option | Description |
|---|---|
| `project` | Project to build in. Defaults to `CBWS_PROJECT`. |
| `machine_type` (required) | E.g. `zones/nl-ein-1/types/g4.2`, or `machineTypes/g4.2` to let CBWS pick a zone. |
| `source_image` (required) | An image (`projects/<p>/images/<name>`) or an image family (`projects/<p>/families/<name>`). |
| `ssh_username` (required) | The default user of the image, e.g. `ubuntu` or `debian`. |
| `machine_name` | Defaults to `packer-<uuid>`. |
| `hostname` | Defaults to the machine name. |
| `user_data` / `user_data_file` | Cloud-init userdata. The SSH key for Packer is merged into it. |
| `image_name` | Name of the image, created in the build's project. Defaults to `packer-{{timestamp}}`. |
| `image_family` | Family to add the image to, e.g. `projects/my-project/families/my-app`. Created if it doesn't exist. |
| `skip_create_image` | Don't create an image, e.g. to test provisioners. |
| `state_timeout` | Timeout for machine operations. Defaults to `10m`. |
| `image_timeout` | Timeout for creating the image. Copying the disk takes minutes per GB. Defaults to `1h`. |
| `credentials_file`, `access_token`, `compute_endpoint` | Override credentials or the API endpoint. |

All the usual [SSH communicator](https://developer.hashicorp.com/packer/docs/communicators/ssh) options work as well.

### `cbws-image`

| Option | Description |
|---|---|
| `image` | Full image name. |
| `family` | Full image family name. Needs `machine_type`. |
| `machine_type` | Machine type to pick the family's image for. |

Outputs `name`, `parent` and `family`.

## Development

Requires Go 1.26.11 or newer.

```sh
make build     # build the plugin
make test      # unit tests
make generate  # regenerate HCL2 specs and docs after changing a config struct
make dev       # install the local build into Packer
```

`make testacc` runs the example against the real API, which creates (and deletes) a machine.

The `e2e` workflow does the same on GitHub with [`e2e/build.pkr.hcl`](e2e/build.pkr.hcl). It
authenticates with [CBWS auth](https://github.com/marketplace/actions/cbws-auth) and needs the
repository variables `CBWS_PROVIDER`, `CBWS_SERVICE_ACCOUNT` and `CBWS_PROJECT`.

## License

[Mozilla Public License 2.0](LICENSE)
