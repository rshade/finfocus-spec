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

package pluginsdk

import (
	"google.golang.org/protobuf/types/known/anypb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// PolicyEvaluationTypeURL is the only type_url accepted for
// ResourceRecommendationInfo.policy_evaluation.
const PolicyEvaluationTypeURL = plugintesting.PolicyEvaluationTypeURL

// PackPolicyEvaluation packs evaluation without checking its outcomes.
// A nil evaluation is an error. The type_url is PolicyEvaluationTypeURL.
func PackPolicyEvaluation(evaluation *pbc.PolicyEvaluation) (*anypb.Any, error) {
	return plugintesting.PackPolicyEvaluation(evaluation)
}

// UnpackPolicyEvaluation returns the packed PolicyEvaluation.
// Any other type_url, or bytes that are not that message, is an error.
// The error never includes the serialized bytes.
func UnpackPolicyEvaluation(packed *anypb.Any) (*pbc.PolicyEvaluation, error) {
	return plugintesting.UnpackPolicyEvaluation(packed)
}

// ValidatePackedPolicyEvaluation unpacks packed and applies ValidatePolicyEvaluation.
// Callers that treat an unset attachment as unknown do not call this.
func ValidatePackedPolicyEvaluation(packed *anypb.Any) error {
	return plugintesting.ValidatePackedPolicyEvaluation(packed)
}
