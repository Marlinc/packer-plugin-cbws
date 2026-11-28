// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestAuthorizedKeyLine(t *testing.T) {
	cases := map[string]struct{ key, name, want string }{
		"adds comment":     {"ssh-ed25519 AAAAkey\n", "packer_x", "ssh-ed25519 AAAAkey packer_x"},
		"replaces comment": {"ssh-ed25519 AAAAkey me@laptop", "packer_x", "ssh-ed25519 AAAAkey packer_x"},
		"no name":          {"ssh-ed25519 AAAAkey me@laptop", "", "ssh-ed25519 AAAAkey"},
		"empty key":        {"", "packer_x", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := authorizedKeyLine(tc.key, tc.name); got != tc.want {
				t.Fatalf("authorizedKeyLine() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConfigSetsTemporaryKeyPairName(t *testing.T) {
	var c Config
	if _, err := c.Prepare(validConfig()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(c.Comm.SSHTemporaryKeyPairName, "packer_") {
		t.Fatalf("SSHTemporaryKeyPairName = %q, want packer_ prefix", c.Comm.SSHTemporaryKeyPairName)
	}
}

func TestRetry(t *testing.T) {
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = 10 * time.Second })

	calls := 0
	err := retry(context.Background(), 3, func() error {
		calls++
		if calls < 3 {
			return errors.New("transient")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d, want success on the third call", err, calls)
	}

	calls = 0
	err = retry(context.Background(), 3, func() error { calls++; return errors.New("still broken") })
	if err == nil || calls != 3 {
		t.Fatalf("err=%v calls=%d, want the last error after 3 calls", err, calls)
	}
}
