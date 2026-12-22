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
	"context"
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MockUnitMetricSource serves raw functional-unit counts for tests and conformance runs.
// When Rows is empty, it returns no rows and reports any requested metric name not listed
// in KnownMetrics (or every requested metric when KnownMetrics is empty) in warnings.
type MockUnitMetricSource struct {
	Rows         []*pbc.UnitMetricRow
	KnownMetrics []string
}

// GetUnitMetrics validates the request, filters Rows by selector and metrics, and warns
// on unknown requested metric names.
func (m *MockUnitMetricSource) GetUnitMetrics(
	_ context.Context, req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	if err := ValidateGetUnitMetricsRequest(req); err != nil {
		return nil, err
	}
	resp := &pbc.GetUnitMetricsResponse{}
	selector := req.GetSelector()
	requested := req.GetMetrics()
	known := make(map[string]bool, len(m.KnownMetrics)+len(m.Rows))
	for _, name := range m.KnownMetrics {
		known[name] = true
	}
	for _, row := range m.Rows {
		if row != nil {
			known[row.GetMetric()] = true
		}
	}
	for _, name := range requested {
		if !known[name] {
			resp.Warnings = append(resp.Warnings, fmt.Sprintf("unknown unit metric %q", name))
		}
	}
	for _, row := range m.Rows {
		if row == nil || !subjectMatchesSelector(row.GetSubject(), selector) {
			continue
		}
		if len(requested) > 0 && !slices.Contains(requested, row.GetMetric()) {
			continue
		}
		resp.Rows = append(resp.Rows, proto.CloneOf(row))
	}
	return resp, nil
}

func subjectMatchesSelector(subject, selector map[string]string) bool {
	if len(selector) == 0 {
		return true
	}
	for k, v := range selector {
		sv, ok := subject[k]
		if !ok || sv != v {
			return false
		}
	}
	return true
}
