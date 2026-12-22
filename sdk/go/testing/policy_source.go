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

	"github.com/rshade/finfocus-spec/sdk/go/internal/descriptorlimits"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidPolicyEvaluation is wrapped by every ValidatePolicyEvaluation failure.
	ErrInvalidPolicyEvaluation = errors.New("invalid policy evaluation")
	// ErrInvalidEvaluatePoliciesRequest is wrapped by a policy source request that is
	// empty, over the batch cap, or holds an invalid resource.
	ErrInvalidEvaluatePoliciesRequest = errors.New("invalid evaluate policies request")
	// ErrInvalidEvaluatePoliciesResponse is wrapped by a policy source response with the
	// wrong result count, a nil or empty result, or a bad per-resource error. A bad
	// evaluation wraps ErrInvalidPolicyEvaluation instead.
	ErrInvalidEvaluatePoliciesResponse = errors.New("invalid evaluate policies response")
)

// ValidateEvaluatePoliciesRequest validates a policy source batch: 1 to
// MaxSourceBatchSize resources, each with a provider and a resource type and within
// the field limits of pluginsdk.ValidateResourceDescriptor, so every resource the
// cost RPCs accept is accepted here. The provider value is not restricted, because
// policy rules are not tied to a provider list. An oversize batch also
// carries the BATCH_TOO_LARGE reason. A valid request allocates nothing unless a
// resource carries attributes, which cost one size computation each.
func ValidateEvaluatePoliciesRequest(req *pbc.EvaluatePoliciesRequest) error {
	resources := req.GetResources()
	if err := validateBatchSize(
		ErrInvalidEvaluatePoliciesRequest, PolicySourceErrorDomain, "resources", len(resources),
	); err != nil {
		return err
	}
	for i, resource := range resources {
		if problem := sourceResourceProblem(resource); problem != "" {
			return newInvalidArgument(ErrInvalidEvaluatePoliciesRequest, "resources[%d]: %s", i, problem)
		}
	}
	return nil
}

func sourceResourceProblem(resource *pbc.ResourceDescriptor) string {
	if problem := descriptorlimits.Problem(resource); problem != "" {
		return problem
	}
	switch {
	case resource.GetProvider() == "":
		return "provider must not be empty"
	case resource.GetResourceType() == "":
		return "resource_type must not be empty"
	}
	return ""
}

// ValidatePolicyEvaluation validates the outcomes of one resource. Each outcome has a
// non-empty rule_id that no other outcome repeats, a defined outcome other than
// UNSPECIFIED, and a defined severity, which must be set on a FAIL. An evaluation
// with no outcomes is valid. A valid evaluation with up to 64 outcomes allocates
// nothing. Errors wrap ErrInvalidPolicyEvaluation and name the field.
func ValidatePolicyEvaluation(e *pbc.PolicyEvaluation) error {
	if e == nil {
		return newInvalidArgument(ErrInvalidPolicyEvaluation, "policy evaluation is nil")
	}
	if err := policyEvaluationProblem(e); err != nil {
		return newInvalidArgument(ErrInvalidPolicyEvaluation, "%v", err)
	}
	return nil
}

func policyEvaluationProblem(e *pbc.PolicyEvaluation) error {
	outcomes := e.GetOutcomes()
	for i, outcome := range outcomes {
		if problem := policyOutcomeProblem(outcome); problem != "" {
			return fmt.Errorf("outcomes[%d]%s", i, problem)
		}
	}
	if repeat, first, found := findDuplicate(outcomes, (*pbc.PolicyRuleOutcome).GetRuleId); found {
		return fmt.Errorf("outcomes[%d].rule_id repeats outcomes[%d]", repeat, first)
	}
	return nil
}

// policyOutcomeProblem returns the failing field and rule of one outcome, written to
// follow "outcomes[i]", or an empty string when the outcome is valid.
func policyOutcomeProblem(o *pbc.PolicyRuleOutcome) string {
	switch {
	case o == nil:
		return " is nil"
	case o.GetRuleId() == "":
		return ".rule_id must not be empty"
	case o.GetOutcome() < pbc.PolicyOutcome_POLICY_OUTCOME_PASS ||
		o.GetOutcome() > pbc.PolicyOutcome_POLICY_OUTCOME_NOT_APPLICABLE:
		return ".outcome must be PASS, FAIL, or NOT_APPLICABLE"
	case o.GetSeverity() < pbc.PolicySeverity_POLICY_SEVERITY_UNSPECIFIED ||
		o.GetSeverity() > pbc.PolicySeverity_POLICY_SEVERITY_MANDATORY:
		return ".severity is not a defined value"
	case o.GetOutcome() == pbc.PolicyOutcome_POLICY_OUTCOME_FAIL &&
		o.GetSeverity() == pbc.PolicySeverity_POLICY_SEVERITY_UNSPECIFIED:
		return ".severity must be set when outcome is FAIL"
	}
	return ""
}

// ValidateEvaluatePoliciesResponse checks a policy source answer against the request
// it answers. The response must hold exactly one result per resource, in order. Each
// result holds an evaluation that passes ValidatePolicyEvaluation, a per-resource
// error with a non-OK code that does not set resource_type_unsupported, or neither,
// which means unknown. Errors name the result index and wrap
// ErrInvalidEvaluatePoliciesResponse, or ErrInvalidPolicyEvaluation for a bad
// evaluation. A valid response with up to 64 outcomes per resource allocates nothing.
func ValidateEvaluatePoliciesResponse(
	req *pbc.EvaluatePoliciesRequest,
	resp *pbc.EvaluatePoliciesResponse,
) error {
	resources, results := req.GetResources(), resp.GetResults()
	if len(results) != len(resources) {
		return newInvalidArgument(ErrInvalidEvaluatePoliciesResponse,
			"%d results for %d resources", len(results), len(resources))
	}
	for i, result := range results {
		if err := validatePolicyResult(i, result); err != nil {
			return err
		}
	}
	return nil
}

func validatePolicyResult(i int, result *pbc.PolicyResult) error {
	if result == nil {
		return newInvalidArgument(ErrInvalidEvaluatePoliciesResponse, "results[%d] is nil", i)
	}
	switch answer := result.GetResult().(type) {
	case nil:
		return nil
	case *pbc.PolicyResult_Evaluation:
		if answer.Evaluation == nil {
			return newInvalidArgument(ErrInvalidEvaluatePoliciesResponse, "results[%d] holds no evaluation", i)
		}
		if err := policyEvaluationProblem(answer.Evaluation); err != nil {
			return newInvalidArgument(ErrInvalidPolicyEvaluation, "results[%d].evaluation.%v", i, err)
		}
		return nil
	case *pbc.PolicyResult_Error:
		return validateSourceResultError(ErrInvalidEvaluatePoliciesResponse, i, answer.Error)
	}
	return nil
}
