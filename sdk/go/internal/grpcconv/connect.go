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

package grpcconv

import (
	"errors"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectproto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
)

// StatusFromConnect returns the gRPC status of the *connect.Error in err's chain, with the
// same code, message, and details, and false when there is none. The numeric values of
// codes.Code and connect.Code match for codes 1-16.
func StatusFromConnect(err error) (*status.Status, bool) {
	var connectErr *connect.Error
	if !errors.As(err, &connectErr) {
		return nil, false
	}
	statusProto := status.New(codes.Code(connectErr.Code()), connectErr.Message()).Proto()
	for _, detail := range connectErr.Details() {
		statusProto.Details = append(statusProto.Details, forwardedDetail(detail))
	}
	return status.FromProto(statusProto), true
}

// forwardedDetail returns detail as an Any. A message type this binary has not linked cannot
// be decoded, so it is kept as the raw type name and bytes the peer produced.
func forwardedDetail(detail *connect.ErrorDetail) *anypb.Any {
	if msg, err := connectproto.UnmarshalErrorDetail(detail); err == nil {
		if packed, packErr := anypb.New(msg); packErr == nil {
			return packed
		}
	}
	return connectproto.ErrorDetailToAny(detail)
}
