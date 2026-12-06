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
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// Support lifecycle errors are shared with the conformance suite, so plugin self-validation
// and conformance report the same sentinels.
var (
	// ErrInvalidSupportLifecycle is returned when a support_lifecycle record breaks a rule.
	ErrInvalidSupportLifecycle = plugintesting.ErrInvalidSupportLifecycle
	// ErrSupportLifecycleWithDryRun is returned when support_lifecycle is set alongside dry_run_result.
	ErrSupportLifecycleWithDryRun = plugintesting.ErrSupportLifecycleWithDryRun
)

const supportPastEndWarning = "past support end: the dates imply a later phase than the plugin reports"

// unknownSupportPhaseWarner logs a window or current phase value this SDK does not define,
// once per value. The readers then treat it as UNSPECIFIED.
//
//nolint:gochecknoglobals // Process-wide dedup state for the unknown-support-phase warning.
var unknownSupportPhaseWarner = unknownValueWarner{
	field:      "support_phase",
	unknownMsg: "Unknown support phase, treating as UNSPECIFIED",
	limitMsg:   "Too many unknown support phase values, no longer logging new values",
}

// SupportTransition is the next phase window after a given time.
type SupportTransition struct {
	Phase       pbc.SupportPhase
	Start       time.Time
	MonthlyCost *float64
}

// SupportPhaseAt returns the phase of the one window whose dates contain t. It returns
// false when no window contains t, or when more than one does. It reads no clock and
// ignores CurrentPhase, which the plugin reported when it priced the response.
func SupportPhaseAt(l *pbc.SupportLifecycle, t time.Time) (pbc.SupportPhase, bool) {
	if l == nil {
		return pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, false
	}
	windows := l.GetPhases()
	found := -1
	for i := range windows {
		if !windowContains(windows, i, t) {
			continue
		}
		if found >= 0 {
			return pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, false
		}
		found = i
	}
	if found < 0 {
		return pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, false
	}
	return readSupportPhase(windows[found].GetPhase()), true
}

// NextSupportTransition returns the first window, in list order, that starts after t. It
// returns false when no such window has a start date. MonthlyCost points at the window's
// own cost in l, so reading a transition allocates nothing.
func NextSupportTransition(l *pbc.SupportLifecycle, t time.Time) (SupportTransition, bool) {
	if l == nil {
		return SupportTransition{}, false
	}
	for _, w := range l.GetPhases() {
		start := w.GetStart()
		if start == nil || !start.AsTime().After(t) {
			continue
		}
		return SupportTransition{
			Phase:       readSupportPhase(w.GetPhase()),
			Start:       start.AsTime(),
			MonthlyCost: w.MonthlyCost,
		}, true
	}
	return SupportTransition{}, false
}

// TimeToEndOfLife returns the time from t until the first END_OF_LIFE window starts. Once
// that start has passed it returns zero with true. It returns false when there is no such
// window or it has no start, so an unknown answer is never reported as zero remaining.
func TimeToEndOfLife(l *pbc.SupportLifecycle, t time.Time) (time.Duration, bool) {
	if l == nil {
		return 0, false
	}
	for _, w := range l.GetPhases() {
		if w.GetPhase() != pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE {
			continue
		}
		start := w.GetStart()
		if start == nil {
			return 0, false
		}
		if !start.AsTime().After(t) {
			return 0, true
		}
		return start.AsTime().Sub(t), true
	}
	return 0, false
}

// SupportPhaseMismatch compares the phase the plugin reported with the phase the dates imply
// at t. implied is UNSPECIFIED when the dates do not settle a phase, and mismatch is false in
// that case. An UNSPECIFIED reported phase is not a mismatch, because the host derives it.
func SupportPhaseMismatch(l *pbc.SupportLifecycle, t time.Time) (pbc.SupportPhase, pbc.SupportPhase, bool) {
	unspecified := pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED
	if l == nil {
		return unspecified, unspecified, false
	}
	reported := readSupportPhase(l.GetCurrentPhase())
	implied, ok := SupportPhaseAt(l, t)
	if !ok || implied == unspecified {
		return reported, unspecified, false
	}
	return reported, implied, reported != unspecified && reported != implied
}

// CheckSupportLifecycleConsistency returns advisory warnings for a reported phase that the
// dates at t do not match. It returns nil when they agree or the dates settle no phase. A
// later implied phase also adds the past-support-end warning. The response is never changed.
func CheckSupportLifecycleConsistency(l *pbc.SupportLifecycle, t time.Time) []string {
	reported, implied, mismatch := SupportPhaseMismatch(l, t)
	if !mismatch {
		return nil
	}
	warnings := []string{"reported support phase differs from the phase the dates imply"}
	if implied > reported {
		warnings = append(warnings, supportPastEndWarning)
	}
	return warnings
}

// WithProjectedCostSupportLifecycle returns a GetProjectedCostResponseOption that sets
// support_lifecycle to a deep copy of l. The option does not validate; call
// ValidateGetProjectedCostResponse on the result.
func WithProjectedCostSupportLifecycle(l *pbc.SupportLifecycle) GetProjectedCostResponseOption {
	return func(resp *pbc.GetProjectedCostResponse) {
		resp.SupportLifecycle = cloneSupportLifecycle(l)
	}
}

// WithEstimateSupportLifecycle returns an EstimateCostResponseOption that sets
// support_lifecycle to a deep copy of l. The option does not validate; call
// ValidateEstimateCostResponse on the result.
func WithEstimateSupportLifecycle(l *pbc.SupportLifecycle) EstimateCostResponseOption {
	return func(resp *pbc.EstimateCostResponse) {
		resp.SupportLifecycle = cloneSupportLifecycle(l)
	}
}

func cloneSupportLifecycle(l *pbc.SupportLifecycle) *pbc.SupportLifecycle {
	if l == nil {
		return nil
	}
	return proto.CloneOf(l)
}

// windowContains reports whether t falls inside window i. A window with neither date
// settles nothing. Otherwise its start, when set, must not be after t, and its effective end
// must be known and after t, or open-ended.
func windowContains(windows []*pbc.SupportPhaseWindow, i int, t time.Time) bool {
	w := windows[i]
	if w.GetStart() == nil && w.GetEnd() == nil {
		return false
	}
	if start := w.GetStart(); start != nil && t.Before(start.AsTime()) {
		return false
	}
	end, open, known := effectiveEnd(windows, i)
	if !known {
		return false
	}
	return open || t.Before(end.AsTime())
}

// effectiveEnd applies the end rule: an explicit end wins; an unset end on the last window is
// open-ended; an unset end on an earlier window runs to the next window's start when that is
// set, and is otherwise unknown.
func effectiveEnd(windows []*pbc.SupportPhaseWindow, i int) (*timestamppb.Timestamp, bool, bool) {
	if e := windows[i].GetEnd(); e != nil {
		return e, false, true
	}
	if i == len(windows)-1 {
		return nil, true, true
	}
	if next := windows[i+1].GetStart(); next != nil {
		return next, false, true
	}
	return nil, false, false
}

// readSupportPhase returns p, or UNSPECIFIED with a one-time warning when p is a value this
// SDK does not define.
func readSupportPhase(p pbc.SupportPhase) pbc.SupportPhase {
	if plugintesting.IsValidSupportPhase(p) {
		return p
	}
	unknownSupportPhaseWarner.warn(int32(p))
	return pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED
}
