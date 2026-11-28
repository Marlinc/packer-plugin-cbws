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
