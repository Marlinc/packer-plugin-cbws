// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"log"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
)

// Plugin logs show up in the Packer log with PACKER_LOG=1.

// logCalls logs every API call with its result and duration. Request and
// response bodies are not logged, as they can contain userdata.
func logCalls(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	start := time.Now()
	err := invoker(ctx, method, req, reply, cc, opts...)
	elapsed := time.Since(start).Round(time.Millisecond)

	if err != nil {
		st := status.Convert(err)
		log.Printf("[DEBUG] cbws: %s: %s after %s: %s%s", method, st.Code(), elapsed, st.Message(), requestIDSuffix(st.Proto().GetDetails()))
		return err
	}

	log.Printf("[DEBUG] cbws: %s: OK after %s", method, elapsed)
	return nil
}

// requestIDSuffix returns " (request id ...)" when the error details carry a
// request ID, which helps when asking about a failed request.
func requestIDSuffix(details []*anypb.Any) string {
	for _, d := range details {
		var info errdetails.RequestInfo
		if d.UnmarshalTo(&info) == nil && info.GetRequestId() != "" {
			return " (request id " + info.GetRequestId() + ")"
		}
	}

	return ""
}

func operationErrorDetails(st *spb.Status) string {
	return requestIDSuffix(st.GetDetails())
}
