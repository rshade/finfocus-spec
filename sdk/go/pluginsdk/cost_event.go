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

const (
	// MaxCostEventIDBytes is identical to the sdk/go/testing constant of the same name.
	MaxCostEventIDBytes = plugintesting.MaxCostEventIDBytes
	// MaxCostEventFilterBytes is identical to the sdk/go/testing constant of the same name.
	MaxCostEventFilterBytes = plugintesting.MaxCostEventFilterBytes
)

var (
	// ErrInvalidCostEvent is wrapped by every ValidateCostEvent failure.
	ErrInvalidCostEvent = plugintesting.ErrInvalidCostEvent
	// ErrInvalidListCostEventsRequest is wrapped by every ValidateListCostEventsRequest
	// and PaginateCostEvents failure.
	ErrInvalidListCostEventsRequest = plugintesting.ErrInvalidListCostEventsRequest
	// ErrInvalidListCostEventsResponse is wrapped by every ValidateListCostEventsResponse failure.
	ErrInvalidListCostEventsResponse = plugintesting.ErrInvalidListCostEventsResponse
)

// ValidateCostEvent is identical to the sdk/go/testing function of the same name.
// It checks required identity, timestamp, title, and source fields plus optional
// monetary, currency, and usage constraints.
func ValidateCostEvent(e *pbc.CostEvent) error {
	return plugintesting.ValidateCostEvent(e)
}

// ValidateListCostEventsRequest is identical to the sdk/go/testing function of the
// same name. Providers call it first and return its error directly.
func ValidateListCostEventsRequest(req *pbc.ListCostEventsRequest) error {
	return plugintesting.ValidateListCostEventsRequest(req)
}

// CostEventMatchesFilter is identical to the sdk/go/testing function of the same
// name. It reports whether e satisfies all filters in req.
func CostEventMatchesFilter(e *pbc.CostEvent, req *pbc.ListCostEventsRequest) bool {
	return plugintesting.CostEventMatchesFilter(e, req)
}

// PaginateCostEvents is identical to the sdk/go/testing function of the same name.
// Providers pass an already filtered, chronologically ordered slice (sorted via SortCostEvents).
func PaginateCostEvents(
	events []*pbc.CostEvent, req *pbc.ListCostEventsRequest,
) ([]*pbc.CostEvent, string, error) {
	return plugintesting.PaginateCostEvents(events, req)
}

// CompareCostEvents is identical to the sdk/go/testing function of the same name.
// It compares two CostEvent records by (occurred_at ASC, id ASC).
func CompareCostEvents(a, b *pbc.CostEvent) int {
	return plugintesting.CompareCostEvents(a, b)
}

// SortCostEvents is identical to the sdk/go/testing function of the same name.
// It sorts events in-place by (occurred_at ASC, id ASC).
func SortCostEvents(events []*pbc.CostEvent) {
	plugintesting.SortCostEvents(events)
}

// ValidateListCostEventsResponse is identical to the sdk/go/testing function of
// the same name. Hosts call it on every page before using it.
func ValidateListCostEventsResponse(
	req *pbc.ListCostEventsRequest, resp *pbc.ListCostEventsResponse,
) error {
	return plugintesting.ValidateListCostEventsResponse(req, resp)
}

// costEventSourceGRPCServer adapts a CostEventSourceProvider to the generated gRPC
// server interface, so plugins need not embed the Unimplemented server.
type costEventSourceGRPCServer struct {
	pbc.UnimplementedCostEventSourceServiceServer

	provider CostEventSourceProvider
}

func (s *costEventSourceGRPCServer) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	return s.provider.ListCostEvents(ctx, req)
}

// costEventSourceConnectHandler adapts a CostEventSourceProvider to the generated
// Connect handler interface, preserving gRPC status codes via toConnectError.
type costEventSourceConnectHandler struct {
	provider CostEventSourceProvider
}

func (h *costEventSourceConnectHandler) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	resp, err := h.provider.ListCostEvents(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}
