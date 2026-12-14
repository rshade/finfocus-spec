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

	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestIsValidPricingCurrency(t *testing.T) {
	for code, want := range map[string]bool{
		"USD":            true,
		"EUR":            true,
		"Credits":        true,
		"ZZZ":            true,
		"Platform Units": true,
		"usd":            false,
		"Usd":            false,
		"uSD":            false,
		"eur":            false,
		"":               false,
	} {
		assert.Equal(t, want, plugintesting.IsValidPricingCurrency(code), "%q", code)
	}
}

func TestIsValidPricingCurrencyAllocationFree(t *testing.T) {
	for _, code := range []string{"USD", "Credits", "usd"} {
		allocs := testing.AllocsPerRun(100, func() { plugintesting.IsValidPricingCurrency(code) })
		assert.Zero(t, allocs, "%q", code)
	}
}

func TestValidateContractCommitmentPricingCurrency(t *testing.T) {
	for code, wantErr := range map[string]bool{"Credits": false, "EUR": false, "usd": true} {
		c := commitment("cc-1", date(2025, 1, 1), date(2026, 1, 1))
		cost := 1000.0
		c.PricingCurrency = code
		c.PricingCurrencyContractCommitmentCost = &cost

		err := plugintesting.ValidateContractCommitment(c)
		if !wantErr {
			require.NoError(t, err, "%q", code)
			continue
		}
		require.Error(t, err, "%q", code)
		assert.Contains(t, err.Error(), "pricing_currency must be an ISO 4217 code or a consumption currency")
	}
}
