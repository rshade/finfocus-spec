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

package pluginsdk_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestImpactOnly(t *testing.T) {
	billed := pbc.CostProvenance_COST_PROVENANCE_BILLED
	metrics := []*pbc.ImpactMetric{{Provenance: billed}}
	require.Equal(t, billed, pluginsdk.ImpactMetricProvenance(metrics[0]))
	require.Zero(t, pluginsdk.ImpactMetricProvenance(nil))
	require.Zero(t, pluginsdk.ImpactMetricProvenance(&pbc.ImpactMetric{Provenance: 99}))
	for _, tc := range []struct {
		name    string
		marked  bool
		cost    float64
		metrics []*pbc.ImpactMetric
		want    error
	}{
		{"legacy", false, 0, nil, nil},
		{"mixed", false, 1, metrics, nil},
		{"impact only", true, 0, metrics, nil},
		{"cost present", true, 1, metrics, pluginsdk.ErrInvalidImpactOnly},
		{"missing metrics", true, 0, nil, pluginsdk.ErrInvalidImpactOnly},
		{"nil metric", true, 0, []*pbc.ImpactMetric{nil}, pluginsdk.ErrInvalidImpactOnly},
		{"unknown", false, 0, []*pbc.ImpactMetric{{Provenance: 99}}, pluginsdk.ErrInvalidCostProvenance},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := &pbc.ActualCostResult{Timestamp: timestamppb.Now(), Source: "custom", Cost: tc.cost,
				CostNotReported: tc.marked, ImpactMetrics: tc.metrics}
			resp := &pbc.GetActualCostResponse{Results: []*pbc.ActualCostResult{row}}
			require.ErrorIs(t, pluginsdk.ValidateActualCostResponse(resp), tc.want)
			require.ErrorIs(t, plugintesting.ValidateActualCostResponse(resp), tc.want)
		})
	}
}
