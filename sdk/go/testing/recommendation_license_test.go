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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestValidateRecommendationLicenseUnspecifiedValidOnEveryAction(t *testing.T) {
	for value := range pbc.RecommendationActionType_name {
		action := pbc.RecommendationActionType(value)
		t.Run(action.String(), func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateRecommendationLicense(
				action, pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED))
		})
	}
}

func TestValidateRecommendationLicenseTargetOnModifyAndMigrate(t *testing.T) {
	models := []pbc.LicenseModel{
		pbc.LicenseModel_LICENSE_MODEL_INCLUDED,
		pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN,
		pbc.LicenseModel_LICENSE_MODEL_NONE,
	}
	for _, model := range models {
		for _, action := range []pbc.RecommendationActionType{
			pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
			pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MIGRATE,
		} {
			require.NoError(t, plugintesting.ValidateRecommendationLicense(action, model),
				"model %s on %s", model, action)
		}
	}
}

func TestValidateRecommendationLicenseTargetRejectedOnOtherActions(t *testing.T) {
	for value := range pbc.RecommendationActionType_name {
		action := pbc.RecommendationActionType(value)
		if action == pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY ||
			action == pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MIGRATE {
			continue
		}
		t.Run(action.String(), func(t *testing.T) {
			err := plugintesting.ValidateRecommendationLicense(
				action, pbc.LicenseModel_LICENSE_MODEL_INCLUDED)
			require.ErrorIs(t, err, plugintesting.ErrInvalidRecommendationLicense)
		})
	}
}

func TestValidateRecommendationLicenseRejectsUnknownModel(t *testing.T) {
	err := plugintesting.ValidateRecommendationLicense(
		pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY, pbc.LicenseModel(42))
	require.ErrorIs(t, err, plugintesting.ErrInvalidRecommendationLicense)
	assert.Contains(t, err.Error(), "target_license_model")
}

func TestValidateRecommendationLicenseUnspecifiedAllocationFree(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		_ = plugintesting.ValidateRecommendationLicense(
			pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
			pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED)
	})
	assert.Zero(t, allocs)
}
