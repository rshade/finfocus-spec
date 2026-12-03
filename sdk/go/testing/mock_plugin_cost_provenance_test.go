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
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestMockPluginProvenancePaged(t *testing.T) {
	mock := plugintesting.NewMockPlugin()
	mock.ActualCostProvenance = pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
	mock.SetActualCostDataPoints(10)
	start, end := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)

	req := &pbc.GetActualCostRequest{
		ResourceId: "custom-vm-1",
		Resource:   &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "custom:vm"},
		Start:      start,
		End:        end,
		PageSize:   3,
	}
	seen := 0
	for range 10 {
		resp, err := mock.GetActualCost(context.Background(), req)
		require.NoError(t, err)
		for _, result := range resp.GetResults() {
			assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_ESTIMATED, result.GetProvenance())
			seen++
		}
		if resp.GetNextPageToken() == "" {
			break
		}
		req.PageToken = resp.GetNextPageToken()
	}
	assert.Equal(t, 10, seen)
}

func TestMockPluginProvenanceBatch(t *testing.T) {
	mock := plugintesting.NewMockPlugin()
	mock.ActualCostProvenance = pbc.CostProvenance_COST_PROVENANCE_BILLED
	start, end := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)

	resp, err := mock.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Start:     start,
		End:       end,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "custom", ResourceType: "custom:vm"},
			{Provider: "custom", ResourceType: "custom:db"},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 2)
	for i, item := range resp.GetResults() {
		results := item.GetCostData().GetActualCost().GetResults()
		require.NotEmpty(t, results, "item %d", i)
		for _, result := range results {
			assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_BILLED, result.GetProvenance(), "item %d", i)
		}
	}
}

func TestMockPluginProvenanceDefaultUnset(t *testing.T) {
	mock := plugintesting.NewMockPlugin()
	start, end := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)
	resp, err := mock.GetActualCost(context.Background(), &pbc.GetActualCostRequest{
		ResourceId: "custom-vm-1",
		Start:      start,
		End:        end,
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.GetResults())
	for _, result := range resp.GetResults() {
		assert.Equal(t, pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED, result.GetProvenance())
		withField, marshalErr := proto.Marshal(result)
		require.NoError(t, marshalErr)
		cleared := proto.CloneOf(result)
		cleared.ProtoReflect().Clear(cleared.ProtoReflect().Descriptor().Fields().ByName("provenance"))
		withoutField, clearedErr := proto.Marshal(cleared)
		require.NoError(t, clearedErr)
		assert.Equal(t, withoutField, withField, "an unset provenance must not be on the wire")
	}
}
