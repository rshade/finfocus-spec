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
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	carbon = pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT
	energy = pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION
	water  = pbc.MetricKind_METRIC_KIND_WATER_USAGE
)

func allKinds(carbonValue, energyValue, waterValue float64) []*pbc.ImpactMetric {
	return []*pbc.ImpactMetric{
		plugintesting.NewImpactMetric(carbon, carbonValue),
		plugintesting.NewImpactMetric(energy, energyValue),
		plugintesting.NewImpactMetric(water, waterValue),
	}
}

func TestCanonicalImpactMetricUnit(t *testing.T) {
	tests := []struct {
		kind pbc.MetricKind
		want string
	}{
		{carbon, "gCO2e"},
		{energy, "kWh"},
		{water, "L"},
		{pbc.MetricKind_METRIC_KIND_UNSPECIFIED, ""},
		{pbc.MetricKind(99), ""},
		{pbc.MetricKind(-1), ""},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, plugintesting.CanonicalImpactMetricUnit(tt.kind), tt.kind.String())
	}
}

func TestCanonicalUnitKindsFitDuplicateBitSet(t *testing.T) {
	for value, name := range pbc.MetricKind_name {
		if plugintesting.CanonicalImpactMetricUnit(pbc.MetricKind(value)) != "" {
			assert.Less(t, value, int32(8),
				"%s has a canonical unit but does not fit the uint8 duplicate bit set", name)
		}
	}
}

func TestNewImpactMetric(t *testing.T) {
	m := plugintesting.NewImpactMetric(carbon, 1200)

	assert.Equal(t, carbon, m.GetKind())
	assert.InDelta(t, 1200, m.GetValue(), 0)
	assert.Equal(t, "gCO2e", m.GetUnit())
}

func TestValidateRecommendationImpactMetricsValid(t *testing.T) {
	tests := []struct {
		name      string
		current   []*pbc.ImpactMetric
		projected []*pbc.ImpactMetric
	}{
		{
			name:      "carbon on both sides",
			current:   []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 1200)},
			projected: []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 950)},
		},
		{
			name:      "every kind on both sides",
			current:   allKinds(1200, 14.5, 30),
			projected: allKinds(950, 11.25, 30),
		},
		{
			name:    "kinds in a different order on each side",
			current: allKinds(1200, 14.5, 30),
			projected: []*pbc.ImpactMetric{
				plugintesting.NewImpactMetric(water, 30), plugintesting.NewImpactMetric(carbon, 950),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateRecommendationImpactMetrics(tt.current, tt.projected))
		})
	}
}

func TestValidateRecommendationImpactMetricsUnknown(t *testing.T) {
	carbonNow := []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 1200)}
	tests := []struct {
		name      string
		current   []*pbc.ImpactMetric
		projected []*pbc.ImpactMetric
	}{
		{name: "both nil"},
		{name: "both empty", current: []*pbc.ImpactMetric{}, projected: []*pbc.ImpactMetric{}},
		{name: "current only", current: carbonNow},
		{name: "projected only", projected: carbonNow},
		{
			name:      "different kinds on each side",
			current:   carbonNow,
			projected: []*pbc.ImpactMetric{plugintesting.NewImpactMetric(water, 30)},
		},
		{
			name:      "projected zero is a real zero",
			current:   carbonNow,
			projected: []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 0)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateRecommendationImpactMetrics(tt.current, tt.projected))
		})
	}
}

func TestValidateRecommendationImpactMetricsRejects(t *testing.T) {
	metric := func(kind pbc.MetricKind, value float64, unit string) *pbc.ImpactMetric {
		return &pbc.ImpactMetric{Kind: kind, Value: value, Unit: unit}
	}
	tests := []struct {
		name    string
		entries []*pbc.ImpactMetric
		index   int
		wantErr error
	}{
		{"nil entry", []*pbc.ImpactMetric{nil}, 0, plugintesting.ErrRecommendationImpactMetricNil},
		{"unspecified kind", []*pbc.ImpactMetric{metric(0, 1, "gCO2e")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidKind},
		{"undefined kind", []*pbc.ImpactMetric{metric(99, 1, "gCO2e")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidKind},
		{"negative value", []*pbc.ImpactMetric{metric(carbon, -1, "gCO2e")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidValue},
		{"NaN value", []*pbc.ImpactMetric{metric(carbon, math.NaN(), "gCO2e")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidValue},
		{"positive infinity", []*pbc.ImpactMetric{metric(energy, math.Inf(1), "kWh")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidValue},
		{"negative infinity", []*pbc.ImpactMetric{metric(water, math.Inf(-1), "L")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidValue},
		{"carbon in kWh", []*pbc.ImpactMetric{metric(carbon, 1, "kWh")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidUnit},
		{"energy without a unit", []*pbc.ImpactMetric{metric(energy, 1, "")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidUnit},
		{"water in lowercase l", []*pbc.ImpactMetric{metric(water, 1, "l")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidUnit},
		{"carbon in kgCO2e", []*pbc.ImpactMetric{metric(carbon, 1, "kgCO2e")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidUnit},
		{"carbon twice", []*pbc.ImpactMetric{
			plugintesting.NewImpactMetric(carbon, 1), plugintesting.NewImpactMetric(water, 2),
			plugintesting.NewImpactMetric(carbon, 3),
		}, 2, plugintesting.ErrRecommendationImpactMetricDuplicateKind},
		{"kind checked before value", []*pbc.ImpactMetric{metric(0, math.NaN(), "")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidKind},
		{"value checked before unit", []*pbc.ImpactMetric{metric(carbon, -1, "kWh")}, 0,
			plugintesting.ErrRecommendationImpactMetricInvalidValue},
	}
	for _, list := range []string{"current_impact_metrics", "projected_impact_metrics"} {
		for _, tt := range tests {
			t.Run(list+"/"+tt.name, func(t *testing.T) {
				var err error
				if list == "current_impact_metrics" {
					err = plugintesting.ValidateRecommendationImpactMetrics(tt.entries, nil)
				} else {
					err = plugintesting.ValidateRecommendationImpactMetrics(nil, tt.entries)
				}
				require.ErrorIs(t, err, tt.wantErr)
				prefix := list + "[" + strconv.Itoa(tt.index) + "]: "
				assert.True(t, strings.HasPrefix(err.Error(), prefix), "error %q must start with %q", err, prefix)
			})
		}
	}
}

func TestValidateRecommendationImpactMetricsCurrentFirst(t *testing.T) {
	bad := []*pbc.ImpactMetric{{Kind: carbon, Value: -1, Unit: "gCO2e"}}
	err := plugintesting.ValidateRecommendationImpactMetrics(bad, []*pbc.ImpactMetric{nil})

	require.ErrorIs(t, err, plugintesting.ErrRecommendationImpactMetricInvalidValue)
	assert.True(t, strings.HasPrefix(err.Error(), "current_impact_metrics[0]: "), err.Error())
}

func TestValidateRecommendationImpactMetricsAllocationFree(t *testing.T) {
	current, projected := allKinds(1200, 14.5, 30), allKinds(950, 11.25, 0)
	require.NoError(t, plugintesting.ValidateRecommendationImpactMetrics(current, projected))

	allocs := testing.AllocsPerRun(100, func() {
		_ = plugintesting.ValidateRecommendationImpactMetrics(current, projected)
	})
	assert.Zero(t, allocs, "valid path must not allocate")
}

func BenchmarkValidateRecommendationImpactMetrics(b *testing.B) {
	current, projected := allKinds(1200, 14.5, 30), allKinds(950, 11.25, 0)
	b.ReportAllocs()
	for b.Loop() {
		_ = plugintesting.ValidateRecommendationImpactMetrics(current, projected)
	}
}

func TestNewImpactMetricsRecommendation(t *testing.T) {
	current, projected := allKinds(1200, 14.5, 30), allKinds(950, 11.25, 30)
	rec := plugintesting.NewImpactMetricsRecommendation("rec-1", current, projected)

	assert.Equal(t, "rec-1", rec.GetId())
	assert.Equal(t, pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY, rec.GetActionType())
	assert.Equal(t, current, rec.GetImpact().GetCurrentImpactMetrics())
	assert.Equal(t, projected, rec.GetImpact().GetProjectedImpactMetrics())
	require.NoError(t, plugintesting.ValidateRecommendationImpactMetrics(
		rec.GetImpact().GetCurrentImpactMetrics(), rec.GetImpact().GetProjectedImpactMetrics()))
}

func TestRecommendationImpactMetricsRoundTripOverHarness(t *testing.T) {
	plugin := plugintesting.NewMockPlugin()
	sent := plugintesting.NewImpactMetricsRecommendation("rec-1",
		[]*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 1200), plugintesting.NewImpactMetric(energy, 14.5)},
		[]*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 950), plugintesting.NewImpactMetric(energy, 0)},
	)
	plugin.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
		Recommendations: []*pbc.Recommendation{sent},
	})

	harness := plugintesting.NewTestHarness(plugin)
	harness.Start(t)
	defer harness.Stop()

	resp, err := harness.Client().GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	require.NoError(t, err)
	require.Len(t, resp.GetRecommendations(), 1)

	got := resp.GetRecommendations()[0].GetImpact()
	assert.True(t, proto.Equal(sent.GetImpact(), got), "impact must round-trip unchanged")
	require.NoError(t, plugintesting.ValidateRecommendationImpactMetrics(
		got.GetCurrentImpactMetrics(), got.GetProjectedImpactMetrics()))
}

func TestScoreRequestIgnoresImpactMetrics(t *testing.T) {
	req := scoreRequest("a")
	rec := req.GetRecommendations()[0]
	rec.Impact = &pbc.RecommendationImpact{
		CurrentImpactMetrics: []*pbc.ImpactMetric{{Kind: carbon, Value: -1, Unit: "gCO2e"}},
	}

	require.Error(t, plugintesting.ValidateRecommendationImpactMetrics(
		rec.GetImpact().GetCurrentImpactMetrics(), rec.GetImpact().GetProjectedImpactMetrics()))
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(req, 0),
		"the scorer request validator must not apply the impact metric rule")
}
