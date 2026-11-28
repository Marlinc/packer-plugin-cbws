// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	computepb "go.cbws.cloud/api/compute/v1alpha1"
	computesdk "go.cbws.cloud/sdk/cbws/compute/v1alpha1"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

// stepStopMachine stops the machine before the image is created.
type stepStopMachine struct{}

func (s *stepStopMachine) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	c := state.Get(stateConfig).(*Config)
	ui := state.Get(stateUI).(packersdk.Ui)
	client := state.Get(stateClient).(*computesdk.Client)
	name := state.Get(stateMachine).(string)

	ui.Say(fmt.Sprintf("Stopping machine %s...", name))
	op, err := client.UnderlyingClient().StopMachine(cbws.WithIdempotencyKey(ctx), &computepb.StopMachineRequest{Name: name})
	if err != nil {
		return halt(state, ui, fmt.Errorf("stopping machine %s: %w", name, err))
	}

	waitCtx, cancel := context.WithTimeout(ctx, c.StateTimeout)
	defer cancel()
	if _, err := cbws.WaitOperation(waitCtx, client.Longrunning(), op); err != nil {
		return halt(state, ui, fmt.Errorf("stopping machine %s: %w", name, err))
	}

	return multistep.ActionContinue
}

func (s *stepStopMachine) Cleanup(multistep.StateBag) {}
