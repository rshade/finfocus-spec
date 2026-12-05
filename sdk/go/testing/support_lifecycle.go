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

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	maxSupportLifecycleWindows   = 16
	maxSupportLifecycleTextBytes = 128
)

var (
	// ErrInvalidSupportLifecycle is wrapped by every ValidateSupportLifecycle failure.
	ErrInvalidSupportLifecycle = errors.New("invalid support lifecycle")
	// ErrSupportLifecycleWithDryRun is returned when support_lifecycle is set alongside dry_run_result.
	ErrSupportLifecycleWithDryRun = errors.New("support_lifecycle must be empty for dry-run responses")
)

// IsValidSupportPhase reports whether p is a phase this SDK defines, including UNSPECIFIED.
func IsValidSupportPhase(p pbc.SupportPhase) bool {
	switch p {
	case pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED,
		pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
		pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
		pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE:
		return true
	default:
		return false
	}
}

// ValidateSupportLifecycle validates a SupportLifecycle record on a cost response or a
// source answer. A record needs a product, a current phase, or at least one window.
// Each window needs a known phase other than UNSPECIFIED, a finite non-negative
// monthly cost when set, and dates that agree with the list order. Errors wrap
// ErrInvalidSupportLifecycle and name the field, for example
// support_lifecycle.phases[1].end. The rule reads no clock, and a valid record does
// not allocate.
func ValidateSupportLifecycle(l *pbc.SupportLifecycle) error {
	if l == nil {
		return newInvalidArgument(ErrInvalidSupportLifecycle, "support_lifecycle is nil")
	}
	if err := validateSupportLifecycleText(l); err != nil {
		return err
	}
	if !IsValidSupportPhase(l.GetCurrentPhase()) {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.current_phase %d is not a known phase", int32(l.GetCurrentPhase()))
	}
	if asOf := l.GetAsOf(); asOf != nil {
		if err := asOf.CheckValid(); err != nil {
			return newInvalidArgument(
				ErrInvalidSupportLifecycle,
				"support_lifecycle.as_of is not a valid timestamp: %v",
				err,
			)
		}
	}
	if l.GetProduct() == "" && l.GetCurrentPhase() == pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED &&
		len(l.GetPhases()) == 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle needs a product, a current phase, or a window")
	}
	return validateSupportWindows(l.GetPhases())
}

// validateSupportLifecycleText checks the product slug and the version length.
func validateSupportLifecycleText(l *pbc.SupportLifecycle) error {
	if err := productHintProblem("support_lifecycle", l.GetProduct(), l.GetVersion()); err != nil {
		return newInvalidArgument(ErrInvalidSupportLifecycle, "%v", err)
	}
	return nil
}

// productHintProblem checks a product slug and a version string, each at most
// maxSupportLifecycleTextBytes long. prefix names the field path in the error. It
// returns nil on the valid path and allocates nothing there.
func productHintProblem(prefix, product, version string) error {
	switch {
	case len(product) > maxSupportLifecycleTextBytes:
		return fmt.Errorf("%s.product is %d bytes, max %d", prefix, len(product), maxSupportLifecycleTextBytes)
	case product != "" && !isSupportProductSlug(product):
		return fmt.Errorf("%s.product must use only a-z, 0-9, '.', '_', and '-'", prefix)
	case len(version) > maxSupportLifecycleTextBytes:
		return fmt.Errorf("%s.version is %d bytes, max %d", prefix, len(version), maxSupportLifecycleTextBytes)
	}
	return nil
}

func isSupportProductSlug(s string) bool {
	for i := range len(s) {
		c := s[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isDigit && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// validateSupportWindows checks each window in list order against the windows before it.
func validateSupportWindows(windows []*pbc.SupportPhaseWindow) error {
	if len(windows) > maxSupportLifecycleWindows {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases has %d windows, max %d", len(windows), maxSupportLifecycleWindows)
	}
	var order supportWindowOrder
	for i, w := range windows {
		if err := validateSupportWindowFields(i, w); err != nil {
			return err
		}
		if err := order.check(i, w.GetStart(), w.GetEnd()); err != nil {
			return err
		}
	}
	return nil
}

// supportWindowOrder holds the latest start and end seen so far, so a date that moves
// backwards is reported against the window it contradicts.
type supportWindowOrder struct {
	maxStart, maxEnd       *timestamppb.Timestamp
	maxStartIdx, maxEndIdx int
}

func (o *supportWindowOrder) check(i int, start, end *timestamppb.Timestamp) error {
	if err := o.checkAgainstEarlier(i, start, end); err != nil {
		return err
	}
	if start != nil && (o.maxStart == nil || compareTimestamps(start, o.maxStart) > 0) {
		o.maxStart, o.maxStartIdx = start, i
	}
	if end != nil && (o.maxEnd == nil || compareTimestamps(end, o.maxEnd) > 0) {
		o.maxEnd, o.maxEndIdx = end, i
	}
	return nil
}

func (o *supportWindowOrder) checkAgainstEarlier(i int, start, end *timestamppb.Timestamp) error {
	if start != nil && o.maxEnd != nil && compareTimestamps(start, o.maxEnd) < 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].end must not be after support_lifecycle.phases[%d].start",
			o.maxEndIdx, i)
	}
	if start != nil && o.maxStart != nil && compareTimestamps(start, o.maxStart) <= 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].start is not after support_lifecycle.phases[%d].start", i, o.maxStartIdx)
	}
	if end != nil && o.maxStart != nil && compareTimestamps(end, o.maxStart) <= 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].end is not after support_lifecycle.phases[%d].start", i, o.maxStartIdx)
	}
	if end != nil && o.maxEnd != nil && compareTimestamps(end, o.maxEnd) <= 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].end is not after support_lifecycle.phases[%d].end", i, o.maxEndIdx)
	}
	if start != nil && end != nil && compareTimestamps(end, start) <= 0 {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].end must be after start", i)
	}
	return nil
}

func validateSupportWindowFields(i int, w *pbc.SupportPhaseWindow) error {
	if w == nil {
		return newInvalidArgument(ErrInvalidSupportLifecycle, "support_lifecycle.phases[%d] is nil", i)
	}
	if w.GetPhase() == pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED || !IsValidSupportPhase(w.GetPhase()) {
		return newInvalidArgument(ErrInvalidSupportLifecycle,
			"support_lifecycle.phases[%d].phase must be a known phase other than UNSPECIFIED, got %d",
			i, int32(w.GetPhase()))
	}
	if w.MonthlyCost != nil {
		if v := w.GetMonthlyCost(); !isFinite(v) || v < 0 {
			return newInvalidArgument(ErrInvalidSupportLifecycle,
				"support_lifecycle.phases[%d].monthly_cost must be finite and non-negative, got %v", i, v)
		}
	}
	if start := w.GetStart(); start != nil {
		if err := start.CheckValid(); err != nil {
			return newInvalidArgument(ErrInvalidSupportLifecycle,
				"support_lifecycle.phases[%d].start is not a valid timestamp: %v", i, err)
		}
	}
	if end := w.GetEnd(); end != nil {
		if err := end.CheckValid(); err != nil {
			return newInvalidArgument(ErrInvalidSupportLifecycle,
				"support_lifecycle.phases[%d].end is not a valid timestamp: %v", i, err)
		}
	}
	return nil
}

// ValidateSupportLifecycleForResponse validates the support_lifecycle of a cost response.
// A dry-run response must carry none, so a dry-run record fails with
// ErrSupportLifecycleWithDryRun. An absent record is valid.
func ValidateSupportLifecycleForResponse(l *pbc.SupportLifecycle, isDryRun bool) error {
	if l == nil {
		return nil
	}
	if isDryRun {
		return ErrSupportLifecycleWithDryRun
	}
	return ValidateSupportLifecycle(l)
}

// compareTimestamps orders two set timestamps by seconds, then nanos, without
// converting to time.Time.
func compareTimestamps(a, b *timestamppb.Timestamp) int {
	switch {
	case a.GetSeconds() < b.GetSeconds():
		return -1
	case a.GetSeconds() > b.GetSeconds():
		return 1
	case a.GetNanos() < b.GetNanos():
		return -1
	case a.GetNanos() > b.GetNanos():
		return 1
	default:
		return 0
	}
}

// cloneSupportLifecycle deep-copies l so a mock's configuration and earlier responses
// cannot change each other. It returns nil for a nil input.
func cloneSupportLifecycle(l *pbc.SupportLifecycle) *pbc.SupportLifecycle {
	if l == nil {
		return nil
	}
	return proto.CloneOf(l)
}
