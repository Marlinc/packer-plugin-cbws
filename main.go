// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"fmt"
	"os"

	"github.com/hashicorp/packer-plugin-sdk/plugin"

	"github.com/marlinc/packer-plugin-cbws/builder/machine"
	"github.com/marlinc/packer-plugin-cbws/datasource/image"
	"github.com/marlinc/packer-plugin-cbws/version"
)

func main() {
	pps := plugin.NewSet()
	pps.RegisterBuilder("machine", new(machine.Builder))
	pps.RegisterDatasource("image", new(image.Datasource))
	pps.SetVersion(version.PluginVersion)

	if err := pps.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
