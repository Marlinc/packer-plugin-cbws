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

// stepCreateImage creates an image from the stopped build machine. If the
// build fails after the image was requested, the image is deleted again.
type stepCreateImage struct {
	imageName string // set once the create call succeeded
}

func (s *stepCreateImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	c := state.Get(stateConfig).(*Config)
	ui := state.Get(stateUI).(packersdk.Ui)
	client := state.Get(stateClient).(*computesdk.Client)
	machine := state.Get(stateMachine).(string)

	name := fmt.Sprintf("%s/images/%s", c.ProjectName(), c.ImageName)
	ui.Say(fmt.Sprintf("Creating image %s from %s...", name, machine))

	op, err := client.UnderlyingClient().CreateImage(cbws.WithIdempotencyKey(ctx), &computepb.CreateImageRequest{
		Parent:  c.ProjectName(),
		ImageId: c.ImageName,
		Image: &computepb.Image{
			SourceMachine: machine,
			Family:        c.ImageFamily,
		},
	})
	if err != nil {
		return halt(state, ui, fmt.Errorf("creating image %s: %w", name, err))
	}
	s.imageName = name
	ui.Message(fmt.Sprintf("Waiting for %s, this can take several minutes...", op.GetName()))

	waitCtx, cancel := context.WithTimeout(ctx, c.ImageTimeout)
	defer cancel()
	if _, err := cbws.WaitOperation(waitCtx, client.Longrunning(), op); err != nil {
		return halt(state, ui, fmt.Errorf("creating image %s: %w", name, err))
	}

	image, err := client.UnderlyingClient().GetImage(ctx, &computepb.GetImageRequest{Name: name})
	if err != nil {
		return halt(state, ui, fmt.Errorf("reading image %s: %w", name, err))
	}
	if image.GetState() != computepb.Image_STATE_READY {
		return halt(state, ui, fmt.Errorf("image %s is %s, not STATE_READY", name, image.GetState()))
	}

	ui.Say(fmt.Sprintf("Image %s is ready", name))
	state.Put(stateImage, name)

	return multistep.ActionContinue
}

func (s *stepCreateImage) Cleanup(state multistep.StateBag) {
	if s.imageName == "" {
		return
	}
	_, cancelled := state.GetOk(multistep.StateCancelled)
	_, halted := state.GetOk(multistep.StateHalted)
	if !cancelled && !halted {
		return
	}

	c := state.Get(stateConfig).(*Config)
	ui := state.Get(stateUI).(packersdk.Ui)
	client := state.Get(stateClient).(*computesdk.Client)

	// An image that is still being created has to finish first, so this can
	// take as long as creating it.
	ui.Say(fmt.Sprintf("Deleting image %s because the build did not finish...", s.imageName))
	ctx, cancel := context.WithTimeout(context.Background(), c.ImageTimeout)
	defer cancel()
	if err := cbws.DeleteImage(ctx, client, s.imageName); err != nil {
		ui.Error(fmt.Sprintf("Error deleting image %s, please delete it manually: %s", s.imageName, err))
	}
}
