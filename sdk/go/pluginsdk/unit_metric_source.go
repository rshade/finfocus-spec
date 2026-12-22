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
	// ErrInvalidUnitMetricRow is wrapped by ValidateUnitMetricRow failures.
	ErrInvalidUnitMetricRow = plugintesting.ErrInvalidUnitMetricRow
	// ErrInvalidGetUnitMetricsRequest is wrapped by an invalid unit metric request.
	ErrInvalidGetUnitMetricsRequest = plugintesting.ErrInvalidGetUnitMetricsRequest
	// ErrInvalidGetUnitMetricsResponse is wrapped by a nil or malformed unit metric response.
	ErrInvalidGetUnitMetricsResponse = plugintesting.ErrInvalidGetUnitMetricsResponse
)

// ValidateUnitMetricRow is identical to the sdk/go/testing function of the same name.
func ValidateUnitMetricRow(row *pbc.UnitMetricRow) error {
	return plugintesting.ValidateUnitMetricRow(row)
}

// ValidateGetUnitMetricsRequest is identical to the sdk/go/testing function of the same name.
// Sources call it first and return its error directly (codes.InvalidArgument).
// Serve does not call it.
func ValidateGetUnitMetricsRequest(req *pbc.GetUnitMetricsRequest) error {
	return plugintesting.ValidateGetUnitMetricsRequest(req)
}

// ValidateGetUnitMetricsResponse is identical to the sdk/go/testing function of the same name.
// Hosts call it on every response before using it.
func ValidateGetUnitMetricsResponse(resp *pbc.GetUnitMetricsResponse) error {
	return plugintesting.ValidateGetUnitMetricsResponse(resp)
}

type unitMetricSourceGRPCServer struct {
	pbc.UnimplementedUnitMetricSourceServiceServer

	provider UnitMetricSourceProvider
}

func (s *unitMetricSourceGRPCServer) GetUnitMetrics(
	ctx context.Context, req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	return s.provider.GetUnitMetrics(ctx, req)
}

type unitMetricSourceConnectHandler struct {
	provider UnitMetricSourceProvider
}

func (h *unitMetricSourceConnectHandler) GetUnitMetrics(
	ctx context.Context, req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	resp, err := h.provider.GetUnitMetrics(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// UnitMetricSourceProvider supplies optional, price-free functional-unit counts.
// Call ValidateGetUnitMetricsRequest before querying the upstream source.
type UnitMetricSourceProvider interface {
	GetUnitMetrics(context.Context, *pbc.GetUnitMetricsRequest) (*pbc.GetUnitMetricsResponse, error)
}
