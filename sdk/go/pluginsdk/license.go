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
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidLicenseFields reports an invalid license model, price, or hint on a cost response.
	ErrInvalidLicenseFields = plugintesting.ErrInvalidLicenseFields
	// ErrLicenseWithDryRun reports a license field on a dry-run projected cost response.
	ErrLicenseWithDryRun = plugintesting.ErrLicenseWithDryRun
	// ErrInvalidRecommendationLicense reports an invalid Recommendation.target_license_model.
	ErrInvalidRecommendationLicense = plugintesting.ErrInvalidRecommendationLicense
)

// WithProjectedCostLicense sets the license model, the license-included and bring-your-own prices,
// and the publisher, product, and edition hints on a GetProjectedCostResponse. A nil price is
// absent; a non-nil zero price is a real price. Prices are copied, so later changes to the caller's
// values do not reach the response.
func WithProjectedCostLicense(
	model pbc.LicenseModel, included, byol *float64, publisher, product, edition string,
) GetProjectedCostResponseOption {
	return func(resp *pbc.GetProjectedCostResponse) {
		resp.LicenseModel = model
		resp.LicenseIncludedMonthlyCost = copyLicensePrice(included)
		resp.BringYourOwnMonthlyCost = copyLicensePrice(byol)
		resp.LicensePublisher = publisher
		resp.LicenseProduct = product
		resp.LicenseEdition = edition
	}
}

// WithEstimateLicense sets the license fields on an EstimateCostResponse, with the same rules as
// WithProjectedCostLicense.
func WithEstimateLicense(
	model pbc.LicenseModel, included, byol *float64, publisher, product, edition string,
) EstimateCostResponseOption {
	return func(resp *pbc.EstimateCostResponse) {
		resp.LicenseModel = model
		resp.LicenseIncludedMonthlyCost = copyLicensePrice(included)
		resp.BringYourOwnMonthlyCost = copyLicensePrice(byol)
		resp.LicensePublisher = publisher
		resp.LicenseProduct = product
		resp.LicenseEdition = edition
	}
}

// NewLicenseRecommendation builds a valid MODIFY recommendation that names target as the license
// model. The savings and currency come from the plugin; the SDK does not compute them. The
// resource is a placeholder fixture (id "resource-1"), as in plugintesting.NewSpotRecommendation:
// set rec.Resource to the resource the recommendation concerns before returning it.
func NewLicenseRecommendation(
	id string, target pbc.LicenseModel, estimatedSavings float64, currency string,
) *pbc.Recommendation {
	return plugintesting.NewLicenseRecommendation(id, target, estimatedSavings, currency)
}

func copyLicensePrice(price *float64) *float64 {
	if price == nil {
		return nil
	}
	value := *price
	return &value
}
