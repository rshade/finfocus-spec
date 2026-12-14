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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func referencePolicySource() *plugintesting.MockPolicySource {
	return &plugintesting.MockPolicySource{
		Evaluations: map[string]*pbc.PolicyEvaluation{
			"compute:instance": {Outcomes: []*pbc.PolicyRuleOutcome{passOutcome("required-tags")}},
			"nil":              nil,
		},
		Failures: map[string]*pbc.ResourceError{
			"broken": {Code: int32(codes.Unavailable), Message: "rule file unreadable"},
		},
	}
}

func TestMockPolicySourceAnswers(t *testing.T) {
	src := referencePolicySource()
	req := &pbc.EvaluatePoliciesRequest{}
	for _, resourceType := range []string{"compute:instance", "broken", "unlisted", "nil"} {
		req.Resources = append(req.Resources,
			&pbc.ResourceDescriptor{Provider: "custom", ResourceType: resourceType})
	}

	resp, err := src.EvaluatePolicies(context.Background(), req)
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateEvaluatePoliciesResponse(req, resp))
	require.Len(t, resp.GetResults(), 4)
	assert.Equal(t, "required-tags", resp.GetResults()[0].GetEvaluation().GetOutcomes()[0].GetRuleId())
	assert.Equal(t, int32(codes.Unavailable), resp.GetResults()[1].GetError().GetCode())
	assert.Nil(t, resp.GetResults()[2].GetResult(), "an unlisted type is unknown, never a pass")
	assert.Nil(t, resp.GetResults()[3].GetResult())

	resp.GetResults()[0].GetEvaluation().Outcomes[0].RuleId = "changed"
	assert.Equal(t, "required-tags", src.Evaluations["compute:instance"].GetOutcomes()[0].GetRuleId())
}

func TestMockPolicySourceRejectsInvalidRequest(t *testing.T) {
	_, err := referencePolicySource().EvaluatePolicies(context.Background(), &pbc.EvaluatePoliciesRequest{})
	require.ErrorIs(t, err, plugintesting.ErrInvalidEvaluatePoliciesRequest)
}

func TestMockPolicySourceConformance(t *testing.T) {
	plugintesting.RunPolicySourceConformance(t, referencePolicySource())
}
