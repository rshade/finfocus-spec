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
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// CostEventSourceServer is satisfied by any type with a ListCostEvents method,
// including pluginsdk.CostEventSourceProvider plugins and MockCostEventSource.
type CostEventSourceServer interface {
	ListCostEvents(ctx context.Context, req *pbc.ListCostEventsRequest) (
		*pbc.ListCostEventsResponse, error)
}

const (
	costEventConformanceNoProvider = "conformance-no-such-provider"
	costEventConformancePageSize   = 2
	costEventClampExtra            = 500
	costEventUnknownEnumProbe      = 99
)

type costEventSourceAdapter struct {
	pbc.UnimplementedCostEventSourceServiceServer

	impl CostEventSourceServer
}

func (a *costEventSourceAdapter) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	return a.impl.ListCostEvents(ctx, req)
}

// CostEventSourceHarness serves a CostEventSourceServer as
// CostEventSourceService over an in-memory bufconn.
type CostEventSourceHarness struct {
	bufconnHarness[pbc.CostEventSourceServiceClient]
}

// NewCostEventSourceHarness creates a harness serving impl as
// CostEventSourceService.
func NewCostEventSourceHarness(impl CostEventSourceServer) *CostEventSourceHarness {
	return &CostEventSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterCostEventSourceServiceServer(s, &costEventSourceAdapter{impl: impl})
	}, pbc.NewCostEventSourceServiceClient)}
}

// Client returns the CostEventSourceService client; call Start first.
func (h *CostEventSourceHarness) Client() pbc.CostEventSourceServiceClient {
	return h.client
}

// RunCostEventSourceConformance serves impl over a CostEventSourceHarness and
// runs the cost event source contract scenarios as subtests. The scenarios
// validate full cursor walks, cross-page chronological order and uniqueness,
// stable order across page sizes, page_size > 1000 clamping, since (inclusive),
// until (exclusive), types, min_severity, case-insensitive provider, and
// account_id filters, empty filter results, and InvalidArgument rejections for
// negative page_size, inverted time windows, unspecified or unknown type filters,
// unknown min_severity, oversize provider or account_id filters, malformed
// cursors, and cursors replayed across different filters. They pass for a
// source holding zero events.
func RunCostEventSourceConformance(t *testing.T, impl CostEventSourceServer) {
	t.Helper()
	harness := NewCostEventSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()

	client := harness.Client()
	runSourceScenarios(t, costEventConformanceScenarios(client))
}

// RunCostEventSourceConformanceWithConnContext runs the cost event source contract scenarios
// over an existing gRPC client connection without requiring *testing.T.
// It returns ErrNilConnection when conn is nil and the context error when ctx is
// already done; check failures are recorded in the result.
func RunCostEventSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	scenarios := sourceScenariosToOptional(
		"ListCostEvents",
		costEventConformanceScenarios(pbc.NewCostEventSourceServiceClient(conn)),
	)
	return runOptionalScenarios(ctx, TestCategory("cost_event_source"), commitmentScenarioTimeout, scenarios)
}

// RunCostEventSourceConformanceWithConn runs the cost event source contract scenarios
// over an existing gRPC client connection.
func RunCostEventSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunCostEventSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func costEventConformanceScenarios(client pbc.CostEventSourceServiceClient) []sourceScenario {
	scenarios := []sourceScenario{
		{nameFullWalk, func(ctx context.Context) error { return runCostEventFullWalk(ctx, client) }},
		{nameStableOrder, func(ctx context.Context) error { return runCostEventStableOrder(ctx, client) }},
		{"since_filter", func(ctx context.Context) error { return runCostEventSinceFilter(ctx, client) }},
		{"until_filter", func(ctx context.Context) error { return runCostEventUntilFilter(ctx, client) }},
		{"type_filter", func(ctx context.Context) error { return runCostEventTypeFilter(ctx, client) }},
		{"min_severity_filter", func(ctx context.Context) error { return runCostEventSeverityFilter(ctx, client) }},
		{"provider_filter", func(ctx context.Context) error { return runCostEventProviderFilter(ctx, client) }},
		{"account_id_filter", func(ctx context.Context) error { return runCostEventAccountFilter(ctx, client) }},
		{"page_size_clamp", func(ctx context.Context) error { return runCostEventPageSizeClamp(ctx, client) }},
		{"empty_filter_result", func(ctx context.Context) error { return runCostEventEmptyResult(ctx, client) }},
		{"cursor_other_filter", func(ctx context.Context) error {
			return runCostEventCursorOtherFilter(ctx, client)
		}},
	}
	return append(scenarios, costEventRejectionScenarios(client)...)
}

func costEventRejectionScenarios(client pbc.CostEventSourceServiceClient) []sourceScenario {
	reject := func(ctx context.Context, req *pbc.ListCostEventsRequest, what string) error {
		_, err := client.ListCostEvents(ctx, req)
		return wantInvalidArgument(err, what)
	}
	return []sourceScenario{
		{nameNegativePageSize, func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{PageSize: -1}, "a negative page_size")
		}},
		{"invalid_time_range", func(ctx context.Context) error {
			now := timestamppb.Now()
			return reject(ctx, &pbc.ListCostEventsRequest{Since: now, Until: now}, "until <= since")
		}},
		{"invalid_type_filter", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{
				Types: []pbc.CostEventType{pbc.CostEventType_COST_EVENT_TYPE_UNSPECIFIED},
			}, "an unspecified type filter")
		}},
		{"unknown_type_filter", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{
				Types: []pbc.CostEventType{pbc.CostEventType(costEventUnknownEnumProbe)},
			}, "an unknown type filter")
		}},
		{"unknown_min_severity", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{
				MinSeverity: pbc.CostEventSeverity(costEventUnknownEnumProbe),
			}, "an unknown min_severity")
		}},
		{"oversize_provider_filter", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{
				Provider: strings.Repeat("p", MaxCostEventFilterBytes+1),
			}, "an oversize provider filter")
		}},
		{"oversize_account_id_filter", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{
				AccountId: strings.Repeat("a", MaxCostEventFilterBytes+1),
			}, "an oversize account_id filter")
		}},
		{"malformed_cursor", func(ctx context.Context) error {
			return reject(ctx, &pbc.ListCostEventsRequest{Cursor: malformedPageToken}, "a malformed cursor")
		}},
	}
}

func walkCostEvents(
	ctx context.Context, client pbc.CostEventSourceServiceClient, filter *pbc.ListCostEventsRequest,
) ([]string, []*pbc.CostEvent, error) {
	seen := make(map[string]int)
	var ids []string
	var events []*pbc.CostEvent
	req := proto.CloneOf(filter)
	var prev *pbc.CostEvent

	for page := range maxCommitmentWalkPages {
		resp, err := client.ListCostEvents(ctx, req)
		if err != nil {
			return ids, events, fmt.Errorf("page %d: %w", page, err)
		}
		if err = ValidateListCostEventsResponse(req, resp); err != nil {
			return ids, events, fmt.Errorf("page %d: %w", page, err)
		}
		for _, ev := range resp.GetEvents() {
			if first, dup := seen[ev.GetId()]; dup {
				return ids, events, fmt.Errorf("page %d: duplicate event id %q (first at index %d)",
					page, ev.GetId(), first)
			}
			if prev != nil && CompareCostEvents(prev, ev) > 0 {
				return ids, events, fmt.Errorf("page %d: event %q violates cross-page chronological order",
					page, ev.GetId())
			}
			seen[ev.GetId()] = len(ids)
			ids = append(ids, ev.GetId())
			events = append(events, ev)
			prev = ev
		}
		if resp.GetNextCursor() == "" {
			return ids, events, nil
		}
		req.Cursor = resp.GetNextCursor()
	}
	return ids, events, fmt.Errorf("walk did not end within %d pages", maxCommitmentWalkPages)
}

func runCostEventFullWalk(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, _, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{PageSize: costEventConformancePageSize})
	return err
}

func runCostEventStableOrder(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	smallIDs, _, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{PageSize: 1})
	if err != nil {
		return err
	}
	largeIDs, _, err := walkCostEvents(
		ctx, client, &pbc.ListCostEventsRequest{PageSize: costEventConformancePageSize},
	)
	if err != nil {
		return err
	}
	if !slices.Equal(smallIDs, largeIDs) {
		return errors.New("page size changed the order of the walk")
	}
	return nil
}

func countMatchingCostEvents(all []*pbc.CostEvent, req *pbc.ListCostEventsRequest) int {
	expected := 0
	for _, ev := range all {
		if CostEventMatchesFilter(ev, req) {
			expected++
		}
	}
	return expected
}

func runCostEventSinceFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	last := all[len(all)-1]
	sinceLast := &pbc.ListCostEventsRequest{Since: last.GetOccurredAt(), PageSize: 1}
	expected := countMatchingCostEvents(all, sinceLast)
	_, matched, err := walkCostEvents(ctx, client, sinceLast)
	if err != nil {
		return err
	}
	if len(matched) != expected {
		return fmt.Errorf("inclusive since at last event returned %d events, want %d", len(matched), expected)
	}
	afterAll := timestamppb.New(last.GetOccurredAt().AsTime().Add(time.Hour))
	_, empty, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{Since: afterAll})
	if err != nil {
		return err
	}
	if len(empty) != 0 {
		return fmt.Errorf("since after last event returned %d events, want 0", len(empty))
	}
	return nil
}

func runCostEventUntilFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	last := all[len(all)-1]
	untilReq := &pbc.ListCostEventsRequest{Until: last.GetOccurredAt(), PageSize: 1}
	expected := countMatchingCostEvents(all, untilReq)
	_, matched, err := walkCostEvents(ctx, client, untilReq)
	if err != nil {
		return err
	}
	if len(matched) != expected {
		return fmt.Errorf("exclusive until at last event returned %d events, want %d", len(matched), expected)
	}
	return nil
}

func runCostEventTypeFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	req := &pbc.ListCostEventsRequest{Types: []pbc.CostEventType{all[0].GetType()}, PageSize: 1}
	expected := countMatchingCostEvents(all, req)
	_, filtered, err := walkCostEvents(ctx, client, req)
	if err != nil {
		return err
	}
	if len(filtered) != expected {
		return fmt.Errorf("type %s filter returned %d events, want %d", all[0].GetType(), len(filtered), expected)
	}
	return nil
}

func runCostEventSeverityFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	var minSev pbc.CostEventSeverity
	for _, ev := range all {
		if ev.GetSeverity() > minSev {
			minSev = ev.GetSeverity()
		}
	}
	if minSev == pbc.CostEventSeverity_COST_EVENT_SEVERITY_UNSPECIFIED {
		return nil
	}
	req := &pbc.ListCostEventsRequest{MinSeverity: minSev, PageSize: 1}
	expected := countMatchingCostEvents(all, req)
	_, filtered, err := walkCostEvents(ctx, client, req)
	if err != nil {
		return err
	}
	if len(filtered) != expected {
		return fmt.Errorf("min_severity %s filter returned %d events, want %d", minSev, len(filtered), expected)
	}
	return nil
}

func runCostEventProviderFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	provider := ""
	for _, ev := range all {
		if ev.GetProvider() != "" {
			provider = ev.GetProvider()
			break
		}
	}
	if provider == "" {
		return nil
	}
	req := &pbc.ListCostEventsRequest{Provider: strings.ToUpper(provider), PageSize: 1}
	expected := countMatchingCostEvents(all, req)
	_, filtered, err := walkCostEvents(ctx, client, req)
	if err != nil {
		return err
	}
	if len(filtered) != expected {
		return fmt.Errorf("provider %q filter returned %d events, want %d", req.GetProvider(), len(filtered), expected)
	}
	return nil
}

func runCostEventAccountFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	_, all, err := walkCostEvents(ctx, client, &pbc.ListCostEventsRequest{})
	if err != nil || len(all) == 0 {
		return err
	}
	accountID := ""
	for _, ev := range all {
		if ev.GetAccountId() != "" {
			accountID = ev.GetAccountId()
			break
		}
	}
	if accountID == "" {
		return nil
	}
	req := &pbc.ListCostEventsRequest{AccountId: accountID, PageSize: 1}
	expected := countMatchingCostEvents(all, req)
	_, filtered, err := walkCostEvents(ctx, client, req)
	if err != nil {
		return err
	}
	if len(filtered) != expected {
		return fmt.Errorf("account_id %q filter returned %d events, want %d", accountID, len(filtered), expected)
	}
	return nil
}

func runCostEventPageSizeClamp(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	req := &pbc.ListCostEventsRequest{PageSize: MaxPageSize + costEventClampExtra}
	resp, err := client.ListCostEvents(ctx, req)
	if err != nil {
		return fmt.Errorf("page_size above MaxPageSize failed: %w", err)
	}
	return ValidateListCostEventsResponse(req, resp)
}

func runCostEventEmptyResult(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	resp, err := client.ListCostEvents(ctx, &pbc.ListCostEventsRequest{
		Provider: costEventConformanceNoProvider,
	})
	if err != nil {
		return fmt.Errorf("a filter that matches nothing failed the call: %w", err)
	}
	if len(resp.GetEvents()) != 0 || resp.GetNextCursor() != "" {
		return fmt.Errorf("a filter that matches nothing returned %d events and next_cursor %q",
			len(resp.GetEvents()), resp.GetNextCursor())
	}
	return nil
}

func runCostEventCursorOtherFilter(ctx context.Context, client pbc.CostEventSourceServiceClient) error {
	first, err := client.ListCostEvents(ctx, &pbc.ListCostEventsRequest{PageSize: 1})
	if err != nil {
		return err
	}
	if first.GetNextCursor() == "" {
		return nil
	}
	_, err = client.ListCostEvents(ctx, &pbc.ListCostEventsRequest{
		Provider: costEventConformanceNoProvider,
		PageSize: 1,
		Cursor:   first.GetNextCursor(),
	})
	return wantInvalidArgument(err, "a cursor issued for another filter")
}
