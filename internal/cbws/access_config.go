// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:generate packer-sdc struct-markdown

// Package cbws contains the config and API helpers shared by the builder and
// the data source.
package cbws

import (
	"context"
	"errors"
	"fmt"
	"os"

	computesdk "go.cbws.cloud/sdk/cbws/compute/v1alpha1"
	"go.cbws.cloud/sdk/option"
	"golang.org/x/oauth2"
	"google.golang.org/grpc"

	"github.com/marlinc/packer-plugin-cbws/version"
)

// AccessConfig holds the project and credentials to use. Without
// `credentials_file` or `access_token`, the default credentials of the CBWS
// SDK are used (`CBWS_ACCESS_TOKEN`, `CBWS_CREDENTIALS`, or the `cbws` CLI
// login).
type AccessConfig struct {
	// The project to use, without the `projects/` prefix. Defaults to
	// `CBWS_PROJECT`.
	Project string `mapstructure:"project" required:"true"`
	// Path to a service account key file.
	CredentialsFile string `mapstructure:"credentials_file" required:"false"`
	// An OAuth2 access token. It is not refreshed, so it has to stay valid
	// for the whole build.
	AccessToken string `mapstructure:"access_token" required:"false"`
	// Compute API endpoint. Defaults to `dns:///compute.cbws.cloud:443`.
	ComputeEndpoint string `mapstructure:"compute_endpoint" required:"false"`
}

func (c *AccessConfig) Prepare() []error {
	var errs []error

	if c.Project == "" {
		c.Project = os.Getenv("CBWS_PROJECT")
	}
	if c.Project == "" {
		errs = append(errs, errors.New("project is required (or set CBWS_PROJECT)"))
	}
	if c.CredentialsFile != "" && c.AccessToken != "" {
		errs = append(errs, errors.New("credentials_file and access_token are mutually exclusive"))
	}

	return errs
}

// ProjectName returns the project resource name, e.g. projects/my-project.
func (c *AccessConfig) ProjectName() string {
	return "projects/" + c.Project
}

// Set by tests to dial a local server.
var extraClientOptions []option.ClientOption

// UserAgent returns the plugin's User-Agent product token. The SDK appends
// its own token after it.
func UserAgent() string {
	return "packer-plugin-cbws/" + version.PluginVersion.FormattedVersion()
}

func (c *AccessConfig) ComputeClient(ctx context.Context) (*computesdk.Client, error) {
	opts := []option.ClientOption{
		option.WithUserAgent(UserAgent()),
		option.WithGRPCDialOption(grpc.WithChainUnaryInterceptor(logCalls)),
	}

	switch {
	case c.CredentialsFile != "":
		opts = append(opts, option.WithCredentialsFile(c.CredentialsFile))
	case c.AccessToken != "":
		opts = append(opts, option.WithTokenSource(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: c.AccessToken})))
	}

	if c.ComputeEndpoint != "" {
		opts = append(opts, option.WithEndpoint(c.ComputeEndpoint))
	}
	opts = append(opts, extraClientOptions...)

	client, err := computesdk.NewClient(ctx, c.Project, opts...)
	if err != nil {
		return nil, fmt.Errorf("creating compute client: %w", err)
	}

	return client, nil
}
