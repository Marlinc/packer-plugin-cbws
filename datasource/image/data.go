// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:generate packer-sdc mapstructure-to-hcl2 -type Config,DatasourceOutput
//go:generate packer-sdc struct-markdown

// Package image implements the cbws-image data source.
package image

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/hcl2helper"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/zclconf/go-cty/cty"
	computepb "go.cbws.cloud/api/compute/v1alpha1"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

type Config struct {
	cbws.AccessConfig `mapstructure:",squash"`

	// Full name of the image, e.g. `projects/undercloud/images/ubuntu-2404-lts`.
	Image string `mapstructure:"image" required:"false"`
	// Full name of an image family, e.g.
	// `projects/undercloud/families/ubuntu-2404-lts`. Resolves to the current
	// image of the family for `machine_type`.
	Family string `mapstructure:"family" required:"false"`
	// Machine type to resolve the family for, e.g. `zones/nl-ein-1/types/g4.2`.
	// Required with `family`.
	MachineType string `mapstructure:"machine_type" required:"false"`
}

type DatasourceOutput struct {
	// Full name of the image.
	Name string `mapstructure:"name"`
	// Project the image belongs to.
	Parent string `mapstructure:"parent"`
	// Family of the image, if any.
	Family string `mapstructure:"family"`
}

type Datasource struct {
	config Config
}

func (d *Datasource) ConfigSpec() hcldec.ObjectSpec { return d.config.FlatMapstructure().HCL2Spec() }

func (d *Datasource) OutputSpec() hcldec.ObjectSpec {
	return (&DatasourceOutput{}).FlatMapstructure().HCL2Spec()
}

func (d *Datasource) Configure(raws ...interface{}) error {
	if err := config.Decode(&d.config, nil, raws...); err != nil {
		return err
	}

	var errs *packersdk.MultiError
	errs = packersdk.MultiErrorAppend(errs, d.config.AccessConfig.Prepare()...)

	switch {
	case d.config.Image == "" && d.config.Family == "":
		errs = packersdk.MultiErrorAppend(errs, errors.New("one of image or family is required"))
	case d.config.Image != "" && d.config.Family != "":
		errs = packersdk.MultiErrorAppend(errs, errors.New("image and family are mutually exclusive"))
	case d.config.Family != "" && d.config.MachineType == "":
		errs = packersdk.MultiErrorAppend(errs, errors.New("machine_type is required with family"))
	}

	if errs != nil && len(errs.Errors) > 0 {
		return errs
	}

	return nil
}

func (d *Datasource) Execute() (cty.Value, error) {
	ctx := context.Background()
	empty := hcl2helper.HCL2ValueFromConfig(DatasourceOutput{}, d.OutputSpec())

	client, err := d.config.ComputeClient(ctx)
	if err != nil {
		return empty, err
	}

	var img *computepb.Image
	if d.config.Family != "" {
		img, err = client.UnderlyingClient().GetImageFromFamily(ctx, &computepb.GetImageFromFamilyRequest{
			Name:        d.config.Family,
			MachineType: d.config.MachineType,
		})
	} else {
		img, err = client.UnderlyingClient().GetImage(ctx, &computepb.GetImageRequest{Name: d.config.Image})
	}
	if err != nil {
		return empty, fmt.Errorf("getting image: %w", err)
	}

	return hcl2helper.HCL2ValueFromConfig(DatasourceOutput{
		Name:   img.GetName(),
		Parent: img.GetParent(),
		Family: img.GetFamily(),
	}, d.OutputSpec()), nil
}
