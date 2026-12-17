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

package pluginsdk_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

type parityHandler struct {
	pbcconnect.UnimplementedCostSourceServiceHandler
	pbcconnect.UnimplementedUsageSourceServiceHandler
	pbcconnect.UnimplementedAllocatorServiceHandler
	pbcconnect.UnimplementedSupplementalDatasetServiceHandler
	pbcconnect.UnimplementedRecommendationScorerServiceHandler
	pbcconnect.UnimplementedCostParseServiceHandler
	pbcconnect.UnimplementedSupportLifecycleSourceServiceHandler
	pbcconnect.UnimplementedLicenseEntitlementSourceServiceHandler
	pbcconnect.UnimplementedVulnerabilitySourceServiceHandler
	pbcconnect.UnimplementedPolicySourceServiceHandler
	pbcconnect.UnimplementedCostEventSourceServiceHandler
}

func (parityHandler) GetPluginInfo(context.Context, *pbc.GetPluginInfoRequest) (*pbc.GetPluginInfoResponse, error) {
	return &pbc.GetPluginInfoResponse{Name: "echo-plugin"}, nil
}

func (parityHandler) DryRun(context.Context, *pbc.DryRunRequest) (*pbc.DryRunResponse, error) {
	return &pbc.DryRunResponse{ResourceTypeSupported: true}, nil
}

func (parityHandler) ResolveResourceTypes(
	context.Context, *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	return &pbc.ResolveResourceTypesResponse{
		Mappings: map[string]*pbc.ResourceTypeMapping{"custom:type": {}},
	}, nil
}

func (parityHandler) GetCarbonEmissions(
	context.Context, *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	return &pbc.GetCarbonEmissionsResponse{Records: []*pbc.CarbonEmissionRecord{{Id: "carbon-1"}}}, nil
}

func (parityHandler) GetStats(context.Context, *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error) {
	return &pbc.GetStatsResponse{Warnings: []string{"stats"}}, nil
}

func (parityHandler) Allocate(context.Context, *pbc.AllocateRequest) (*pbc.AllocateResponse, error) {
	return &pbc.AllocateResponse{Warnings: []string{"allocate"}}, nil
}

func (parityHandler) GetContractCommitments(
	context.Context, *pbc.GetContractCommitmentsRequest,
) (*pbc.GetContractCommitmentsResponse, error) {
	return &pbc.GetContractCommitmentsResponse{Commitments: []*pbc.ContractCommitment{{}}}, nil
}

func (parityHandler) GetBillingPeriods(
	context.Context, *pbc.GetBillingPeriodsRequest,
) (*pbc.GetBillingPeriodsResponse, error) {
	return &pbc.GetBillingPeriodsResponse{BillingPeriods: []*pbc.BillingPeriod{{}}}, nil
}

func (parityHandler) GetInvoiceDetails(
	context.Context, *pbc.GetInvoiceDetailsRequest,
) (*pbc.GetInvoiceDetailsResponse, error) {
	return &pbc.GetInvoiceDetailsResponse{InvoiceDetails: []*pbc.InvoiceDetail{{}}}, nil
}

func (parityHandler) ScoreRecommendations(
	context.Context, *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
	return &pbc.ScoreRecommendationsResponse{MaxBatchSize: 7}, nil
}

func (parityHandler) Parse(context.Context, *pbc.ParseRequest) (*pbc.ParseResponse, error) {
	return &pbc.ParseResponse{Warnings: []*pbc.ParseWarning{{Message: "echo"}}}, nil
}

func (parityHandler) GetSupportLifecycles(
	context.Context, *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	return &pbc.GetSupportLifecyclesResponse{Results: []*pbc.SupportLifecycleResult{{}}}, nil
}

func (parityHandler) GetLicenseEntitlements(
	context.Context, *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	return &pbc.GetLicenseEntitlementsResponse{Entitlements: []*pbc.LicenseEntitlement{{}}}, nil
}

func (parityHandler) GetVulnerabilities(
	context.Context, *pbc.GetVulnerabilitiesRequest,
) (*pbc.GetVulnerabilitiesResponse, error) {
	return &pbc.GetVulnerabilitiesResponse{Results: []*pbc.VulnerabilityResult{{}}}, nil
}

func (parityHandler) EvaluatePolicies(
	context.Context, *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	return &pbc.EvaluatePoliciesResponse{Results: []*pbc.PolicyResult{{}}}, nil
}

func (parityHandler) ListCostEvents(
	context.Context, *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	return &pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{{Id: "evt-1"}}}, nil
}

type failingInfoHandler struct {
	pbcconnect.UnimplementedCostSourceServiceHandler
}

func (failingInfoHandler) GetPluginInfo(
	context.Context, *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	return nil, connect.NewError(connect.CodeNotFound, "missing plugin")
}

type pageLog struct {
	mu     sync.Mutex
	tokens []string
	sizes  []int32
}

func (p *pageLog) add(token string, size int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokens = append(p.tokens, token)
	p.sizes = append(p.sizes, size)
}

func (p *pageLog) snapshot() ([]string, []int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	tokens := append([]string(nil), p.tokens...)
	sizes := append([]int32(nil), p.sizes...)
	return tokens, sizes
}

type recommendationPager struct {
	pbcconnect.UnimplementedCostSourceServiceHandler

	log *pageLog
}

func (h recommendationPager) GetRecommendations(
	_ context.Context, req *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	if req.GetPageToken() == "" {
		return &pbc.GetRecommendationsResponse{
			Recommendations: []*pbc.Recommendation{{Id: "a"}},
			NextPageToken:   "%%not-a-number%%",
		}, nil
	}
	if req.GetPageToken() != "%%not-a-number%%" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "token was parsed")
	}
	return &pbc.GetRecommendationsResponse{Recommendations: []*pbc.Recommendation{{Id: "b"}}}, nil
}

type carbonPager struct {
	pbcconnect.UnimplementedCostSourceServiceHandler

	log *pageLog
}

func (h carbonPager) GetCarbonEmissions(
	_ context.Context, req *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	if req.GetPageToken() == "" {
		return &pbc.GetCarbonEmissionsResponse{
			Records:       []*pbc.CarbonEmissionRecord{{Id: "c1"}},
			NextPageToken: "carbon-page",
		}, nil
	}
	return &pbc.GetCarbonEmissionsResponse{Records: []*pbc.CarbonEmissionRecord{{Id: "c2"}}}, nil
}

type commitmentPager struct {
	pbcconnect.UnimplementedSupplementalDatasetServiceHandler

	log *pageLog
}

func (h commitmentPager) GetContractCommitments(
	_ context.Context, req *pbc.GetContractCommitmentsRequest,
) (*pbc.GetContractCommitmentsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	if req.GetPageToken() == "" {
		return &pbc.GetContractCommitmentsResponse{
			Commitments:   []*pbc.ContractCommitment{{}},
			NextPageToken: "commit-2",
		}, nil
	}
	return &pbc.GetContractCommitmentsResponse{Commitments: []*pbc.ContractCommitment{{}}}, nil
}

type billingPager struct {
	pbcconnect.UnimplementedSupplementalDatasetServiceHandler

	log *pageLog
}

func (h billingPager) GetBillingPeriods(
	_ context.Context, req *pbc.GetBillingPeriodsRequest,
) (*pbc.GetBillingPeriodsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	return &pbc.GetBillingPeriodsResponse{BillingPeriods: []*pbc.BillingPeriod{{}}}, nil
}

type invoicePager struct {
	pbcconnect.UnimplementedSupplementalDatasetServiceHandler

	log *pageLog
}

func (h invoicePager) GetInvoiceDetails(
	_ context.Context, req *pbc.GetInvoiceDetailsRequest,
) (*pbc.GetInvoiceDetailsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	return &pbc.GetInvoiceDetailsResponse{InvoiceDetails: []*pbc.InvoiceDetail{{}}}, nil
}

type entitlementPager struct {
	pbcconnect.UnimplementedLicenseEntitlementSourceServiceHandler

	log *pageLog
}

func (h entitlementPager) GetLicenseEntitlements(
	_ context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	h.log.add(req.GetPageToken(), req.GetPageSize())
	return &pbc.GetLicenseEntitlementsResponse{Entitlements: []*pbc.LicenseEntitlement{{}}}, nil
}

func startPluginServer(t *testing.T, register func(*connect.Server), tls bool) *httptest.Server {
	t.Helper()
	rpcServer := connect.NewServer()
	register(rpcServer)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpcServer)
	var server *httptest.Server
	if tls {
		server = httptest.NewUnstartedServer(mux)
		server.EnableHTTP2 = true
		server.StartTLS()
	} else {
		server = httptest.NewServer(mux)
	}
	t.Cleanup(server.Close)
	return server
}

func pluginClient(server *httptest.Server, protocol pluginsdk.Protocol) *pluginsdk.Client {
	httpClient := server.Client()
	httpClient.Timeout = 5 * time.Second
	return pluginsdk.NewClient(pluginsdk.ClientConfig{
		BaseURL:    server.URL,
		Protocol:   protocol,
		HTTPClient: httpClient,
	})
}

func registerParity(server *connect.Server, handler *parityHandler) {
	pbcconnect.RegisterCostSourceServiceHandler(server, handler)
	pbcconnect.RegisterUsageSourceServiceHandler(server, handler)
	pbcconnect.RegisterAllocatorServiceHandler(server, handler)
	pbcconnect.RegisterSupplementalDatasetServiceHandler(server, handler)
	pbcconnect.RegisterRecommendationScorerServiceHandler(server, handler)
	pbcconnect.RegisterCostParseServiceHandler(server, handler)
	pbcconnect.RegisterSupportLifecycleSourceServiceHandler(server, handler)
	pbcconnect.RegisterLicenseEntitlementSourceServiceHandler(server, handler)
	pbcconnect.RegisterVulnerabilitySourceServiceHandler(server, handler)
	pbcconnect.RegisterPolicySourceServiceHandler(server, handler)
	pbcconnect.RegisterCostEventSourceServiceHandler(server, handler)
}

func TestClientServicesRejectNilRequests(t *testing.T) {
	client := pluginsdk.NewConnectClient("http://127.0.0.1:1")
	ctx := context.Background()
	checks := []func() error{
		func() error { _, err := client.GetPluginInfo(ctx, nil); return err },
		func() error { _, err := client.DryRun(ctx, nil); return err },
		func() error { _, err := client.ResolveResourceTypes(ctx, nil); return err },
		func() error { _, err := client.GetCarbonEmissions(ctx, nil); return err },
		func() error { _, err := client.UsageSource().GetStats(ctx, nil); return err },
		func() error { _, err := client.Allocator().Allocate(ctx, nil); return err },
		func() error {
			_, err := client.SupplementalDataset().GetContractCommitments(ctx, nil)
			return err
		},
		func() error { _, err := client.SupplementalDataset().GetBillingPeriods(ctx, nil); return err },
		func() error { _, err := client.SupplementalDataset().GetInvoiceDetails(ctx, nil); return err },
		func() error { _, err := client.RecommendationScorer().ScoreRecommendations(ctx, nil); return err },
		func() error { _, err := client.CostParse().Parse(ctx, nil); return err },
		func() error { _, err := client.SupportLifecycleSource().GetSupportLifecycles(ctx, nil); return err },
		func() error { _, err := client.LicenseEntitlementSource().GetLicenseEntitlements(ctx, nil); return err },
		func() error { _, err := client.VulnerabilitySource().GetVulnerabilities(ctx, nil); return err },
		func() error { _, err := client.PolicySource().EvaluatePolicies(ctx, nil); return err },
		func() error { _, err := client.CostEventSource().ListCostEvents(ctx, nil); return err },
	}
	for _, check := range checks {
		require.EqualError(t, check(), "request cannot be nil")
	}
	assert.False(t, client.IterateRecommendations(ctx, nil).Next())
	require.EqualError(t, client.IterateRecommendations(ctx, nil).Err(), "request cannot be nil")
	require.EqualError(t, client.IterateCarbonEmissions(ctx, nil).Err(), "request cannot be nil")
	require.EqualError(
		t, client.SupplementalDataset().IterateContractCommitments(ctx, nil).Err(), "request cannot be nil",
	)
	require.EqualError(t, client.SupplementalDataset().IterateBillingPeriods(ctx, nil).Err(), "request cannot be nil")
	require.EqualError(t, client.SupplementalDataset().IterateInvoiceDetails(ctx, nil).Err(), "request cannot be nil")
	require.EqualError(
		t,
		client.LicenseEntitlementSource().IterateEntitlements(ctx, nil).Err(),
		"request cannot be nil",
	)
	require.EqualError(
		t,
		client.CostEventSource().IterateCostEvents(ctx, nil).Err(),
		"request cannot be nil",
	)
}

func TestClientServicesShareTransport(t *testing.T) {
	server := startPluginServer(t, func(rpc *connect.Server) {
		registerParity(rpc, &parityHandler{})
	}, false)
	client := pluginClient(server, pluginsdk.ProtocolConnect)
	ctx := context.Background()

	info, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.Equal(t, "echo-plugin", info.GetName())

	dry, err := client.DryRun(ctx, &pbc.DryRunRequest{})
	require.NoError(t, err)
	assert.True(t, dry.GetResourceTypeSupported())

	resolved, err := client.ResolveResourceTypes(ctx, &pbc.ResolveResourceTypesRequest{})
	require.NoError(t, err)
	assert.Contains(t, resolved.GetMappings(), "custom:type")

	carbon, err := client.GetCarbonEmissions(ctx, &pbc.GetCarbonEmissionsRequest{})
	require.NoError(t, err)
	require.Len(t, carbon.GetRecords(), 1)
	assert.Equal(t, "carbon-1", carbon.GetRecords()[0].GetId())

	stats, err := client.UsageSource().GetStats(ctx, &pbc.GetStatsRequest{})
	require.NoError(t, err)
	assert.Equal(t, []string{"stats"}, stats.GetWarnings())

	allocated, err := client.Allocator().Allocate(ctx, &pbc.AllocateRequest{})
	require.NoError(t, err)
	assert.Equal(t, []string{"allocate"}, allocated.GetWarnings())

	commitments, err := client.SupplementalDataset().GetContractCommitments(ctx, &pbc.GetContractCommitmentsRequest{})
	require.NoError(t, err)
	assert.Len(t, commitments.GetCommitments(), 1)

	periods, err := client.SupplementalDataset().GetBillingPeriods(ctx, &pbc.GetBillingPeriodsRequest{})
	require.NoError(t, err)
	assert.Len(t, periods.GetBillingPeriods(), 1)

	invoices, err := client.SupplementalDataset().GetInvoiceDetails(ctx, &pbc.GetInvoiceDetailsRequest{})
	require.NoError(t, err)
	assert.Len(t, invoices.GetInvoiceDetails(), 1)

	scored, err := client.RecommendationScorer().ScoreRecommendations(ctx, &pbc.ScoreRecommendationsRequest{})
	require.NoError(t, err)
	assert.Equal(t, int32(7), scored.GetMaxBatchSize())

	parsed, err := client.CostParse().Parse(ctx, &pbc.ParseRequest{})
	require.NoError(t, err)
	require.Len(t, parsed.GetWarnings(), 1)
	assert.Equal(t, "echo", parsed.GetWarnings()[0].GetMessage())

	lifecycles, err := client.SupportLifecycleSource().GetSupportLifecycles(ctx, &pbc.GetSupportLifecyclesRequest{})
	require.NoError(t, err)
	assert.Len(t, lifecycles.GetResults(), 1)

	entitlements, err := client.LicenseEntitlementSource().
		GetLicenseEntitlements(ctx, &pbc.GetLicenseEntitlementsRequest{})
	require.NoError(t, err)
	assert.Len(t, entitlements.GetEntitlements(), 1)

	vulns, err := client.VulnerabilitySource().GetVulnerabilities(ctx, &pbc.GetVulnerabilitiesRequest{})
	require.NoError(t, err)
	assert.Len(t, vulns.GetResults(), 1)

	policies, err := client.PolicySource().EvaluatePolicies(ctx, &pbc.EvaluatePoliciesRequest{})
	require.NoError(t, err)
	assert.Len(t, policies.GetResults(), 1)

	events, err := client.CostEventSource().ListCostEvents(ctx, &pbc.ListCostEventsRequest{})
	require.NoError(t, err)
	assert.Len(t, events.GetEvents(), 1)
}

func TestClientGetPluginInfoKeepsStatus(t *testing.T) {
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterCostSourceServiceHandler(rpc, failingInfoHandler{})
	}, false)
	client := pluginClient(server, pluginsdk.ProtocolConnect)
	_, err := client.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.Error(t, err)
	require.ErrorContains(t, err, "GetPluginInfo RPC failed")
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

func TestClientServiceCredentialsUseSharedCallContext(t *testing.T) {
	server := startPluginServer(t, func(rpc *connect.Server) {
		registerParity(rpc, &parityHandler{})
	}, false)
	recorder := &headerRecorder{}
	httpClient := server.Client()
	httpClient.Transport = recorder
	httpClient.Timeout = 5 * time.Second
	client := pluginsdk.NewClient(pluginsdk.ClientConfig{
		BaseURL:    server.URL,
		HTTPClient: httpClient,
	})
	creds, err := pluginsdk.NewCredentials(map[string]string{"api_key": "secret"})
	require.NoError(t, err)
	ctx := pluginsdk.WithCredentials(context.Background(), creds)

	_, err = client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	_, err = client.UsageSource().GetStats(ctx, &pbc.GetStatsRequest{})
	require.NoError(t, err)

	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	assert.Equal(t, "secret", recorder.header.Get("X-Finfocus-Credential-Api_key"))
}

func TestIterateRecommendationsKeepsRequestAndOpaqueToken(t *testing.T) {
	log := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterCostSourceServiceHandler(rpc, recommendationPager{log: log})
	}, false)
	client := pluginClient(server, pluginsdk.ProtocolConnect)
	req := &pbc.GetRecommendationsRequest{PageSize: 0, ProjectionPeriod: "monthly"}
	it := client.IterateRecommendations(context.Background(), req)
	var ids []string
	for it.Next() {
		ids = append(ids, it.Record().GetId())
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"a", "b"}, ids)
	assert.Equal(t, int32(0), req.GetPageSize())
	assert.Empty(t, req.GetPageToken())
	assert.Equal(t, "monthly", req.GetProjectionPeriod())
	tokens, sizes := log.snapshot()
	assert.Equal(t, []string{"", "%%not-a-number%%"}, tokens)
	assert.Equal(t, []int32{0, 0}, sizes)
}

func TestIterateCarbonEmissionsKeepsRequest(t *testing.T) {
	log := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterCostSourceServiceHandler(rpc, carbonPager{log: log})
	}, false)
	client := pluginClient(server, pluginsdk.ProtocolConnect)
	req := &pbc.GetCarbonEmissionsRequest{PageSize: 25}
	it := client.IterateCarbonEmissions(context.Background(), req)
	var ids []string
	for it.Next() {
		ids = append(ids, it.Record().GetId())
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"c1", "c2"}, ids)
	assert.Equal(t, int32(25), req.GetPageSize())
	assert.Empty(t, req.GetPageToken())
	tokens, sizes := log.snapshot()
	assert.Equal(t, []string{"", "carbon-page"}, tokens)
	assert.Equal(t, []int32{25, 25}, sizes)
}

func TestIterateContractCommitmentsDefaultsZeroPageSize(t *testing.T) {
	commitLog := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterSupplementalDatasetServiceHandler(rpc, commitmentPager{log: commitLog})
	}, false)
	client := pluginClient(server, pluginsdk.ProtocolConnect)
	commitReq := &pbc.GetContractCommitmentsRequest{}
	commitIt := client.SupplementalDataset().IterateContractCommitments(context.Background(), commitReq)
	count := 0
	for commitIt.Next() {
		count++
	}
	require.NoError(t, commitIt.Err())
	assert.Equal(t, 2, count)
	assert.Equal(t, int32(0), commitReq.GetPageSize())
	assert.Empty(t, commitReq.GetPageToken())
	tokens, sizes := commitLog.snapshot()
	assert.Equal(t, []string{"", "commit-2"}, tokens)
	assert.Equal(t, []int32{pluginsdk.DefaultPageSize, pluginsdk.DefaultPageSize}, sizes)
}

func TestIterateBillingPeriodsDefaultsZeroPageSize(t *testing.T) {
	log := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterSupplementalDatasetServiceHandler(rpc, billingPager{log: log})
	}, false)
	req := &pbc.GetBillingPeriodsRequest{PageSize: -3}
	it := pluginClient(server, pluginsdk.ProtocolConnect).SupplementalDataset().IterateBillingPeriods(
		context.Background(), req,
	)
	require.True(t, it.Next())
	require.False(t, it.Next())
	require.NoError(t, it.Err())
	assert.Equal(t, int32(-3), req.GetPageSize())
	_, sizes := log.snapshot()
	assert.Equal(t, []int32{-3}, sizes)
}

func TestIterateInvoiceDetailsDefaultsZeroPageSize(t *testing.T) {
	log := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterSupplementalDatasetServiceHandler(rpc, invoicePager{log: log})
	}, false)
	req := &pbc.GetInvoiceDetailsRequest{}
	it := pluginClient(server, pluginsdk.ProtocolConnect).SupplementalDataset().IterateInvoiceDetails(
		context.Background(), req,
	)
	require.True(t, it.Next())
	require.False(t, it.Next())
	require.NoError(t, it.Err())
	assert.Equal(t, int32(0), req.GetPageSize())
	_, sizes := log.snapshot()
	assert.Equal(t, []int32{pluginsdk.DefaultPageSize}, sizes)
}

func TestIterateEntitlementsDefaultsZeroPageSize(t *testing.T) {
	log := &pageLog{}
	server := startPluginServer(t, func(rpc *connect.Server) {
		pbcconnect.RegisterLicenseEntitlementSourceServiceHandler(rpc, entitlementPager{log: log})
	}, false)
	req := &pbc.GetLicenseEntitlementsRequest{}
	it := pluginClient(server, pluginsdk.ProtocolConnect).LicenseEntitlementSource().IterateEntitlements(
		context.Background(), req,
	)
	require.True(t, it.Next())
	require.False(t, it.Next())
	require.NoError(t, it.Err())
	assert.Equal(t, int32(0), req.GetPageSize())
	_, sizes := log.snapshot()
	assert.Equal(t, []int32{pluginsdk.DefaultPageSize}, sizes)
}

func TestClientServicesGRPCProtocol(t *testing.T) {
	server := startPluginServer(t, func(rpc *connect.Server) {
		registerParity(rpc, &parityHandler{})
	}, true)
	client := pluginClient(server, pluginsdk.ProtocolGRPC)
	ctx := context.Background()
	info, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.Equal(t, "echo-plugin", info.GetName())
	stats, err := client.UsageSource().GetStats(ctx, &pbc.GetStatsRequest{})
	require.NoError(t, err)
	assert.Equal(t, []string{"stats"}, stats.GetWarnings())
}
