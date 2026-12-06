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

// ErrInvalidRecommendationLicense reports an unknown Recommendation.target_license_model, or a
// known target on an action other than MODIFY or MIGRATE.
var ErrInvalidRecommendationLicense = errors.New("recommendation.target_license_model is invalid")

// ValidateRecommendationLicense validates the typed license target of a recommendation. UNSPECIFIED
// is valid on every action. A known target is valid only on MODIFY or MIGRATE. The valid path does
// not allocate.
func ValidateRecommendationLicense(action pbc.RecommendationActionType, model pbc.LicenseModel) error {
	if model == pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED {
		return nil
	}
	if model < pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED || model > pbc.LicenseModel_LICENSE_MODEL_NONE {
		return fmt.Errorf("%w: unknown value %d", ErrInvalidRecommendationLicense, int32(model))
	}
	if action != pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY &&
		action != pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MIGRATE {
		return fmt.Errorf("%w: %s requires action MODIFY or MIGRATE, got %s",
			ErrInvalidRecommendationLicense, model.String(), action.String())
	}
	return nil
}

// NewLicenseRecommendation returns a valid MODIFY recommendation that names a target license model.
// The savings and currency are plugin-supplied; the SDK never computes them. The saving is conditional
// on an available entitlement, which the recommendation does not carry. The resource is a
// placeholder fixture; callers set Resource to the real resource.
func NewLicenseRecommendation(
	id string, target pbc.LicenseModel, estimatedSavings float64, currency string,
) *pbc.Recommendation {
	return &pbc.Recommendation{
		Id:         id,
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
		Resource: &pbc.ResourceRecommendationInfo{
			Id:       placeholderResourceID,
			Provider: mockParseProvider,
		},
		Impact: &pbc.RecommendationImpact{
			EstimatedSavings: estimatedSavings,
			Currency:         currency,
		},
		Priority:           pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_MEDIUM,
		TargetLicenseModel: target,
	}
}
