// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package image

import (
	"strings"
	"testing"
)

func TestConfigure(t *testing.T) {
	cases := map[string]struct {
		raw     map[string]interface{}
		wantErr string
	}{
		"image":               {map[string]interface{}{"project": "p", "image": "projects/undercloud/images/x"}, ""},
		"family":              {map[string]interface{}{"project": "p", "family": "projects/undercloud/families/x", "machine_type": "zones/nl-ein-1/types/g4.2"}, ""},
		"neither":             {map[string]interface{}{"project": "p"}, "one of image or family"},
		"both":                {map[string]interface{}{"project": "p", "image": "a", "family": "b", "machine_type": "c"}, "mutually exclusive"},
		"family without type": {map[string]interface{}{"project": "p", "family": "b"}, "machine_type is required"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var d Datasource
			err := d.Configure(tc.raw)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("Configure: %v", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("Configure error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
