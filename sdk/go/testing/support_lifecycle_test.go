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
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func supportDay(days int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days))
}

func supportWindow(phase pbc.SupportPhase, start, end *timestamppb.Timestamp) *pbc.SupportPhaseWindow {
	return &pbc.SupportPhaseWindow{Phase: phase, Start: start, End: end}
}

func supportWindowCost(phase pbc.SupportPhase, cost float64) *pbc.SupportPhaseWindow {
	return &pbc.SupportPhaseWindow{Phase: phase, MonthlyCost: &cost}
}

func manyWindows(n int) []*pbc.SupportPhaseWindow {
	out := make([]*pbc.SupportPhaseWindow, n)
	for i := range out {
		out[i] = supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, nil, nil)
	}
	return out
}

func TestValidateSupportLifecycle(t *testing.T) {
	tests := []struct {
		name      string
		lifecycle *pbc.SupportLifecycle
		wantErr   bool
		wantField string
	}{
		{
			name: "dated windows with product and as_of",
			lifecycle: &pbc.SupportLifecycle{
				Product: "postgresql", Version: "16", CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
				Phases: []*pbc.SupportPhaseWindow{
					{
						Phase:       pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
						Start:       supportDay(0),
						End:         supportDay(10),
						MonthlyCost: ptrFloat(100),
					},
					{
						Phase:       pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
						Start:       supportDay(10),
						End:         supportDay(40),
						MonthlyCost: ptrFloat(130),
					},
					{Phase: pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE, Start: supportDay(40)},
				},
				AsOf: supportDay(1),
			},
		},
		{name: "product hint only", lifecycle: &pbc.SupportLifecycle{Product: "aks.lts-1"}},
		{
			name:      "current phase without windows",
			lifecycle: &pbc.SupportLifecycle{CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD},
		},
		{
			name: "windows without dates",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindowCost(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, 80),
				supportWindowCost(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, 120),
			}},
		},
		{
			name: "two extended windows told apart by order",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(0), supportDay(100)),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(100), supportDay(200)),
			}},
		},
		{
			name: "unset earlier end runs to the next start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(0), nil),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(10), nil),
			}},
		},
		{
			name:      "sixteen windows",
			lifecycle: &pbc.SupportLifecycle{Phases: manyWindows(16)},
		},
		{
			name:      "product at 128 bytes",
			lifecycle: &pbc.SupportLifecycle{Product: strings.Repeat("a", 128)},
		},
		{name: "empty lifecycle", lifecycle: &pbc.SupportLifecycle{}, wantErr: true, wantField: "support_lifecycle"},
		{
			name:      "version alone is not a record",
			lifecycle: &pbc.SupportLifecycle{Version: "16"},
			wantErr:   true, wantField: "support_lifecycle",
		},
		{
			name:      "nil window",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{nil}},
			wantErr:   true, wantField: "phases[0]",
		},
		{
			name: "unspecified window phase",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, nil, nil),
			}},
			wantErr: true, wantField: "phases[0].phase",
		},
		{
			name: "unknown window phase value",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase(9), nil, nil),
			}},
			wantErr: true, wantField: "phases[0].phase",
		},
		{
			name:      "unknown current phase",
			lifecycle: &pbc.SupportLifecycle{CurrentPhase: pbc.SupportPhase(9)},
			wantErr:   true, wantField: "current_phase",
		},
		{
			name: "end before start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(10), supportDay(5)),
			}},
			wantErr: true, wantField: "phases[0].end",
		},
		{
			name: "end equal to start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(10), supportDay(10)),
			}},
			wantErr: true, wantField: "phases[0].end",
		},
		{
			name: "start before the previous start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(10), nil),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(5), nil),
			}},
			wantErr: true, wantField: "phases[1].start",
		},
		{
			name: "undated start whose end is before the previous end",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(0), supportDay(20)),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, nil, supportDay(10)),
			}},
			wantErr: true, wantField: "phases[1].end",
		},
		{
			name: "two undated starts with ends going backwards",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, nil, supportDay(20)),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, nil, supportDay(10)),
			}},
			wantErr: true, wantField: "phases[1].end",
		},
		{
			name: "end equal to the previous start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(10), nil),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, nil, supportDay(10)),
			}},
			wantErr: true, wantField: "phases[1].end",
		},
		{
			name: "start equal to the previous start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(10), nil),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(10), nil),
			}},
			wantErr: true, wantField: "phases[1].start",
		},
		{
			name: "end after the next start",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, supportDay(0), supportDay(20)),
				supportWindow(pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, supportDay(10), nil),
			}},
			wantErr: true, wantField: "phases[0].end",
		},
		{
			name: "monthly cost NaN",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindowCost(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, math.NaN()),
			}},
			wantErr: true, wantField: "phases[0].monthly_cost",
		},
		{
			name: "monthly cost infinite",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindowCost(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, math.Inf(1)),
			}},
			wantErr: true, wantField: "phases[0].monthly_cost",
		},
		{
			name: "monthly cost negative",
			lifecycle: &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
				supportWindowCost(pbc.SupportPhase_SUPPORT_PHASE_STANDARD, -1),
			}},
			wantErr: true, wantField: "phases[0].monthly_cost",
		},
		{
			name: "invalid as_of",
			lifecycle: &pbc.SupportLifecycle{
				Product: "postgresql",
				AsOf:    &timestamppb.Timestamp{Nanos: 1_000_000_000},
			},
			wantErr: true, wantField: "as_of",
		},
		{
			name:      "seventeen windows",
			lifecycle: &pbc.SupportLifecycle{Phases: manyWindows(17)},
			wantErr:   true, wantField: "phases",
		},
		{
			name:      "product over 128 bytes",
			lifecycle: &pbc.SupportLifecycle{Product: strings.Repeat("a", 129)},
			wantErr:   true, wantField: "product",
		},
		{
			name:      "product with uppercase letters",
			lifecycle: &pbc.SupportLifecycle{Product: "PostgreSQL"},
			wantErr:   true, wantField: "product",
		},
		{
			name:      "product with a space",
			lifecycle: &pbc.SupportLifecycle{Product: "post gres"},
			wantErr:   true, wantField: "product",
		},
		{
			name:      "version over 128 bytes",
			lifecycle: &pbc.SupportLifecycle{Version: strings.Repeat("v", 129)},
			wantErr:   true, wantField: "version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateSupportLifecycle(tt.lifecycle)
			if !tt.wantErr {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidSupportLifecycle)
			assert.Contains(t, err.Error(), "support_lifecycle")
			assert.Contains(t, err.Error(), tt.wantField)
		})
	}
}

func TestValidateSupportLifecycleNilIsInvalid(t *testing.T) {
	require.ErrorIs(t, plugintesting.ValidateSupportLifecycle(nil), plugintesting.ErrInvalidSupportLifecycle)
}

func TestValidateSupportLifecycleValidPathAllocatesNothing(t *testing.T) {
	lifecycle := &pbc.SupportLifecycle{
		Product: "postgresql",
		Phases: []*pbc.SupportPhaseWindow{
			{
				Phase:       pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
				Start:       supportDay(0),
				End:         supportDay(10),
				MonthlyCost: ptrFloat(100),
			},
			{Phase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, Start: supportDay(10), End: supportDay(40)},
			{Phase: pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE, Start: supportDay(40)},
		},
		AsOf: supportDay(1),
	}
	allocs := testing.AllocsPerRun(100, func() {
		if err := plugintesting.ValidateSupportLifecycle(lifecycle); err != nil {
			t.Fatal(err)
		}
	})
	assert.Zero(t, allocs)
}

func ptrFloat(v float64) *float64 { return &v }

func BenchmarkValidateSupportLifecycle(b *testing.B) {
	cost := 100.0
	lifecycle := &pbc.SupportLifecycle{
		Product: "postgresql",
		Phases: []*pbc.SupportPhaseWindow{
			{
				Phase:       pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
				Start:       timestamppb.New(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)),
				End:         timestamppb.New(time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC)),
				MonthlyCost: &cost,
			},
			{
				Phase: pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE,
				Start: timestamppb.New(time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC)),
			},
		},
	}
	if err := plugintesting.ValidateSupportLifecycle(lifecycle); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := plugintesting.ValidateSupportLifecycle(lifecycle); err != nil {
			b.Fatal(err)
		}
	}
}
