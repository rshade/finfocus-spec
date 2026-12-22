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
	"testing"

	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestOwnershipSource(t *testing.T) {
	node := &pbc.LineageNode{Type: pbc.LineageNodeType_LINEAGE_NODE_TYPE_RESOURCE, Id: "opaque"}
	mock := &plugintesting.MockOwnershipSource{
		Records: map[string]*pbc.OwnershipRecord{"vm": {Lineage: node, VirtualTags: map[string]string{"team": "ops"}}},
	}
	plugintesting.RunOwnershipSourceConformance(t, mock)
	req := &pbc.ResolveOwnershipRequest{
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "vm", Id: "vm"},
			{Provider: "gcp", ResourceType: "other"},
		},
	}
	resp, err := mock.ResolveOwnership(t.Context(), req)
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateResolveOwnershipResponse(req, resp))
	require.Nil(t, resp.GetResults()[1].GetResult())
	record := resp.GetResults()[0].GetRecord()
	require.Equal(t, "ops", record.GetVirtualTags()["team"])
	require.NotSame(t, node, record.GetLineage())
	record.Lineage.Parent = &pbc.LineageNode{}
	require.Error(t, plugintesting.ValidateResolveOwnershipResponse(req, resp))
	resp.Results = nil
	require.Error(t, plugintesting.ValidateResolveOwnershipResponse(req, resp))
	row := allocRow("workload", 3, 3, 6)
	row.Lineage = node
	require.NoError(
		t,
		plugintesting.ValidateAllocateResponse(singleNodeAllocRequest(6), allocResponse(row, idleRow("n1", 0, 0))),
	)
	node.Parent = &pbc.LineageNode{}
	require.Error(
		t,
		plugintesting.ValidateAllocateResponse(singleNodeAllocRequest(6), allocResponse(row, idleRow("n1", 0, 0))),
	)
}

func BenchmarkOwnershipRecord(b *testing.B) {
	record := &pbc.OwnershipRecord{Lineage: &pbc.LineageNode{Type: pbc.LineageNodeType_LINEAGE_NODE_TYPE_RESOURCE}}
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateOwnershipRecord(record); err != nil {
			b.Fatal(err)
		}
	}
}

func TestOwnershipRecordValidation(t *testing.T) {
	node := &pbc.LineageNode{Type: pbc.LineageNodeType_LINEAGE_NODE_TYPE_RESOURCE}
	node.Parent = node
	for _, record := range []*pbc.OwnershipRecord{nil, {}, {Lineage: node}, {VirtualTags: map[string]string{"": "ops"}}} {
		require.ErrorIs(t, plugintesting.ValidateOwnershipRecord(record), plugintesting.ErrInvalidOwnershipRecord)
	}
}
