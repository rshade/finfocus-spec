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
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func anomalyStartTime() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }

func anomalyArm(mutate func(a *pbc.AnomalyAction)) *pbc.AnomalyAction {
	a := &pbc.AnomalyAction{
		WindowStart:   timestamppb.New(anomalyStartTime()),
		WindowEnd:     timestamppb.New(anomalyStartTime().Add(24 * time.Hour)),
		DetectedAt:    timestamppb.New(anomalyStartTime().Add(36 * time.Hour)),
		ExpectedCost:  proto.Float64(100),
		ObservedCost:  proto.Float64(340),
		Deviation:     proto.Float64(3.2),
		DeviationUnit: "stddev",
	}
	if mutate != nil {
		mutate(a)
	}
	return a
}

func TestValidateRecommendationAnomaly(t *testing.T) {
	anomalyCat := pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY
	tests := []struct {
		name        string
		category    pbc.RecommendationCategory
		arm         *pbc.AnomalyAction
		hasResource bool
		wantErr     error
		wantText    string
	}{
		{"valid with resource", anomalyCat, anomalyArm(nil), true, nil, ""},
		{"valid start only", anomalyCat,
			&pbc.AnomalyAction{WindowStart: timestamppb.New(anomalyStartTime())}, true, nil, ""},
		{"valid ongoing", anomalyCat, anomalyArm(func(a *pbc.AnomalyAction) { a.WindowEnd = nil }), true, nil, ""},
		{"valid dimensions without resource", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Dimensions = map[string]string{"account": "a1"} }),
			false, nil, ""},
		{"valid zero costs", anomalyCat, anomalyArm(func(a *pbc.AnomalyAction) {
			a.ExpectedCost, a.ObservedCost = proto.Float64(0), proto.Float64(0)
		}), true, nil, ""},
		{"valid negative deviation", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Deviation = proto.Float64(-2.5) }), true, nil, ""},
		{"valid detected before start and after end", anomalyCat,
			anomalyArm(
				func(a *pbc.AnomalyAction) { a.DetectedAt = timestamppb.New(anomalyStartTime().Add(-time.Hour)) },
			),
			true, nil, ""},
		{"valid costs disagree with deviation", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Deviation = proto.Float64(0.1) }), true, nil, ""},
		{"wrong category", pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST, anomalyArm(nil), true,
			plugintesting.ErrAnomalyCategory, ""},
		{"no start", anomalyCat, anomalyArm(func(a *pbc.AnomalyAction) { a.WindowStart = nil }), true,
			plugintesting.ErrAnomalyWindowStartRequired, ""},
		{"no start with end reports start", anomalyCat,
			&pbc.AnomalyAction{WindowEnd: timestamppb.New(anomalyStartTime())}, true,
			plugintesting.ErrAnomalyWindowStartRequired, ""},
		{"malformed start", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.WindowStart = &timestamppb.Timestamp{Nanos: 2_000_000_000} }),
			true, plugintesting.ErrAnomalyWindowStartRequired, ""},
		{"end equals start", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.WindowEnd = timestamppb.New(anomalyStartTime()) }), true,
			plugintesting.ErrAnomalyWindowOrder, ""},
		{"end before start", anomalyCat,
			anomalyArm(
				func(a *pbc.AnomalyAction) { a.WindowEnd = timestamppb.New(anomalyStartTime().Add(-time.Second)) },
			),
			true, plugintesting.ErrAnomalyWindowOrder, ""},
		{"malformed end", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.WindowEnd = &timestamppb.Timestamp{Nanos: -1} }), true,
			plugintesting.ErrAnomalyWindowOrder, ""},
		{"malformed detected_at", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.DetectedAt = &timestamppb.Timestamp{Nanos: -1} }), true,
			plugintesting.ErrAnomalyInvalidValue, "detected_at"},
		{"negative expected", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.ExpectedCost = proto.Float64(-1) }), true,
			plugintesting.ErrAnomalyInvalidValue, "expected_cost"},
		{"NaN expected", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.ExpectedCost = proto.Float64(math.NaN()) }), true,
			plugintesting.ErrAnomalyInvalidValue, "expected_cost"},
		{"Inf observed", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.ObservedCost = proto.Float64(math.Inf(1)) }), true,
			plugintesting.ErrAnomalyInvalidValue, "observed_cost"},
		{"negative observed", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.ObservedCost = proto.Float64(-0.01) }), true,
			plugintesting.ErrAnomalyInvalidValue, "observed_cost"},
		{"NaN deviation", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Deviation = proto.Float64(math.NaN()) }), true,
			plugintesting.ErrAnomalyInvalidValue, "deviation"},
		{"-Inf deviation", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Deviation = proto.Float64(math.Inf(-1)) }), true,
			plugintesting.ErrAnomalyInvalidValue, "deviation"},
		{"no scope", anomalyCat, anomalyArm(nil), false, plugintesting.ErrAnomalyScopeRequired, ""},
		{"deviation_unit 128 valid", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.DeviationUnit = strings.Repeat("u", 128) }), true, nil, ""},
		{"deviation_unit 129", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.DeviationUnit = strings.Repeat("u", 129) }), true,
			plugintesting.ErrAnomalyFieldTooLong, "deviation_unit"},
		{"detection_method 129", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.DetectionMethod = strings.Repeat("m", 129) }), true,
			plugintesting.ErrAnomalyFieldTooLong, "detection_method"},
		{"anomaly_type 129", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.AnomalyType = strings.Repeat("t", 129) }), true,
			plugintesting.ErrAnomalyFieldTooLong, "anomaly_type"},
		{"metric 129", anomalyCat,
			anomalyArm(func(a *pbc.AnomalyAction) { a.Metric = strings.Repeat("c", 129) }), true,
			plugintesting.ErrAnomalyFieldTooLong, "metric"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateRecommendationAnomaly(tt.category, tt.arm, tt.hasResource)
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantText != "" {
				assert.Contains(t, err.Error(), tt.wantText)
			}
		})
	}
}

func TestNewAnomalyRecommendationValid(t *testing.T) {
	rec := plugintesting.NewAnomalyRecommendation("a-1", timestamppb.New(anomalyStartTime()), "USD")
	assert.Equal(t, pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE, rec.GetActionType())
	assert.Equal(t, "USD", rec.GetImpact().GetCurrency())
	require.NoError(t, plugintesting.ValidateRecommendationAnomaly(rec.GetCategory(), rec.GetAnomaly(),
		rec.GetResource() != nil))
}

func TestAnomalyValidatorAllocationFree(t *testing.T) {
	arm := anomalyArm(nil)
	allocs := testing.AllocsPerRun(100, func() {
		_ = plugintesting.ValidateRecommendationAnomaly(
			pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY, arm, true)
	})
	assert.Zero(t, allocs)
}

func TestScoreRequestIgnoresAnomalyArm(t *testing.T) {
	for _, dropResource := range []bool{false, true} {
		req := scoreRequest("a")
		rec := req.GetRecommendations()[0]
		rec.Category = pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY
		rec.ActionDetail = &pbc.Recommendation_Anomaly{Anomaly: &pbc.AnomalyAction{}}
		if dropResource {
			rec.Resource = nil
		}
		require.Error(t, plugintesting.ValidateRecommendationAnomaly(rec.GetCategory(), rec.GetAnomaly(), false))
		require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(req, 0),
			"the scorer request validator must not apply the anomaly rule (dropResource=%v)", dropResource)
	}
}
