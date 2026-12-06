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

//nolint:testpackage // Uses the unexported unknown-phase warner and the warner log capture.
package pluginsdk

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const supportLifecycleCasesPath = "../testing/testdata/support_lifecycle_cases.json"

type supportLifecycleCases struct {
	Lifecycles map[string]json.RawMessage `json:"lifecycles"`
	PhaseAt    []struct {
		Name      string `json:"name"`
		Lifecycle string `json:"lifecycle"`
		At        string `json:"at"`
		WantOk    bool   `json:"wantOk"`
		WantPhase string `json:"wantPhase"`
	} `json:"phaseAt"`
	NextTransition []struct {
		Name        string   `json:"name"`
		Lifecycle   string   `json:"lifecycle"`
		At          string   `json:"at"`
		WantOk      bool     `json:"wantOk"`
		WantPhase   string   `json:"wantPhase"`
		WantStart   string   `json:"wantStart"`
		WantMonthly *float64 `json:"wantMonthlyCost"`
	} `json:"nextTransition"`
	TimeToEndOfLife []struct {
		Name        string `json:"name"`
		Lifecycle   string `json:"lifecycle"`
		At          string `json:"at"`
		WantOk      bool   `json:"wantOk"`
		WantSeconds int64  `json:"wantSeconds"`
	} `json:"timeToEndOfLife"`
	Mismatch []struct {
		Name         string `json:"name"`
		Lifecycle    string `json:"lifecycle"`
		Reported     string `json:"reported"`
		At           string `json:"at"`
		WantImplied  string `json:"wantImplied"`
		WantMismatch bool   `json:"wantMismatch"`
	} `json:"mismatch"`
}

func loadSupportLifecycleCases(t *testing.T) supportLifecycleCases {
	t.Helper()
	raw, err := os.ReadFile(supportLifecycleCasesPath)
	require.NoError(t, err)
	var cases supportLifecycleCases
	require.NoError(t, json.Unmarshal(raw, &cases))
	return cases
}

func (c supportLifecycleCases) lifecycle(t *testing.T, name string) *pbc.SupportLifecycle {
	t.Helper()
	raw, ok := c.Lifecycles[name]
	require.True(t, ok, "unknown lifecycle %q", name)
	var lifecycle pbc.SupportLifecycle
	require.NoError(t, protojson.Unmarshal(raw, &lifecycle))
	return &lifecycle
}

func parseCaseTime(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return at
}

func enumFromCase(t *testing.T, name string) pbc.SupportPhase {
	t.Helper()
	value, ok := pbc.SupportPhase_value[name]
	require.True(t, ok, "unknown phase %q", name)
	return pbc.SupportPhase(value)
}

func TestSupportLifecycleReadersMatchSharedCases(t *testing.T) {
	cases := loadSupportLifecycleCases(t)

	for _, tt := range cases.PhaseAt {
		t.Run("SupportPhaseAt/"+tt.Name, func(t *testing.T) {
			phase, ok := SupportPhaseAt(cases.lifecycle(t, tt.Lifecycle), parseCaseTime(t, tt.At))
			assert.Equal(t, tt.WantOk, ok)
			if tt.WantOk {
				assert.Equal(t, enumFromCase(t, tt.WantPhase), phase)
			}
		})
	}

	for _, tt := range cases.NextTransition {
		t.Run("NextSupportTransition/"+tt.Name, func(t *testing.T) {
			next, ok := NextSupportTransition(cases.lifecycle(t, tt.Lifecycle), parseCaseTime(t, tt.At))
			assert.Equal(t, tt.WantOk, ok)
			if !tt.WantOk {
				return
			}
			assert.Equal(t, enumFromCase(t, tt.WantPhase), next.Phase)
			assert.True(t, parseCaseTime(t, tt.WantStart).Equal(next.Start), "start %v", next.Start)
			assert.Equal(t, tt.WantMonthly, next.MonthlyCost)
		})
	}

	for _, tt := range cases.TimeToEndOfLife {
		t.Run("TimeToEndOfLife/"+tt.Name, func(t *testing.T) {
			remaining, ok := TimeToEndOfLife(cases.lifecycle(t, tt.Lifecycle), parseCaseTime(t, tt.At))
			assert.Equal(t, tt.WantOk, ok)
			if tt.WantOk {
				assert.Equal(t, time.Duration(tt.WantSeconds)*time.Second, remaining)
			}
		})
	}

	for _, tt := range cases.Mismatch {
		t.Run("SupportPhaseMismatch/"+tt.Name, func(t *testing.T) {
			lifecycle := cases.lifecycle(t, tt.Lifecycle)
			lifecycle.CurrentPhase = enumFromCase(t, tt.Reported)
			reported, implied, mismatch := SupportPhaseMismatch(lifecycle, parseCaseTime(t, tt.At))
			assert.Equal(t, lifecycle.GetCurrentPhase(), reported)
			assert.Equal(t, enumFromCase(t, tt.WantImplied), implied)
			assert.Equal(t, tt.WantMismatch, mismatch)
		})
	}
}

func TestCheckSupportLifecycleConsistency(t *testing.T) {
	cases := loadSupportLifecycleCases(t)
	dated := cases.lifecycle(t, "dated")
	at := parseCaseTime(t, "2027-08-01T00:00:00Z")

	tests := []struct {
		name         string
		reported     pbc.SupportPhase
		wantWarnings int
		wantPastEnd  bool
	}{
		{"dates imply a later phase", pbc.SupportPhase_SUPPORT_PHASE_STANDARD, 2, true},
		{"reported phase is later than dates", pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE, 1, false},
		{"reported phase matches the dates", pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dated.CurrentPhase = tt.reported
			warnings := CheckSupportLifecycleConsistency(dated, at)
			require.Len(t, warnings, tt.wantWarnings, "%v", warnings)
			pastEnd := false
			for _, w := range warnings {
				if w == supportPastEndWarning {
					pastEnd = true
				}
			}
			assert.Equal(t, tt.wantPastEnd, pastEnd)
		})
	}
}

func TestSupportLifecycleHelpersNeverChangeInput(t *testing.T) {
	cases := loadSupportLifecycleCases(t)
	lifecycle := cases.lifecycle(t, "dated")
	before := proto.Clone(lifecycle)
	at := parseCaseTime(t, "2027-03-01T00:00:00Z")

	_, _ = SupportPhaseAt(lifecycle, at)
	_, _ = NextSupportTransition(lifecycle, at)
	_, _ = TimeToEndOfLife(lifecycle, at)
	_, _, _ = SupportPhaseMismatch(lifecycle, at)
	_ = CheckSupportLifecycleConsistency(lifecycle, at)

	assert.True(t, proto.Equal(before, lifecycle))
}

func TestUnknownSupportPhaseReadsAsUnspecifiedWithOneWarning(t *testing.T) {
	buf := captureWarnerLog(t, &unknownSupportPhaseWarner)
	const unknownPhase = pbc.SupportPhase(9)
	lifecycle := &pbc.SupportLifecycle{
		CurrentPhase: unknownPhase,
		Phases: []*pbc.SupportPhaseWindow{{
			Phase: unknownPhase,
			Start: timestamppb.New(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
		}},
	}
	at := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)

	for range 3 {
		phase, ok := SupportPhaseAt(lifecycle, at)
		assert.True(t, ok)
		assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, phase)
		reported, _, _ := SupportPhaseMismatch(lifecycle, at)
		assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, reported)
	}

	warnings := logLinesContaining(buf, "Unknown support phase")
	require.Len(t, warnings, 1, buf.String())
	assert.Contains(t, warnings[0], `"support_phase":9`)
}

func TestSupportPhaseMismatchIgnoresUnknownWindowPhase(t *testing.T) {
	_ = captureWarnerLog(t, &unknownSupportPhaseWarner)
	lifecycle := &pbc.SupportLifecycle{
		CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
		Phases: []*pbc.SupportPhaseWindow{{
			Phase: pbc.SupportPhase(9),
			Start: timestamppb.New(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)),
		}},
	}
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	_, implied, mismatch := SupportPhaseMismatch(lifecycle, at)
	assert.False(t, mismatch)
	assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, implied)
	assert.Empty(t, CheckSupportLifecycleConsistency(lifecycle, at))
}

func TestSupportLifecycleHelpersAcceptNilLifecycle(t *testing.T) {
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	_, ok := SupportPhaseAt(nil, at)
	assert.False(t, ok)
	_, ok = NextSupportTransition(nil, at)
	assert.False(t, ok)
	_, ok = TimeToEndOfLife(nil, at)
	assert.False(t, ok)
}

//nolint:gochecknoglobals // Benchmark sinks keep the compiler from eliding the call.
var (
	supportPhaseBenchPhase    pbc.SupportPhase
	supportPhaseBenchFound    bool
	supportTransitionBenchOut SupportTransition
)

func benchmarkSupportLifecycle() *pbc.SupportLifecycle {
	return &pbc.SupportLifecycle{
		Product: "postgresql",
		Phases: []*pbc.SupportPhaseWindow{
			{
				Phase:       pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
				Start:       timestamppb.New(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)),
				End:         timestamppb.New(time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC)),
				MonthlyCost: proto.Float64(100),
			},
			{
				Phase:       pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
				Start:       timestamppb.New(time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC)),
				End:         timestamppb.New(time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC)),
				MonthlyCost: proto.Float64(130),
			},
			{
				Phase: pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE,
				Start: timestamppb.New(time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC)),
			},
		},
	}
}

func BenchmarkSupportPhaseAt(b *testing.B) {
	lifecycle := benchmarkSupportLifecycle()
	at := time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)
	if _, ok := SupportPhaseAt(lifecycle, at); !ok {
		b.Fatal("benchmark time must fall inside one window")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		supportPhaseBenchPhase, supportPhaseBenchFound = SupportPhaseAt(lifecycle, at)
	}
}

func BenchmarkNextSupportTransition(b *testing.B) {
	lifecycle := benchmarkSupportLifecycle()
	at := time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)
	if _, ok := NextSupportTransition(lifecycle, at); !ok {
		b.Fatal("benchmark time must have a later transition")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		supportTransitionBenchOut, supportPhaseBenchFound = NextSupportTransition(lifecycle, at)
	}
}
