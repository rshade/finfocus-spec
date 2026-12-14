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

// durationCases maps a ContractCommitmentDurationType to whether the FOCUS 1.5
// strict path accepts it: no Quarter, and the number in the largest whole unit.
func durationCases() map[string]bool {
	return map[string]bool{
		"1 Quarter":                             false,
		"4 Quarters":                            false,
		"60 Minutes":                            false,
		"120 Minutes":                           false,
		"24 Hours":                              false,
		"48 Hours":                              false,
		"7 Days":                                false,
		"14 Days":                               false,
		"12 Months":                             false,
		"24 Months":                             false,
		"120000000000000000000000000000 Months": false,
		"90 Minutes":                            true,
		"36 Hours":                              true,
		"10 Days":                               true,
		"30 Days":                               true,
		"1 Week":                                true,
		"2 Weeks":                               true,
		"52 Weeks":                              true,
		"3 Months":                              true,
		"13 Months":                             true,
		"18 Months":                             true,
		"1 Year":                                true,
		"3 Years":                               true,
		"120000000000000000000000000001 Months": true,
	}
}

func TestValidateContractCommitmentDurationStrict(t *testing.T) {
	for value, valid := range durationCases() {
		c := commitment("cc-1", date(2025, 1, 1), date(2026, 1, 1))
		c.ContractCommitmentDurationType = value

		err := plugintesting.ValidateContractCommitment(c)
		if valid {
			require.NoError(t, err, "%q", value)
			continue
		}
		require.Error(t, err, "%q", value)
		assert.Contains(t, err.Error(), "contract_commitment_duration_type", "%q", value)
	}
}

func TestValidateContractCommitmentBaseDurationUnchanged(t *testing.T) {
	for value := range durationCases() {
		c := commitment("cc-1", date(2025, 1, 1), date(2026, 1, 1))
		c.ContractCommitmentDurationType = value
		assert.NoError(t, plugintesting.ValidateContractCommitmentBase(c), "%q", value)
	}
}
