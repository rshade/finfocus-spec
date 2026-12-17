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
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func sampleMockCostEvents() []*pbc.CostEvent {
	base := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	tokens := float64(500000)
	amount := float64(900)
	threshold := float64(800)

	// Intentionally out of chronological order to verify sorting.
	return []*pbc.CostEvent{
		{
			Id:         "evt-3",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_ANOMALY_DETECTED,
			Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL,
			OccurredAt: timestamppb.New(base.Add(2 * time.Minute)),
			Title:      "GPU cluster spend anomaly",
			Source:     "vantage",
			Provider:   "aws",
			AccountId:  "acct-1",
			Amount:     &amount,
			Currency:   "USD",
		},
		{
			Id:          "evt-2-b",
			Type:        pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
			Severity:    pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL,
			OccurredAt:  timestamppb.New(base.Add(time.Minute)),
			Title:       "Runaway agent token loop",
			Source:      "litellm",
			Provider:    "openai",
			UsageAmount: &tokens,
			UsageUnit:   "tokens",
		},
		{
			Id:              "evt-2-a",
			Type:            pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
			Severity:        pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
			OccurredAt:      timestamppb.New(base.Add(time.Minute)),
			Title:           "Budget threshold crossed",
			Source:          "aws-budgets",
			Provider:        "aws",
			AccountId:       "acct-1",
			Amount:          &amount,
			ThresholdAmount: &threshold,
			Currency:        "USD",
		},
		{
			Id:         "evt-1",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_COMMITMENT_EXPIRY,
			Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_INFO,
			OccurredAt: timestamppb.New(base),
			Title:      "Savings plan expiring in 14 days",
			Source:     "cloudzero",
			Provider:   "aws",
			AccountId:  "acct-2",
		},
	}
}

func TestNewMockCostEventSource(t *testing.T) {
	t.Run("rejects invalid event", func(t *testing.T) {
		_, err := plugintesting.NewMockCostEventSource([]*pbc.CostEvent{{Id: "bad"}})
		require.ErrorIs(t, err, plugintesting.ErrInvalidCostEvent)
	})

	t.Run("rejects duplicate ids", func(t *testing.T) {
		t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
		_, err := plugintesting.NewMockCostEventSource([]*pbc.CostEvent{
			validCostEvent("dup-1", t0),
			validCostEvent("dup-1", t0.Add(time.Minute)),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate")
	})

	t.Run("sorts chronologically and deep-copies input and output", func(t *testing.T) {
		input := sampleMockCostEvents()
		src, err := plugintesting.NewMockCostEventSource(input)
		require.NoError(t, err)

		// Mutating caller input does not affect stored events.
		input[0].Title = "mutated-input"

		req := &pbc.ListCostEventsRequest{PageSize: 10}
		resp, err := src.ListCostEvents(context.Background(), req)
		require.NoError(t, err)
		require.NoError(t, plugintesting.ValidateListCostEventsResponse(req, resp))
		require.Len(t, resp.GetEvents(), 4)

		gotIDs := []string{
			resp.GetEvents()[0].GetId(),
			resp.GetEvents()[1].GetId(),
			resp.GetEvents()[2].GetId(),
			resp.GetEvents()[3].GetId(),
		}
		assert.Equal(t, []string{"evt-1", "evt-2-a", "evt-2-b", "evt-3"}, gotIDs)
		assert.Equal(t, "GPU cluster spend anomaly", resp.GetEvents()[3].GetTitle())

		// Mutating response output does not affect subsequent calls.
		resp.GetEvents()[0].Title = "mutated-output"
		resp2, err := src.ListCostEvents(context.Background(), req)
		require.NoError(t, err)
		assert.Equal(t, "Savings plan expiring in 14 days", resp2.GetEvents()[0].GetTitle())
	})

	t.Run("invalid request returns InvalidArgument", func(t *testing.T) {
		src, err := plugintesting.NewMockCostEventSource(nil)
		require.NoError(t, err)
		_, err = src.ListCostEvents(context.Background(), &pbc.ListCostEventsRequest{PageSize: -1})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestRunCostEventSourceConformance(t *testing.T) {
	t.Run("populated source", func(t *testing.T) {
		src, err := plugintesting.NewMockCostEventSource(sampleMockCostEvents())
		require.NoError(t, err)
		plugintesting.RunCostEventSourceConformance(t, src)
	})

	t.Run("empty source", func(t *testing.T) {
		src, err := plugintesting.NewMockCostEventSource(nil)
		require.NoError(t, err)
		plugintesting.RunCostEventSourceConformance(t, src)
	})
}
