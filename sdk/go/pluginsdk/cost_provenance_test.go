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

//nolint:testpackage // Uses the unexported provenance warner and batch test plugin.
package pluginsdk

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func definedCostProvenances() []pbc.CostProvenance {
	return []pbc.CostProvenance{
		pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED,
		pbc.CostProvenance_COST_PROVENANCE_BILLED,
		pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
	}
}

func TestWithActualCostResultProvenance(t *testing.T) {
	result := &pbc.ActualCostResult{Cost: 1, Source: "custom-billing"}

	ApplyActualCostResultOptions(result, WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_BILLED))
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_BILLED, result.GetProvenance())

	ApplyActualCostResultOptions(result, WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_ESTIMATED))
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_ESTIMATED, result.GetProvenance())

	ApplyActualCostResultOptions(result, WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED))
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED, result.GetProvenance())

	ApplyActualCostResultOptions(result, WithActualCostResultProvenance(7))
	assert.Equal(t, pbc.CostProvenance(7), result.GetProvenance(), "the option stores the value; validators reject it")
}

func TestActualCostProvenanceDefined(t *testing.T) {
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED, ActualCostProvenance(nil))
	for _, p := range definedCostProvenances() {
		assert.Equal(t, p, ActualCostProvenance(&pbc.ActualCostResult{Provenance: p}))
	}
}

func TestIsValidCostProvenanceDelegates(t *testing.T) {
	for _, p := range []pbc.CostProvenance{-1, 0, 1, 2, 3} {
		assert.Equal(t, plugintesting.IsValidCostProvenance(p), IsValidCostProvenance(p), "provenance %d", p)
	}
	assert.Same(t, plugintesting.ErrInvalidCostProvenance, ErrInvalidCostProvenance)
}

type provenanceBatchPlugin struct {
	batchServerTestPlugin
}

func (p *provenanceBatchPlugin) GetActualCost(
	_ context.Context,
	_ *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return &pbc.GetActualCostResponse{
		Results: []*pbc.ActualCostResult{
			{Cost: 1, Source: "custom", Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED},
			{Cost: 2, Source: "custom", Provenance: pbc.CostProvenance_COST_PROVENANCE_ESTIMATED},
		},
	}, nil
}

func TestBatchCostFallbackKeepsProvenance(t *testing.T) {
	server := NewServer(&provenanceBatchPlugin{})
	end := time.Now()
	resp, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Start:     timestamppb.New(end.Add(-time.Hour)),
		End:       timestamppb.New(end),
		Resources: []*pbc.ResourceDescriptor{{Provider: "custom", ResourceType: "custom:vm"}},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 1)
	results := resp.GetResults()[0].GetCostData().GetActualCost().GetResults()
	require.Len(t, results, 2)
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_BILLED, results[0].GetProvenance())
	assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_ESTIMATED, results[1].GetProvenance())
}

func provenanceResponse(values ...pbc.CostProvenance) *pbc.GetActualCostResponse {
	results := make([]*pbc.ActualCostResult, len(values))
	for i, p := range values {
		results[i] = &pbc.ActualCostResult{Cost: float64(i + 1), Source: "custom", Provenance: p}
	}
	return &pbc.GetActualCostResponse{Results: results}
}

func TestValidateActualCostResponseProvenance(t *testing.T) {
	billed := pbc.CostProvenance_COST_PROVENANCE_BILLED
	estimated := pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
	unspecified := pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED

	tests := []struct {
		name    string
		resp    *pbc.GetActualCostResponse
		wantErr string
	}{
		{name: "unmarked", resp: provenanceResponse(unspecified, unspecified)},
		{name: "billed", resp: provenanceResponse(billed)},
		{name: "estimated", resp: provenanceResponse(estimated)},
		{name: "mixed", resp: provenanceResponse(billed, estimated, unspecified)},
		{
			name:    "undefined on second result",
			resp:    provenanceResponse(billed, 7, estimated),
			wantErr: "results[1].provenance: invalid cost provenance 7",
		},
		{
			name:    "negative",
			resp:    provenanceResponse(-1),
			wantErr: "results[0].provenance: invalid cost provenance -1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateActualCostResponse(tc.resp)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrInvalidCostProvenance)
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestValidateActualCostResponseProvenanceAllocs(t *testing.T) {
	for name, resp := range map[string]*pbc.GetActualCostResponse{
		"unmarked": provenanceResponse(0, 0, 0),
		"marked": provenanceResponse(
			pbc.CostProvenance_COST_PROVENANCE_BILLED,
			pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
			pbc.CostProvenance_COST_PROVENANCE_BILLED,
		),
	} {
		allocs := testing.AllocsPerRun(100, func() {
			if err := ValidateActualCostResponse(resp); err != nil {
				t.Fatal(err)
			}
		})
		assert.Zero(t, allocs, name)
	}
}

func BenchmarkValidateActualCostResponse(b *testing.B) {
	resp := provenanceResponse(0, 0, 0)
	b.ReportAllocs()
	for range b.N {
		if err := ValidateActualCostResponse(resp); err != nil {
			b.Fatal(err)
		}
	}
}

func TestActualCostProvenanceWarnsOncePerValue(t *testing.T) {
	buf := captureWarnerLog(t, &unknownProvenanceWarner)

	for _, raw := range []pbc.CostProvenance{7, 7, 8, 7} {
		assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED,
			ActualCostProvenance(&pbc.ActualCostResult{Provenance: raw}))
	}

	warnings := logLinesContaining(buf, "Unknown actual cost provenance")
	require.Len(t, warnings, 2, buf.String())
	assert.Contains(t, warnings[0], `"provenance":7`)
	assert.Contains(t, warnings[1], `"provenance":8`)
}

func TestActualCostProvenanceWarningsAreBounded(t *testing.T) {
	buf := captureWarnerLog(t, &unknownProvenanceWarner)

	for raw := range pbc.CostProvenance(maxUnknownValuesTracked + 1) {
		ActualCostProvenance(&pbc.ActualCostResult{Provenance: 100 + raw})
	}

	assert.Len(t, logLinesContaining(buf, "Unknown actual cost provenance, treating"), maxUnknownValuesTracked)
	assert.Len(t, logLinesContaining(buf, "Too many unknown actual cost provenance values"), 1, buf.String())
}

func TestActualCostProvenanceKnownAllocs(t *testing.T) {
	results := []*pbc.ActualCostResult{nil}
	for _, p := range definedCostProvenances() {
		results = append(results, &pbc.ActualCostResult{Provenance: p})
	}
	for _, result := range results {
		allocs := testing.AllocsPerRun(100, func() {
			_ = ActualCostProvenance(result)
		})
		assert.Zero(t, allocs, "provenance %s", result.GetProvenance())
	}
}

func TestUnknownValueWarnerLimit(t *testing.T) {
	assert.Equal(t, 64, maxUnknownValuesTracked,
		"the TypeScript reader caps at 64 too (MAX_UNKNOWN_VALUES_TRACKED); change both together")
}
