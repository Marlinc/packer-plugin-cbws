// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package machine implements the cbws-machine builder.
package machine

import (
	"context"
	"fmt"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

const BuilderID = "cbws.machine"

const (
	stateConfig  = "config"
	stateHook    = "hook"
	stateUI      = "ui"
	stateClient  = "client"
	stateMachine = "machine_name"
	stateAddress = "machine_address"
	stateImage   = "image_name"
)

type Builder struct {
	config Config
	runner multistep.Runner
}

func (b *Builder) ConfigSpec() hcldec.ObjectSpec { return b.config.FlatMapstructure().HCL2Spec() }

func (b *Builder) Prepare(raws ...interface{}) ([]string, []string, error) {
	warnings, err := b.config.Prepare(raws...)
	if err != nil {
		return nil, warnings, err
	}

	return []string{"image_name", "machine_name"}, warnings, nil
}

func (b *Builder) Run(ctx context.Context, ui packersdk.Ui, hook packersdk.Hook) (packersdk.Artifact, error) {
	client, err := b.config.ComputeClient(ctx)
	if err != nil {
		return nil, err
	}

	state := new(multistep.BasicStateBag)
	state.Put(stateConfig, &b.config)
	state.Put(stateHook, hook)
	state.Put(stateUI, ui)
	state.Put(stateClient, client)

	steps := []multistep.Step{
		&communicator.StepSSHKeyGen{
			CommConf:            &b.config.Comm,
			SSHTemporaryKeyPair: b.config.Comm.SSH.SSHTemporaryKeyPair,
		},
		multistep.If(b.config.PackerDebug && b.config.Comm.SSHPrivateKeyFile == "",
			&communicator.StepDumpSSHKey{
				Path: fmt.Sprintf("cbws_%s.pem", b.config.PackerBuildName),
				SSH:  &b.config.Comm.SSH,
			},
		),
		&stepCreateMachine{},
		&communicator.StepConnect{
			Config:    &b.config.Comm,
			Host:      communicator.CommHost(b.config.Comm.Host(), stateAddress),
			SSHConfig: b.config.Comm.SSHConfigFunc(),
		},
		&commonsteps.StepProvision{},
		&commonsteps.StepCleanupTempKeys{Comm: &b.config.Comm},
		multistep.If(!b.config.SkipCreateImage, &stepStopMachine{}),
		multistep.If(!b.config.SkipCreateImage, &stepCreateImage{}),
	}

	b.runner = commonsteps.NewRunner(steps, b.config.PackerConfig, ui)
	b.runner.Run(ctx, state)

	if rawErr, ok := state.GetOk("error"); ok {
		return nil, rawErr.(error)
	}

	imageName, ok := state.GetOk(stateImage)
	if !ok {
		return nil, nil
	}

	return &Artifact{
		ImageName: imageName.(string),
		StateData: map[string]interface{}{
			"generated_data": state.Get("generated_data"),
		},
		client: client,
	}, nil
}
