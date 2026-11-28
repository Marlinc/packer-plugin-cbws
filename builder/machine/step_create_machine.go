// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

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

	key := authorizedKeyLine(string(c.Comm.SSHPublicKey), c.Comm.SSHTemporaryKeyPairName)
	var sshKeys []string
	if key != "" {
		sshKeys = append(sshKeys, key)
	}

	userData, warning, err := buildUserData(userData, key)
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

// authorizedKeyLine returns the public key as an authorized_keys line with
// name as its comment, replacing any comment it had. Packer's
// ssh_clear_authorized_keys removes the lines that end in that name.
func authorizedKeyLine(publicKey, name string) string {
	fields := strings.Fields(publicKey)
	if len(fields) < 2 {
		return strings.TrimSpace(publicKey)
	}
	line := fields[0] + " " + fields[1]
	if name != "" {
		line += " " + name
	}
	return line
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
	err := retry(ctx, deleteAttempts, func() error { return deleteMachine(ctx, client, s.machineName) })
	if err == nil {
		return
	}

	// A machine that is left behind keeps costing money, so fail the build
	// instead of only printing the error.
	err = fmt.Errorf("could not delete build machine %s, please delete it manually: %w", s.machineName, err)
	if image, ok := state.GetOk(stateImage); ok {
		err = fmt.Errorf("image %s was created, but %w", image, err)
	}
	ui.Error(err.Error())
	if prev, ok := state.GetOk("error"); ok {
		err = errors.Join(prev.(error), err)
	}
	state.Put("error", err)
}

func deleteMachine(ctx context.Context, client *computesdk.Client, name string) error {
	op, err := client.UnderlyingClient().DeleteMachine(cbws.WithIdempotencyKey(ctx), &computepb.DeleteMachineRequest{Name: name})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = cbws.WaitOperation(ctx, client.Longrunning(), op)
	return err
}

const deleteAttempts = 3

// retryDelay is the pause after the first failed attempt; it doubles after
// each next one.
var retryDelay = 10 * time.Second

// retry calls fn up to attempts times until it succeeds or ctx is done, and
// returns the last error.
func retry(ctx context.Context, attempts int, fn func() error) error {
	delay := retryDelay
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		log.Printf("[INFO] cbws: attempt %d/%d failed, retrying in %s: %s", i+1, attempts, delay, err)
		select {
		case <-ctx.Done():
			return err
		case <-time.After(delay):
		}
		delay *= 2
	}
	return err
}

func halt(state multistep.StateBag, ui packersdk.Ui, err error) multistep.StepAction {
	state.Put("error", err)
	ui.Error(err.Error())

	return multistep.ActionHalt
}
