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
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidSplitCharge reports a split_charge with a missing or malformed field, or a
	// share that reports no valid cost or lies outside the charge's period.
	ErrInvalidSplitCharge = errors.New("invalid split charge")

	// ErrSplitChargeMismatch reports shares of one charge that describe it differently.
	ErrSplitChargeMismatch = errors.New("shares of one charge disagree")

	// ErrSplitChargeExceeded reports shares that total more than their charge.
	ErrSplitChargeExceeded = errors.New("shares total more than the charge")

	// ErrSplitChargeIncomplete reports a complete set of shares that totals less than its
	// charge.
	ErrSplitChargeIncomplete = errors.New("shares total less than the charge")
)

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
	var ledger splitLedger
	if err := ledger.addAll(results); err != nil {
		return err
	}
	return ledger.checkNotExceeded()
}

// ValidateCompleteSplitCharges applies ValidateSplitCharges and also fails when the shares
// of a charge total less than the charge. Pass every share of each charge, joined across
// pages, windows, and resources.
func ValidateCompleteSplitCharges(results []*pbc.ActualCostResult) error {
	var ledger splitLedger
	if err := ledger.addAll(results); err != nil {
		return err
	}
	if err := ledger.checkNotExceeded(); err != nil {
		return err
	}
	return ledger.checkComplete()
}

// chargeShares is the running total of one charge's shares.
type chargeShares struct {
	charge   *pbc.SplitCharge
	currency string
	total    float64
}

// splitLedger adds up shares by charge. The zero value is ready to use and allocates
// nothing until it meets a share.
type splitLedger struct {
	byID    map[string]*chargeShares
	charges []*chargeShares
}

func (l *splitLedger) addAll(results []*pbc.ActualCostResult) error {
	for i, result := range results {
		if err := l.add(result); err != nil {
			return fmt.Errorf("results[%d].%w", i, err)
		}
	}
	return nil
}

func (l *splitLedger) add(result *pbc.ActualCostResult) error {
	charge := result.GetSplitCharge()
	if charge == nil {
		return nil
	}
	if reason := splitChargeProblem(result, charge); reason != "" {
		return fmt.Errorf("split_charge: %w %q: %s", ErrInvalidSplitCharge, charge.GetChargeId(), reason)
	}
	currency := result.GetFocusRecord().GetBillingCurrency()
	shares := l.byID[charge.GetChargeId()]
	if shares == nil {
		if l.byID == nil {
			l.byID = map[string]*chargeShares{}
		}
		shares = &chargeShares{charge: charge}
		l.byID[charge.GetChargeId()] = shares
		l.charges = append(l.charges, shares)
	}
	if field := splitChargeDifference(shares, charge, currency); field != "" {
		return fmt.Errorf("split_charge: %w: charge %q has a different %s than an earlier share",
			ErrSplitChargeMismatch, charge.GetChargeId(), field)
	}
	if shares.currency == "" {
		shares.currency = currency
	}
	shares.total += result.GetCost()
	return nil
}

func (l *splitLedger) checkNotExceeded() error {
	for _, shares := range l.charges {
		cost := shares.charge.GetChargeCost()
		// Subtract, because cost plus the tolerance can overflow and hide an infinite total.
		if shares.total-cost > allocationTolerance(cost, DefaultConservationEpsilon) {
			return fmt.Errorf("%w: charge %q is %v and its shares total %v",
				ErrSplitChargeExceeded, shares.charge.GetChargeId(), cost, shares.total)
		}
	}
	return nil
}

func (l *splitLedger) checkComplete() error {
	for _, shares := range l.charges {
		cost := shares.charge.GetChargeCost()
		if shares.total < cost-allocationTolerance(cost, DefaultConservationEpsilon) {
			return fmt.Errorf("%w: charge %q is %v and its shares total %v, %v less",
				ErrSplitChargeIncomplete, shares.charge.GetChargeId(), cost, shares.total, cost-shares.total)
		}
	}
	return nil
}

// checkSameCharges reports a charge that both ledgers hold but describe differently. The
// ledgers come from separate requests, so their totals are not added.
func (l *splitLedger) checkSameCharges(other splitLedger) error {
	for _, shares := range other.charges {
		known := l.byID[shares.charge.GetChargeId()]
		if known == nil {
			continue
		}
		if field := splitChargeDifference(known, shares.charge, shares.currency); field != "" {
			return fmt.Errorf("%w: charge %q has a different %s than in another request",
				ErrSplitChargeMismatch, shares.charge.GetChargeId(), field)
		}
	}
	return nil
}

// splitChargeProblem says what is wrong with one share, or returns "".
func splitChargeProblem(result *pbc.ActualCostResult, charge *pbc.SplitCharge) string {
	if reason := splitChargeFieldProblem(charge); reason != "" {
		return reason
	}
	focus := result.GetFocusRecord()
	start, end := charge.GetChargeStart().AsTime(), charge.GetChargeEnd().AsTime()
	switch day := utcDay(result.GetTimestamp()); {
	case result.GetCostNotReported():
		return "a share must report a cost"
	case !isFiniteNonNegative(result.GetCost()):
		return "the share's cost must be finite and not negative"
	case !result.GetTimestamp().IsValid():
		return "the share needs a valid timestamp"
	case !day.Before(end) || !day.AddDate(0, 0, 1).After(start):
		return "the share is dated on a day outside the charge's period"
	case !periodInside(focus.GetChargePeriodStart(), focus.GetChargePeriodEnd(), start, end):
		return "the share's stated charge period is not inside the charge's period"
	}
	return ""
}

func splitChargeFieldProblem(charge *pbc.SplitCharge) string {
	cost := charge.GetChargeCost()
	switch {
	case strings.TrimSpace(charge.GetChargeId()) == "":
		return "charge_id is required"
	case strings.TrimSpace(charge.GetMethod()) == "":
		return "method is required"
	case math.IsNaN(cost) || math.IsInf(cost, 0) || cost <= 0:
		return "charge_cost must be finite and greater than zero"
	case !charge.GetChargeStart().IsValid():
		return "charge_start must be a valid timestamp"
	case !charge.GetChargeEnd().IsValid():
		return "charge_end must be a valid timestamp"
	case !charge.GetChargeStart().AsTime().Before(charge.GetChargeEnd().AsTime()):
		return "charge_start must be before charge_end"
	}
	return ""
}

// splitChargeDifference names the first field in which a share describes its charge
// differently than earlier shares, or returns "". A currency that is not stated agrees with
// any other.
func splitChargeDifference(shares *chargeShares, charge *pbc.SplitCharge, currency string) string {
	first := shares.charge
	switch {
	case charge.GetChargeCost() != first.GetChargeCost():
		return "charge_cost"
	case !charge.GetChargeStart().AsTime().Equal(first.GetChargeStart().AsTime()):
		return "charge_start"
	case !charge.GetChargeEnd().AsTime().Equal(first.GetChargeEnd().AsTime()):
		return "charge_end"
	case charge.GetMethod() != first.GetMethod():
		return "method"
	case currency != "" && shares.currency != "" && currency != shares.currency:
		return "billing currency"
	}
	return ""
}

// periodInside reports whether a stated period lies from lo to hi. Either end may be
// unset: a start alone must be before hi, and an end alone must be after lo.
func periodInside(start, end *timestamppb.Timestamp, lo, hi time.Time) bool {
	if start != nil {
		if !start.IsValid() || start.AsTime().Before(lo) || !start.AsTime().Before(hi) {
			return false
		}
	}
	if end != nil {
		if !end.IsValid() || end.AsTime().After(hi) {
			return false
		}
		if start == nil {
			return end.AsTime().After(lo)
		}
		return !end.AsTime().Before(start.AsTime())
	}
	return true
}

// utcDay returns the UTC midnight that starts the day of ts.
func utcDay(ts *timestamppb.Timestamp) time.Time {
	year, month, day := ts.AsTime().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
