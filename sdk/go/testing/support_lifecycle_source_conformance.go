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

package testing //nolint:dupl // Each service needs its own generated adapter; the runners are parallel by design.

import (
	"context"
	"testing"

	"google.golang.org/grpc"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// SupportLifecycleSourceServer is satisfied by any type with GetSupportLifecycles,
// including MockSupportLifecycleSource and pluginsdk plugins that implement
// SupportLifecycleSourceProvider.
type SupportLifecycleSourceServer interface {
	GetSupportLifecycles(ctx context.Context, req *pbc.GetSupportLifecyclesRequest) (
		*pbc.GetSupportLifecyclesResponse, error)
}

// lifecycleCoverageAdvertiser is implemented by a source that advertises the
// supported_lifecycle map a plugin would publish in GetPluginInfo.
type lifecycleCoverageAdvertiser interface {
	SupportedLifecycle() map[string]*pbc.ProviderResources
}

type supportLifecycleSourceAdapter struct {
	pbc.UnimplementedSupportLifecycleSourceServiceServer

	impl SupportLifecycleSourceServer
}

func (a *supportLifecycleSourceAdapter) GetSupportLifecycles(
	ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	return a.impl.GetSupportLifecycles(ctx, req)
}

// SupportLifecycleSourceHarness serves a SupportLifecycleSourceServer as
// SupportLifecycleSourceService over an in-memory bufconn.
type SupportLifecycleSourceHarness struct {
	bufconnHarness[pbc.SupportLifecycleSourceServiceClient]
}

// NewSupportLifecycleSourceHarness creates a harness serving impl as
// SupportLifecycleSourceService.
func NewSupportLifecycleSourceHarness(impl SupportLifecycleSourceServer) *SupportLifecycleSourceHarness {
	return &SupportLifecycleSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterSupportLifecycleSourceServiceServer(s, &supportLifecycleSourceAdapter{impl: impl})
	}, pbc.NewSupportLifecycleSourceServiceClient)}
}

// Client returns the SupportLifecycleSourceService client; call Start first.
func (h *SupportLifecycleSourceHarness) Client() pbc.SupportLifecycleSourceServiceClient {
	return h.client
}

// RunSupportLifecycleSourceConformance serves impl over a SupportLifecycleSourceHarness
// and runs the source scenarios as subtests. The scenarios check the source's
// answers, not its data: results align one to one with items, an unknown product is
// a normal answer, an empty or oversize batch is InvalidArgument with the
// BATCH_TOO_LARGE reason, and a source that advertises a supported_lifecycle map
// advertises a valid one. They pass for a source that knows no products.
func RunSupportLifecycleSourceConformance(t *testing.T, impl SupportLifecycleSourceServer) {
	t.Helper()
	harness := NewSupportLifecycleSourceHarness(impl)
	runSourceConformance(t, &harness.bufconnHarness,
		sendSupportLifecycles, checkSupportLifecycles)

	if advertiser, ok := impl.(lifecycleCoverageAdvertiser); ok {
		t.Run(sourceScenarioCoverageMapValid, func(t *testing.T) {
			if err := ValidateSupportedLifecycle(advertiser.SupportedLifecycle()); err != nil {
				t.Error(err)
			}
		})
	}
}

// RunSupportLifecycleSourceConformanceWithConnContext runs the support lifecycle source
// scenarios over an existing gRPC client connection without requiring *testing.T.
// It returns ErrNilConnection when conn is nil and the context error when ctx is
// already done; check failures are recorded in the result.
func RunSupportLifecycleSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	client := pbc.NewSupportLifecycleSourceServiceClient(conn)
	scenarios := sourceScenariosToOptional("GetSupportLifecycles", sourceConformanceScenarios(
		func(scCtx context.Context, items []*pbc.ProductLookup) (*pbc.GetSupportLifecyclesResponse, error) {
			return sendSupportLifecycles(scCtx, client, items)
		},
		checkSupportLifecycles,
	))
	scenarios = append(scenarios, servedCoverageScenario(
		conn,
		"GetSupportLifecycles",
		(*pbc.GetPluginInfoResponse).GetSupportedLifecycle,
		ValidateSupportedLifecycle,
	))
	return runOptionalScenarios(
		ctx,
		TestCategory("support_lifecycle_source"),
		commitmentScenarioTimeout,
		scenarios,
	)
}

// RunSupportLifecycleSourceConformanceWithConn runs the support lifecycle source
// scenarios over an existing gRPC client connection.
func RunSupportLifecycleSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunSupportLifecycleSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func sendSupportLifecycles(
	ctx context.Context, client pbc.SupportLifecycleSourceServiceClient, items []*pbc.ProductLookup,
) (*pbc.GetSupportLifecyclesResponse, error) {
	return client.GetSupportLifecycles(ctx, &pbc.GetSupportLifecyclesRequest{Items: items})
}

func checkSupportLifecycles(items []*pbc.ProductLookup, resp *pbc.GetSupportLifecyclesResponse) error {
	return ValidateGetSupportLifecyclesResponse(&pbc.GetSupportLifecyclesRequest{Items: items}, resp)
}
