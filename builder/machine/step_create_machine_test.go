// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"testing"

	computepb "go.cbws.cloud/api/compute/v1alpha1"
)

func TestConnectAddress(t *testing.T) {
	cases := map[string]struct {
		machine *computepb.Machine
		want    string
	}{
		"nil machine":  {nil, ""},
		"no addresses": {&computepb.Machine{}, ""},
		"ipv4 only":    {&computepb.Machine{Address: "192.0.2.10"}, "192.0.2.10"},
		"ipv6 only":    {&computepb.Machine{Ipv6Address: "2001:db8::10"}, "2001:db8::10"},
		"both prefers ipv4": {
			&computepb.Machine{Address: "192.0.2.10", Ipv6Address: "2001:db8::10"}, "192.0.2.10",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := connectAddress(tc.machine); got != tc.want {
				t.Fatalf("connectAddress() = %q, want %q", got, tc.want)
			}
		})
	}
}
