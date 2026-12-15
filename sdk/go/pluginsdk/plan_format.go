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
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	// PlanFormatTerraformPlan is the canonical format name for Terraform plan JSON.
	PlanFormatTerraformPlan = pt.PlanFormatTerraformPlan
	// PlanFormatOpenTofuPlan is the canonical format name for an OpenTofu plan JSON document.
	PlanFormatOpenTofuPlan = pt.PlanFormatOpenTofuPlan
	// PlanFormatCloudFormationChangeSet is the canonical format name for a CloudFormation change set.
	PlanFormatCloudFormationChangeSet = pt.PlanFormatCloudFormationChangeSet
	// MaxPlanAddressBytes is the longest accepted Terraform or OpenTofu managed-resource address.
	MaxPlanAddressBytes = pt.MaxPlanAddressBytes
	// MaxCloudFormationLogicalIDBytes is the longest accepted CloudFormation logical id.
	MaxCloudFormationLogicalIDBytes = pt.MaxCloudFormationLogicalIDBytes
)

var (
	// ErrInvalidPlanFormat reports a format name that is not a canonical plan format.
	ErrInvalidPlanFormat = pt.ErrInvalidPlanFormat
	// ErrUnmappedPlanAction reports change tokens that have no ParseAction.
	ErrUnmappedPlanAction = pt.ErrUnmappedPlanAction
	// ErrInvalidPlanSourceID reports a source id outside the format's identity grammar.
	ErrInvalidPlanSourceID = pt.ErrInvalidPlanSourceID
	// ErrPlanActionRequired reports a plan resource whose action was left unset.
	ErrPlanActionRequired = pt.ErrPlanActionRequired
)

// IsCanonicalPlanFormat reports whether format is one of the three plan format names.
func IsCanonicalPlanFormat(format string) bool {
	return pt.IsCanonicalPlanFormat(format)
}

// SourceFormatForPlan reports the resource-type vocabulary for a canonical plan format.
func SourceFormatForPlan(format string) (pbc.SourceFormat, bool) {
	return pt.SourceFormatForPlan(format)
}

// MapTerraformPlanActions classifies Terraform or OpenTofu plan change tokens.
func MapTerraformPlanActions(actions []string) (pbc.ParseAction, error) {
	return pt.MapTerraformPlanActions(actions)
}

// MapCloudFormationChange classifies a CloudFormation change-set action and replacement word.
func MapCloudFormationChange(action, replacement string) (pbc.ParseAction, error) {
	return pt.MapCloudFormationChange(action, replacement)
}

// MapPlanChange classifies tokens for a canonical plan format.
func MapPlanChange(format string, tokens []string) (pbc.ParseAction, error) {
	return pt.MapPlanChange(format, tokens)
}

// ValidPlanSourceID reports whether sourceID is the canonical identity for format.
func ValidPlanSourceID(format, sourceID string) bool {
	return pt.ValidPlanSourceID(format, sourceID)
}
