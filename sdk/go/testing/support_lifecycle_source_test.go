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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func sourceLookup(product string) *pbc.ProductLookup {
	return &pbc.ProductLookup{
		Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "compute:instance"},
		Product:  product,
		Version:  "1.2",
	}
}

func sourceLookups(n int) []*pbc.ProductLookup {
	items := make([]*pbc.ProductLookup, n)
	for i := range items {
		items[i] = sourceLookup("engine")
	}
	return items
}

func sourceRequest(items ...*pbc.ProductLookup) *pbc.GetSupportLifecyclesRequest {
	return &pbc.GetSupportLifecyclesRequest{Items: items}
}

func sourceStandardLifecycle() *pbc.SupportLifecycle {
	return &pbc.SupportLifecycle{
		Product: "engine",
		Phases: []*pbc.SupportPhaseWindow{{
			Phase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
			Start: timestamppb.New(sourceTime("2024-01-01T00:00:00Z")),
			End:   timestamppb.New(sourceTime("2027-01-01T00:00:00Z")),
		}},
	}
}

func lifecycleResult(l *pbc.SupportLifecycle) *pbc.SupportLifecycleResult {
	return &pbc.SupportLifecycleResult{Result: &pbc.SupportLifecycleResult_Lifecycle{Lifecycle: l}}
}

func errorResult(code int32) *pbc.SupportLifecycleResult {
	return &pbc.SupportLifecycleResult{Result: &pbc.SupportLifecycleResult_Error{
		Error: &pbc.ResourceError{Code: code, Message: "lookup failed"},
	}}
}

func TestValidateGetSupportLifecyclesRequest(t *testing.T) {
	tests := []struct {
		name     string
		req      *pbc.GetSupportLifecyclesRequest
		sentinel error
		want     string
	}{
		{name: "nil request is empty", req: nil, sentinel: plugintesting.ErrInvalidGetSupportLifecyclesRequest,
			want: "items must not be empty"},
		{name: "empty batch", req: sourceRequest(), sentinel: plugintesting.ErrInvalidGetSupportLifecyclesRequest,
			want: "items must not be empty"},
		{name: "nil item", req: sourceRequest(nil), sentinel: plugintesting.ErrInvalidProductLookup,
			want: "items[0]: product lookup is nil"},
		{
			name:     "item without resource",
			req:      sourceRequest(&pbc.ProductLookup{Product: "engine"}),
			sentinel: plugintesting.ErrInvalidProductLookup,
			want:     "items[0]",
		},
		{
			name:     "item without provider",
			req:      sourceRequest(&pbc.ProductLookup{Resource: &pbc.ResourceDescriptor{ResourceType: "x"}}),
			sentinel: plugintesting.ErrInvalidProductLookup,
			want:     "items[0]",
		},
		{
			name:     "uppercase product",
			req:      sourceRequest(sourceLookup("Engine")),
			sentinel: plugintesting.ErrInvalidProductLookup,
			want:     "items[0]: product_lookup.product",
		},
		{
			name:     "product over 128 bytes",
			req:      sourceRequest(sourceLookup(strings.Repeat("a", 129))),
			sentinel: plugintesting.ErrInvalidProductLookup,
			want:     "items[0]: product_lookup.product",
		},
		{
			name: "version over 128 bytes",
			req: sourceRequest(&pbc.ProductLookup{
				Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "x"},
				Version:  strings.Repeat("v", 129),
			}),
			sentinel: plugintesting.ErrInvalidProductLookup,
			want:     "items[0]: product_lookup.version",
		},
		{
			name:     "101 items exceed the cap",
			req:      sourceRequest(sourceLookups(101)...),
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesRequest,
			want:     "101 items exceed the limit of 100",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateGetSupportLifecyclesRequest(tt.req)
			require.Error(t, err)
			require.ErrorIs(t, err, tt.sentinel)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestValidateGetSupportLifecyclesRequestAccepts(t *testing.T) {
	tests := []struct {
		name string
		req  *pbc.GetSupportLifecyclesRequest
	}{
		{name: "one item", req: sourceRequest(sourceLookup("engine"))},
		{name: "one hundred items", req: sourceRequest(sourceLookups(100)...)},
		{
			name: "descriptor without hints",
			req: sourceRequest(&pbc.ProductLookup{
				Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "x"},
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateGetSupportLifecyclesRequest(tt.req))
		})
	}
}

func TestBatchTooLargeIsReportedWithReason(t *testing.T) {
	err := plugintesting.ValidateGetSupportLifecyclesRequest(sourceRequest(sourceLookups(101)...))
	assert.True(t, plugintesting.IsBatchTooLarge(err))

	empty := plugintesting.ValidateGetSupportLifecyclesRequest(sourceRequest())
	assert.False(t, plugintesting.IsBatchTooLarge(empty))
}

func TestValidateGetSupportLifecyclesResponse(t *testing.T) {
	twoItems := sourceRequest(sourceLookup("engine"), sourceLookup("other"))
	tests := []struct {
		name     string
		req      *pbc.GetSupportLifecyclesRequest
		resp     *pbc.GetSupportLifecyclesResponse
		sentinel error
		want     string
	}{
		{
			name:     "fewer results than items",
			req:      twoItems,
			resp:     &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{{}}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "1 results for 2 items",
		},
		{
			name:     "more results than items",
			req:      twoItems,
			resp:     &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{{}, {}, {}}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "3 results for 2 items",
		},
		{
			name:     "nil result",
			req:      twoItems,
			resp:     &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{nil, {}}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "results[0] is nil",
		},
		{
			name:     "error with OK code",
			req:      twoItems,
			resp:     &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{errorResult(0), {}}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "results[0].error.code must not be OK",
		},
		{
			name: "error with the unsupported-resource flag",
			req:  twoItems,
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				{Result: &pbc.SupportLifecycleResult_Error{Error: &pbc.ResourceError{
					Code: 5, ResourceTypeUnsupported: true,
				}}},
				{},
			}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "results[0].error.resource_type_unsupported must not be set",
		},
		{
			name: "lifecycle with a current phase",
			req:  twoItems,
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				lifecycleResult(&pbc.SupportLifecycle{
					Product:      "engine",
					CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
				}),
				{},
			}},
			sentinel: plugintesting.ErrInvalidSourceSupportLifecycle,
			want:     "results[0]",
		},
		{
			name: "lifecycle window with a monthly cost",
			req:  twoItems,
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				lifecycleResult(&pbc.SupportLifecycle{Product: "engine", Phases: []*pbc.SupportPhaseWindow{{
					Phase:       pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
					MonthlyCost: float64Ptr(0),
				}}}),
				{},
			}},
			sentinel: plugintesting.ErrInvalidSourceSupportLifecycle,
			want:     "results[0]: support_lifecycle.phases[0].monthly_cost",
		},
		{
			name: "lifecycle wrapper without a record",
			req:  twoItems,
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				{Result: &pbc.SupportLifecycleResult_Lifecycle{}},
				{},
			}},
			sentinel: plugintesting.ErrInvalidGetSupportLifecyclesResponse,
			want:     "results[0] holds no lifecycle",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateGetSupportLifecyclesResponse(tt.req, tt.resp)
			require.Error(t, err)
			require.ErrorIs(t, err, tt.sentinel)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestValidateGetSupportLifecyclesResponseAccepts(t *testing.T) {
	req := sourceRequest(sourceLookup("engine"), sourceLookup("unknown-product"), sourceLookup("broken"))
	tests := []struct {
		name string
		resp *pbc.GetSupportLifecyclesResponse
	}{
		{
			name: "known, unknown, and failed lookups in one batch",
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				lifecycleResult(sourceStandardLifecycle()),
				{},
				errorResult(14),
			}},
		},
		{
			name: "source answer with dates and no phase or cost",
			resp: &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{
				lifecycleResult(sourceStandardLifecycle()),
				{},
				{},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateGetSupportLifecyclesResponse(req, tt.resp))
		})
	}
}

func sourceTime(s string) time.Time {
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return parsed
}

func float64Ptr(v float64) *float64 {
	return &v
}

func BenchmarkValidateGetSupportLifecyclesResponse(b *testing.B) {
	items := sourceLookups(64)
	req := sourceRequest(items...)
	results := make([]*pbc.SupportLifecycleResult, len(items))
	for i := range results {
		results[i] = lifecycleResult(sourceStandardLifecycle())
	}
	resp := &pbc.GetSupportLifecyclesResponse{Results: results}
	if err := plugintesting.ValidateGetSupportLifecyclesResponse(req, resp); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := plugintesting.ValidateGetSupportLifecyclesResponse(req, resp); err != nil {
			b.Fatal(err)
		}
	}
}
