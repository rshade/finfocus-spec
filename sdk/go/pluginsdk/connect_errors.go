// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pluginsdk

import (
	"context"
	"errors"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectproto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// toConnectError converts an error carrying a gRPC status into a *connect.Error
// with the same code, message and details. nil, locally created *connect.Error values, and errors
// without a gRPC status are returned unchanged.
//
// An error from a pluginsdk.Client carries the child's status through GRPCStatus even though it wraps
// a *connect.Error. connect-go v2 reports a wrapped remote *connect.Error as Internal, so the status
// is converted first to keep a router plugin's forwarded code.
//
// connect-go reports any error that is not a *connect.Error as CodeUnknown, so
// without this conversion a gRPC status such as PermissionDenied would lose its
// code over Connect. The numeric values of codes.Code and connect.Code match
// for codes 1-16.
func toConnectError(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok || st.Code() == codes.OK {
		var connectErr *connect.Error
		if errors.As(err, &connectErr) {
			return err
		}
		return contextConnectError(err)
	}
	out := connect.NewError(connect.Code(st.Code()), st.Message())
	for _, detail := range st.Proto().GetDetails() {
		if d, detailErr := connectproto.NewErrorDetail(detail); detailErr == nil {
			out = out.WithDetail(d)
		}
	}
	return out
}

// contextConnectError keeps the code and text of a context error. connect-go v2 sends a plain error
// as a bare code with no message, so without this a deadline or cancellation would reach the client
// with no text.
func contextConnectError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeDeadlineExceeded, err.Error())
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, err.Error())
	}
	return err
}
