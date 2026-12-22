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
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type unitMetricPlugin struct {
	*BasePlugin
	*plugintesting.MockUnitMetricSource
}

func TestUnitMetricTransports(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	req := &pbc.GetUnitMetricsRequest{
		Scope:    "prod",
		Start:    timestamppb.New(start),
		End:      timestamppb.New(start.Add(time.Hour)),
		Selector: map[string]string{"service": "api"},
		Metrics:  []string{"requests"},
	}
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			plugin := &unitMetricPlugin{
				NewBasePlugin("units"),
				&plugintesting.MockUnitMetricSource{
					Rows: []*pbc.UnitMetricRow{
						{
							Subject: map[string]string{"service": "api"},
							Metric:  "requests",
							Amount:  420,
							Unit:    "requests",
						},
					},
				},
			}
			require.Contains(
				t,
				inferCapabilities(plugin),
				pbc.PluginCapability_PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE,
			)
			addr, _ := startPolicySourceServer(t, plugin, tr.web)
			if tr.web {
				client := NewConnectClient("http://" + addr).UnitMetricSource()
				resp, err := client.GetUnitMetrics(t.Context(), req)
				require.NoError(t, err)
				require.NoError(t, ValidateGetUnitMetricsResponse(resp))
				require.Len(t, resp.GetRows(), 1)
				require.InDelta(t, float64(420), resp.GetRows()[0].GetAmount(), 0)
				return
			}
			conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, conn.Close()) })
			plugintesting.RunUnitMetricSourceConformanceWithConn(t, conn)
			resp, callErr := pbc.NewUnitMetricSourceServiceClient(conn).GetUnitMetrics(t.Context(), req)
			require.NoError(t, callErr)
			require.NoError(t, ValidateGetUnitMetricsResponse(resp))
			require.Len(t, resp.GetRows(), 1)
			require.InDelta(t, float64(420), resp.GetRows()[0].GetAmount(), 0)
		})
	}
}
