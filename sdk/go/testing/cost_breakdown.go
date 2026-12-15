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
)

const (
	// maxCostBreakdownEntries matches the metadata entry limit.
	maxCostBreakdownEntries = 32
	// maxCostBreakdownKeyLen matches the metadata key length limit.
	maxCostBreakdownKeyLen = 64
	// costBreakdownAbsTolerance absorbs per-component rounding to cents on small totals.
	costBreakdownAbsTolerance = 0.01
	// costBreakdownRelTolerance (0.1%) absorbs float and upstream rounding on large totals.
	costBreakdownRelTolerance = 0.001
)

var (
	// ErrCostBreakdownTooManyEntries is returned when cost_breakdown exceeds 32 entries.
	ErrCostBreakdownTooManyEntries = errors.New("cost_breakdown has too many entries")
	// ErrCostBreakdownInvalidKey is returned when a component name is not 1-64 bytes
	// of lowercase snake_case ([a-z][a-z0-9_]*).
	ErrCostBreakdownInvalidKey = errors.New("cost_breakdown key is invalid")
	// ErrCostBreakdownInvalidValue is returned when a component value is NaN, infinite, or negative.
	ErrCostBreakdownInvalidValue = errors.New("cost_breakdown value is invalid")
	// ErrCostBreakdownSumMismatch is returned when the components do not sum to the
	// parent monthly total within max(0.01, 0.001 * total).
	ErrCostBreakdownSumMismatch = errors.New("cost_breakdown does not sum to cost_per_month")
	// ErrCostBreakdownWithDryRun is returned when cost_breakdown is set alongside dry_run_result.
	ErrCostBreakdownWithDryRun = errors.New("cost_breakdown must be empty for dry-run responses")
)

// ValidateCostBreakdown checks breakdown against total. totalName is the parent
// field named in a sum-mismatch detail ("cost_per_month" or "cost_monthly").
// isDryRun rejects a non-empty map, which is the projected-cost dry-run rule.
// Estimate responses pass false because they have no dry-run result.
//
// An empty map returns nil. Entries are checked before the sum, so a NaN
// component reports ErrCostBreakdownInvalidValue rather than a sum mismatch.
// A non-finite total reports ErrCostBreakdownSumMismatch. If several entries
// are invalid, Go map iteration makes the reported entry non-deterministic.
// A valid map returns nil without allocating.
func ValidateCostBreakdown(breakdown map[string]float64, total float64, totalName string, isDryRun bool) error {
	if len(breakdown) == 0 {
		return nil
	}
	if isDryRun {
		return ErrCostBreakdownWithDryRun
	}
	if len(breakdown) > maxCostBreakdownEntries {
		return fmt.Errorf("%w: got %d, max %d",
			ErrCostBreakdownTooManyEntries, len(breakdown), maxCostBreakdownEntries)
	}

	var sum float64
	for k, v := range breakdown {
		if err := validateCostBreakdownEntry(k, v); err != nil {
			return err
		}
		sum += v
	}

	if math.IsNaN(total) || math.IsInf(total, 0) {
		return fmt.Errorf("%w: sum %g, %s %g, tolerance %g",
			ErrCostBreakdownSumMismatch, sum, totalName, total, costBreakdownAbsTolerance)
	}
	tol := max(costBreakdownAbsTolerance, costBreakdownRelTolerance*total)
	if math.Abs(sum-total) > tol {
		return fmt.Errorf("%w: sum %g, %s %g, tolerance %g",
			ErrCostBreakdownSumMismatch, sum, totalName, total, tol)
	}
	return nil
}

// validateCostBreakdownEntry validates one component name and its monthly cost.
func validateCostBreakdownEntry(k string, v float64) error {
	if err := validateCostBreakdownKey(k); err != nil {
		return err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return fmt.Errorf("%w: key %q value %v must be finite and non-negative",
			ErrCostBreakdownInvalidValue, k, v)
	}
	return nil
}

// validateCostBreakdownKey checks that k is 1-64 bytes of lowercase snake_case:
// a first byte in a-z, then bytes in a-z, 0-9, or '_'.
func validateCostBreakdownKey(k string) error {
	if len(k) == 0 || len(k) > maxCostBreakdownKeyLen {
		return fmt.Errorf("%w: key %q is %d bytes, want 1-%d",
			ErrCostBreakdownInvalidKey, k, len(k), maxCostBreakdownKeyLen)
	}
	if k[0] < 'a' || k[0] > 'z' {
		return fmt.Errorf("%w: key %q byte 0 must be a-z", ErrCostBreakdownInvalidKey, k)
	}
	for i := 1; i < len(k); i++ {
		c := k[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return fmt.Errorf("%w: key %q byte %d (0x%02X) must be a-z, 0-9, or _",
				ErrCostBreakdownInvalidKey, k, i, c)
		}
	}
	return nil
}
