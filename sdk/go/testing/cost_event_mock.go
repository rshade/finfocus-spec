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

// MockCostEventSource is the reference producer for
// CostEventSourceService.ListCostEvents. It serves a fixed set of validated
// cost events sorted chronologically by (occurred_at ASC, id ASC), filtered by
// the request parameters and cursor-paginated. It passes
// RunCostEventSourceConformance and is safe for concurrent use.
type MockCostEventSource struct {
	events []*pbc.CostEvent
}

// NewMockCostEventSource returns a source serving deep copies of events,
// sorted by (occurred_at ASC, id ASC). It returns an error if any event fails
// ValidateCostEvent or if any two events share the same id.
func NewMockCostEventSource(events []*pbc.CostEvent) (*MockCostEventSource, error) {
	seen := make(map[string]int, len(events))
	copies := make([]*pbc.CostEvent, 0, len(events))
	for i, ev := range events {
		if err := ValidateCostEvent(ev); err != nil {
			return nil, fmt.Errorf("events[%d]: %w", i, err)
		}
		if first, dup := seen[ev.GetId()]; dup {
			return nil, fmt.Errorf("events[%d]: duplicates id %q of events[%d]", i, ev.GetId(), first)
		}
		seen[ev.GetId()] = i
		copies = append(copies, proto.CloneOf(ev))
	}
	slices.SortFunc(copies, CompareCostEvents)
	return &MockCostEventSource{events: copies}, nil
}

// ListCostEvents validates req with ValidateListCostEventsRequest, filters
// stored events with CostEventMatchesFilter, and returns the requested page via
// PaginateCostEvents. Returned events are deep copies.
func (m *MockCostEventSource) ListCostEvents(
	_ context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	if err := ValidateListCostEventsRequest(req); err != nil {
		return nil, err
	}
	matching := make([]*pbc.CostEvent, 0, len(m.events))
	for _, ev := range m.events {
		if CostEventMatchesFilter(ev, req) {
			matching = append(matching, ev)
		}
	}
	page, next, err := PaginateCostEvents(matching, req)
	if err != nil {
		return nil, err
	}
	out := make([]*pbc.CostEvent, len(page))
	for i, ev := range page {
		out[i] = proto.CloneOf(ev)
	}
	return &pbc.ListCostEventsResponse{
		Events:     out,
		NextCursor: next,
	}, nil
}
