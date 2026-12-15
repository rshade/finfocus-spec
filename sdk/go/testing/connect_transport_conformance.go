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

package testing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

// costConnectAdapter serves a CostSourceServiceServer on Connect and keeps gRPC status
// codes. Methods the parity pass does not call stay on the embedded unimplemented handler.
type costConnectAdapter struct {
	pbcconnect.UnimplementedCostSourceServiceHandler

	impl pbc.CostSourceServiceServer
}

func (a *costConnectAdapter) Name(ctx context.Context, req *pbc.NameRequest) (*pbc.NameResponse, error) {
	resp, err := a.impl.Name(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) DryRun(ctx context.Context, req *pbc.DryRunRequest) (*pbc.DryRunResponse, error) {
	resp, err := a.impl.DryRun(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) BatchCost(
	ctx context.Context, req *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	resp, err := a.impl.BatchCost(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) ResolveResourceTypes(
	ctx context.Context, req *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	resp, err := a.impl.ResolveResourceTypes(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) GetCarbonEmissions(
	ctx context.Context, req *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	resp, err := a.impl.GetCarbonEmissions(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) DismissRecommendation(
	ctx context.Context, req *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	resp, err := a.impl.DismissRecommendation(ctx, req)
	return resp, statusToConnect(err)
}

func (a *costConnectAdapter) GetRecommendationHistory(
	ctx context.Context, req *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	resp, err := a.impl.GetRecommendationHistory(ctx, req)
	return resp, statusToConnect(err)
}

// RunConnectTransportConformance compares Name and the six optional cost RPCs across
// bufconn gRPC and a Connect handler on an HTTP test server. It compares status codes.
// Dismiss and history use a different disposable id on each transport. This pass is not
// part of RunStandardConformance: a suite check receives only the gRPC harness.
func RunConnectTransportConformance(t *testing.T, impl pbc.CostSourceServiceServer) {
	t.Helper()
	if impl == nil {
		t.Fatal("cost source is nil")
	}
	harness := NewTestHarness(impl)
	harness.Start(t)
	defer harness.Stop()

	web, stop := serveCostConnect(impl)
	defer stop()

	compareTransportName(t, harness.Client(), web)
	compareTransportStatuses(t, harness.Client(), web, harness.SampleResource())
}

func serveCostConnect(impl pbc.CostSourceServiceServer) (pbcconnect.CostSourceServiceClient, func()) {
	mux := http.NewServeMux()
	server := connect.NewServer()
	pbcconnect.RegisterCostSourceServiceHandler(server, &costConnectAdapter{impl: impl})
	connecthttp.Mount(mux, server)
	httpServer := httptest.NewServer(mux)
	client := pbcconnect.NewCostSourceServiceClient(
		connect.NewClient(connecthttp.NewTransport(httpServer.Client(), httpServer.URL)),
	)
	return client, httpServer.Close
}

func compareTransportName(
	t *testing.T,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) {
	t.Helper()
	ctx, cancel := gapCallContext()
	defer cancel()
	grpcResp, grpcErr := grpcClient.Name(ctx, &pbc.NameRequest{})
	webResp, webErr := web.Name(ctx, &pbc.NameRequest{})
	if rpcCode(grpcErr) != rpcCode(webErr) {
		t.Fatalf("Name status grpc=%s connect=%s", rpcCode(grpcErr), rpcCode(webErr))
	}
	if grpcErr != nil || webErr != nil {
		return
	}
	if grpcResp.GetName() == "" || grpcResp.GetName() != webResp.GetName() {
		t.Fatalf("Name grpc=%q connect=%q", grpcResp.GetName(), webResp.GetName())
	}
}

// transportCall holds one RPC on each transport. The gRPC client takes call options
// and the Connect client does not, so the two calls stay as separate functions.
type transportCall struct {
	name string
	grpc func() error
	web  func() error
}

func compareTransportStatuses(
	t *testing.T,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) {
	t.Helper()
	ctx, cancel := gapCallContext()
	defer cancel()
	for _, check := range transportCalls(ctx, grpcClient, web, resource) {
		t.Run(check.name, func(t *testing.T) {
			grpcCode := rpcCode(check.grpc())
			webCode := rpcCode(check.web())
			if grpcCode != webCode {
				t.Errorf("%s status grpc=%s connect=%s", check.name, grpcCode, webCode)
			}
		})
	}
}

func transportCalls(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) []transportCall {
	return []transportCall{
		dryRunTransportCall(ctx, grpcClient, web, resource),
		batchTransportCall(ctx, grpcClient, web, resource),
		resolveTransportCall(ctx, grpcClient, web),
		carbonTransportCall(ctx, grpcClient, web),
		dismissTransportCall(ctx, grpcClient, web),
		historyTransportCall(ctx, grpcClient, web),
	}
}

func dryRunTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) transportCall {
	req := func() *pbc.DryRunRequest {
		return &pbc.DryRunRequest{Resource: proto.CloneOf(resource)}
	}
	return transportCall{
		name: MethodDryRun,
		grpc: func() error {
			_, err := grpcClient.DryRun(ctx, req())
			return err
		},
		web: func() error {
			_, err := web.DryRun(ctx, req())
			return err
		},
	}
}

func batchTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) transportCall {
	req := func() *pbc.BatchCostRequest {
		return &pbc.BatchCostRequest{
			Resources: []*pbc.ResourceDescriptor{proto.CloneOf(resource)},
			QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		}
	}
	return transportCall{
		name: MethodBatchCost,
		grpc: func() error {
			_, err := grpcClient.BatchCost(ctx, req())
			return err
		},
		web: func() error {
			_, err := web.BatchCost(ctx, req())
			return err
		},
	}
}

func resolveTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	req := func() *pbc.ResolveResourceTypesRequest {
		return &pbc.ResolveResourceTypesRequest{
			SourceFormat: pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM,
			SourceTypes:  []string{conformanceSourceType},
		}
	}
	return transportCall{
		name: MethodResolveResourceTypes,
		grpc: func() error {
			_, err := grpcClient.ResolveResourceTypes(ctx, req())
			return err
		},
		web: func() error {
			_, err := web.ResolveResourceTypes(ctx, req())
			return err
		},
	}
}

func carbonTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodGetCarbonEmissions,
		grpc: func() error {
			_, err := grpcClient.GetCarbonEmissions(ctx, carbonConformanceRequest())
			return err
		},
		web: func() error {
			_, err := web.GetCarbonEmissions(ctx, carbonConformanceRequest())
			return err
		},
	}
}

func dismissTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodDismissRecommendation,
		grpc: func() error {
			_, err := grpcClient.DismissRecommendation(ctx, &pbc.DismissRecommendationRequest{
				RecommendationId: disposableDismissID + "-grpc",
			})
			return err
		},
		web: func() error {
			_, err := web.DismissRecommendation(ctx, &pbc.DismissRecommendationRequest{
				RecommendationId: disposableDismissID + "-connect",
			})
			return err
		},
	}
}

func historyTransportCall(
	ctx context.Context,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodGetRecommendationHistory,
		grpc: func() error {
			_, err := grpcClient.GetRecommendationHistory(ctx, &pbc.GetRecommendationHistoryRequest{
				RecommendationId: disposableRecommendationID + "-grpc",
			})
			return err
		},
		web: func() error {
			_, err := web.GetRecommendationHistory(ctx, &pbc.GetRecommendationHistoryRequest{
				RecommendationId: disposableRecommendationID + "-connect",
			})
			return err
		},
	}
}
