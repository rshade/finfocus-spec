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
	"math"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// maxLicenseHintBytes caps license_publisher, license_product, and license_edition.
const maxLicenseHintBytes = 128

var (
	// ErrInvalidLicenseFields reports an unknown license model, a NaN, infinite, or negative
	// license price, or a license hint longer than 128 bytes.
	ErrInvalidLicenseFields = errors.New("license fields are invalid")
	// ErrLicenseWithDryRun reports a license field on a dry-run response.
	ErrLicenseWithDryRun = errors.New("license fields are not allowed on a dry-run response")
)

// LicenseFields holds the license fields shared by GetProjectedCostResponse and
// EstimateCostResponse. A nil price is absent; a non-nil zero price is a real price.
type LicenseFields struct {
	Model                   pbc.LicenseModel
	IncludedMonthlyCost     *float64
	BringYourOwnMonthlyCost *float64
	Publisher               string
	Product                 string
	Edition                 string
}

// ValidateLicenseFields validates the license fields of one cost response. Both prices are
// advisory, so either may be set alone and with any model. Set fields are rejected on a dry-run
// response. The valid path does not allocate.
func ValidateLicenseFields(fields LicenseFields, isDryRun bool) error {
	if isDryRun {
		if hasLicenseFields(fields) {
			return ErrLicenseWithDryRun
		}
		return nil
	}
	if isUnknownLicenseModel(fields.Model) {
		return fmt.Errorf("%w: license_model value %d is unknown", ErrInvalidLicenseFields, int32(fields.Model))
	}
	if err := validateLicensePrice("license_included_monthly_cost", fields.IncludedMonthlyCost); err != nil {
		return err
	}
	if err := validateLicensePrice("bring_your_own_monthly_cost", fields.BringYourOwnMonthlyCost); err != nil {
		return err
	}
	if err := validateLicenseHint("license_publisher", fields.Publisher); err != nil {
		return err
	}
	if err := validateLicenseHint("license_product", fields.Product); err != nil {
		return err
	}
	return validateLicenseHint("license_edition", fields.Edition)
}

// ValidateProjectedLicense validates the license fields of a GetProjectedCostResponse, rejecting
// them when the response is a dry run. A nil response has no license fields and is valid.
func ValidateProjectedLicense(resp *pbc.GetProjectedCostResponse) error {
	if resp == nil {
		return nil
	}
	return ValidateLicenseFields(LicenseFields{
		Model:                   resp.GetLicenseModel(),
		IncludedMonthlyCost:     resp.LicenseIncludedMonthlyCost,
		BringYourOwnMonthlyCost: resp.BringYourOwnMonthlyCost,
		Publisher:               resp.GetLicensePublisher(),
		Product:                 resp.GetLicenseProduct(),
		Edition:                 resp.GetLicenseEdition(),
	}, resp.GetDryRunResult() != nil)
}

// ValidateEstimateLicense validates the license fields of an EstimateCostResponse.
func ValidateEstimateLicense(resp *pbc.EstimateCostResponse) error {
	if resp == nil {
		return nil
	}
	return ValidateLicenseFields(LicenseFields{
		Model:                   resp.GetLicenseModel(),
		IncludedMonthlyCost:     resp.LicenseIncludedMonthlyCost,
		BringYourOwnMonthlyCost: resp.BringYourOwnMonthlyCost,
		Publisher:               resp.GetLicensePublisher(),
		Product:                 resp.GetLicenseProduct(),
		Edition:                 resp.GetLicenseEdition(),
	}, false)
}

// cloneLicensePrice copies a present price so a configured value and a response never share storage.
func cloneLicensePrice(price *float64) *float64 {
	if price == nil {
		return nil
	}
	value := *price
	return &value
}

func isUnknownLicenseModel(model pbc.LicenseModel) bool {
	return model < pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED || model > pbc.LicenseModel_LICENSE_MODEL_NONE
}

func hasLicenseFields(fields LicenseFields) bool {
	return fields.Model != pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED ||
		fields.IncludedMonthlyCost != nil ||
		fields.BringYourOwnMonthlyCost != nil ||
		fields.Publisher != "" ||
		fields.Product != "" ||
		fields.Edition != ""
}

func validateLicensePrice(name string, price *float64) error {
	if price == nil {
		return nil
	}
	if math.IsNaN(*price) || math.IsInf(*price, 0) || *price < 0 {
		return fmt.Errorf("%w: %s must be finite and non-negative, got %v", ErrInvalidLicenseFields, name, *price)
	}
	return nil
}

func validateLicenseHint(name, value string) error {
	if len(value) > maxLicenseHintBytes {
		return fmt.Errorf("%w: %s is %d bytes, max %d",
			ErrInvalidLicenseFields, name, len(value), maxLicenseHintBytes)
	}
	return nil
}
