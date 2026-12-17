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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/anypb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestPackPolicyEvaluationRoundTrip(t *testing.T) {
	in := &pbc.PolicyEvaluation{Outcomes: []*pbc.PolicyRuleOutcome{{
		RuleId: "owner-tag", Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS,
	}}}
	packed, err := plugintesting.PackPolicyEvaluation(in)
	require.NoError(t, err)
	assert.Equal(t, plugintesting.PolicyEvaluationTypeURL, packed.GetTypeUrl())
	out, err := plugintesting.UnpackPolicyEvaluation(packed)
	require.NoError(t, err)
	assert.Equal(t, "owner-tag", out.GetOutcomes()[0].GetRuleId())
	require.NoError(t, plugintesting.ValidatePackedPolicyEvaluation(packed))
}

func TestPackPolicyEvaluationSkipsContentRules(t *testing.T) {
	packed, err := plugintesting.PackPolicyEvaluation(&pbc.PolicyEvaluation{Outcomes: []*pbc.PolicyRuleOutcome{{
		RuleId: "hidden-rule", Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_FAIL,
	}}})
	require.NoError(t, err)
	err = plugintesting.ValidatePackedPolicyEvaluation(packed)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "hidden-rule")
	_, err = plugintesting.PackPolicyEvaluation(nil)
	require.Error(t, err)
}

func TestUnpackPolicyEvaluationRejectsOtherTypes(t *testing.T) {
	const marker = "serialized-secret"
	_, err := plugintesting.UnpackPolicyEvaluation(nil)
	require.Error(t, err)
	_, err = plugintesting.UnpackPolicyEvaluation(&anypb.Any{
		TypeUrl: "type.googleapis.com/finfocus.v1.ResourceError", Value: []byte(marker),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "type.googleapis.com/finfocus.v1.ResourceError")
	assert.NotContains(t, err.Error(), marker)
	_, err = plugintesting.UnpackPolicyEvaluation(&anypb.Any{
		TypeUrl: plugintesting.PolicyEvaluationTypeURL, Value: []byte{0xff, 's', 'e', 'c', 'r', 'e', 't'},
	})
	require.EqualError(t, err, "policy evaluation bytes are not a PolicyEvaluation")
}

func TestSampleRecommendationsExcludeSustainability(t *testing.T) {
	recs := plugintesting.GenerateSampleRecommendations(15)
	for _, index := range []int{4, 9, 14} {
		assert.Equal(t, pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY, recs[index].GetCategory())
	}
	for _, rec := range recs {
		assert.NotEqual(t, pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_SUSTAINABILITY, rec.GetCategory())
	}
}
