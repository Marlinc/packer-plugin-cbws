// Package version holds the plugin version. Release builds set Version and
// VersionPrerelease with -ldflags.
package version

import "github.com/hashicorp/packer-plugin-sdk/version"

var (
	Version           = "0.1.0"
	VersionPrerelease = "dev"
	VersionMetadata   = ""

	PluginVersion = version.NewPluginVersion(Version, VersionPrerelease, VersionMetadata)
)
