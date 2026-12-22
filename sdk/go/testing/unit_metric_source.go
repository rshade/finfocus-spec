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

package testing

import (
	"errors"
	"math"
	"strings"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidUnitMetricRow is wrapped by every ValidateUnitMetricRow failure.
	ErrInvalidUnitMetricRow = errors.New("invalid unit metric row")
	// ErrInvalidGetUnitMetricsRequest is wrapped by a unit metric request with missing,
	// malformed, zero-width, or inverted window bounds, an empty selector key, or a
	// blank metric name.
	ErrInvalidGetUnitMetricsRequest = errors.New("invalid get unit metrics request")
	// ErrInvalidGetUnitMetricsResponse is wrapped by a unit metric response that is nil
	// or contains an invalid row.
	ErrInvalidGetUnitMetricsResponse = errors.New("invalid get unit metrics response")
)

// ValidateGetUnitMetricsRequest validates a unit metric query: both start and end
// must be present and valid timestamps with end strictly after start, selector keys
// must be non-empty, and every requested metric name must be nonblank.
// Valid requests allocate nothing.
func ValidateGetUnitMetricsRequest(req *pbc.GetUnitMetricsRequest) error {
	start, end := req.GetStart(), req.GetEnd()
	if start == nil || end == nil {
		return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "start and end are required")
	}
	if err := start.CheckValid(); err != nil {
		return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "start is invalid: %v", err)
	}
	if err := end.CheckValid(); err != nil {
		return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "end is invalid: %v", err)
	}
	if !end.AsTime().After(start.AsTime()) {
		return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "end must be strictly after start")
	}
	if _, ok := req.GetSelector()[""]; ok {
		return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "selector contains an empty key")
	}
	for i, metric := range req.GetMetrics() {
		if strings.TrimSpace(metric) == "" {
			return newInvalidArgument(ErrInvalidGetUnitMetricsRequest, "metrics[%d] is blank", i)
		}
	}
	return nil
}

// ValidateUnitMetricRow validates one raw functional-unit count row.
// Valid rows allocate nothing.
func ValidateUnitMetricRow(row *pbc.UnitMetricRow) error {
	if row == nil {
		return ErrInvalidUnitMetricRow
	}
	if _, ok := row.GetSubject()[""]; ok {
		return ErrInvalidUnitMetricRow
	}
	if strings.TrimSpace(row.GetMetric()) == "" {
		return ErrInvalidUnitMetricRow
	}
	if strings.TrimSpace(row.GetUnit()) == "" {
		return ErrInvalidUnitMetricRow
	}
	amount := row.GetAmount()
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 {
		return ErrInvalidUnitMetricRow
	}
	return nil
}

// ValidateGetUnitMetricsResponse validates a unit metric response and every row it carries.
// Valid responses allocate nothing.
func ValidateGetUnitMetricsResponse(resp *pbc.GetUnitMetricsResponse) error {
	if resp == nil {
		return newInvalidArgument(ErrInvalidGetUnitMetricsResponse, "response is nil")
	}
	for i, row := range resp.GetRows() {
		if err := ValidateUnitMetricRow(row); err != nil {
			return newInvalidArgument(ErrInvalidUnitMetricRow, "rows[%d]: %v", i, err)
		}
	}
	return nil
}
