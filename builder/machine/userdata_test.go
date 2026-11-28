// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"io"
	"mime"
	"mime/multipart"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const testKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAItest packer"

func TestBuildUserDataKeyOnly(t *testing.T) {
	got, warning, err := buildUserData("", testKey+"\n")
	if err != nil || warning != "" {
		t.Fatalf("buildUserData: err=%v warning=%q", err, warning)
	}
	if !strings.HasPrefix(got, "#cloud-config\n") {
		t.Fatalf("userdata does not start with #cloud-config: %q", got)
	}

	var doc struct {
		Keys []string `yaml:"ssh_authorized_keys"`
	}
	if err := yaml.Unmarshal([]byte(got), &doc); err != nil {
		t.Fatalf("userdata is not YAML: %v", err)
	}
	if len(doc.Keys) != 1 || doc.Keys[0] != testKey {
		t.Fatalf("ssh_authorized_keys = %q, want [%q]", doc.Keys, testKey)
	}
}

func TestBuildUserDataNoKey(t *testing.T) {
	got, _, err := buildUserData("#!/bin/sh\ntrue\n", "")
	if err != nil || got != "#!/bin/sh\ntrue\n" {
		t.Fatalf("buildUserData = %q, %v; want the userdata unchanged", got, err)
	}
}

func TestBuildUserDataMultipart(t *testing.T) {
	user := "#!/bin/sh\necho hello\n"
	got, warning, err := buildUserData(user, testKey)
	if err != nil || warning != "" {
		t.Fatalf("buildUserData: err=%v warning=%q", err, warning)
	}

	header, body, ok := strings.Cut(got, "\n\n")
	if !ok {
		t.Fatalf("no header separator in %q", got)
	}
	ct := strings.TrimPrefix(strings.SplitN(header, "\n", 2)[0], "Content-Type: ")
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil || mediaType != "multipart/mixed" {
		t.Fatalf("Content-Type %q: %v", ct, err)
	}

	r := multipart.NewReader(strings.NewReader(body), params["boundary"])
	var types, bodies []string
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("NextPart: %v", err)
		}
		b, _ := io.ReadAll(p)
		types = append(types, p.Header.Get("Content-Type"))
		bodies = append(bodies, string(b))
	}

	if len(types) != 2 {
		t.Fatalf("got %d parts, want 2", len(types))
	}
	if !strings.HasPrefix(types[0], "text/x-shellscript") || bodies[0] != user {
		t.Errorf("part 1 = %q %q, want the user's shell script", types[0], bodies[0])
	}
	if !strings.HasPrefix(types[1], "text/cloud-config") || !strings.Contains(bodies[1], testKey) {
		t.Errorf("part 2 = %q %q, want cloud-config with the key", types[1], bodies[1])
	}
}

func TestBuildUserDataUnknownFormat(t *testing.T) {
	user := "Content-Type: multipart/mixed; boundary=x\n\n--x--\n"
	got, warning, err := buildUserData(user, testKey)
	if err != nil {
		t.Fatalf("buildUserData: %v", err)
	}
	if got != user || warning == "" {
		t.Fatalf("got %q warning %q; want the userdata unchanged and a warning", got, warning)
	}
}
