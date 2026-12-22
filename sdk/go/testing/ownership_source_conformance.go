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

package testing //nolint:dupl // Generated service types require separate adapters. Batch scenarios are shared.

import (
	"context"
	"testing"

	"google.golang.org/grpc"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// OwnershipSourceServer is the server surface the ownership source harness and conformance
// runner drive. Every pluginsdk.OwnershipSourceProvider satisfies it.
type OwnershipSourceServer interface {
	ResolveOwnership(ctx context.Context, req *pbc.ResolveOwnershipRequest) (
		*pbc.ResolveOwnershipResponse, error)
}

type ownershipSourceAdapter struct {
	pbc.UnimplementedOwnershipSourceServiceServer

	impl OwnershipSourceServer
}

func (a *ownershipSourceAdapter) ResolveOwnership(
	ctx context.Context, req *pbc.ResolveOwnershipRequest,
) (*pbc.ResolveOwnershipResponse, error) {
	return a.impl.ResolveOwnership(ctx, req)
}

// OwnershipSourceHarness serves an OwnershipSourceServer as OwnershipSourceService over an
// in-memory bufconn connection.
type OwnershipSourceHarness struct {
	bufconnHarness[pbc.OwnershipSourceServiceClient]
}

// NewOwnershipSourceHarness creates a harness serving impl as OwnershipSourceService.
func NewOwnershipSourceHarness(impl OwnershipSourceServer) *OwnershipSourceHarness {
	return &OwnershipSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterOwnershipSourceServiceServer(s, &ownershipSourceAdapter{impl: impl})
	}, pbc.NewOwnershipSourceServiceClient)}
}

// Client returns the connected OwnershipSourceService client, or nil before Start.
func (h *OwnershipSourceHarness) Client() pbc.OwnershipSourceServiceClient {
	return h.client
}

// RunOwnershipSourceConformance serves impl over an OwnershipSourceHarness and checks the
// ownership source contract: answers that pass ValidateResolveOwnershipResponse for one
// resource and for a full batch, any provider name accepted, and InvalidArgument for
// an empty batch, an oversize batch (with the BATCH_TOO_LARGE reason), and a resource
// with no provider or type.
func RunOwnershipSourceConformance(t *testing.T, impl OwnershipSourceServer) {
	t.Helper()
	harness := NewOwnershipSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	runSourceScenarios(t, ownershipSourceScenarios(harness.Client()))
}

// RunOwnershipSourceConformanceWithConnContext runs the ownership source contract checks over an
// existing gRPC client connection without requiring *testing.T.
// It returns ErrNilConnection when conn is nil and the context error when ctx is
// already done; check failures are recorded in the result.
func RunOwnershipSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	scenarios := sourceScenariosToOptional(
		"ResolveOwnership",
		ownershipSourceScenarios(pbc.NewOwnershipSourceServiceClient(conn)),
	)
	return runOptionalScenarios(ctx, TestCategory("ownership_source"), commitmentScenarioTimeout, scenarios)
}

// RunOwnershipSourceConformanceWithConn runs the ownership source contract checks over an
// existing gRPC client connection.
func RunOwnershipSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunOwnershipSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func ownershipSourceScenarios(client pbc.OwnershipSourceServiceClient) []sourceScenario {
	return descriptorSourceScenarios(
		func(ctx context.Context, resources []*pbc.ResourceDescriptor) (*pbc.ResolveOwnershipResponse, error) {
			return client.ResolveOwnership(ctx, &pbc.ResolveOwnershipRequest{Resources: resources})
		},
		func(resources []*pbc.ResourceDescriptor, resp *pbc.ResolveOwnershipResponse) error {
			return ValidateResolveOwnershipResponse(&pbc.ResolveOwnershipRequest{Resources: resources}, resp)
		},
	)
}
