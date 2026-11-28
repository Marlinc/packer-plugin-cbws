// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"errors"
	"fmt"
)

// Artifact is an image created by the builder.
type Artifact struct {
	ImageName string // e.g. projects/my-project/images/packer-1700000000
	StateData map[string]interface{}
}

func (*Artifact) BuilderId() string { return BuilderID }

func (*Artifact) Files() []string { return nil }

func (a *Artifact) Id() string { return a.ImageName }

func (a *Artifact) String() string { return fmt.Sprintf("Image created: %s", a.ImageName) }

func (a *Artifact) State(name string) interface{} { return a.StateData[name] }

func (a *Artifact) Destroy() error {
	return errors.New("deleting images is not supported yet")
}
