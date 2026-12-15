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
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/anypb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// PolicyEvaluationTypeURL is the only type_url a scoring-context policy attachment may carry.
// PolicyEvaluation stays in policy_source.proto. That file already imports costsource.proto, so a
// typed field on ResourceRecommendationInfo would be a file cycle, and moving the message fails
// buf FILE compatibility.
const PolicyEvaluationTypeURL = "type.googleapis.com/finfocus.v1.PolicyEvaluation"

// PackPolicyEvaluation packs evaluation as an Any of PolicyEvaluationTypeURL.
// It does not validate the outcomes. A nil evaluation is an error.
func PackPolicyEvaluation(evaluation *pbc.PolicyEvaluation) (*anypb.Any, error) {
	if evaluation == nil {
		return nil, errors.New("policy evaluation is nil")
	}
	return anypb.New(evaluation)
}

// UnpackPolicyEvaluation returns the PolicyEvaluation stored in packed.
// A nil Any, any other type_url, or bytes that are not that message is an error.
// The error names the type_url and never includes the serialized bytes.
func UnpackPolicyEvaluation(packed *anypb.Any) (*pbc.PolicyEvaluation, error) {
	if packed == nil {
		return nil, errors.New("policy evaluation is nil")
	}
	if packed.GetTypeUrl() != PolicyEvaluationTypeURL {
		return nil, fmt.Errorf("type_url %q is not %s", packed.GetTypeUrl(), PolicyEvaluationTypeURL)
	}
	out := &pbc.PolicyEvaluation{}
	if err := packed.UnmarshalTo(out); err != nil {
		return nil, errors.New("policy evaluation bytes are not a PolicyEvaluation")
	}
	return out, nil
}

// ValidatePackedPolicyEvaluation unpacks packed and applies ValidatePolicyEvaluation.
// Unset is not valid here: callers that treat unset as unknown skip this function.
func ValidatePackedPolicyEvaluation(packed *anypb.Any) error {
	evaluation, err := UnpackPolicyEvaluation(packed)
	if err != nil {
		return err
	}
	return ValidatePolicyEvaluation(evaluation)
}
