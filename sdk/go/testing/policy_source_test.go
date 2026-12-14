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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func policyResource() *pbc.ResourceDescriptor {
	return &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "compute:instance"}
}

func policyRequestOf(n int) *pbc.EvaluatePoliciesRequest {
	resources := make([]*pbc.ResourceDescriptor, n)
	for i := range resources {
		resources[i] = policyResource()
	}
	return &pbc.EvaluatePoliciesRequest{Resources: resources}
}

func passOutcome(ruleID string) *pbc.PolicyRuleOutcome {
	return &pbc.PolicyRuleOutcome{RuleId: ruleID, Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS}
}

func evaluationResult(outcomes ...*pbc.PolicyRuleOutcome) *pbc.PolicyResult {
	return &pbc.PolicyResult{Result: &pbc.PolicyResult_Evaluation{
		Evaluation: &pbc.PolicyEvaluation{Outcomes: outcomes},
	}}
}

func policyErrorResult(e *pbc.ResourceError) *pbc.PolicyResult {
	return &pbc.PolicyResult{Result: &pbc.PolicyResult_Error{Error: e}}
}

func distinctOutcomes(n int) []*pbc.PolicyRuleOutcome {
	outcomes := make([]*pbc.PolicyRuleOutcome, n)
	for i := range outcomes {
		outcomes[i] = passOutcome(fmt.Sprintf("rule-%d", i))
	}
	return outcomes
}

func tagsOf(n int) map[string]string {
	tags := make(map[string]string, n)
	for i := range n {
		tags[fmt.Sprintf("k%d", i)] = "v"
	}
	return tags
}

// A policy request accepts every resource the cost RPCs accept, so one well-labelled
// resource cannot fail a whole batch.
func TestValidateEvaluatePoliciesRequestAcceptsProductionLimits(t *testing.T) {
	req := &pbc.EvaluatePoliciesRequest{Resources: []*pbc.ResourceDescriptor{
		{Provider: "custom", ResourceType: "t", Tags: tagsOf(256), Region: strings.Repeat("a", 64)},
	}}
	require.NoError(t, plugintesting.ValidateEvaluatePoliciesRequest(req))
}

func TestValidateEvaluatePoliciesRequest(t *testing.T) {
	bigAttrs, err := structpb.NewStruct(map[string]any{"v": strings.Repeat("a", plugintesting.MaxAttributesBytes)})
	require.NoError(t, err)

	tests := []struct {
		name     string
		resource *pbc.ResourceDescriptor
		want     string
	}{
		{name: "nil resource", resource: nil, want: "resources[1]"},
		{
			name:     "provider too long",
			resource: &pbc.ResourceDescriptor{Provider: strings.Repeat("a", 33), ResourceType: "t"},
			want:     "resources[1]: provider length",
		},
		{
			name:     "region too long",
			resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "t", Region: strings.Repeat("a", 65)},
			want:     "resources[1]: region length",
		},
		{
			name:     "too many tags",
			resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "t", Tags: tagsOf(257)},
			want:     "resources[1]: tag count",
		},
		{
			name:     "no provider",
			resource: &pbc.ResourceDescriptor{ResourceType: "t"},
			want:     "resources[1]: provider must not be empty",
		},
		{name: "no type", resource: &pbc.ResourceDescriptor{Provider: "custom"}, want: "resources[1]"},
		{
			name: "type too long",
			resource: &pbc.ResourceDescriptor{
				Provider:     "custom",
				ResourceType: strings.Repeat("a", plugintesting.MaxResourceTypeLength+1),
			},
			want: "resources[1]",
		},
		{
			name: "tag value too long",
			resource: &pbc.ResourceDescriptor{
				Provider:     "custom",
				ResourceType: "t",
				Tags:         map[string]string{"k": strings.Repeat("a", plugintesting.MaxTagValueLength+1)},
			},
			want: "resources[1]",
		},
		{
			name:     "attributes too large",
			resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "t", Attributes: bigAttrs},
			want:     "resources[1]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &pbc.EvaluatePoliciesRequest{Resources: []*pbc.ResourceDescriptor{policyResource(), tt.resource}}
			gotErr := plugintesting.ValidateEvaluatePoliciesRequest(req)
			require.ErrorIs(t, gotErr, plugintesting.ErrInvalidEvaluatePoliciesRequest)
			assert.Contains(t, gotErr.Error(), tt.want)
			assert.Equal(t, codes.InvalidArgument, status.Code(gotErr))
		})
	}
}

func TestValidateEvaluatePoliciesRequestBatchSize(t *testing.T) {
	for _, n := range []int{1, plugintesting.MaxSourceBatchSize} {
		require.NoError(t, plugintesting.ValidateEvaluatePoliciesRequest(policyRequestOf(n)), "n=%d", n)
	}

	empty := plugintesting.ValidateEvaluatePoliciesRequest(policyRequestOf(0))
	require.ErrorIs(t, empty, plugintesting.ErrInvalidEvaluatePoliciesRequest)
	assert.Contains(t, empty.Error(), "resources must not be empty")
	assert.False(t, plugintesting.IsBatchTooLarge(empty))

	over := plugintesting.ValidateEvaluatePoliciesRequest(policyRequestOf(plugintesting.MaxSourceBatchSize + 1))
	require.ErrorIs(t, over, plugintesting.ErrInvalidEvaluatePoliciesRequest)
	assert.Contains(t, over.Error(), "101 resources")
	assert.True(t, plugintesting.IsBatchTooLarge(over))
}

func TestValidateEvaluatePoliciesRequestAcceptsAnyProvider(t *testing.T) {
	req := &pbc.EvaluatePoliciesRequest{Resources: []*pbc.ResourceDescriptor{
		{Provider: "some-other-cloud", ResourceType: "t"},
	}}
	require.NoError(t, plugintesting.ValidateEvaluatePoliciesRequest(req))
}

func TestValidateEvaluatePoliciesResponseValid(t *testing.T) {
	fail := &pbc.PolicyRuleOutcome{
		RuleId:   "tags",
		Outcome:  pbc.PolicyOutcome_POLICY_OUTCOME_FAIL,
		Severity: pbc.PolicySeverity_POLICY_SEVERITY_MANDATORY,
		Message:  "owner tag missing",
	}
	notApplicable := &pbc.PolicyRuleOutcome{
		RuleId:   "size",
		Outcome:  pbc.PolicyOutcome_POLICY_OUTCOME_NOT_APPLICABLE,
		Severity: pbc.PolicySeverity_POLICY_SEVERITY_ADVISORY,
	}
	resp := &pbc.EvaluatePoliciesResponse{Results: []*pbc.PolicyResult{
		evaluationResult(passOutcome("region"), fail, notApplicable),
		evaluationResult(),
		policyErrorResult(&pbc.ResourceError{Code: int32(codes.Unavailable)}),
		{},
	}}
	require.NoError(t, plugintesting.ValidateEvaluatePoliciesResponse(policyRequestOf(4), resp))
}

func TestValidateEvaluatePoliciesResponseRejects(t *testing.T) {
	const at = "results[0].evaluation.outcomes[0]"
	outcome := func(mutate func(*pbc.PolicyRuleOutcome)) *pbc.PolicyResult {
		o := passOutcome("rule")
		mutate(o)
		return evaluationResult(o)
	}

	tests := []struct {
		name     string
		result   *pbc.PolicyResult
		sentinel error
		want     string
	}{
		{name: "nil result", result: nil, want: "results[0] is nil"},
		{
			name:   "nil evaluation",
			result: &pbc.PolicyResult{Result: &pbc.PolicyResult_Evaluation{}},
			want:   "results[0]",
		},
		{name: "nil error", result: policyErrorResult(nil), want: "results[0].error"},
		{name: "error code OK", result: policyErrorResult(&pbc.ResourceError{}), want: "results[0].error.code"},
		{
			name:   "resource type unsupported",
			result: policyErrorResult(&pbc.ResourceError{Code: 5, ResourceTypeUnsupported: true}),
			want:   "resource_type_unsupported",
		},
		{
			name:     "nil outcome",
			result:   evaluationResult(nil),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at,
		},
		{
			name:     "empty rule id",
			result:   outcome(func(o *pbc.PolicyRuleOutcome) { o.RuleId = "" }),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".rule_id",
		},
		{
			name: "unspecified outcome",
			result: outcome(func(o *pbc.PolicyRuleOutcome) {
				o.Outcome = pbc.PolicyOutcome_POLICY_OUTCOME_UNSPECIFIED
			}),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".outcome",
		},
		{
			name:     "undefined outcome",
			result:   outcome(func(o *pbc.PolicyRuleOutcome) { o.Outcome = 99 }),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".outcome",
		},
		{
			name:     "negative outcome",
			result:   outcome(func(o *pbc.PolicyRuleOutcome) { o.Outcome = -1 }),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".outcome",
		},
		{
			name: "fail without severity",
			result: outcome(func(o *pbc.PolicyRuleOutcome) {
				o.Outcome = pbc.PolicyOutcome_POLICY_OUTCOME_FAIL
			}),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".severity",
		},
		{
			name:     "undefined severity on a pass",
			result:   outcome(func(o *pbc.PolicyRuleOutcome) { o.Severity = 99 }),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".severity",
		},
		{
			name:     "negative severity",
			result:   outcome(func(o *pbc.PolicyRuleOutcome) { o.Severity = -1 }),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     at + ".severity",
		},
		{
			name:     "duplicate rule id",
			result:   evaluationResult(passOutcome("a"), passOutcome("b"), passOutcome("a")),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     "results[0].evaluation.outcomes[2].rule_id repeats outcomes[0]",
		},
		{
			name:     "duplicate rule id in a large evaluation",
			result:   evaluationResult(append(distinctOutcomes(100), passOutcome("rule-7"))...),
			sentinel: plugintesting.ErrInvalidPolicyEvaluation,
			want:     "results[0].evaluation.outcomes[100].rule_id repeats outcomes[7]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sentinel := tt.sentinel
			if sentinel == nil {
				sentinel = plugintesting.ErrInvalidEvaluatePoliciesResponse
			}
			resp := &pbc.EvaluatePoliciesResponse{Results: []*pbc.PolicyResult{tt.result}}
			err := plugintesting.ValidateEvaluatePoliciesResponse(policyRequestOf(1), resp)
			require.ErrorIs(t, err, sentinel)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestValidateEvaluatePoliciesResponseCount(t *testing.T) {
	for _, results := range [][]*pbc.PolicyResult{nil, {{}}, {{}, {}, {}}} {
		err := plugintesting.ValidateEvaluatePoliciesResponse(
			policyRequestOf(2), &pbc.EvaluatePoliciesResponse{Results: results})
		require.ErrorIs(t, err, plugintesting.ErrInvalidEvaluatePoliciesResponse)
	}
}

func TestValidatePolicyEvaluation(t *testing.T) {
	require.NoError(t, plugintesting.ValidatePolicyEvaluation(&pbc.PolicyEvaluation{}))
	require.ErrorIs(t, plugintesting.ValidatePolicyEvaluation(nil), plugintesting.ErrInvalidPolicyEvaluation)
	err := plugintesting.ValidatePolicyEvaluation(&pbc.PolicyEvaluation{
		Outcomes: []*pbc.PolicyRuleOutcome{passOutcome("")},
	})
	require.ErrorIs(t, err, plugintesting.ErrInvalidPolicyEvaluation)
	assert.Contains(t, err.Error(), "outcomes[0].rule_id")
}

func validPolicyBatch() (*pbc.EvaluatePoliciesRequest, *pbc.EvaluatePoliciesResponse) {
	results := make([]*pbc.PolicyResult, plugintesting.MaxSourceBatchSize)
	for i := range results {
		results[i] = evaluationResult(distinctOutcomes(64)...)
	}
	return policyRequestOf(len(results)), &pbc.EvaluatePoliciesResponse{Results: results}
}

func TestEvaluatePoliciesValidatorsAllocationFree(t *testing.T) {
	req, resp := validPolicyBatch()
	assert.Zero(t, testing.AllocsPerRun(20, func() {
		_ = plugintesting.ValidateEvaluatePoliciesRequest(req)
		_ = plugintesting.ValidateEvaluatePoliciesResponse(req, resp)
	}))
}

func BenchmarkValidateEvaluatePoliciesResponse(b *testing.B) {
	req, resp := validPolicyBatch()
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateEvaluatePoliciesResponse(req, resp); err != nil {
			b.Fatal(err)
		}
	}
}
