// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	computepb "go.cbws.cloud/api/compute/v1alpha1"
	computesdk "go.cbws.cloud/sdk/cbws/compute/v1alpha1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

// stepCreateMachine creates the build machine and deletes it on cleanup.
type stepCreateMachine struct {
	machineName string // set once the create call succeeded
}

func (s *stepCreateMachine) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	c := state.Get(stateConfig).(*Config)
	ui := state.Get(stateUI).(packersdk.Ui)
	client := state.Get(stateClient).(*computesdk.Client)

	userData := c.UserData
	if c.UserDataFile != "" {
		data, err := os.ReadFile(c.UserDataFile)
		if err != nil {
			return halt(state, ui, fmt.Errorf("reading user_data_file: %w", err))
		}
		userData = string(data)
	}

	var sshKeys []string
	if key := strings.TrimSpace(string(c.Comm.SSHPublicKey)); key != "" {
		sshKeys = append(sshKeys, key)
	}

	userData, warning, err := buildUserData(userData, string(c.Comm.SSHPublicKey))
	if err != nil {
		return halt(state, ui, err)
	}
	if warning != "" {
		ui.Error(fmt.Sprintf("Warning: %s", warning))
	}

	name := fmt.Sprintf("%s/machines/%s", c.ProjectName(), c.MachineName)
	ui.Say(fmt.Sprintf("Creating machine %s (type %s, image %s)...", name, c.MachineType, c.SourceImage))

	op, err := client.UnderlyingClient().CreateMachine(cbws.WithIdempotencyKey(ctx), &computepb.CreateMachineRequest{
		Parent:    c.ProjectName(),
		MachineId: c.MachineName,
		Machine: &computepb.Machine{
			Type:     c.MachineType,
			Image:    c.SourceImage,
			Hostname: c.Hostname,
			SshKeys:  sshKeys,
			Userdata: userData,
		},
	})
	if err != nil {
		return halt(state, ui, fmt.Errorf("creating machine %s: %w", name, err))
	}
	s.machineName = name
	state.Put(stateMachine, name)
	ui.Message(fmt.Sprintf("Waiting for %s...", op.GetName()))

	waitCtx, cancel := context.WithTimeout(ctx, c.StateTimeout)
	defer cancel()
	finished, err := cbws.WaitOperation(waitCtx, client.Longrunning(), op)
	if err != nil {
		return halt(state, ui, fmt.Errorf("creating machine %s: %w", name, err))
	}

	// Take the addresses from the operation metadata, or look the machine up.
	var machine *computepb.Machine
	meta := new(computepb.CreateMachineMetadata)
	if finished.GetMetadata() != nil && finished.GetMetadata().UnmarshalTo(meta) == nil {
		machine = meta.GetMachine()
	}
	if connectAddress(machine) == "" {
		machine, err = client.UnderlyingClient().GetMachine(ctx, &computepb.GetMachineRequest{Name: name})
		if err != nil {
			return halt(state, ui, fmt.Errorf("reading machine %s: %w", name, err))
		}
	}

	address := connectAddress(machine)
	if address == "" {
		return halt(state, ui, fmt.Errorf("machine %s has no IP address", name))
	}

	ui.Say(fmt.Sprintf("Machine %s is up at %s", name, address))
	state.Put(stateAddress, address)

	return multistep.ActionContinue
}

// connectAddress prefers IPv4 and falls back to IPv6.
func connectAddress(machine *computepb.Machine) string {
	if v4 := machine.GetAddress(); v4 != "" {
		return v4
	}

	return machine.GetIpv6Address()
}

func (s *stepCreateMachine) Cleanup(state multistep.StateBag) {
	if s.machineName == "" {
		return
	}

	c := state.Get(stateConfig).(*Config)
	ui := state.Get(stateUI).(packersdk.Ui)
	client := state.Get(stateClient).(*computesdk.Client)

	// The build context may already be cancelled at this point.
	ctx, cancel := context.WithTimeout(context.Background(), c.StateTimeout)
	defer cancel()

	ui.Say(fmt.Sprintf("Deleting machine %s...", s.machineName))
	op, err := client.UnderlyingClient().DeleteMachine(cbws.WithIdempotencyKey(ctx), &computepb.DeleteMachineRequest{Name: s.machineName})
	if status.Code(err) == codes.NotFound {
		return
	}
	if err == nil {
		_, err = cbws.WaitOperation(ctx, client.Longrunning(), op)
	}
	if err != nil {
		ui.Error(fmt.Sprintf("Error deleting machine %s, please delete it manually: %s", s.machineName, err))
	}
}

func halt(state multistep.StateBag, ui packersdk.Ui, err error) multistep.StepAction {
	state.Put("error", err)
	ui.Error(err.Error())

	return multistep.ActionHalt
}
