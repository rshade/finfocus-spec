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

//nolint:testpackage // Uses the unexported batch test plugin.
package pluginsdk

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func billedCoverageDay(day int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2026, time.March, day, 0, 0, 0, 0, time.UTC))
}

// billedAnswer returns 14 daily BILLED results from March 1 and coverage in which the
// last two days have not settled.
func billedAnswer() *pbc.GetActualCostResponse {
	const days = 14
	results := make([]*pbc.ActualCostResult, days)
	for i := range results {
		results[i] = &pbc.ActualCostResult{
			Timestamp: billedCoverageDay(i + 1), Cost: 1, Source: "custom",
			Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED,
		}
	}
	return NewActualCostResponse(WithResults(results), WithBilledCoverage(&pbc.BilledCoverage{
		Start: billedCoverageDay(1), End: billedCoverageDay(days + 1), SettledBefore: billedCoverageDay(days - 1),
		SourceRetention: durationpb.New(14 * 24 * time.Hour),
	}))
}

func TestWithBilledCoverage(t *testing.T) {
	assert.Nil(t, NewActualCostResponse().GetBilledCoverage())
	coverage := &pbc.BilledCoverage{Start: billedCoverageDay(1)}
	assert.Same(t, coverage, NewActualCostResponse(WithBilledCoverage(coverage)).GetBilledCoverage())
}

func TestValidateActualCostResponseBilledCoverage(t *testing.T) {
	require.NoError(t, ValidateActualCostResponse(billedAnswer()))

	missing := billedAnswer()
	missing.Results = slices.Delete(missing.GetResults(), 3, 4)
	err := ValidateActualCostResponse(missing)
	require.ErrorIs(t, err, ErrMissingBilledDay)
	assert.Contains(t, err.Error(), "2026-03-04")

	empty := billedAnswer()
	empty.Results = nil
	require.ErrorIs(t, ValidateActualCostResponse(empty), ErrMissingBilledDay)

	estimate := billedAnswer()
	estimate.Results = append(estimate.Results, &pbc.ActualCostResult{
		Timestamp: billedCoverageDay(1), Source: "custom", Provenance: pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
	})
	require.ErrorIs(t, ValidateActualCostResponse(estimate), ErrEstimatedSettledDay)

	malformed := billedAnswer()
	malformed.BilledCoverage.End = nil
	require.ErrorIs(t, ValidateActualCostResponse(malformed), ErrInvalidBilledCoverage)
}

func TestValidateActualCostResponseAllocatesNothingWithoutCoverage(t *testing.T) {
	resp := billedAnswer()
	resp.BilledCoverage = nil
	allocs := testing.AllocsPerRun(100, func() {
		if err := ValidateActualCostResponse(resp); err != nil {
			t.Fatal(err)
		}
	})
	require.Zero(t, allocs)
}

func TestBilledCoverageErrorsMatchTheSharedRule(t *testing.T) {
	assert.Equal(t, plugintesting.ErrInvalidBilledCoverage, ErrInvalidBilledCoverage)
	assert.Equal(t, plugintesting.ErrMissingBilledDay, ErrMissingBilledDay)
	assert.Equal(t, plugintesting.ErrEstimatedSettledDay, ErrEstimatedSettledDay)
	assert.Equal(t, plugintesting.ErrBilledCoveragePages, ErrBilledCoveragePages)
}

func TestShouldReplaceActualCost(t *testing.T) {
	billed := pbc.CostProvenance_COST_PROVENANCE_BILLED
	unspecified := pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED
	estimated := pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
	unknown := pbc.CostProvenance(7)

	cases := []struct {
		stored, incoming pbc.CostProvenance
		want             bool
	}{
		{billed, billed, true},
		{billed, unspecified, false},
		{billed, estimated, false},
		{unspecified, billed, true},
		{unspecified, unspecified, true},
		{unspecified, estimated, false},
		{estimated, billed, true},
		{estimated, unspecified, true},
		{estimated, estimated, true},
		{billed, unknown, false},
		{unknown, estimated, false},
		{estimated, unknown, true},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, ShouldReplaceActualCost(tc.stored, tc.incoming),
			"stored %v, incoming %v", tc.stored, tc.incoming)
	}
}

// pagedBilledAnswer splits resp with PaginateActualCosts, as a plugin does.
func pagedBilledAnswer(t *testing.T, resp *pbc.GetActualCostResponse, size int32) []*pbc.GetActualCostResponse {
	t.Helper()
	var pages []*pbc.GetActualCostResponse
	for token := ""; ; {
		results, next, total, err := PaginateActualCosts(resp.GetResults(), size, token)
		require.NoError(t, err)
		pages = append(pages, NewActualCostResponse(WithResults(results), WithNextPageToken(next),
			WithTotalCount(total), WithBilledCoverage(resp.GetBilledCoverage())))
		if next == "" {
			return pages
		}
		token = next
	}
}

func TestBilledCoverageSurvivesPagination(t *testing.T) {
	pages := pagedBilledAnswer(t, billedAnswer(), 5)
	require.Len(t, pages, 3)
	for i, page := range pages {
		require.NoError(t, ValidateActualCostResponse(page), "page %d alone, including the last", i)
	}
	require.NoError(t, ValidateBilledCoveragePages(pages))
	days, err := KeepableBilledDays(pages)
	require.NoError(t, err)
	assert.Len(t, days, 12)

	missing := billedAnswer()
	missing.Results = slices.Delete(missing.GetResults(), 3, 4)
	require.ErrorIs(t, ValidateBilledCoveragePages(pagedBilledAnswer(t, missing, 5)), ErrMissingBilledDay)
}

type billedCoveragePlugin struct {
	batchServerTestPlugin

	resp *pbc.GetActualCostResponse
}

func (p *billedCoveragePlugin) GetActualCost(
	context.Context, *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return p.resp, nil
}

func TestBatchCostFallbackCarriesBilledCoverage(t *testing.T) {
	want := billedAnswer()
	resp, err := NewServer(&billedCoveragePlugin{resp: want}).BatchCost(t.Context(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Resources: []*pbc.ResourceDescriptor{{Provider: "custom", ResourceType: "vm"}},
		Start:     billedCoverageDay(1),
		End:       billedCoverageDay(15),
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 1)
	got := resp.GetResults()[0].GetCostData().GetActualCost().GetBilledCoverage()
	assert.True(t, proto.Equal(want.GetBilledCoverage(), got), "got %v", got)
}

func BenchmarkValidateActualCostResponseBilledCoverage(b *testing.B) {
	resp := billedAnswer()
	b.ReportAllocs()
	for range b.N {
		if err := ValidateActualCostResponse(resp); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkKeepableBilledDays(b *testing.B) {
	pages := []*pbc.GetActualCostResponse{billedAnswer()}
	b.ReportAllocs()
	for range b.N {
		if _, err := KeepableBilledDays(pages); err != nil {
			b.Fatal(err)
		}
	}
}
