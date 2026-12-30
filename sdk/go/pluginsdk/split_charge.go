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
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// Errors from the SplitCharge rules and the daily rule of KeepableBilledDays. Each is the
// same value as the plugintesting error of that name.
var (
	// ErrInvalidSplitCharge reports a split_charge with a missing or malformed field, or a
	// share that reports no valid cost or lies outside the charge's period.
	ErrInvalidSplitCharge = plugintesting.ErrInvalidSplitCharge

	// ErrSplitChargeMismatch reports shares of one charge that describe it differently.
	ErrSplitChargeMismatch = plugintesting.ErrSplitChargeMismatch

	// ErrSplitChargeExceeded reports shares that total more than their charge.
	ErrSplitChargeExceeded = plugintesting.ErrSplitChargeExceeded

	// ErrSplitChargeIncomplete reports a complete set of shares that totals less than its
	// charge.
	ErrSplitChargeIncomplete = plugintesting.ErrSplitChargeIncomplete

	// ErrBilledResultNotDaily reports a BILLED result whose stated charge period is not
	// inside the UTC day it is dated.
	ErrBilledResultNotDaily = plugintesting.ErrBilledResultNotDaily
)

// WithActualCostResultSplitCharge returns an ActualCostResultOption that marks a result as
// one share of a larger charge, such as one day of a monthly support fee. The result's own
// cost is the share. The plugin decides how to divide the charge. It does not validate;
// ValidateSplitCharges does.
//
// Usage:
//
//	pluginsdk.ApplyActualCostResultOptions(result,
//	    pluginsdk.WithActualCostResultSplitCharge(&pbc.SplitCharge{
//	        ChargeId:    "support-2026-12",
//	        ChargeCost:  100,
//	        ChargeStart: timestamppb.New(feeStart),
//	        ChargeEnd:   timestamppb.New(feeEnd),
//	        Method:      "even-by-day",
//	    }),
//	)
func WithActualCostResultSplitCharge(charge *pbc.SplitCharge) ActualCostResultOption {
	return func(result *pbc.ActualCostResult) {
		result.SplitCharge = charge
	}
}

// ValidateSplitCharges checks the results that carry a split_charge against the plugin
// rules on SplitCharge: each share is well formed, the shares of one charge describe it
// the same way, and they total no more than the charge. Other results are ignored. Pass the
// results of one answer, or of all its pages together.
//
// Shares that total less than the charge pass, because a request may cover only some of
// its days or resources. When you hold every share, use ValidateCompleteSplitCharges.
//
// Use it in tests. Don't discard an answer that fails: its costs still count.
func ValidateSplitCharges(results []*pbc.ActualCostResult) error {
	return plugintesting.ValidateSplitCharges(results)
}

// ValidateCompleteSplitCharges applies ValidateSplitCharges and also fails when the shares
// of a charge total less than the charge. Pass every share of each charge, joined across
// pages, windows, and resources.
func ValidateCompleteSplitCharges(results []*pbc.ActualCostResult) error {
	return plugintesting.ValidateCompleteSplitCharges(results)
}
