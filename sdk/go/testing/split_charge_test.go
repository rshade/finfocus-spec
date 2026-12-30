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
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type splitChargeCase struct {
	Name      string            `json:"name"`
	Check     string            `json:"check"`
	WantError string            `json:"wantError"`
	Results   []json.RawMessage `json:"results"`
}

func splitChargeCases(t *testing.T) []splitChargeCase {
	t.Helper()
	data, err := os.ReadFile("testdata/split_charge_cases.json")
	require.NoError(t, err)
	var file struct {
		Cases []splitChargeCase `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(data, &file))
	require.NotEmpty(t, file.Cases)
	return file.Cases
}

// TestSplitChargeSharedCases runs the cases that the TypeScript and Python SDKs also run.
func TestSplitChargeSharedCases(t *testing.T) {
	checks := map[string]func([]*pbc.ActualCostResult) error{
		"split":    plugintesting.ValidateSplitCharges,
		"complete": plugintesting.ValidateCompleteSplitCharges,
	}
	kinds := map[string]error{
		"invalid":    plugintesting.ErrInvalidSplitCharge,
		"mismatch":   plugintesting.ErrSplitChargeMismatch,
		"exceeded":   plugintesting.ErrSplitChargeExceeded,
		"incomplete": plugintesting.ErrSplitChargeIncomplete,
	}
	for _, tc := range splitChargeCases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			results := make([]*pbc.ActualCostResult, len(tc.Results))
			for i, raw := range tc.Results {
				results[i] = &pbc.ActualCostResult{}
				require.NoError(t, protojson.Unmarshal(raw, results[i]))
			}
			require.Contains(t, checks, tc.Check)
			err := checks[tc.Check](results)
			if tc.WantError == "" {
				require.NoError(t, err)
				return
			}
			require.Contains(t, kinds, tc.WantError)
			for kind, sentinel := range kinds {
				assert.Equal(t, kind == tc.WantError, errors.Is(err, sentinel), "%s: %v", kind, err)
			}
		})
	}
}

// shareRow is a share dated the given day of March of a $100 fee for March 1 to 10.
func shareRow(day int, cost float64) *pbc.ActualCostResult {
	row := costRow(day, billedCost)
	row.Cost = cost
	row.SplitCharge = &pbc.SplitCharge{
		ChargeId: "support-1", ChargeCost: 100, Method: "even-by-day",
		ChargeStart: coverageDay(1), ChargeEnd: coverageDay(11),
	}
	return row
}

func TestSplitChargeErrorsNameTheCharge(t *testing.T) {
	over := plugintesting.ValidateSplitCharges([]*pbc.ActualCostResult{shareRow(1, 60), shareRow(2, 50)})
	require.ErrorContains(t, over, `"support-1"`)
	require.ErrorContains(t, over, "110")
	require.ErrorContains(t, over, "100")

	under := plugintesting.ValidateCompleteSplitCharges([]*pbc.ActualCostResult{shareRow(1, 60), shareRow(2, 30)})
	require.ErrorContains(t, under, `"support-1"`)
	require.ErrorContains(t, under, "10 less")

	differs := shareRow(2, 10)
	differs.SplitCharge.Method = "by-usage"
	mismatch := plugintesting.ValidateSplitCharges([]*pbc.ActualCostResult{shareRow(1, 10), differs})
	require.ErrorContains(t, mismatch, `"support-1"`)
	require.ErrorContains(t, mismatch, "results[1]")
	require.ErrorContains(t, mismatch, "method")

	blank := shareRow(1, 10)
	blank.SplitCharge.ChargeId = " "
	require.ErrorContains(t, plugintesting.ValidateSplitCharges([]*pbc.ActualCostResult{costRow(1, billedCost), blank}),
		"results[1]", "a blank id cannot name the charge")
}

func TestValidateSplitChargesAllocatesNothingWithoutShares(t *testing.T) {
	results := []*pbc.ActualCostResult{costRow(1, billedCost), costRow(2, billedCost)}
	require.Zero(t, testing.AllocsPerRun(100, func() {
		if err := plugintesting.ValidateSplitCharges(results); err != nil {
			t.Fatal(err)
		}
	}))
}

func TestValidateSplitChargesRejectsInvalidTimestamps(t *testing.T) {
	badNanos := func(day int) *timestamppb.Timestamp {
		return &timestamppb.Timestamp{Seconds: coverageDay(day).GetSeconds(), Nanos: -1}
	}
	for name, change := range map[string]func(*pbc.ActualCostResult){
		"timestamp":    func(r *pbc.ActualCostResult) { r.Timestamp = badNanos(2) },
		"charge_start": func(r *pbc.ActualCostResult) { r.SplitCharge.ChargeStart = badNanos(1) },
		"charge_end":   func(r *pbc.ActualCostResult) { r.SplitCharge.ChargeEnd = badNanos(11) },
	} {
		t.Run(name, func(t *testing.T) {
			share := shareRow(2, 10)
			change(share)
			err := plugintesting.ValidateSplitCharges([]*pbc.ActualCostResult{share})
			require.ErrorIs(t, err, plugintesting.ErrInvalidSplitCharge)
			assert.Contains(t, err.Error(), name)
		})
	}
}
