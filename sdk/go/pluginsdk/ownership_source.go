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

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

var (
	// ErrInvalidOwnershipRecord is wrapped by ValidateOwnershipRecord failures.
	ErrInvalidOwnershipRecord = plugintesting.ErrInvalidOwnershipRecord
	// ErrInvalidResolveOwnershipRequest is wrapped by an invalid ownership source request.
	ErrInvalidResolveOwnershipRequest = plugintesting.ErrInvalidResolveOwnershipRequest
	// ErrInvalidResolveOwnershipResponse is wrapped by a misaligned or malformed ownership source response.
	// A bad record wraps ErrInvalidOwnershipRecord instead.
	ErrInvalidResolveOwnershipResponse = plugintesting.ErrInvalidResolveOwnershipResponse
)

// ValidateOwnershipRecord is identical to the sdk/go/testing function of the same
// name. Records carry lineage or virtual tags.
func ValidateOwnershipRecord(e *pbc.OwnershipRecord) error {
	return plugintesting.ValidateOwnershipRecord(e)
}

// ValidateResolveOwnershipRequest is identical to the sdk/go/testing function of the
// same name. Sources call it first and return its error directly: it carries
// codes.InvalidArgument, and an oversize batch also carries the BATCH_TOO_LARGE reason.
// Serve does not call it.
func ValidateResolveOwnershipRequest(req *pbc.ResolveOwnershipRequest) error {
	return plugintesting.ValidateResolveOwnershipRequest(req)
}

// ValidateResolveOwnershipResponse is identical to the sdk/go/testing function of the
// same name. Hosts call it on every answer before using it.
func ValidateResolveOwnershipResponse(
	req *pbc.ResolveOwnershipRequest,
	resp *pbc.ResolveOwnershipResponse,
) error {
	return plugintesting.ValidateResolveOwnershipResponse(req, resp)
}

// ownershipSourceGRPCServer adapts an OwnershipSourceProvider to the generated gRPC server
// interface, so plugins need not embed the Unimplemented server.
type ownershipSourceGRPCServer struct {
	pbc.UnimplementedOwnershipSourceServiceServer

	provider OwnershipSourceProvider
}

func (s *ownershipSourceGRPCServer) ResolveOwnership(
	ctx context.Context, req *pbc.ResolveOwnershipRequest,
) (*pbc.ResolveOwnershipResponse, error) {
	return s.provider.ResolveOwnership(ctx, req)
}

// ownershipSourceConnectHandler adapts an OwnershipSourceProvider to the generated Connect
// handler interface, preserving gRPC status codes via toConnectError.
type ownershipSourceConnectHandler struct {
	provider OwnershipSourceProvider
}

func (h *ownershipSourceConnectHandler) ResolveOwnership(
	ctx context.Context, req *pbc.ResolveOwnershipRequest,
) (*pbc.ResolveOwnershipResponse, error) {
	resp, err := h.provider.ResolveOwnership(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// OwnershipSourceProvider supplies optional stateless catalog lookups.
// Call ValidateResolveOwnershipRequest before resolving the batch.
type OwnershipSourceProvider interface {
	ResolveOwnership(context.Context, *pbc.ResolveOwnershipRequest) (*pbc.ResolveOwnershipResponse, error)
}
