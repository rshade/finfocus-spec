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

package pluginsdk_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestResponseWithoutLicenseFieldsStillValidates(t *testing.T) {
	raw := &pbc.GetProjectedCostResponse{CostPerMonth: 100, Currency: "USD"}
	wire, err := proto.Marshal(raw)
	require.NoError(t, err)

	var decoded pbc.GetProjectedCostResponse
	require.NoError(t, proto.Unmarshal(wire, &decoded))
	require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(&decoded))
	assert.Nil(t, decoded.LicenseIncludedMonthlyCost)
	assert.Nil(t, decoded.BringYourOwnMonthlyCost)

	est := &pbc.EstimateCostResponse{Currency: "USD", CostMonthly: 100}
	require.NoError(t, pluginsdk.ValidateEstimateCostResponse(est))
}

func TestWithProjectedCostLicenseSetsFields(t *testing.T) {
	included := 120.0
	byol := 0.0
	resp := pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostLicense(
			pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, &included, &byol,
			"microsoft", "windows-server", "datacenter",
		),
	)

	assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, resp.GetLicenseModel())
	require.NotNil(t, resp.LicenseIncludedMonthlyCost)
	assert.InDelta(t, 120.0, resp.GetLicenseIncludedMonthlyCost(), 1e-12)
	require.NotNil(t, resp.BringYourOwnMonthlyCost, "a real zero price must stay present")
	assert.Zero(t, resp.GetBringYourOwnMonthlyCost())
	assert.Equal(t, "microsoft", resp.GetLicensePublisher())
	assert.Equal(t, "windows-server", resp.GetLicenseProduct())
	assert.Equal(t, "datacenter", resp.GetLicenseEdition())
	require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(resp))
}

func TestWithProjectedCostLicenseDeepCopiesPrices(t *testing.T) {
	included := 120.0
	resp := pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostLicense(pbc.LicenseModel_LICENSE_MODEL_INCLUDED, &included, nil, "", "", ""),
	)

	included = 999
	require.NotNil(t, resp.LicenseIncludedMonthlyCost)
	assert.InDelta(t, 120.0, resp.GetLicenseIncludedMonthlyCost(), 1e-12)
	assert.Nil(t, resp.BringYourOwnMonthlyCost)
}

func TestWithEstimateLicenseSetsFieldsAndDeepCopies(t *testing.T) {
	byol := 80.0
	resp := pluginsdk.NewEstimateCostResponse(
		pluginsdk.WithEstimateLicense(pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, nil, &byol,
			"", "sql-server", "standard"),
	)
	byol = 1

	require.NotNil(t, resp.BringYourOwnMonthlyCost)
	assert.InDelta(t, 80.0, resp.GetBringYourOwnMonthlyCost(), 1e-12)
	assert.Nil(t, resp.LicenseIncludedMonthlyCost)
	assert.Equal(t, "sql-server", resp.GetLicenseProduct())
	assert.Equal(t, "standard", resp.GetLicenseEdition())
	require.NoError(t, pluginsdk.ValidateEstimateCostResponse(resp))
}

func TestWithProjectedCostLicenseRejectedOnDryRun(t *testing.T) {
	included := 1.0
	resp := pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostLicense(pbc.LicenseModel_LICENSE_MODEL_INCLUDED, &included, nil, "", "", ""),
	)
	resp.DryRunResult = &pbc.DryRunResponse{}
	require.ErrorIs(t, pluginsdk.ValidateGetProjectedCostResponse(resp), pluginsdk.ErrLicenseWithDryRun)
}

func TestLicenseResponseRejectsNegativePriceAndNamesField(t *testing.T) {
	negative := -5.0
	resp := pluginsdk.NewEstimateCostResponse(
		pluginsdk.WithEstimateLicense(pbc.LicenseModel_LICENSE_MODEL_INCLUDED, &negative, nil, "", "", ""),
	)
	err := pluginsdk.ValidateEstimateCostResponse(resp)
	require.ErrorIs(t, err, pluginsdk.ErrInvalidLicenseFields)
	assert.Contains(t, err.Error(), "license_included_monthly_cost")

	nan := math.NaN()
	projected := pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostLicense(pbc.LicenseModel_LICENSE_MODEL_INCLUDED, nil, &nan, "", "", ""),
	)
	require.ErrorIs(t, pluginsdk.ValidateGetProjectedCostResponse(projected), pluginsdk.ErrInvalidLicenseFields)
}

func TestNewLicenseRecommendationIsValid(t *testing.T) {
	rec := pluginsdk.NewLicenseRecommendation(
		"rec-license-1", pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, 42.5, "USD",
	)

	require.NoError(t, pluginsdk.ValidateRecommendation(rec))
	assert.Equal(t, pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY, rec.GetActionType())
	assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, rec.GetTargetLicenseModel())
	require.NotNil(t, rec.GetImpact())
	assert.InDelta(t, 42.5, rec.GetImpact().GetEstimatedSavings(), 1e-12)
	assert.Equal(t, "USD", rec.GetImpact().GetCurrency())
}

func TestValidateRecommendationRejectsLicenseTargetOnInvestigate(t *testing.T) {
	rec := pluginsdk.NewLicenseRecommendation(
		"rec-license-2", pbc.LicenseModel_LICENSE_MODEL_INCLUDED, 10, "USD",
	)
	rec.ActionType = pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE
	require.ErrorIs(t, pluginsdk.ValidateRecommendation(rec), pluginsdk.ErrInvalidRecommendationLicense)
}

func TestValidateRecommendationUnsetLicenseTargetAllocationFree(t *testing.T) {
	rec := &pbc.Recommendation{
		Id:         "rec-001",
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_RIGHTSIZE,
		Resource:   &pbc.ResourceRecommendationInfo{Id: "i-12345", Provider: "aws"},
		Impact:     &pbc.RecommendationImpact{EstimatedSavings: 100.0, Currency: "USD"},
	}
	allocs := testing.AllocsPerRun(100, func() {
		_ = pluginsdk.ValidateRecommendation(rec)
	})
	assert.Zero(t, allocs)
}
