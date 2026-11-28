// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"strings"
	"testing"
	"time"
)

func validConfig() map[string]interface{} {
	return map[string]interface{}{
		"project":           "my-project",
		"machine_type":      "zones/nl-ein-1/types/g4.2",
		"source_image":      "projects/undercloud/families/ubuntu-2404-lts",
		"ssh_username":      "ubuntu",
		"skip_create_image": true,
	}
}

func TestConfigPrepareDefaults(t *testing.T) {
	var c Config
	if _, err := c.Prepare(validConfig()); err != nil {
		t.Fatalf("Prepare: %v", err)
	}

	if !strings.HasPrefix(c.MachineName, "packer-") {
		t.Errorf("MachineName = %q, want packer- prefix", c.MachineName)
	}
	if !machineIDPattern.MatchString(c.MachineName) {
		t.Errorf("default MachineName %q is not a valid machine id", c.MachineName)
	}
	if !strings.HasPrefix(c.ImageName, "packer-") {
		t.Errorf("ImageName = %q, want packer- prefix", c.ImageName)
	}
	if c.StateTimeout != 10*time.Minute {
		t.Errorf("StateTimeout = %s, want 10m", c.StateTimeout)
	}
	if got := c.ProjectName(); got != "projects/my-project" {
		t.Errorf("ProjectName() = %q", got)
	}
}

func TestConfigPrepareProjectFromEnv(t *testing.T) {
	t.Setenv("CBWS_PROJECT", "env-project")
	raw := validConfig()
	delete(raw, "project")

	var c Config
	if _, err := c.Prepare(raw); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if c.Project != "env-project" {
		t.Errorf("Project = %q, want env-project", c.Project)
	}
}

func TestConfigPrepareErrors(t *testing.T) {
	t.Setenv("CBWS_PROJECT", "")

	cases := map[string]struct {
		mutate  func(map[string]interface{})
		wantErr string
	}{
		"missing project":      {func(m map[string]interface{}) { delete(m, "project") }, "project is required"},
		"missing machine_type": {func(m map[string]interface{}) { delete(m, "machine_type") }, "machine_type is required"},
		"missing source_image": {func(m map[string]interface{}) { delete(m, "source_image") }, "source_image is required"},
		"missing ssh_username": {func(m map[string]interface{}) { delete(m, "ssh_username") }, "ssh_username is required"},
		"image capture":        {func(m map[string]interface{}) { m["skip_create_image"] = false }, "not supported yet"},
		"bad machine_name":     {func(m map[string]interface{}) { m["machine_name"] = "bad_name-" }, "invalid machine_name"},
		"both user_data":       {func(m map[string]interface{}) { m["user_data"] = "x"; m["user_data_file"] = "config_test.go" }, "mutually exclusive"},
		"missing user_data_file": {
			func(m map[string]interface{}) { m["user_data_file"] = "does-not-exist" }, "user_data_file",
		},
		"both credentials": {
			func(m map[string]interface{}) { m["credentials_file"] = "a.json"; m["access_token"] = "t" }, "mutually exclusive",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			raw := validConfig()
			tc.mutate(raw)

			var c Config
			_, err := c.Prepare(raw)
			if err == nil {
				t.Fatalf("Prepare succeeded, want error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err, tc.wantErr)
			}
		})
	}
}
