// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Command delete-image deletes an image, for cleaning up after e2e builds.
// The cbws CLI can't delete images yet. An image that is still being created
// is deleted once creation has finished.
//
//	go run ./e2e/delete-image projects/my-project/images/my-image
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/marlinc/packer-plugin-cbws/internal/cbws"
)

func main() {
	if len(os.Args) != 2 || !strings.HasPrefix(os.Args[1], "projects/") {
		fmt.Fprintln(os.Stderr, "usage: delete-image projects/<project>/images/<image>")
		os.Exit(2)
	}
	name := os.Args[1]

	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	access := cbws.AccessConfig{Project: strings.Split(name, "/")[1]}
	client, err := access.ComputeClient(ctx)
	if err != nil {
		fail(err)
	}
	if err := cbws.DeleteImage(ctx, client, name); err != nil {
		fail(err)
	}
	fmt.Printf("%s is gone\n", name)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
