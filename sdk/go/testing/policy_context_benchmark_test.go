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

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func policyEvaluationSample() *pbc.PolicyEvaluation {
	return &pbc.PolicyEvaluation{Outcomes: []*pbc.PolicyRuleOutcome{{
		RuleId: "owner-tag", Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS,
	}}}
}

func BenchmarkPackPolicyEvaluation(b *testing.B) {
	evaluation := policyEvaluationSample()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := plugintesting.PackPolicyEvaluation(evaluation); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnpackPolicyEvaluation(b *testing.B) {
	packed, err := plugintesting.PackPolicyEvaluation(policyEvaluationSample())
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err = plugintesting.UnpackPolicyEvaluation(packed); err != nil {
			b.Fatal(err)
		}
	}
}
