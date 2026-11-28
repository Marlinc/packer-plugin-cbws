// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"fmt"
	"log"
	"time"

	computepb "go.cbws.cloud/api/compute/v1alpha1"
	computesdk "go.cbws.cloud/sdk/cbws/compute/v1alpha1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// imagePollInterval is how often DeleteImage checks an image that is still
// being created.
var imagePollInterval = 15 * time.Second

// DeleteImage deletes an image and waits for it. An image that is still being
// created can't be deleted, so it first waits until creation has finished or
// failed. An image that doesn't exist is not an error.
func DeleteImage(ctx context.Context, client *computesdk.Client, name string) error {
	for {
		image, err := client.UnderlyingClient().GetImage(ctx, &computepb.GetImageRequest{Name: name})
		if status.Code(err) == codes.NotFound {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading image %s: %w", name, err)
		}
		if image.GetState() != computepb.Image_STATE_CREATING {
			break
		}

		log.Printf("[INFO] cbws: %s is still being created, waiting before deleting it", name)
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %s to finish creating before deleting it: %w", name, ctx.Err())
		case <-time.After(imagePollInterval):
		}
	}

	op, err := client.UnderlyingClient().DeleteImage(WithIdempotencyKey(ctx), &computepb.DeleteImageRequest{Name: name})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("deleting image %s: %w", name, err)
	}
	if _, err := WaitOperation(ctx, client.Longrunning(), op); err != nil {
		return fmt.Errorf("deleting image %s: %w", name, err)
	}

	return nil
}
