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

package testing_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func testCostEventFloat(v float64) *float64 { return &v }

func validCostEvent(id string, occurredAt time.Time) *pbc.CostEvent {
	return &pbc.CostEvent{
		Id:         id,
		Type:       pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
		Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
		OccurredAt: timestamppb.New(occurredAt),
		Title:      "Monthly budget 80% crossed",
		Source:     "aws-budgets",
		Provider:   "aws",
		AccountId:  "123456789012",
		Amount:     testCostEventFloat(820.50),
		Currency:   "USD",
	}
}

func TestValidateCostEvent(t *testing.T) {
	baseTime := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	base := validCostEvent("evt-1", baseTime)

	tests := []struct {
		name    string
		mutate  func(e *pbc.CostEvent)
		wantErr string
	}{
		{name: "valid monetary event", mutate: func(*pbc.CostEvent) {}},
		{
			name: "valid unspecified severity",
			mutate: func(e *pbc.CostEvent) {
				e.Severity = pbc.CostEventSeverity_COST_EVENT_SEVERITY_UNSPECIFIED
			},
		},
		{
			name: "valid usage-only event without currency",
			mutate: func(e *pbc.CostEvent) {
				e.Type = pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE
				e.Amount = nil
				e.ThresholdAmount = nil
				e.Currency = ""
				e.UsageAmount = testCostEventFloat(250000)
				e.UsageUnit = "tokens"
				e.Provider = "openai"
				e.Source = "litellm"
			},
		},
		{
			name: "valid explicit zero amounts with currency",
			mutate: func(e *pbc.CostEvent) {
				e.Amount = testCostEventFloat(0)
				e.ThresholdAmount = testCostEventFloat(0)
			},
		},
		{
			name: "valid observed_at before occurred_at due to clock skew",
			mutate: func(e *pbc.CostEvent) {
				e.ObservedAt = timestamppb.New(baseTime.Add(-time.Minute))
			},
		},
		{
			name: "valid threshold exceeds amount or vice versa without comparison",
			mutate: func(e *pbc.CostEvent) {
				e.Amount = testCostEventFloat(50)
				e.ThresholdAmount = testCostEventFloat(100)
			},
		},
		{
			name:    "blank id",
			mutate:  func(e *pbc.CostEvent) { e.Id = "   \t" },
			wantErr: "id is required",
		},
		{
			name: "id over max bytes",
			mutate: func(e *pbc.CostEvent) {
				e.Id = strings.Repeat("x", plugintesting.MaxCostEventIDBytes+1)
			},
			wantErr: "id must be at most",
		},
		{
			name:    "unspecified type",
			mutate:  func(e *pbc.CostEvent) { e.Type = pbc.CostEventType_COST_EVENT_TYPE_UNSPECIFIED },
			wantErr: "type",
		},
		{
			name:    "unknown type",
			mutate:  func(e *pbc.CostEvent) { e.Type = pbc.CostEventType(99) },
			wantErr: "type",
		},
		{
			name:    "unknown severity",
			mutate:  func(e *pbc.CostEvent) { e.Severity = pbc.CostEventSeverity(99) },
			wantErr: "severity",
		},
		{
			name:    "missing occurred_at",
			mutate:  func(e *pbc.CostEvent) { e.OccurredAt = nil },
			wantErr: "occurred_at is required",
		},
		{
			name: "malformed occurred_at",
			mutate: func(e *pbc.CostEvent) {
				e.OccurredAt = &timestamppb.Timestamp{Seconds: 1, Nanos: 2_000_000_000}
			},
			wantErr: "occurred_at",
		},
		{
			name: "malformed observed_at",
			mutate: func(e *pbc.CostEvent) {
				e.ObservedAt = &timestamppb.Timestamp{Seconds: 1, Nanos: -1}
			},
			wantErr: "observed_at",
		},
		{
			name:    "blank title",
			mutate:  func(e *pbc.CostEvent) { e.Title = "  " },
			wantErr: "title is required",
		},
		{
			name:    "blank source",
			mutate:  func(e *pbc.CostEvent) { e.Source = "\n" },
			wantErr: "source is required",
		},
		{
			name:    "negative amount",
			mutate:  func(e *pbc.CostEvent) { e.Amount = testCostEventFloat(-1) },
			wantErr: "amount",
		},
		{
			name:    "NaN amount",
			mutate:  func(e *pbc.CostEvent) { e.Amount = testCostEventFloat(math.NaN()) },
			wantErr: "amount",
		},
		{
			name:    "infinite threshold_amount",
			mutate:  func(e *pbc.CostEvent) { e.ThresholdAmount = testCostEventFloat(math.Inf(1)) },
			wantErr: "threshold_amount",
		},
		{
			name:    "negative threshold_amount",
			mutate:  func(e *pbc.CostEvent) { e.ThresholdAmount = testCostEventFloat(-0.01) },
			wantErr: "threshold_amount",
		},
		{
			name:    "missing currency when amount set",
			mutate:  func(e *pbc.CostEvent) { e.Currency = "" },
			wantErr: "currency is required",
		},
		{
			name: "missing currency when threshold_amount set",
			mutate: func(e *pbc.CostEvent) {
				e.Amount = nil
				e.ThresholdAmount = testCostEventFloat(100)
				e.Currency = ""
			},
			wantErr: "currency is required",
		},
		{
			name:    "invalid currency code",
			mutate:  func(e *pbc.CostEvent) { e.Currency = "INVALID" },
			wantErr: "currency",
		},
		{
			name: "invalid currency even when amounts unset",
			mutate: func(e *pbc.CostEvent) {
				e.Amount = nil
				e.ThresholdAmount = nil
				e.Currency = "12"
			},
			wantErr: "currency",
		},
		{
			name:    "negative usage_amount",
			mutate:  func(e *pbc.CostEvent) { e.UsageAmount = testCostEventFloat(-1); e.UsageUnit = "tokens" },
			wantErr: "usage_amount",
		},
		{
			name:    "NaN usage_amount",
			mutate:  func(e *pbc.CostEvent) { e.UsageAmount = testCostEventFloat(math.NaN()); e.UsageUnit = "tokens" },
			wantErr: "usage_amount",
		},
		{
			name:    "missing usage_unit when usage_amount set",
			mutate:  func(e *pbc.CostEvent) { e.UsageAmount = testCostEventFloat(10); e.UsageUnit = "  " },
			wantErr: "usage_unit",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ev := proto.CloneOf(base)
			tc.mutate(ev)
			err := plugintesting.ValidateCostEvent(ev)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidCostEvent)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}

	nilErr := plugintesting.ValidateCostEvent(nil)
	require.ErrorIs(t, nilErr, plugintesting.ErrInvalidCostEvent)
	assert.Equal(t, codes.InvalidArgument, status.Code(nilErr))
}

func TestValidateListCostEventsRequest(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		req     *pbc.ListCostEventsRequest
		wantErr string
	}{
		{name: "nil request", req: nil, wantErr: "request is nil"},
		{name: "empty request is valid", req: &pbc.ListCostEventsRequest{}},
		{name: "zero page size is valid", req: &pbc.ListCostEventsRequest{PageSize: 0}},
		{name: "oversize page size clamps", req: &pbc.ListCostEventsRequest{PageSize: 5000}},
		{
			name:    "negative page size",
			req:     &pbc.ListCostEventsRequest{PageSize: -1},
			wantErr: "page_size",
		},
		{
			name: "since only is valid",
			req:  &pbc.ListCostEventsRequest{Since: timestamppb.New(now)},
		},
		{
			name: "until only is valid",
			req:  &pbc.ListCostEventsRequest{Until: timestamppb.New(now)},
		},
		{
			name: "valid window",
			req: &pbc.ListCostEventsRequest{
				Since: timestamppb.New(now),
				Until: timestamppb.New(now.Add(time.Hour)),
			},
		},
		{
			name: "until equal to since",
			req: &pbc.ListCostEventsRequest{
				Since: timestamppb.New(now),
				Until: timestamppb.New(now),
			},
			wantErr: "until must be after since",
		},
		{
			name: "until before since",
			req: &pbc.ListCostEventsRequest{
				Since: timestamppb.New(now),
				Until: timestamppb.New(now.Add(-time.Minute)),
			},
			wantErr: "until must be after since",
		},
		{
			name: "malformed since",
			req: &pbc.ListCostEventsRequest{
				Since: &timestamppb.Timestamp{Seconds: 1, Nanos: 2_000_000_000},
			},
			wantErr: "since",
		},
		{
			name: "malformed until",
			req: &pbc.ListCostEventsRequest{
				Until: &timestamppb.Timestamp{Seconds: 1, Nanos: -1},
			},
			wantErr: "until",
		},
		{
			name: "valid types and min_severity",
			req: &pbc.ListCostEventsRequest{
				Types: []pbc.CostEventType{
					pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
					pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
				},
				MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
				Provider:    "OpenAI",
				AccountId:   "acct-1",
			},
		},
		{
			name: "unspecified type in filter",
			req: &pbc.ListCostEventsRequest{
				Types: []pbc.CostEventType{pbc.CostEventType_COST_EVENT_TYPE_UNSPECIFIED},
			},
			wantErr: "types[0]",
		},
		{
			name: "unknown type in filter",
			req: &pbc.ListCostEventsRequest{
				Types: []pbc.CostEventType{
					pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
					pbc.CostEventType(99),
				},
			},
			wantErr: "types[1]",
		},
		{
			name: "unknown min_severity",
			req: &pbc.ListCostEventsRequest{
				MinSeverity: pbc.CostEventSeverity(42),
			},
			wantErr: "min_severity",
		},
		{
			name: "provider over max bytes",
			req: &pbc.ListCostEventsRequest{
				Provider: strings.Repeat("p", plugintesting.MaxCostEventFilterBytes+1),
			},
			wantErr: "provider",
		},
		{
			name: "account_id over max bytes",
			req: &pbc.ListCostEventsRequest{
				AccountId: strings.Repeat("a", plugintesting.MaxCostEventFilterBytes+1),
			},
			wantErr: "account_id",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateListCostEventsRequest(tc.req)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsRequest)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestCostEventMatchesFilter(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	ev := validCostEvent("evt-1", t0)

	assert.False(t, plugintesting.CostEventMatchesFilter(nil, &pbc.ListCostEventsRequest{}))
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, nil))
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{}))

	// since is inclusive, until is exclusive.
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Since: timestamppb.New(t0),
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Since: timestamppb.New(t0.Add(time.Nanosecond)),
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Until: timestamppb.New(t0),
	}))
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Until: timestamppb.New(t0.Add(time.Nanosecond)),
	}))

	// types filter (OR).
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Types: []pbc.CostEventType{
			pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
			pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
		},
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Types: []pbc.CostEventType{pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE},
	}))

	// min_severity filter.
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_INFO,
	}))
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL,
	}))

	// provider is case-insensitive, account_id is exact.
	assert.True(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Provider: "AWS", AccountId: "123456789012",
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		Provider: "gcp",
	}))
	assert.False(t, plugintesting.CostEventMatchesFilter(ev, &pbc.ListCostEventsRequest{
		AccountId: "000000000000",
	}))
}

func TestPaginateCostEvents(t *testing.T) {
	base := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	makeList := func(n int) []*pbc.CostEvent {
		out := make([]*pbc.CostEvent, n)
		for i := range n {
			out[i] = validCostEvent(fmt.Sprintf("evt-%04d", i), base.Add(time.Duration(i)*time.Second))
		}
		return out
	}

	t.Run("default page size 50 and clamping above 1000", func(t *testing.T) {
		page, next, err := plugintesting.PaginateCostEvents(
			makeList(plugintesting.DefaultPageSize+1),
			&pbc.ListCostEventsRequest{},
		)
		require.NoError(t, err)
		assert.Len(t, page, plugintesting.DefaultPageSize)
		assert.NotEmpty(t, next)

		big := makeList(plugintesting.MaxPageSize + 5)
		pageMax, nextMax, err := plugintesting.PaginateCostEvents(
			big,
			&pbc.ListCostEventsRequest{PageSize: plugintesting.MaxPageSize + 500},
		)
		require.NoError(t, err)
		assert.Len(t, pageMax, plugintesting.MaxPageSize)
		assert.NotEmpty(t, nextMax)
	})

	t.Run("rejects nil request, negative page_size, malformed cursor, and changed scope", func(t *testing.T) {
		list := makeList(3)

		_, _, err := plugintesting.PaginateCostEvents(list, nil)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsRequest)

		_, _, err = plugintesting.PaginateCostEvents(list, &pbc.ListCostEventsRequest{PageSize: -1})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsRequest)

		_, _, err = plugintesting.PaginateCostEvents(list, &pbc.ListCostEventsRequest{Cursor: "not-base64!"})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsRequest)
		assert.Contains(t, err.Error(), "cursor")
		assert.NotContains(t, err.Error(), "page_token")

		req := &pbc.ListCostEventsRequest{
			PageSize:    1,
			Provider:    "aws",
			MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_INFO,
			Types: []pbc.CostEventType{
				pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
				pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
			},
		}
		_, cursor, err := plugintesting.PaginateCostEvents(list, req)
		require.NoError(t, err)
		require.NotEmpty(t, cursor)

		// Equivalent reordered/duplicate types slice is normalized to the same scope.
		sameScope := proto.CloneOf(req)
		sameScope.Cursor = cursor
		sameScope.Types = []pbc.CostEventType{
			pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
			pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
			pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
		}
		p2, _, err := plugintesting.PaginateCostEvents(list, sameScope)
		require.NoError(t, err)
		assert.Len(t, p2, 1)

		// Changing provider, since, page_size, or account_id rejects the cursor.
		for _, bad := range []*pbc.ListCostEventsRequest{
			{PageSize: 1, Provider: "gcp", Cursor: cursor},
			{PageSize: 2, Provider: "aws", Cursor: cursor},
			{PageSize: 1, Provider: "aws", Since: timestamppb.New(base), Cursor: cursor},
			{PageSize: 1, Provider: "aws", AccountId: "other", Cursor: cursor},
		} {
			_, _, badErr := plugintesting.PaginateCostEvents(list, bad)
			require.ErrorIs(t, badErr, plugintesting.ErrInvalidListCostEventsRequest)
			assert.Contains(t, badErr.Error(), "cursor")
			assert.NotContains(t, badErr.Error(), "page_token")
		}
	})

	t.Run("keyset cursor tolerates upstream expiry and late arrivals between pages", func(t *testing.T) {
		a := validCostEvent("a", base)
		b := validCostEvent("b", base.Add(time.Second))
		c := validCostEvent("c", base.Add(2*time.Second))
		d := validCostEvent("d", base.Add(3*time.Second))

		page1Req := &pbc.ListCostEventsRequest{PageSize: 2}
		p1, cur1, err := plugintesting.PaginateCostEvents([]*pbc.CostEvent{a, b, c, d}, page1Req)
		require.NoError(t, err)
		require.Len(t, p1, 2)
		assert.Equal(t, []string{"a", "b"}, []string{p1[0].GetId(), p1[1].GetId()})
		require.NotEmpty(t, cur1)

		// Case 1: event "a" expires upstream before page 2 -> "c" must NOT be skipped.
		p2Req := &pbc.ListCostEventsRequest{PageSize: 2, Cursor: cur1}
		p2AfterExpiry, nextAfterExpiry, err := plugintesting.PaginateCostEvents(
			[]*pbc.CostEvent{b, c, d}, p2Req,
		)
		require.NoError(t, err)
		require.Len(t, p2AfterExpiry, 2)
		assert.Equal(t, []string{"c", "d"}, []string{p2AfterExpiry[0].GetId(), p2AfterExpiry[1].GetId()})
		assert.Empty(t, nextAfterExpiry)

		// Case 2: late event "a2" arrives before "b" -> "b" must NOT be duplicated.
		a2 := validCostEvent("a2", base.Add(500*time.Millisecond))
		p2AfterLate, _, err := plugintesting.PaginateCostEvents(
			[]*pbc.CostEvent{a, a2, b, c, d}, p2Req,
		)
		require.NoError(t, err)
		require.Len(t, p2AfterLate, 2)
		assert.Equal(t, []string{"c", "d"}, []string{p2AfterLate[0].GetId(), p2AfterLate[1].GetId()})

		// Case 3: cursor's own event "b" expires upstream -> still resumes cleanly at "c".
		p2CursorGone, _, err := plugintesting.PaginateCostEvents(
			[]*pbc.CostEvent{a, c, d}, p2Req,
		)
		require.NoError(t, err)
		require.Len(t, p2CursorGone, 2)
		assert.Equal(t, []string{"c", "d"}, []string{p2CursorGone[0].GetId(), p2CursorGone[1].GetId()})
	})
}

func TestCompareAndSortCostEvents(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	eEarly := validCostEvent("z-early", t0)
	eMidA := validCostEvent("a-mid", t0.Add(time.Second))
	eMidB := validCostEvent("b-mid", t0.Add(time.Second))
	eMidNano := validCostEvent("a-nano", t0.Add(time.Second+time.Nanosecond))

	assert.Negative(t, plugintesting.CompareCostEvents(eEarly, eMidA))
	assert.Negative(t, plugintesting.CompareCostEvents(eMidA, eMidB))
	assert.Negative(t, plugintesting.CompareCostEvents(eMidB, eMidNano))
	assert.Equal(t, 0, plugintesting.CompareCostEvents(eMidA, eMidA))
	assert.Positive(t, plugintesting.CompareCostEvents(eMidNano, eEarly))

	events := []*pbc.CostEvent{eMidNano, eMidB, eEarly, eMidA}
	plugintesting.SortCostEvents(events)
	assert.Equal(t, []string{"z-early", "a-mid", "b-mid", "a-nano"}, []string{
		events[0].GetId(), events[1].GetId(), events[2].GetId(), events[3].GetId(),
	})
}

func TestValidateListCostEventsResponse(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	e1 := validCostEvent("evt-1", t0)
	e2 := validCostEvent("evt-2", t0.Add(time.Second))

	t.Run("valid response", func(t *testing.T) {
		req := &pbc.ListCostEventsRequest{PageSize: 2, Cursor: "c1"}
		resp := &pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{e1, e2}, NextCursor: "c2"}
		require.NoError(t, plugintesting.ValidateListCostEventsResponse(req, resp))
	})

	t.Run("valid tie-break by id when timestamps are equal", func(t *testing.T) {
		a := validCostEvent("evt-a", t0)
		b := validCostEvent("evt-b", t0)
		resp := &pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{a, b}}
		require.NoError(t, plugintesting.ValidateListCostEventsResponse(nil, resp))
	})

	t.Run("rejects nil, oversize, repeated cursor, nil item, invalid item, filter mismatch", func(t *testing.T) {
		err := plugintesting.ValidateListCostEventsResponse(nil, nil)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)

		err = plugintesting.ValidateListCostEventsResponse(
			&pbc.ListCostEventsRequest{PageSize: 1},
			&pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{e1, e2}},
		)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "exceed page size")

		err = plugintesting.ValidateListCostEventsResponse(
			&pbc.ListCostEventsRequest{Cursor: "same"},
			&pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{e1}, NextCursor: "same"},
		)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "next_cursor")

		err = plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{nil},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)

		bad := proto.CloneOf(e1)
		bad.Title = ""
		err = plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{bad},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		require.ErrorIs(t, err, plugintesting.ErrInvalidCostEvent)
		assert.Contains(t, err.Error(), "events[0]")

		err = plugintesting.ValidateListCostEventsResponse(
			&pbc.ListCostEventsRequest{Provider: "openai"},
			&pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{e1}},
		)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "filters")
	})

	t.Run("rejects out of chronological order and duplicate ids", func(t *testing.T) {
		err := plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{e2, e1},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "chronological order")

		b := validCostEvent("evt-b", t0)
		a := validCostEvent("evt-a", t0)
		err = plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{b, a},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "chronological order")

		dupSameTime := validCostEvent("evt-1", t0)
		err = plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{e1, dupSameTime},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "duplicate")

		dupLaterTime := validCostEvent("evt-1", t0.Add(time.Minute))
		err = plugintesting.ValidateListCostEventsResponse(nil, &pbc.ListCostEventsResponse{
			Events: []*pbc.CostEvent{e1, e2, dupLaterTime},
		})
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "duplicate")
	})

	t.Run("checks duplicates above 64 events", func(t *testing.T) {
		events := make([]*pbc.CostEvent, 66)
		for i := range 65 {
			events[i] = validCostEvent(fmt.Sprintf("evt-%03d", i), t0.Add(time.Duration(i)*time.Second))
		}
		events[65] = validCostEvent("evt-000", t0.Add(65*time.Second))
		err := plugintesting.ValidateListCostEventsResponse(
			&pbc.ListCostEventsRequest{PageSize: 100},
			&pbc.ListCostEventsResponse{Events: events},
		)
		require.ErrorIs(t, err, plugintesting.ErrInvalidListCostEventsResponse)
		assert.Contains(t, err.Error(), "duplicate")
	})
}

func TestCostEventValidatorsZeroAlloc(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	ev := validCostEvent("evt-1", t0)
	req := &pbc.ListCostEventsRequest{
		Since:       timestamppb.New(t0.Add(-time.Hour)),
		Until:       timestamppb.New(t0.Add(time.Hour)),
		PageSize:    64,
		Types:       []pbc.CostEventType{pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD},
		MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_INFO,
		Provider:    "aws",
		AccountId:   "123456789012",
	}
	events := make([]*pbc.CostEvent, 64)
	for i := range events {
		events[i] = validCostEvent(fmt.Sprintf("evt-%03d", i), t0.Add(time.Duration(i)*time.Second))
	}
	resp := &pbc.ListCostEventsResponse{Events: events}

	assert.Zero(t, testing.AllocsPerRun(100, func() {
		if err := plugintesting.ValidateCostEvent(ev); err != nil {
			t.Fatal(err)
		}
	}))
	assert.Zero(t, testing.AllocsPerRun(100, func() {
		if err := plugintesting.ValidateListCostEventsRequest(req); err != nil {
			t.Fatal(err)
		}
	}))
	assert.Zero(t, testing.AllocsPerRun(100, func() {
		if err := plugintesting.ValidateListCostEventsResponse(req, resp); err != nil {
			t.Fatal(err)
		}
	}))
}

func BenchmarkValidateCostEvent(b *testing.B) {
	ev := validCostEvent("evt-1", time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC))
	if err := plugintesting.ValidateCostEvent(ev); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := plugintesting.ValidateCostEvent(ev); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateListCostEventsRequest(b *testing.B) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	req := &pbc.ListCostEventsRequest{
		Since:       timestamppb.New(t0),
		Until:       timestamppb.New(t0.Add(time.Hour)),
		PageSize:    50,
		Types:       []pbc.CostEventType{pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD},
		MinSeverity: pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
		Provider:    "aws",
	}
	if err := plugintesting.ValidateListCostEventsRequest(req); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := plugintesting.ValidateListCostEventsRequest(req); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateListCostEventsResponse(b *testing.B) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	req := &pbc.ListCostEventsRequest{PageSize: 1000}
	events := make([]*pbc.CostEvent, 64)
	for i := range events {
		events[i] = validCostEvent(fmt.Sprintf("evt-%03d", i), t0.Add(time.Duration(i)*time.Second))
	}
	resp := &pbc.ListCostEventsResponse{Events: events}
	if err := plugintesting.ValidateListCostEventsResponse(req, resp); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := plugintesting.ValidateListCostEventsResponse(req, resp); err != nil {
			b.Fatal(err)
		}
	}
}
