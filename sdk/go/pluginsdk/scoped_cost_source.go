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
	// ErrInvalidScopedCostRow is wrapped by ValidateScopedCostRow failures.
	ErrInvalidScopedCostRow = plugintesting.ErrInvalidScopedCostRow
	// ErrInvalidGetScopedCostRequest is wrapped by an invalid scoped cost request.
	ErrInvalidGetScopedCostRequest = plugintesting.ErrInvalidGetScopedCostRequest
	// ErrInvalidGetScopedCostResponse is wrapped by a nil or malformed scoped cost response.
	ErrInvalidGetScopedCostResponse = plugintesting.ErrInvalidGetScopedCostResponse
)

// ValidateScopedCostRow is identical to the sdk/go/testing function of the same name.
func ValidateScopedCostRow(row *pbc.ScopedCostRow) error {
	return plugintesting.ValidateScopedCostRow(row)
}

// ValidateGetScopedCostRequest is identical to the sdk/go/testing function of the same name.
// Sources call it first and return its error directly (codes.InvalidArgument).
// Serve does not call it.
func ValidateGetScopedCostRequest(req *pbc.GetScopedCostRequest) error {
	return plugintesting.ValidateGetScopedCostRequest(req)
}

// ValidateGetScopedCostResponse is identical to the sdk/go/testing function of the same name.
// Hosts call it on every response before using it.
func ValidateGetScopedCostResponse(req *pbc.GetScopedCostRequest, resp *pbc.GetScopedCostResponse) error {
	return plugintesting.ValidateGetScopedCostResponse(req, resp)
}

// ScopedCostSourceProvider reports actuals and optional forecasts for a scope.
// Call ValidateGetScopedCostRequest before querying the upstream source.
type ScopedCostSourceProvider interface {
	GetScopedCost(context.Context, *pbc.GetScopedCostRequest) (*pbc.GetScopedCostResponse, error)
}

type scopedCostSourceGRPCServer struct {
	pbc.UnimplementedScopedCostSourceServiceServer

	provider ScopedCostSourceProvider
}

func (s *scopedCostSourceGRPCServer) GetScopedCost(
	ctx context.Context, req *pbc.GetScopedCostRequest,
) (*pbc.GetScopedCostResponse, error) {
	return s.provider.GetScopedCost(ctx, req)
}

type scopedCostSourceConnectHandler struct {
	provider ScopedCostSourceProvider
}

func (h *scopedCostSourceConnectHandler) GetScopedCost(
	ctx context.Context, req *pbc.GetScopedCostRequest,
) (*pbc.GetScopedCostResponse, error) {
	resp, err := h.provider.GetScopedCost(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}
