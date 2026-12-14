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
	"errors"

	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-spec/sdk/go/internal/grpcconv"
)

// rpcStatusError carries the gRPC status of a failed Client call. The connect-go client reports
// every failure, over any wire protocol, as a *connect.Error, which has no GRPCStatus method.
// A plugin that returns such an error from a gRPC handler (a routing plugin forwarding to a
// child, for example) would otherwise reach the host as codes.Unknown.
//
// The wrapped error is unchanged: Error, Unwrap, errors.Is, and errors.As behave as before.
type rpcStatusError struct {
	error

	status *status.Status
}

func (e *rpcStatusError) Unwrap() error { return e.error }

// GRPCStatus reports the code, message, and details the child plugin sent.
func (e *rpcStatusError) GRPCStatus() *status.Status { return e.status }

// withGRPCStatus returns err with a GRPCStatus method when err wraps a *connect.Error and no
// status is reachable yet. Any other error is returned as it is.
func withGRPCStatus(err error) error {
	var withStatus interface{ GRPCStatus() *status.Status }
	if err == nil || errors.As(err, &withStatus) {
		return err
	}
	st, ok := grpcconv.StatusFromConnect(err)
	if !ok {
		return err
	}
	return &rpcStatusError{error: err, status: st}
}
