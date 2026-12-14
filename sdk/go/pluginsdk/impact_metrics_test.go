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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func impactMetricsRecommendation(current, projected []*pbc.ImpactMetric) *pbc.Recommendation {
	return &pbc.Recommendation{
		Id:         "rec-metrics",
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
		Resource:   &pbc.ResourceRecommendationInfo{Id: "res-1", Provider: "custom"},
		Impact: &pbc.RecommendationImpact{
			EstimatedSavings:       18,
			Currency:               "USD",
			CurrentImpactMetrics:   current,
			ProjectedImpactMetrics: projected,
		},
	}
}

func TestImpactMetricHelpers(t *testing.T) {
	assert.Equal(t, "gCO2e", pluginsdk.CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT))
	assert.Equal(t, "kWh", pluginsdk.CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION))
	assert.Equal(t, "L", pluginsdk.CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_WATER_USAGE))
	assert.Empty(t, pluginsdk.CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_UNSPECIFIED))

	m := pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_WATER_USAGE, 30)
	assert.Equal(t, pbc.MetricKind_METRIC_KIND_WATER_USAGE, m.GetKind())
	assert.InDelta(t, 30, m.GetValue(), 0)
	assert.Equal(t, "L", m.GetUnit())
}

func TestImpactMetricSentinelAliases(t *testing.T) {
	assert.Same(t, plugintesting.ErrRecommendationImpactMetricNil, pluginsdk.ErrRecommendationImpactMetricNil)
	assert.Same(t, plugintesting.ErrRecommendationImpactMetricInvalidKind,
		pluginsdk.ErrRecommendationImpactMetricInvalidKind)
	assert.Same(t, plugintesting.ErrRecommendationImpactMetricInvalidValue,
		pluginsdk.ErrRecommendationImpactMetricInvalidValue)
	assert.Same(t, plugintesting.ErrRecommendationImpactMetricInvalidUnit,
		pluginsdk.ErrRecommendationImpactMetricInvalidUnit)
	assert.Same(t, plugintesting.ErrRecommendationImpactMetricDuplicateKind,
		pluginsdk.ErrRecommendationImpactMetricDuplicateKind)
}

func TestValidateRecommendationImpactMetrics(t *testing.T) {
	carbonNow := pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200)
	carbonAfter := pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950)

	t.Run("no metrics", func(t *testing.T) {
		rec := impactMetricsRecommendation(nil, nil)
		require.NoError(t, pluginsdk.ValidateRecommendationImpact(rec.GetImpact()))
		require.NoError(t, pluginsdk.ValidateRecommendation(rec))
	})

	t.Run("valid metrics", func(t *testing.T) {
		rec := impactMetricsRecommendation([]*pbc.ImpactMetric{carbonNow}, []*pbc.ImpactMetric{carbonAfter})
		require.NoError(t, pluginsdk.ValidateRecommendationImpact(rec.GetImpact()))
		require.NoError(t, pluginsdk.ValidateRecommendation(rec))
	})

	t.Run("invalid entry", func(t *testing.T) {
		bad := &pbc.ImpactMetric{Kind: pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, Value: 950, Unit: "kgCO2e"}
		rec := impactMetricsRecommendation([]*pbc.ImpactMetric{carbonNow}, []*pbc.ImpactMetric{bad})

		err := pluginsdk.ValidateRecommendationImpact(rec.GetImpact())
		require.ErrorIs(t, err, pluginsdk.ErrRecommendationImpactMetricInvalidUnit)
		assert.Equal(t, "projected_impact_metrics[0]: "+
			"recommendation impact metric unit must be the canonical unit of its kind: "+
			`got "kgCO2e" for METRIC_KIND_CARBON_FOOTPRINT, want "gCO2e"`, err.Error())

		err = pluginsdk.ValidateRecommendation(rec)
		require.ErrorIs(t, err, pluginsdk.ErrRecommendationImpactMetricInvalidUnit)
		assert.Equal(t, "recommendation.impact: projected_impact_metrics[0]: "+
			"recommendation impact metric unit must be the canonical unit of its kind: "+
			`got "kgCO2e" for METRIC_KIND_CARBON_FOOTPRINT, want "gCO2e"`, err.Error())
	})

	t.Run("money checks run first", func(t *testing.T) {
		rec := impactMetricsRecommendation([]*pbc.ImpactMetric{nil}, nil)
		rec.Impact.Currency = ""
		err := pluginsdk.ValidateRecommendationImpact(rec.GetImpact())
		require.Error(t, err)
		assert.NotErrorIs(t, err, pluginsdk.ErrRecommendationImpactMetricNil)
	})
}

func TestValidateRecommendationImpactMetricsNotCompared(t *testing.T) {
	rec := impactMetricsRecommendation(
		[]*pbc.ImpactMetric{pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950)},
		[]*pbc.ImpactMetric{
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200),
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_WATER_USAGE, 30),
		},
	)
	require.Positive(t, rec.GetImpact().GetEstimatedSavings())

	require.NoError(t, pluginsdk.ValidateRecommendation(rec),
		"a carbon increase next to positive savings, and a kind on one side only, must still validate")
}

func TestValidateRecommendationImpactMetricsAllocationFree(t *testing.T) {
	rec := impactMetricsRecommendation(
		[]*pbc.ImpactMetric{pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200)},
		[]*pbc.ImpactMetric{pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950)},
	)
	require.NoError(t, pluginsdk.ValidateRecommendation(rec))

	allocs := testing.AllocsPerRun(100, func() {
		_ = pluginsdk.ValidateRecommendation(rec)
	})
	assert.Zero(t, allocs, "a recommendation with valid metrics must validate without allocating")
}

func BenchmarkValidateRecommendationWithImpactMetrics(b *testing.B) {
	rec := impactMetricsRecommendation(
		[]*pbc.ImpactMetric{
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200),
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION, 14.5),
		},
		[]*pbc.ImpactMetric{
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950),
			pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION, 11.25),
		},
	)
	b.ReportAllocs()
	for b.Loop() {
		if err := pluginsdk.ValidateRecommendation(rec); err != nil {
			b.Fatal(err)
		}
	}
}
