// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"fmt"
	"log"
	"time"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/google/uuid"
	computepb "go.cbws.cloud/api/compute/v1alpha1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

// waitTimeout is how long one WaitOperation call may block on the server. It
// stays below the client's per-call deadline for the operations service.
const waitTimeout = 25 * time.Second

// WithIdempotencyKey adds a new Idempotency-Key to the outgoing metadata.
func WithIdempotencyKey(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "Idempotency-Key", uuid.NewString())
}

// WaitOperation waits until op is done or ctx is cancelled, and returns an
// error if the operation failed.
func WaitOperation(ctx context.Context, ops longrunningpb.OperationsClient, op *longrunningpb.Operation) (*longrunningpb.Operation, error) {
	start := time.Now()
	log.Printf("[INFO] cbws: waiting for %s%s", op.GetName(), operationState(op))

	for !op.GetDone() {
		if err := ctx.Err(); err != nil {
			return op, fmt.Errorf("waiting for %s: %w", op.GetName(), err)
		}

		next, err := ops.WaitOperation(ctx, &longrunningpb.WaitOperationRequest{
			Name:    op.GetName(),
			Timeout: durationpb.New(waitTimeout),
		})
		if err != nil {
			// A single call timing out or hitting a transient error just means
			// asking again, as long as the caller's context has time left.
			if code := status.Code(err); (code == codes.DeadlineExceeded || code == codes.Unavailable) && ctx.Err() == nil {
				time.Sleep(time.Second)
				continue
			}
			return op, fmt.Errorf("waiting for %s: %w", op.GetName(), err)
		}
		op = next
		log.Printf("[DEBUG] cbws: %s done=%t after %s%s", op.GetName(), op.GetDone(), time.Since(start).Round(time.Second), operationState(op))
	}

	if opErr := op.GetError(); opErr != nil {
		log.Printf("[INFO] cbws: %s failed after %s", op.GetName(), time.Since(start).Round(time.Second))
		return op, fmt.Errorf("%s failed: %s (code %d)%s", op.GetName(), opErr.GetMessage(), opErr.GetCode(), operationErrorDetails(opErr))
	}

	log.Printf("[INFO] cbws: %s finished after %s", op.GetName(), time.Since(start).Round(time.Second))
	return op, nil
}

// operationState describes the operation metadata for the log, e.g.
// " state=STATE_PROVISIONING". Only the state is logged, not the machine.
func operationState(op *longrunningpb.Operation) string {
	md := op.GetMetadata()
	if md == nil {
		return ""
	}

	var create computepb.CreateMachineMetadata
	if md.MessageIs(&create) && md.UnmarshalTo(&create) == nil {
		return " state=" + create.GetState().String()
	}

	return ""
}
