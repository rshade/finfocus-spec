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
	"context"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func licensePrice(v float64) *float64 {
	return &v
}

func TestValidateLicenseFields(t *testing.T) {
	maxHint := strings.Repeat("a", 128)
	overHint := strings.Repeat("a", 129)

	tests := []struct {
		name    string
		fields  plugintesting.LicenseFields
		wantErr error
	}{
		{name: "all unset", fields: plugintesting.LicenseFields{}},
		{
			name: "included price with included model",
			fields: plugintesting.LicenseFields{
				Model: pbc.LicenseModel_LICENSE_MODEL_INCLUDED, IncludedMonthlyCost: licensePrice(120),
			},
		},
		{
			name: "byol price alone with included model",
			fields: plugintesting.LicenseFields{
				Model: pbc.LicenseModel_LICENSE_MODEL_INCLUDED, BringYourOwnMonthlyCost: licensePrice(80),
			},
		},
		{
			name: "both prices with bring your own model",
			fields: plugintesting.LicenseFields{
				Model:                   pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN,
				IncludedMonthlyCost:     licensePrice(120),
				BringYourOwnMonthlyCost: licensePrice(80),
			},
		},
		{
			name: "prices with none model are allowed",
			fields: plugintesting.LicenseFields{
				Model:                   pbc.LicenseModel_LICENSE_MODEL_NONE,
				IncludedMonthlyCost:     licensePrice(120),
				BringYourOwnMonthlyCost: licensePrice(80),
			},
		},
		{
			name:   "real zero price is valid",
			fields: plugintesting.LicenseFields{IncludedMonthlyCost: licensePrice(0)},
		},
		{
			name: "hints at the 128 byte limit are valid",
			fields: plugintesting.LicenseFields{
				Publisher: maxHint, Product: maxHint, Edition: maxHint,
			},
		},
		{
			name:    "unknown model value",
			fields:  plugintesting.LicenseFields{Model: pbc.LicenseModel(99)},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "negative model value",
			fields:  plugintesting.LicenseFields{Model: pbc.LicenseModel(-1)},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "NaN included price",
			fields:  plugintesting.LicenseFields{IncludedMonthlyCost: licensePrice(math.NaN())},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "positive infinity byol price",
			fields:  plugintesting.LicenseFields{BringYourOwnMonthlyCost: licensePrice(math.Inf(1))},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "negative infinity included price",
			fields:  plugintesting.LicenseFields{IncludedMonthlyCost: licensePrice(math.Inf(-1))},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "negative included price",
			fields:  plugintesting.LicenseFields{IncludedMonthlyCost: licensePrice(-0.01)},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "negative byol price",
			fields:  plugintesting.LicenseFields{BringYourOwnMonthlyCost: licensePrice(-1)},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "publisher over 128 bytes",
			fields:  plugintesting.LicenseFields{Publisher: overHint},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "product over 128 bytes",
			fields:  plugintesting.LicenseFields{Product: overHint},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
		{
			name:    "edition over 128 bytes",
			fields:  plugintesting.LicenseFields{Edition: overHint},
			wantErr: plugintesting.ErrInvalidLicenseFields,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateLicenseFields(tt.fields, false)
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestValidateLicenseFieldsNamesTheField(t *testing.T) {
	err := plugintesting.ValidateLicenseFields(
		plugintesting.LicenseFields{BringYourOwnMonthlyCost: licensePrice(-1)}, false)
	require.ErrorIs(t, err, plugintesting.ErrInvalidLicenseFields)
	assert.Contains(t, err.Error(), "bring_your_own_monthly_cost")
}

func TestValidateLicenseFieldsRejectsAnyFieldOnDryRun(t *testing.T) {
	tests := []struct {
		name   string
		fields plugintesting.LicenseFields
	}{
		{name: "model", fields: plugintesting.LicenseFields{Model: pbc.LicenseModel_LICENSE_MODEL_INCLUDED}},
		{name: "included price", fields: plugintesting.LicenseFields{IncludedMonthlyCost: licensePrice(0)}},
		{name: "byol price", fields: plugintesting.LicenseFields{BringYourOwnMonthlyCost: licensePrice(0)}},
		{name: "publisher", fields: plugintesting.LicenseFields{Publisher: "microsoft"}},
		{name: "product", fields: plugintesting.LicenseFields{Product: "windows-server"}},
		{name: "edition", fields: plugintesting.LicenseFields{Edition: "datacenter"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t,
				plugintesting.ValidateLicenseFields(tt.fields, true), plugintesting.ErrLicenseWithDryRun)
		})
	}
}

func TestValidateLicenseFieldsDryRunWithoutFieldsIsValid(t *testing.T) {
	require.NoError(t, plugintesting.ValidateLicenseFields(plugintesting.LicenseFields{}, true))
}

func TestValidateLicenseFieldsValidPathAllocationFree(t *testing.T) {
	fields := plugintesting.LicenseFields{
		Model:                   pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN,
		IncludedMonthlyCost:     licensePrice(120),
		BringYourOwnMonthlyCost: licensePrice(80),
		Publisher:               "microsoft",
		Product:                 "windows-server",
		Edition:                 "datacenter",
	}
	allocs := testing.AllocsPerRun(100, func() {
		_ = plugintesting.ValidateLicenseFields(fields, false)
	})
	assert.Zero(t, allocs)
}

func TestLicenseFieldsOnProjectedResponseOverHarness(t *testing.T) {
	resp := &pbc.GetProjectedCostResponse{
		CostPerMonth:               100,
		Currency:                   "USD",
		LicenseModel:               pbc.LicenseModel_LICENSE_MODEL_INCLUDED,
		LicenseIncludedMonthlyCost: licensePrice(0),
	}
	require.NoError(t, plugintesting.ValidateProjectedCostResponse(resp))

	resp.DryRunResult = &pbc.DryRunResponse{}
	require.ErrorIs(t, plugintesting.ValidateProjectedCostResponse(resp), plugintesting.ErrLicenseWithDryRun)
}

func TestMockPluginLicenseFieldsOnCostResponses(t *testing.T) {
	included := 1200.0
	byol := 350.0
	mock := plugintesting.NewMockPlugin()
	mock.LicenseModel = pbc.LicenseModel_LICENSE_MODEL_INCLUDED
	mock.LicenseIncludedMonthlyCost = &included
	mock.BringYourOwnMonthlyCost = &byol
	mock.LicensePublisher = "microsoft"
	mock.LicenseProduct = "sql-server"
	mock.LicenseEdition = "standard"

	req := &pbc.GetProjectedCostRequest{Resource: &pbc.ResourceDescriptor{
		Provider: "aws", ResourceType: "aws:rds/instance:Instance", Sku: "db.m5.xlarge", Region: "us-east-1",
	}}
	projected, err := mock.GetProjectedCost(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_INCLUDED, projected.GetLicenseModel())
	require.NotNil(t, projected.LicenseIncludedMonthlyCost)
	require.NotNil(t, projected.BringYourOwnMonthlyCost)
	assert.Equal(t, "sql-server", projected.GetLicenseProduct())
	require.NoError(t, plugintesting.ValidateProjectedCostResponse(projected))

	included = 1
	assert.InDelta(t, 1200.0, projected.GetLicenseIncludedMonthlyCost(), 1e-12,
		"configured prices are copied, not shared")

	estimate, err := mock.EstimateCost(context.Background(), &pbc.EstimateCostRequest{
		ResourceType: "aws:rds/instance:Instance",
	})
	require.NoError(t, err)
	assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_INCLUDED, estimate.GetLicenseModel())
	assert.Equal(t, "standard", estimate.GetLicenseEdition())
	require.NoError(t, plugintesting.ValidateEstimateCostResponse(estimate))
}

func TestMockPluginLicenseFieldsAbsentOnDryRun(t *testing.T) {
	included := 1200.0
	mock := plugintesting.NewMockPlugin()
	mock.LicenseModel = pbc.LicenseModel_LICENSE_MODEL_INCLUDED
	mock.LicenseIncludedMonthlyCost = &included

	resp, err := mock.GetProjectedCost(context.Background(), &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{Provider: "aws", ResourceType: "aws:rds/instance:Instance"},
		DryRun:   true,
	})
	require.NoError(t, err)
	assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED, resp.GetLicenseModel())
	assert.Nil(t, resp.LicenseIncludedMonthlyCost)
	require.NoError(t, plugintesting.ValidateProjectedLicense(resp))
}

func TestValidateLicenseNilResponseIsValid(t *testing.T) {
	require.NoError(t, plugintesting.ValidateProjectedLicense(nil))
	require.NoError(t, plugintesting.ValidateEstimateLicense(nil))
}
