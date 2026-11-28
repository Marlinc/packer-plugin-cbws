// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	computepb "go.cbws.cloud/api/compute/v1alpha1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })
	return &buf
}

func TestLogCallsError(t *testing.T) {
	buf := captureLog(t)

	st, err := status.New(codes.PermissionDenied, "denied").WithDetails(&errdetails.RequestInfo{RequestId: "0123456789abcdef0123456789abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	invoker := func(context.Context, string, interface{}, interface{}, *grpc.ClientConn, ...grpc.CallOption) error {
		return st.Err()
	}

	if err := logCalls(context.Background(), "/svc/Method", nil, nil, nil, invoker); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("error = %v, want the invoker's error", err)
	}

	out := buf.String()
	for _, want := range []string{"/svc/Method", "PermissionDenied", "request id 0123456789abcdef0123456789abcdef"} {
		if !strings.Contains(out, want) {
			t.Errorf("log %q does not contain %q", out, want)
		}
	}
}

func TestLogCallsOK(t *testing.T) {
	buf := captureLog(t)

	invoker := func(context.Context, string, interface{}, interface{}, *grpc.ClientConn, ...grpc.CallOption) error {
		return nil
	}
	if err := logCalls(context.Background(), "/svc/Method", nil, nil, nil, invoker); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "/svc/Method: OK") {
		t.Errorf("log %q does not report OK", buf.String())
	}
}

func TestOperationState(t *testing.T) {
	md, err := anypb.New(&computepb.CreateMachineMetadata{
		State:   computepb.Machine_STATE_PROVISIONING,
		Machine: &computepb.Machine{Userdata: "secret"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := operationState(&longrunningpb.Operation{Metadata: md})
	if got != " state=STATE_PROVISIONING" {
		t.Errorf("operationState() = %q", got)
	}
	if strings.Contains(got, "secret") {
		t.Errorf("operationState() leaks the machine: %q", got)
	}
	if got := operationState(&longrunningpb.Operation{}); got != "" {
		t.Errorf("operationState() without metadata = %q, want empty", got)
	}
}
