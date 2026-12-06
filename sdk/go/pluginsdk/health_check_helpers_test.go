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

//nolint:testpackage // Shares the internal health helper with the package-internal tests.
package pluginsdk

import (
	"context"

	connect "connectrpc.com/connect/v2"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// healthCheckCall issues grpc.health.v1.Health/Check over a Connect client.
func healthCheckCall(
	ctx context.Context, client *connect.Client, req *healthpb.HealthCheckRequest,
) (*healthpb.HealthCheckResponse, error) {
	spec := connect.Spec{Procedure: "/grpc.health.v1.Health/Check", StreamType: connect.StreamTypeUnary}
	var resp healthpb.HealthCheckResponse
	if err := client.CallUnary(ctx, spec, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
