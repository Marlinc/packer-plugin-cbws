// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package machine

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"strings"

	"gopkg.in/yaml.v3"
)

// Appends our ssh_authorized_keys to the user's instead of replacing them.
const keyMergeHow = "list(append)+dict(no_replace,recurse_list)+str()"

// buildUserData adds the SSH public key to the userdata as cloud-config, in
// addition to sending it in ssh_keys, so the key also ends up on the machine
// when the user passes their own userdata. If the user passes userdata, both
// are combined into a multipart message.
//
// The returned warning is set when the userdata format can't be combined;
// the userdata is then sent as is.
func buildUserData(userData, publicKey string) (string, string, error) {
	publicKey = strings.TrimSpace(publicKey)
	if publicKey == "" {
		return userData, "", nil
	}

	keyConfig, err := yaml.Marshal(map[string]interface{}{
		"ssh_authorized_keys": []string{publicKey},
		"merge_how":           keyMergeHow,
	})
	if err != nil {
		return "", "", err
	}
	keyPart := "#cloud-config\n" + string(keyConfig)

	if strings.TrimSpace(userData) == "" {
		return keyPart, "", nil
	}

	userType, ok := userDataContentType(userData)
	if !ok {
		return userData, "can't add the SSH key to user_data in this format, relying on ssh_keys only", nil
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fmt.Fprintf(&buf, "Content-Type: multipart/mixed; boundary=%q\nMIME-Version: 1.0\n\n", w.Boundary())

	// Key part last, so its merge_how applies.
	for _, part := range []struct{ contentType, body string }{
		{userType, userData},
		{"text/cloud-config", keyPart},
	} {
		h := textproto.MIMEHeader{}
		h.Set("Content-Type", part.contentType+`; charset="utf-8"`)
		h.Set("MIME-Version", "1.0")
		pw, err := w.CreatePart(h)
		if err != nil {
			return "", "", err
		}
		if _, err := pw.Write([]byte(part.body)); err != nil {
			return "", "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", "", err
	}

	return buf.String(), "", nil
}

// userDataContentType returns the cloud-init MIME type for userdata, based on
// its first line.
func userDataContentType(userData string) (string, bool) {
	switch {
	case strings.HasPrefix(userData, "#cloud-config"):
		return "text/cloud-config", true
	case strings.HasPrefix(userData, "#!"):
		return "text/x-shellscript", true
	case strings.HasPrefix(userData, "#cloud-boothook"):
		return "text/cloud-boothook", true
	default:
		return "", false
	}
}
