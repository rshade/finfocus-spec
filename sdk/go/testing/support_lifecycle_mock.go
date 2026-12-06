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
	"context"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MockSupportLifecycleSource is a reference lifecycle source for tests and for
// hosts that want a known answer. It answers products in Lifecycles with the record
// stripped of its phase and prices, as a source must; it answers products in
// Failures with a per-item error; and it leaves every other product unknown. An
// invalid batch fails the whole call with the request validator's error.
type MockSupportLifecycleSource struct {
	Lifecycles map[string]*pbc.SupportLifecycle
	Failures   map[string]*pbc.ResourceError
	// Coverage is the supported_lifecycle map the mock advertises through SupportedLifecycle.
	Coverage map[string]*pbc.ProviderResources
}

// GetSupportLifecycles answers each item in request order.
func (m *MockSupportLifecycleSource) GetSupportLifecycles(
	_ context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	if err := ValidateGetSupportLifecyclesRequest(req); err != nil {
		return nil, err
	}
	results := make([]*pbc.SupportLifecycleResult, 0, len(req.GetItems()))
	for _, item := range req.GetItems() {
		results = append(results, m.answer(item.GetProduct()))
	}
	return &pbc.GetSupportLifecyclesResponse{Results: results}, nil
}

// SupportedLifecycle returns a copy of the coverage map the mock advertises.
func (m *MockSupportLifecycleSource) SupportedLifecycle() map[string]*pbc.ProviderResources {
	if len(m.Coverage) == 0 {
		return nil
	}
	out := make(map[string]*pbc.ProviderResources, len(m.Coverage))
	for provider, resources := range m.Coverage {
		out[provider] = proto.CloneOf(resources)
	}
	return out
}

func (m *MockSupportLifecycleSource) answer(product string) *pbc.SupportLifecycleResult {
	if e := m.Failures[product]; e != nil {
		return &pbc.SupportLifecycleResult{Result: &pbc.SupportLifecycleResult_Error{Error: proto.CloneOf(e)}}
	}
	if l := m.Lifecycles[product]; l != nil {
		return &pbc.SupportLifecycleResult{Result: &pbc.SupportLifecycleResult_Lifecycle{
			Lifecycle: sourceAnswer(l),
		}}
	}
	return &pbc.SupportLifecycleResult{}
}

// sourceAnswer strips the current phase and every window's cost from l, the shape a
// source answer must have.
func sourceAnswer(l *pbc.SupportLifecycle) *pbc.SupportLifecycle {
	out := cloneSupportLifecycle(l)
	out.CurrentPhase = pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED
	for _, w := range out.GetPhases() {
		w.MonthlyCost = nil
	}
	return out
}
