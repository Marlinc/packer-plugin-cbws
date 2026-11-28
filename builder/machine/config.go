// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:generate packer-sdc mapstructure-to-hcl2 -type Config
//go:generate packer-sdc struct-markdown

package machine

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"
	"github.com/hashicorp/packer-plugin-sdk/uuid"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

var (
	machineIDPattern = regexp.MustCompile(`^[a-zA-Z0-9-]*[a-zA-Z0-9]$`)
	imageIDPattern   = regexp.MustCompile(`^[a-z][a-zA-Z0-9-.]*[a-zA-Z0-9]$`)
	familyPattern    = regexp.MustCompile(`^projects/[^/]+/families/[^/]+$`)
)

type Config struct {
	common.PackerConfig `mapstructure:",squash"`
	cbws.AccessConfig   `mapstructure:",squash"`
	Comm                communicator.Config `mapstructure:",squash"`

	// Machine type to build on, e.g. `zones/nl-ein-1/types/g4.2`. Use
	// `machineTypes/g4.2` to let CBWS pick the zone.
	MachineType string `mapstructure:"machine_type" required:"true"`
	// Image to start from: either an image like
	// `projects/undercloud/images/ubuntu-2404-lts` or a family like
	// `projects/undercloud/families/ubuntu-2404-lts`.
	SourceImage string `mapstructure:"source_image" required:"true"`
	// Name of the build machine. Defaults to `packer-<uuid>`.
	MachineName string `mapstructure:"machine_name" required:"false"`
	// Hostname of the build machine. Defaults to the machine name.
	Hostname string `mapstructure:"hostname" required:"false"`
	// Cloud-init userdata for the build machine.
	UserData string `mapstructure:"user_data" required:"false"`
	// Path to a file containing cloud-init userdata.
	UserDataFile string `mapstructure:"user_data_file" required:"false"`
	// Name of the resulting image, without the `projects/<project>/images/`
	// prefix. Defaults to `packer-{{timestamp}}`.
	ImageName string `mapstructure:"image_name" required:"false"`
	// Image family to add the image to, e.g.
	// `projects/my-project/families/my-app`. The family is created if it
	// doesn't exist yet.
	ImageFamily string `mapstructure:"image_family" required:"false"`
	// Run the build without creating an image, e.g. to test provisioners.
	SkipCreateImage bool `mapstructure:"skip_create_image" required:"false"`
	// Timeout for each machine operation. Defaults to `10m`.
	StateTimeout time.Duration `mapstructure:"state_timeout" required:"false"`
	// Timeout for creating the image. Copying the disk can take several
	// minutes per GB. Defaults to `1h`.
	ImageTimeout time.Duration `mapstructure:"image_timeout" required:"false"`

	ctx interpolate.Context
}

func (c *Config) Prepare(raws ...interface{}) ([]string, error) {
	err := config.Decode(c, &config.DecodeOpts{
		PluginType:         BuilderID,
		Interpolate:        true,
		InterpolateContext: &c.ctx,
		InterpolateFilter: &interpolate.RenderFilter{
			Exclude: []string{"user_data"},
		},
	}, raws...)
	if err != nil {
		return nil, err
	}

	var errs *packersdk.MultiError
	errs = packersdk.MultiErrorAppend(errs, c.AccessConfig.Prepare()...)

	if c.MachineName == "" {
		c.MachineName = "packer-" + uuid.TimeOrderedUUID()
	}
	if !machineIDPattern.MatchString(c.MachineName) {
		errs = packersdk.MultiErrorAppend(errs, fmt.Errorf("invalid machine_name %q: only letters, digits and hyphens are allowed, and it can't end with a hyphen", c.MachineName))
	}
	if c.ImageName == "" {
		name, err := interpolate.Render("packer-{{timestamp}}", nil)
		if err != nil {
			errs = packersdk.MultiErrorAppend(errs, err)
		}
		c.ImageName = name
	}
	if !imageIDPattern.MatchString(c.ImageName) {
		errs = packersdk.MultiErrorAppend(errs, fmt.Errorf("invalid image_name %q: it must start with a lowercase letter, contain only letters, digits, hyphens and dots, and end with a letter or digit", c.ImageName))
	}
	if c.ImageFamily != "" && !familyPattern.MatchString(c.ImageFamily) {
		errs = packersdk.MultiErrorAppend(errs, fmt.Errorf("invalid image_family %q: use projects/<project>/families/<family>", c.ImageFamily))
	}
	if c.StateTimeout == 0 {
		c.StateTimeout = 10 * time.Minute
	}
	if c.ImageTimeout == 0 {
		c.ImageTimeout = time.Hour
	}

	if c.MachineType == "" {
		errs = packersdk.MultiErrorAppend(errs, errors.New("machine_type is required"))
	}
	if c.SourceImage == "" {
		errs = packersdk.MultiErrorAppend(errs, errors.New("source_image is required"))
	}

	if c.UserData != "" && c.UserDataFile != "" {
		errs = packersdk.MultiErrorAppend(errs, errors.New("user_data and user_data_file are mutually exclusive"))
	}
	if c.UserDataFile != "" {
		if _, err := os.Stat(c.UserDataFile); err != nil {
			errs = packersdk.MultiErrorAppend(errs, fmt.Errorf("user_data_file: %w", err))
		}
	}

	// The SSH key is installed for the default user of the image, so there is
	// no sensible default here.
	if (c.Comm.Type == "ssh" || c.Comm.Type == "") && c.Comm.SSHUsername == "" {
		errs = packersdk.MultiErrorAppend(errs, errors.New("ssh_username is required, e.g. \"ubuntu\""))
	}
	// The SSH key is installed with this name as its comment, so that
	// ssh_clear_authorized_keys can find and remove it before the image is made.
	if c.Comm.SSHTemporaryKeyPairName == "" {
		c.Comm.SSHTemporaryKeyPairName = "packer_" + uuid.TimeOrderedUUID()
	}
	errs = packersdk.MultiErrorAppend(errs, c.Comm.Prepare(&c.ctx)...)

	if errs != nil && len(errs.Errors) > 0 {
		return nil, errs
	}

	return nil, nil
}
