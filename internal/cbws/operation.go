// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/durationpb"
)

const waitTimeout = time.Minute

// WithIdempotencyKey adds a new Idempotency-Key to the outgoing metadata.
func WithIdempotencyKey(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "Idempotency-Key", uuid.NewString())
}

// WaitOperation waits until op is done or ctx is cancelled, and returns an
// error if the operation failed.
func WaitOperation(ctx context.Context, ops longrunningpb.OperationsClient, op *longrunningpb.Operation) (*longrunningpb.Operation, error) {
	for !op.GetDone() {
		if err := ctx.Err(); err != nil {
			return op, fmt.Errorf("waiting for %s: %w", op.GetName(), err)
		}

		next, err := ops.WaitOperation(ctx, &longrunningpb.WaitOperationRequest{
			Name:    op.GetName(),
			Timeout: durationpb.New(waitTimeout),
		})
		if err != nil {
			return op, fmt.Errorf("waiting for %s: %w", op.GetName(), err)
		}
		op = next
	}

	if opErr := op.GetError(); opErr != nil {
		return op, fmt.Errorf("%s failed: %s (code %d)", op.GetName(), opErr.GetMessage(), opErr.GetCode())
	}

	return op, nil
}
