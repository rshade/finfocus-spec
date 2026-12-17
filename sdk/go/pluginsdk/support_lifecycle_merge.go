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
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// MergeSupportLifecycle is the merge rule of spec FR-016.
// It matches windows by phase and occurrence, lets the plugin's phase and cost
// win, and fills only the dates the plugin lacks. A source window with no plugin
// match is appended with its cost unset. A phase with windows on both sides in
// different numbers is ambiguous: no dates merge and the merge warns. A merge that
// breaks the ordering rule is dropped. It reports whether anything was skipped.
func MergeSupportLifecycle(plugin, source *pbc.SupportLifecycle) (*pbc.SupportLifecycle, bool) {
	if plugin == nil {
		plugin = &pbc.SupportLifecycle{}
	}
	if len(plugin.GetPhases()) == 0 {
		merged := proto.CloneOf(plugin)
		merged.Phases = costlessWindows(source.GetPhases())
		if err := plugintesting.ValidateSupportLifecycle(merged); err != nil {
			return proto.CloneOf(plugin), true
		}
		return merged, false
	}

	merged := proto.CloneOf(plugin)
	warns := false
	var appended []*pbc.SupportPhaseWindow
	phases := []pbc.SupportPhase{
		pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
		pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
		pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE,
	}
	for _, phase := range phases {
		mine := windowIndexes(merged.GetPhases(), phase)
		theirs := windowIndexes(source.GetPhases(), phase)
		switch {
		case len(mine) == 0:
			for _, i := range theirs {
				appended = append(appended, costlessWindow(source.GetPhases()[i]))
			}
		case len(theirs) == 0:
		case len(mine) != len(theirs):
			warns = true
		default:
			for k := range mine {
				fillMissingDates(merged.GetPhases()[mine[k]], source.GetPhases()[theirs[k]])
			}
		}
	}
	merged.Phases = append(merged.Phases, appended...)

	if err := plugintesting.ValidateSupportLifecycle(merged); err != nil {
		return proto.CloneOf(plugin), true
	}
	return merged, warns
}

func windowIndexes(windows []*pbc.SupportPhaseWindow, phase pbc.SupportPhase) []int {
	var indexes []int
	for i, w := range windows {
		if w.GetPhase() == phase {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func fillMissingDates(target, source *pbc.SupportPhaseWindow) {
	if target.GetStart() == nil {
		target.Start = proto.CloneOf(source.GetStart())
	}
	if target.GetEnd() == nil {
		target.End = proto.CloneOf(source.GetEnd())
	}
}

func costlessWindow(w *pbc.SupportPhaseWindow) *pbc.SupportPhaseWindow {
	if w == nil {
		return nil
	}
	out := proto.CloneOf(w)
	out.MonthlyCost = nil
	return out
}

func costlessWindows(windows []*pbc.SupportPhaseWindow) []*pbc.SupportPhaseWindow {
	out := make([]*pbc.SupportPhaseWindow, 0, len(windows))
	for _, w := range windows {
		out = append(out, costlessWindow(w))
	}
	return out
}
