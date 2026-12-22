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

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type ownershipPlugin struct {
	*BasePlugin
	*plugintesting.MockOwnershipSource
}

func TestOwnershipTransports(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			plugin := &ownershipPlugin{
				NewBasePlugin("catalog"),
				&plugintesting.MockOwnershipSource{Records: map[string]*pbc.OwnershipRecord{
					"vm": {VirtualTags: map[string]string{"team": "ops"}},
				}},
			}
			require.Contains(t, inferCapabilities(plugin), pbc.PluginCapability_PLUGIN_CAPABILITY_OWNERSHIP_SOURCE)
			addr, _ := startPolicySourceServer(t, plugin, tr.web)
			req := &pbc.ResolveOwnershipRequest{
				Resources: []*pbc.ResourceDescriptor{{Provider: "custom", ResourceType: "vm", Id: "vm"}},
			}
			var client *OwnershipSourceClient
			if tr.web {
				client = NewConnectClient("http://" + addr).OwnershipSource()
			} else {
				conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
				require.NoError(t, err)
				t.Cleanup(func() { require.NoError(t, conn.Close()) })
				plugintesting.RunOwnershipSourceConformanceWithConn(t, conn)
				resp, callErr := pbc.NewOwnershipSourceServiceClient(conn).ResolveOwnership(t.Context(), req)
				require.NoError(t, callErr)
				require.Equal(t, "ops", resp.GetResults()[0].GetRecord().GetVirtualTags()["team"])
				return
			}
			resp, err := client.ResolveOwnership(t.Context(), req)
			require.NoError(t, err)
			require.NoError(t, ValidateResolveOwnershipResponse(req, resp))
			require.Equal(t, "ops", resp.GetResults()[0].GetRecord().GetVirtualTags()["team"])
		})
	}
}
