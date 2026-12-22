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

package pluginsdk //nolint:testpackage // Uses unexported inferCapabilities and the shared in-package server helpers.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type scopedCostPlugin struct {
	*BasePlugin
	*plugintesting.MockScopedCostSource
}

func TestScopedCostTransports(t *testing.T) {
	req := &pbc.GetScopedCostRequest{
		Scope: &pbc.CostScope{Provider: "custom", BillingAccountId: "demo"},
		Start: &timestamppb.Timestamp{},
		End:   &timestamppb.Timestamp{Seconds: 10},
	}
	plugin := &scopedCostPlugin{NewBasePlugin("scope"), &plugintesting.MockScopedCostSource{}}
	require.Contains(t, inferCapabilities(plugin), pbc.PluginCapability_PLUGIN_CAPABILITY_SCOPED_COST_SOURCE)
	addr, _ := startPolicySourceServer(t, plugin, true)
	client := NewConnectClient("http://" + addr).ScopedCostSource()
	resp, err := client.GetScopedCost(t.Context(), req)
	require.NoError(t, err)
	require.NoError(t, ValidateGetScopedCostResponse(req, resp))
	addr, _ = startPolicySourceServer(t, plugin, false)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	plugintesting.RunScopedCostSourceConformanceWithConn(t, conn)
}
