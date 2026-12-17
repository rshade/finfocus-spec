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

package pluginsdk_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const supportLifecycleMergeCases = "../testing/testdata/support_lifecycle_merge_cases.json"

type mergeFixture struct {
	Cases []mergeCase `json:"cases"`
}

type mergeCase struct {
	Name   string        `json:"name"`
	At     string        `json:"at"`
	Plugin mergeRecord   `json:"plugin"`
	Source mergeRecord   `json:"source"`
	Want   mergeExpected `json:"want"`
}

type mergeRecord struct {
	CurrentPhase string        `json:"current_phase"`
	Phases       []mergeWindow `json:"phases"`
}

type mergeWindow struct {
	Phase       string   `json:"phase"`
	Start       string   `json:"start"`
	End         string   `json:"end"`
	MonthlyCost *float64 `json:"monthly_cost"`
}

type mergeExpected struct {
	Phases         []mergeWindow `json:"phases"`
	Warns          bool          `json:"warns"`
	PastSupportEnd bool          `json:"past_support_end"`
}

// pastSupportEnd reports whether the dates imply a phase later than the one the
// plugin reported. An unspecified plugin phase or an unknown implied phase never flags.
func pastSupportEnd(l *pbc.SupportLifecycle, at time.Time) bool {
	if l.GetCurrentPhase() == pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED {
		return false
	}
	implied, known := pluginsdk.SupportPhaseAt(l, at)
	return known && implied > l.GetCurrentPhase()
}

func toLifecycle(t *testing.T, r mergeRecord) *pbc.SupportLifecycle {
	t.Helper()
	l := &pbc.SupportLifecycle{CurrentPhase: phaseValue(t, r.CurrentPhase)}
	for _, w := range r.Phases {
		l.Phases = append(l.Phases, toWindow(t, w))
	}
	return l
}

func toWindow(t *testing.T, w mergeWindow) *pbc.SupportPhaseWindow {
	t.Helper()
	out := &pbc.SupportPhaseWindow{Phase: phaseValue(t, w.Phase), MonthlyCost: w.MonthlyCost}
	out.Start = timeValue(t, w.Start)
	out.End = timeValue(t, w.End)
	return out
}

func phaseValue(t *testing.T, name string) pbc.SupportPhase {
	t.Helper()
	if name == "" {
		return pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED
	}
	value, ok := pbc.SupportPhase_value["SUPPORT_PHASE_"+name]
	require.True(t, ok, "unknown phase %q in fixture", name)
	return pbc.SupportPhase(value)
}

func timeValue(t *testing.T, s string) *timestamppb.Timestamp {
	t.Helper()
	if s == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return timestamppb.New(parsed)
}

func TestSupportLifecycleMergeCases(t *testing.T) {
	raw, err := os.ReadFile(supportLifecycleMergeCases)
	require.NoError(t, err)
	var fixture mergeFixture
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.NotEmpty(t, fixture.Cases)

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			at, parseErr := time.Parse(time.RFC3339, tc.At)
			require.NoError(t, parseErr)

			plugin := toLifecycle(t, tc.Plugin)
			source := toLifecycle(t, tc.Source)
			merged, warns := pluginsdk.MergeSupportLifecycle(plugin, source)

			assert.True(t, proto.Equal(plugin, toLifecycle(t, tc.Plugin)))
			assert.True(t, proto.Equal(source, toLifecycle(t, tc.Source)))
			assert.Equal(t, plugin.GetCurrentPhase(), merged.GetCurrentPhase())
			want := toLifecycle(t, mergeRecord{Phases: tc.Want.Phases})
			require.Len(t, merged.GetPhases(), len(want.GetPhases()))
			for i := range want.GetPhases() {
				assert.True(t, proto.Equal(want.GetPhases()[i], merged.GetPhases()[i]),
					"window %d: got %v, want %v", i, merged.GetPhases()[i], want.GetPhases()[i])
			}
			assert.Equal(t, tc.Want.Warns, warns, "warns")
			assert.Equal(t, tc.Want.PastSupportEnd, pastSupportEnd(merged, at), "past_support_end")
		})
	}
}
