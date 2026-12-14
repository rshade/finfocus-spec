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

package testing

import (
	"context"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MockPolicySource is the reference PolicySourceService implementation. It answers
// from maps keyed by resource_type: Failures before Evaluations. A resource type in
// neither map has no result, which means unknown, so the mock never reports a pass
// for a resource it did not evaluate. It rejects invalid requests with
// ValidateEvaluatePoliciesRequest and returns copies.
type MockPolicySource struct {
	Evaluations map[string]*pbc.PolicyEvaluation
	Failures    map[string]*pbc.ResourceError
}

// EvaluatePolicies answers one result per resource, in order.
func (m *MockPolicySource) EvaluatePolicies(
	_ context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	if err := ValidateEvaluatePoliciesRequest(req); err != nil {
		return nil, err
	}
	results := make([]*pbc.PolicyResult, 0, len(req.GetResources()))
	for _, resource := range req.GetResources() {
		results = append(results, m.answer(resource.GetResourceType()))
	}
	return &pbc.EvaluatePoliciesResponse{Results: results}, nil
}

func (m *MockPolicySource) answer(resourceType string) *pbc.PolicyResult {
	if e := m.Failures[resourceType]; e != nil {
		return &pbc.PolicyResult{Result: &pbc.PolicyResult_Error{Error: proto.CloneOf(e)}}
	}
	if e := m.Evaluations[resourceType]; e != nil {
		return &pbc.PolicyResult{Result: &pbc.PolicyResult_Evaluation{Evaluation: proto.CloneOf(e)}}
	}
	return &pbc.PolicyResult{}
}
