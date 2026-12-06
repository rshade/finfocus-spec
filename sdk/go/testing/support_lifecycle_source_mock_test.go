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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func referenceLifecycleSource() *plugintesting.MockSupportLifecycleSource {
	return &plugintesting.MockSupportLifecycleSource{
		Lifecycles: map[string]*pbc.SupportLifecycle{
			"nil": nil,
			"engine": {
				Product:      "engine",
				CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
				Phases: []*pbc.SupportPhaseWindow{{
					Phase:       pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
					End:         timestamppb.New(sourceTime("2027-01-01T00:00:00Z")),
					MonthlyCost: float64Ptr(99),
				}},
			},
		},
		Failures: map[string]*pbc.ResourceError{
			"broken": {Code: int32(codes.Unavailable), Message: "catalog offline"},
			"nilerr": nil,
		},
		Coverage: map[string]*pbc.ProviderResources{
			"custom": {ResourceTypes: []string{"compute:*"}},
		},
	}
}

func TestMockSupportLifecycleSourceAnswers(t *testing.T) {
	src := referenceLifecycleSource()
	req := sourceRequest(sourceLookup("engine"), sourceLookup("broken"), sourceLookup("unknown"),
		sourceLookup("nil"), sourceLookup("nilerr"))

	resp, err := src.GetSupportLifecycles(context.Background(), req)
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateGetSupportLifecyclesResponse(req, resp))

	known := resp.GetResults()[0].GetLifecycle()
	assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED, known.GetCurrentPhase(), "phase stripped")
	assert.Nil(t, known.GetPhases()[0].MonthlyCost, "cost stripped")
	assert.Equal(t, codes.Unavailable, codes.Code(resp.GetResults()[1].GetError().GetCode()))
	for _, i := range []int{2, 3, 4} {
		assert.Nil(t, resp.GetResults()[i].GetResult(), "result %d is unknown", i)
	}
}

func TestMockSupportLifecycleSourceRejectsInvalidBatch(t *testing.T) {
	src := referenceLifecycleSource()
	_, err := src.GetSupportLifecycles(context.Background(), sourceRequest())
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestMockSupportLifecycleSourceCoverageIsCopied(t *testing.T) {
	src := referenceLifecycleSource()
	coverage := src.SupportedLifecycle()
	require.NoError(t, plugintesting.ValidateSupportedLifecycle(coverage))

	coverage["custom"].ResourceTypes[0] = "changed"
	assert.Equal(t, "compute:*", src.SupportedLifecycle()["custom"].GetResourceTypes()[0])
}

func TestSupportLifecycleSourceConformanceMock(t *testing.T) {
	plugintesting.RunSupportLifecycleSourceConformance(t, referenceLifecycleSource())
}
