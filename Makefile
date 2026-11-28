NAME := cbws
BINARY := packer-plugin-$(NAME)
PLUGIN_FQN := github.com/marlinc/$(NAME)
SDK_VERSION ?= $(shell go list -m -f '{{.Version}}' github.com/hashicorp/packer-plugin-sdk)

.PHONY: build test generate install-packer-sdc dev testacc

build:
	go build -o $(BINARY) .

test:
	go test ./...

install-packer-sdc:
	go install github.com/hashicorp/packer-plugin-sdk/cmd/packer-sdc@$(SDK_VERSION)

generate: install-packer-sdc
	PATH="$$(go env GOPATH)/bin:$$PATH" go generate ./...

dev: build
	packer plugins install --path $(BINARY) $(PLUGIN_FQN)

# Creates a real machine
testacc: dev
	cd example && packer init . && packer build .
