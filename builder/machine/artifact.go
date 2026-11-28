// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"context"
	"fmt"
	"time"

	computesdk "go.cbws.cloud/sdk/cbws/compute/v1alpha1"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

// Artifact is an image created by the builder.
type Artifact struct {
	ImageName string // e.g. projects/my-project/images/packer-1700000000
	StateData map[string]interface{}

	client *computesdk.Client
}

func (*Artifact) BuilderId() string { return BuilderID }

func (*Artifact) Files() []string { return nil }

func (a *Artifact) Id() string { return a.ImageName }

func (a *Artifact) String() string { return fmt.Sprintf("Image created: %s", a.ImageName) }

func (a *Artifact) State(name string) interface{} { return a.StateData[name] }

func (a *Artifact) Destroy() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	return cbws.DeleteImage(ctx, a.client, a.ImageName)
}
