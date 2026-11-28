// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakeOperations returns the results in order, one per WaitOperation call.
type fakeOperations struct {
	longrunningpb.OperationsClient
	results []func() (*longrunningpb.Operation, error)
	calls   int
}

func (f *fakeOperations) WaitOperation(context.Context, *longrunningpb.WaitOperationRequest, ...grpc.CallOption) (*longrunningpb.Operation, error) {
	r := f.results[f.calls]
	f.calls++
	return r()
}

func TestWaitOperationRetriesCallTimeouts(t *testing.T) {
	ops := &fakeOperations{results: []func() (*longrunningpb.Operation, error){
		func() (*longrunningpb.Operation, error) {
			return nil, status.Error(codes.DeadlineExceeded, "call timed out")
		},
		func() (*longrunningpb.Operation, error) {
			return &longrunningpb.Operation{Name: "operations/x", Done: true}, nil
		},
	}}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	op, err := WaitOperation(ctx, ops, &longrunningpb.Operation{Name: "operations/x"})
	if err != nil {
		t.Fatalf("WaitOperation: %v", err)
	}
	if !op.GetDone() || ops.calls != 2 {
		t.Fatalf("done=%t calls=%d, want done after 2 calls", op.GetDone(), ops.calls)
	}
}

func TestWaitOperationStopsOnOtherErrors(t *testing.T) {
	ops := &fakeOperations{results: []func() (*longrunningpb.Operation, error){
		func() (*longrunningpb.Operation, error) { return nil, status.Error(codes.PermissionDenied, "no") },
	}}

	_, err := WaitOperation(context.Background(), ops, &longrunningpb.Operation{Name: "operations/x"})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("err = %v, want PermissionDenied", err)
	}
}

func TestWaitOperationFailedOperation(t *testing.T) {
	ops := &fakeOperations{}
	done := &longrunningpb.Operation{
		Name:   "operations/x",
		Done:   true,
		Result: &longrunningpb.Operation_Error{Error: &spb.Status{Code: int32(codes.Internal), Message: "boom"}},
	}

	if _, err := WaitOperation(context.Background(), ops, done); err == nil {
		t.Fatal("WaitOperation succeeded for a failed operation")
	}
}
