package machine

import (
	"context"
	"errors"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

// stepCreateImage will create an image from the stopped build machine. The
// compute API has no call for this yet, and Config.Prepare rejects builds
// without skip_create_image, so this step is never reached for now.
type stepCreateImage struct{}

func (s *stepCreateImage) Run(_ context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get(stateUI).(packersdk.Ui)

	return halt(state, ui, errors.New("creating images is not supported yet"))
}

func (s *stepCreateImage) Cleanup(multistep.StateBag) {}
