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
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/grpc/codes"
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
// bufconn gRPC and a Connect handler on an HTTP test server. Each gRPC call and each
// Connect call has its own timeout. A cancelled or expired local context fails the pass
// even when the status codes match. Each dismiss call uses its own high-entropy id,
// chosen once for that call. History keeps a disposable id with a transport suffix.
// Run this pass on an isolated test plugin. It is not part of RunStandardConformance:
// a suite check receives only the gRPC harness.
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

// transportObservation is one call's status and the context that call actually used.
type transportObservation struct {
	code   codes.Code
	err    error
	ctxErr error
}

// observeTransport reads ctx.Err before cancel. Cancel makes a finished call look cancelled.
func observeTransport(
	newCtx func() (context.Context, context.CancelFunc),
	call func(context.Context) error,
) transportObservation {
	ctx, cancel := newCtx()
	err := call(ctx)
	ctxErr := ctx.Err()
	cancel()
	return transportObservation{code: rpcCode(err), err: err, ctxErr: ctxErr}
}

func observePair(
	newCtx func() (context.Context, context.CancelFunc),
	name string,
	grpcCall, webCall func(context.Context) error,
) (transportObservation, transportObservation, error) {
	grpcObs := observeTransport(newCtx, grpcCall)
	webObs := observeTransport(newCtx, webCall)
	return grpcObs, webObs, transportPairError(name, grpcObs, webObs)
}

// transportPairError reports a cancelled or expired local context even when the status codes match.
func transportPairError(name string, grpcObs, webObs transportObservation) error {
	if grpcObs.ctxErr != nil || webObs.ctxErr != nil {
		return fmt.Errorf("%s local context grpc=%s connect=%s",
			name, contextText(grpcObs.ctxErr), contextText(webObs.ctxErr))
	}
	if grpcObs.code != webObs.code {
		return fmt.Errorf("%s status grpc=%s connect=%s", name, grpcObs.code, webObs.code)
	}
	return nil
}

func contextText(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}

func compareTransportCalls(
	newCtx func() (context.Context, context.CancelFunc),
	name string,
	grpcCall, webCall func(context.Context) error,
) error {
	_, _, err := observePair(newCtx, name, grpcCall, webCall)
	return err
}

func compareTransportName(
	t *testing.T,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) {
	t.Helper()
	var grpcResp, webResp *pbc.NameResponse
	grpcObs, webObs, err := observePair(gapCallContext, "Name",
		func(ctx context.Context) error {
			var callErr error
			grpcResp, callErr = grpcClient.Name(ctx, &pbc.NameRequest{})
			return callErr
		},
		func(ctx context.Context) error {
			var callErr error
			webResp, callErr = web.Name(ctx, &pbc.NameRequest{})
			return callErr
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if grpcObs.err != nil || webObs.err != nil {
		return
	}
	if grpcResp.GetName() == "" || grpcResp.GetName() != webResp.GetName() {
		t.Fatalf("Name grpc=%q connect=%q", grpcResp.GetName(), webResp.GetName())
	}
}

// transportCall holds one RPC on each transport. The gRPC client takes call options
// and the Connect client does not, so the two calls stay as separate functions.
// Each function receives the context for that one call.
type transportCall struct {
	name string
	grpc func(context.Context) error
	web  func(context.Context) error
}

func compareTransportStatuses(
	t *testing.T,
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) {
	t.Helper()
	for _, check := range transportCalls(grpcClient, web, resource) {
		t.Run(check.name, func(t *testing.T) {
			err := compareTransportCalls(gapCallContext, check.name, check.grpc, check.web)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func transportCalls(
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) []transportCall {
	return []transportCall{
		dryRunTransportCall(grpcClient, web, resource),
		batchTransportCall(grpcClient, web, resource),
		resolveTransportCall(grpcClient, web),
		carbonTransportCall(grpcClient, web),
		dismissTransportCall(grpcClient, web),
		historyTransportCall(grpcClient, web),
	}
}

func dryRunTransportCall(
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
	resource *pbc.ResourceDescriptor,
) transportCall {
	req := func() *pbc.DryRunRequest {
		return &pbc.DryRunRequest{Resource: proto.CloneOf(resource)}
	}
	return transportCall{
		name: MethodDryRun,
		grpc: func(ctx context.Context) error {
			_, err := grpcClient.DryRun(ctx, req())
			return err
		},
		web: func(ctx context.Context) error {
			_, err := web.DryRun(ctx, req())
			return err
		},
	}
}

func batchTransportCall(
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
		grpc: func(ctx context.Context) error {
			_, err := grpcClient.BatchCost(ctx, req())
			return err
		},
		web: func(ctx context.Context) error {
			_, err := web.BatchCost(ctx, req())
			return err
		},
	}
}

func resolveTransportCall(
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
		grpc: func(ctx context.Context) error {
			_, err := grpcClient.ResolveResourceTypes(ctx, req())
			return err
		},
		web: func(ctx context.Context) error {
			_, err := web.ResolveResourceTypes(ctx, req())
			return err
		},
	}
}

func carbonTransportCall(
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodGetCarbonEmissions,
		grpc: func(ctx context.Context) error {
			_, err := grpcClient.GetCarbonEmissions(ctx, carbonConformanceRequest())
			return err
		},
		web: func(ctx context.Context) error {
			_, err := web.GetCarbonEmissions(ctx, carbonConformanceRequest())
			return err
		},
	}
}

func dismissTransportCall(
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodDismissRecommendation,
		grpc: func(ctx context.Context) error {
			id := dismissProbeID()
			resp, err := grpcClient.DismissRecommendation(ctx, &pbc.DismissRecommendationRequest{
				RecommendationId: id,
			})
			return dismissEchoResult(resp, id, err)
		},
		web: func(ctx context.Context) error {
			id := dismissProbeID()
			resp, err := web.DismissRecommendation(ctx, &pbc.DismissRecommendationRequest{
				RecommendationId: id,
			})
			return dismissEchoResult(resp, id, err)
		},
	}
}

// dismissEchoResult compares the echo with the id sent on this call. A status
// error is returned unchanged so the transport comparison still sees that code.
func dismissEchoResult(resp *pbc.DismissRecommendationResponse, id string, err error) error {
	if err != nil {
		return err
	}
	if resp.GetSuccess() && resp.GetRecommendationId() != id {
		return fmt.Errorf("dismiss echoed %q", resp.GetRecommendationId())
	}
	return nil
}

func historyTransportCall(
	grpcClient pbc.CostSourceServiceClient,
	web pbcconnect.CostSourceServiceClient,
) transportCall {
	return transportCall{
		name: MethodGetRecommendationHistory,
		grpc: func(ctx context.Context) error {
			_, err := grpcClient.GetRecommendationHistory(ctx, &pbc.GetRecommendationHistoryRequest{
				RecommendationId: disposableRecommendationID + "-grpc",
			})
			return err
		},
		web: func(ctx context.Context) error {
			_, err := web.GetRecommendationHistory(ctx, &pbc.GetRecommendationHistoryRequest{
				RecommendationId: disposableRecommendationID + "-connect",
			})
			return err
		},
	}
}
