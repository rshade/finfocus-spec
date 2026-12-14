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
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const anomalyExamplesDir = "../../../examples/anomaly"

func anomalyTestStart() *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC))
}

func TestAnomalySentinelsAlias(t *testing.T) {
	assert.Same(t, plugintesting.ErrAnomalyScopeRequired, pluginsdk.ErrAnomalyScopeRequired)
	assert.Same(t, plugintesting.ErrAnomalyCategory, pluginsdk.ErrAnomalyCategory)
	assert.Same(t, plugintesting.ErrAnomalyWindowStartRequired, pluginsdk.ErrAnomalyWindowStartRequired)
	assert.Same(t, plugintesting.ErrAnomalyWindowOrder, pluginsdk.ErrAnomalyWindowOrder)
	assert.Same(t, plugintesting.ErrAnomalyInvalidValue, pluginsdk.ErrAnomalyInvalidValue)
	assert.Same(t, plugintesting.ErrAnomalyFieldTooLong, pluginsdk.ErrAnomalyFieldTooLong)
}

func TestValidateRecommendationAnomaly(t *testing.T) {
	tooMany := make(map[string]string, 33)
	for i := range 33 {
		tooMany["k"+strconv.Itoa(i)] = "v"
	}
	tests := []struct {
		name    string
		mutate  func(rec *pbc.Recommendation)
		wantErr error
		wantMsg string
	}{
		{"helper output is valid", func(*pbc.Recommendation) {}, nil, ""},
		{"dimension only without resource", func(rec *pbc.Recommendation) {
			rec.Resource = nil
			rec.GetAnomaly().Dimensions = map[string]string{"account": "a1"}
		}, nil, ""},
		{"resource and dimensions", func(rec *pbc.Recommendation) {
			rec.GetAnomaly().Dimensions = map[string]string{"account": "a1"}
		}, nil, ""},
		{"category anomaly without arm", func(rec *pbc.Recommendation) { rec.ActionDetail = nil }, nil, ""},
		{"neither resource nor dimensions", func(rec *pbc.Recommendation) { rec.Resource = nil },
			pluginsdk.ErrAnomalyScopeRequired, ""},
		{"arm on another category", func(rec *pbc.Recommendation) {
			rec.Category = pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST
		}, pluginsdk.ErrAnomalyCategory, ""},
		{"no window start", func(rec *pbc.Recommendation) { rec.GetAnomaly().WindowStart = nil },
			pluginsdk.ErrAnomalyWindowStartRequired, ""},
		{"arm with other action type", func(rec *pbc.Recommendation) {
			rec.ActionType = pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY
		}, nil, ""},
		{"present resource still validated", func(rec *pbc.Recommendation) {
			rec.Resource.Id = ""
		}, nil, "resource.id"},
		{"dimensions over 32 entries", func(rec *pbc.Recommendation) { rec.GetAnomaly().Dimensions = tooMany },
			pluginsdk.ErrMetadataTooManyEntries, "anomaly.dimensions"},
		{"empty dimension key", func(rec *pbc.Recommendation) {
			rec.GetAnomaly().Dimensions = map[string]string{"": "v"}
		}, pluginsdk.ErrMetadataEmptyKey, "anomaly.dimensions"},
		{"dimension key over 64 bytes", func(rec *pbc.Recommendation) {
			rec.GetAnomaly().Dimensions = map[string]string{strings.Repeat("k", 65): "v"}
		}, pluginsdk.ErrMetadataKeyTooLong, "anomaly.dimensions"},
		{"dimension value over 1024 bytes", func(rec *pbc.Recommendation) {
			rec.GetAnomaly().Dimensions = map[string]string{"k": strings.Repeat("v", 1025)}
		}, pluginsdk.ErrMetadataValueTooLong, "anomaly.dimensions"},
		{"dimension value control character", func(rec *pbc.Recommendation) {
			rec.GetAnomaly().Dimensions = map[string]string{"k": "a\x01b"}
		}, pluginsdk.ErrMetadataValueControlChar, "anomaly.dimensions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := pluginsdk.NewAnomalyRecommendation("a-1", anomalyTestStart(), "USD")
			tt.mutate(rec)
			err := pluginsdk.ValidateRecommendation(rec)
			if tt.wantErr == nil && tt.wantMsg == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
			assert.Contains(t, err.Error(), tt.wantMsg)
		})
	}
}

func TestValidateRecommendationStillRequiresResourceWithoutArm(t *testing.T) {
	rec := pluginsdk.NewAnomalyRecommendation("a-1", anomalyTestStart(), "USD")
	rec.ActionDetail = nil
	rec.Resource = nil
	require.ErrorContains(t, pluginsdk.ValidateRecommendation(rec), "recommendation.resource is required")
}

func TestValidateRecommendationNegativeSavingsOnlyForAnomalies(t *testing.T) {
	rec := pluginsdk.NewAnomalyRecommendation("a-1", anomalyTestStart(), "USD")
	rec.Impact.EstimatedSavings = -150
	require.NoError(t, pluginsdk.ValidateRecommendation(rec))

	rec.Category = pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST
	require.ErrorContains(t, pluginsdk.ValidateRecommendation(rec), "estimated_savings cannot be negative")
}

func TestValidateRecommendationRejectsNonFiniteSavings(t *testing.T) {
	for name, savings := range map[string]float64{"NaN": math.NaN(), "+Inf": math.Inf(1), "-Inf": math.Inf(-1)} {
		rec := pluginsdk.NewAnomalyRecommendation("a-1", anomalyTestStart(), "USD")
		rec.Impact.EstimatedSavings = savings
		require.ErrorContains(t, pluginsdk.ValidateRecommendation(rec),
			"estimated_savings must be finite", "anomaly %s", name)
		require.ErrorContains(t, pluginsdk.ValidateRecommendationImpact(rec.GetImpact()),
			"estimated_savings must be finite", "impact %s", name)
	}
}

func TestSampleRecommendationsPassValidator(t *testing.T) {
	for _, rec := range plugintesting.GenerateSampleRecommendations(60) {
		require.NoError(t, pluginsdk.ValidateRecommendation(rec), "recommendation %s", rec.GetId())
	}
}

func TestAnomalyExamplesValidate(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(anomalyExamplesDir, "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			var rec pbc.Recommendation
			require.NoError(t, protojson.Unmarshal(raw, &rec))
			require.NotNil(t, rec.GetAnomaly())
			require.NoError(t, pluginsdk.ValidateRecommendation(&rec))
		})
	}
}

func TestAnomalyExamplesCoverProvidersAndScopes(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(anomalyExamplesDir, "*.json"))
	require.NoError(t, err)
	for _, provider := range []string{"aws", "azure", "gcp", "kubernetes"} {
		found := false
		for _, path := range paths {
			if strings.HasPrefix(filepath.Base(path), provider) {
				found = true
			}
		}
		assert.True(t, found, "no %s example", provider)
	}
	var withoutResource, ongoing int
	for _, path := range paths {
		raw, readErr := os.ReadFile(path)
		require.NoError(t, readErr)
		var rec pbc.Recommendation
		require.NoError(t, protojson.Unmarshal(raw, &rec))
		if rec.GetResource() == nil {
			withoutResource++
		}
		if rec.GetAnomaly().GetWindowEnd() == nil {
			ongoing++
		}
	}
	assert.Positive(t, withoutResource, "no dimension-scoped example without a resource")
	assert.Positive(t, ongoing, "no ongoing example")
}
