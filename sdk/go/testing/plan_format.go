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

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// PlanFormatTerraformPlan is the canonical ParseRequest.format for Terraform plan JSON.
	PlanFormatTerraformPlan = "terraform_plan"
	// PlanFormatOpenTofuPlan is the canonical ParseRequest.format for an OpenTofu plan JSON document.
	PlanFormatOpenTofuPlan = "opentofu_plan"
	// PlanFormatCloudFormationChangeSet is the canonical ParseRequest.format for a CloudFormation change set.
	PlanFormatCloudFormationChangeSet = "cloudformation_changeset"

	// MaxPlanAddressBytes is the longest accepted Terraform or OpenTofu managed-resource address.
	MaxPlanAddressBytes = 2048
	// MaxCloudFormationLogicalIDBytes is the longest accepted CloudFormation logical id.
	MaxCloudFormationLogicalIDBytes = 255

	terraformCreate = "create"
	terraformDelete = "delete"
	terraformNoOp   = "no-op"
	terraformUpdate = "update"

	// terraformReplaceArity is the only accepted length of a replace token pair.
	terraformReplaceArity = 2
	// cloudFormationTokenLimit is action plus an optional replacement word.
	cloudFormationTokenLimit = 2
	// quotedIndexCloser is the closing quote and bracket of a quoted address index.
	quotedIndexCloser = len(`"]`)

	cloudFormationAdd         = "Add"
	cloudFormationModify      = "Modify"
	cloudFormationRemove      = "Remove"
	cloudFormationFalse       = "False"
	cloudFormationTrue        = "True"
	cloudFormationConditional = "Conditional"

	moduleAddressPrefix = "module."
)

var (
	// ErrInvalidPlanFormat reports a format name that is not a canonical plan format.
	ErrInvalidPlanFormat = errors.New("invalid plan format")
	// ErrUnmappedPlanAction reports change tokens that have no ParseAction.
	ErrUnmappedPlanAction = errors.New("unmapped plan action")
	// ErrInvalidPlanSourceID reports a source id outside the format's identity grammar.
	ErrInvalidPlanSourceID = errors.New("invalid plan source id")
	// ErrPlanActionRequired reports a plan resource whose action was left unset.
	ErrPlanActionRequired = errors.New("plan action required")
)

// IsCanonicalPlanFormat reports whether format is one of the three plan format names.
func IsCanonicalPlanFormat(format string) bool {
	switch format {
	case PlanFormatTerraformPlan, PlanFormatOpenTofuPlan, PlanFormatCloudFormationChangeSet:
		return true
	default:
		return false
	}
}

// SourceFormatForPlan reports the resource-type vocabulary for a canonical plan format.
// The boolean is false for every other format name, including declared templates.
func SourceFormatForPlan(format string) (pbc.SourceFormat, bool) {
	switch format {
	case PlanFormatTerraformPlan, PlanFormatOpenTofuPlan:
		return pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, true
	case PlanFormatCloudFormationChangeSet:
		return pbc.SourceFormat_SOURCE_FORMAT_CLOUDFORMATION, true
	default:
		return pbc.SourceFormat_SOURCE_FORMAT_UNSPECIFIED, false
	}
}

// MapTerraformPlanActions classifies Terraform plan JSON change.actions.
// OpenTofu uses the same words. delete+create and create+delete are both REPLACE.
// The call allocates nothing on success.
func MapTerraformPlanActions(actions []string) (pbc.ParseAction, error) {
	switch len(actions) {
	case 1:
		return mapOneTerraformAction(actions[0])
	case terraformReplaceArity:
		if terraformReplace(actions[0], actions[1]) {
			return pbc.ParseAction_PARSE_ACTION_REPLACE, nil
		}
	}
	return 0, fmt.Errorf("%w", ErrUnmappedPlanAction)
}

func mapOneTerraformAction(action string) (pbc.ParseAction, error) {
	switch action {
	case terraformNoOp:
		return pbc.ParseAction_PARSE_ACTION_NO_CHANGE, nil
	case terraformCreate:
		return pbc.ParseAction_PARSE_ACTION_CREATE, nil
	case terraformUpdate:
		return pbc.ParseAction_PARSE_ACTION_UPDATE, nil
	case terraformDelete:
		return pbc.ParseAction_PARSE_ACTION_DELETE, nil
	default:
		return 0, fmt.Errorf("%w", ErrUnmappedPlanAction)
	}
}

func terraformReplace(first, second string) bool {
	return (first == terraformDelete && second == terraformCreate) ||
		(first == terraformCreate && second == terraformDelete)
}

// MapCloudFormationChange classifies a CloudFormation change-set action and replacement word.
// Conditional replacement is REPLACE. Add and Remove take an empty replacement word.
// The call allocates nothing on success.
func MapCloudFormationChange(action, replacement string) (pbc.ParseAction, error) {
	switch action {
	case cloudFormationAdd:
		if replacement == "" {
			return pbc.ParseAction_PARSE_ACTION_CREATE, nil
		}
	case cloudFormationRemove:
		if replacement == "" {
			return pbc.ParseAction_PARSE_ACTION_DELETE, nil
		}
	case cloudFormationModify:
		return mapCloudFormationModify(replacement)
	}
	return 0, fmt.Errorf("%w", ErrUnmappedPlanAction)
}

func mapCloudFormationModify(replacement string) (pbc.ParseAction, error) {
	switch replacement {
	case cloudFormationFalse:
		return pbc.ParseAction_PARSE_ACTION_UPDATE, nil
	case cloudFormationTrue, cloudFormationConditional:
		return pbc.ParseAction_PARSE_ACTION_REPLACE, nil
	default:
		return 0, fmt.Errorf("%w", ErrUnmappedPlanAction)
	}
}

// MapPlanChange classifies tokens for a canonical plan format.
// A non-plan format returns ErrInvalidPlanFormat. Unlisted tokens return ErrUnmappedPlanAction.
func MapPlanChange(format string, tokens []string) (pbc.ParseAction, error) {
	switch format {
	case PlanFormatTerraformPlan, PlanFormatOpenTofuPlan:
		return MapTerraformPlanActions(tokens)
	case PlanFormatCloudFormationChangeSet:
		if len(tokens) > cloudFormationTokenLimit {
			return 0, fmt.Errorf("%w", ErrUnmappedPlanAction)
		}
		action, replacement := "", ""
		if len(tokens) > 0 {
			action = tokens[0]
		}
		if len(tokens) > 1 {
			replacement = tokens[1]
		}
		return MapCloudFormationChange(action, replacement)
	default:
		return 0, fmt.Errorf("%w: %q", ErrInvalidPlanFormat, format)
	}
}

// ValidPlanSourceID reports whether sourceID is the canonical identity for format.
// Non-plan formats return false. The scan allocates nothing.
func ValidPlanSourceID(format, sourceID string) bool {
	switch format {
	case PlanFormatTerraformPlan, PlanFormatOpenTofuPlan:
		return validTerraformPlanAddress(sourceID)
	case PlanFormatCloudFormationChangeSet:
		return validCloudFormationLogicalID(sourceID)
	default:
		return false
	}
}

func validCloudFormationLogicalID(id string) bool {
	if len(id) == 0 || len(id) > MaxCloudFormationLogicalIDBytes || !isASCIILetter(id[0]) {
		return false
	}
	for i := 1; i < len(id); i++ {
		if !isASCIILetter(id[i]) && !isASCIIDigit(id[i]) {
			return false
		}
	}
	return true
}

func validTerraformPlanAddress(id string) bool {
	if id == "" || len(id) > MaxPlanAddressBytes {
		return false
	}
	i := 0
	for hasPrefixAt(id, i, moduleAddressPrefix) {
		i += len(moduleAddressPrefix)
		next, ok := scanPlanIdent(id, i)
		if !ok {
			return false
		}
		next, ok = scanPlanIndexes(id, next)
		if !ok || next >= len(id) || id[next] != '.' {
			return false
		}
		i = next + 1
	}
	next, ok := scanPlanIdent(id, i)
	if !ok || next >= len(id) || id[next] != '.' {
		return false
	}
	next, ok = scanPlanIdent(id, next+1)
	if !ok {
		return false
	}
	next, ok = scanPlanIndexes(id, next)
	return ok && next == len(id)
}

func hasPrefixAt(s string, i int, prefix string) bool {
	return i+len(prefix) <= len(s) && s[i:i+len(prefix)] == prefix
}

func scanPlanIdent(s string, i int) (int, bool) {
	if i >= len(s) || !isPlanIdentStart(s[i]) {
		return i, false
	}
	i++
	for i < len(s) && isPlanIdentCont(s[i]) {
		i++
	}
	return i, true
}

func scanPlanIndexes(s string, i int) (int, bool) {
	for i < len(s) && s[i] == '[' {
		next, ok := scanPlanIndex(s, i)
		if !ok {
			return i, false
		}
		i = next
	}
	return i, true
}

func scanPlanIndex(s string, i int) (int, bool) {
	i++
	if i >= len(s) {
		return i, false
	}
	if s[i] == '"' {
		return scanQuotedPlanIndex(s, i+1)
	}
	start := i
	for i < len(s) && isASCIIDigit(s[i]) {
		i++
	}
	if i == start || i >= len(s) || s[i] != ']' {
		return i, false
	}
	return i + 1, true
}

func scanQuotedPlanIndex(s string, i int) (int, bool) {
	start := i
	for i < len(s) && s[i] != '"' {
		if s[i] == '\\' || s[i] < 0x20 {
			return i, false
		}
		i++
	}
	if i == start || i >= len(s) || s[i] != '"' || i+1 >= len(s) || s[i+1] != ']' {
		return i, false
	}
	return i + quotedIndexCloser, true
}

func isPlanIdentStart(c byte) bool {
	return c == '_' || isASCIILetter(c)
}

func isPlanIdentCont(c byte) bool {
	return isPlanIdentStart(c) || isASCIIDigit(c) || c == '-'
}

func isASCIIDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// validatePlanResourceAction reports an unset or unknown action. Unset is a known
// zero value and is distinct from a number outside the ParseAction enum.
func validatePlanResourceAction(r *pbc.ParsedResource, index int) error {
	if r.GetAction() == pbc.ParseAction_PARSE_ACTION_UNSPECIFIED {
		return fmt.Errorf(
			"%w: resources[%d].action is unspecified for a plan format: %w",
			ErrInvalidParseResponse, index, ErrPlanActionRequired,
		)
	}
	return validateKnownParseAction(r.GetAction(), index)
}

// validatePlanResources applies the plan action and identity rules.
// Callers run it only for a canonical plan format. Unset and unknown actions are reported
// before a missing or invalid source id.
func validatePlanResources(format string, resources []*pbc.ParsedResource) error {
	for i, r := range resources {
		if err := validatePlanResourceAction(r, i); err != nil {
			return err
		}
		if !ValidPlanSourceID(format, r.GetSourceId()) {
			return fmt.Errorf(
				"%w: resources[%d].source_id is not a canonical plan identifier: %w",
				ErrInvalidParseResponse, i, ErrInvalidPlanSourceID,
			)
		}
	}
	return nil
}
