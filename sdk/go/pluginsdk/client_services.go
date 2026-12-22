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

package pluginsdk

import (
	"context"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

// UsageSourceClient calls UsageSourceService on the parent Client's transport.
type UsageSourceClient struct {
	inner pbcconnect.UsageSourceServiceClient
}

// UsageSource returns the usage client that shares this client's transport.
func (c *Client) UsageSource() *UsageSourceClient {
	return &UsageSourceClient{inner: pbcconnect.NewUsageSourceServiceClient(c.rpc)}
}

// GetStats returns pre-integrated usage for workloads and nodes.
func (c *UsageSourceClient) GetStats(
	ctx context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetStats(clientCallContext(ctx), req)
	return finishCall(ctx, "GetStats", resp, err)
}

// AllocatorClient calls AllocatorService on the parent Client's transport.
type AllocatorClient struct {
	inner pbcconnect.AllocatorServiceClient
}

// Allocator returns the allocator client that shares this client's transport.
func (c *Client) Allocator() *AllocatorClient {
	return &AllocatorClient{inner: pbcconnect.NewAllocatorServiceClient(c.rpc)}
}

// Allocate prices usage rows into cost rows for one window.
func (c *AllocatorClient) Allocate(
	ctx context.Context, req *pbc.AllocateRequest,
) (*pbc.AllocateResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.Allocate(clientCallContext(ctx), req)
	return finishCall(ctx, "Allocate", resp, err)
}

// SupplementalDatasetClient calls SupplementalDatasetService on the parent Client's transport.
type SupplementalDatasetClient struct {
	inner pbcconnect.SupplementalDatasetServiceClient
}

// SupplementalDataset returns the supplemental-dataset client that shares this client's transport.
func (c *Client) SupplementalDataset() *SupplementalDatasetClient {
	return &SupplementalDatasetClient{inner: pbcconnect.NewSupplementalDatasetServiceClient(c.rpc)}
}

// GetContractCommitments returns one page of FOCUS contract commitment records.
func (c *SupplementalDatasetClient) GetContractCommitments(
	ctx context.Context, req *pbc.GetContractCommitmentsRequest,
) (*pbc.GetContractCommitmentsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetContractCommitments(clientCallContext(ctx), req)
	return finishCall(ctx, "GetContractCommitments", resp, err)
}

// GetBillingPeriods returns one page of FOCUS billing period records.
func (c *SupplementalDatasetClient) GetBillingPeriods(
	ctx context.Context, req *pbc.GetBillingPeriodsRequest,
) (*pbc.GetBillingPeriodsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetBillingPeriods(clientCallContext(ctx), req)
	return finishCall(ctx, "GetBillingPeriods", resp, err)
}

// GetInvoiceDetails returns one page of FOCUS invoice detail records.
func (c *SupplementalDatasetClient) GetInvoiceDetails(
	ctx context.Context, req *pbc.GetInvoiceDetailsRequest,
) (*pbc.GetInvoiceDetailsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetInvoiceDetails(clientCallContext(ctx), req)
	return finishCall(ctx, "GetInvoiceDetails", resp, err)
}

// GetSkuPrices returns one page of FOCUS SKU price records.
func (c *SupplementalDatasetClient) GetSkuPrices(
	ctx context.Context, req *pbc.GetSkuPricesRequest,
) (*pbc.GetSkuPricesResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetSkuPrices(clientCallContext(ctx), req)
	return finishCall(ctx, "GetSkuPrices", resp, err)
}

// RecommendationScorerClient calls RecommendationScorerService on the parent Client's transport.
type RecommendationScorerClient struct {
	inner pbcconnect.RecommendationScorerServiceClient
}

// RecommendationScorer returns the scorer client that shares this client's transport.
func (c *Client) RecommendationScorer() *RecommendationScorerClient {
	return &RecommendationScorerClient{inner: pbcconnect.NewRecommendationScorerServiceClient(c.rpc)}
}

// ScoreRecommendations rates one batch of recommendations.
func (c *RecommendationScorerClient) ScoreRecommendations(
	ctx context.Context, req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.ScoreRecommendations(clientCallContext(ctx), req)
	return finishCall(ctx, "ScoreRecommendations", resp, err)
}

// CostParseClient calls CostParseService on the parent Client's transport.
type CostParseClient struct {
	inner pbcconnect.CostParseServiceClient
}

// CostParse returns the parse client that shares this client's transport.
func (c *Client) CostParse() *CostParseClient {
	return &CostParseClient{inner: pbcconnect.NewCostParseServiceClient(c.rpc)}
}

// Parse turns untrusted input into priceable resource descriptors.
func (c *CostParseClient) Parse(ctx context.Context, req *pbc.ParseRequest) (*pbc.ParseResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.Parse(clientCallContext(ctx), req)
	return finishCall(ctx, "Parse", resp, err)
}

// SupportLifecycleSourceClient calls SupportLifecycleSourceService on the parent Client's transport.
type SupportLifecycleSourceClient struct {
	inner pbcconnect.SupportLifecycleSourceServiceClient
}

// SupportLifecycleSource returns the lifecycle client that shares this client's transport.
func (c *Client) SupportLifecycleSource() *SupportLifecycleSourceClient {
	return &SupportLifecycleSourceClient{inner: pbcconnect.NewSupportLifecycleSourceServiceClient(c.rpc)}
}

// GetSupportLifecycles returns support dates for one batch of products.
func (c *SupportLifecycleSourceClient) GetSupportLifecycles(
	ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetSupportLifecycles(clientCallContext(ctx), req)
	return finishCall(ctx, "GetSupportLifecycles", resp, err)
}

// LicenseEntitlementSourceClient calls LicenseEntitlementSourceService on the parent Client's transport.
type LicenseEntitlementSourceClient struct {
	inner pbcconnect.LicenseEntitlementSourceServiceClient
}

// LicenseEntitlementSource returns the entitlement client that shares this client's transport.
func (c *Client) LicenseEntitlementSource() *LicenseEntitlementSourceClient {
	return &LicenseEntitlementSourceClient{inner: pbcconnect.NewLicenseEntitlementSourceServiceClient(c.rpc)}
}

// GetLicenseEntitlements returns one page of license entitlements.
func (c *LicenseEntitlementSourceClient) GetLicenseEntitlements(
	ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetLicenseEntitlements(clientCallContext(ctx), req)
	return finishCall(ctx, "GetLicenseEntitlements", resp, err)
}

// VulnerabilitySourceClient calls VulnerabilitySourceService on the parent Client's transport.
type VulnerabilitySourceClient struct {
	inner pbcconnect.VulnerabilitySourceServiceClient
}

// VulnerabilitySource returns the vulnerability client that shares this client's transport.
func (c *Client) VulnerabilitySource() *VulnerabilitySourceClient {
	return &VulnerabilitySourceClient{inner: pbcconnect.NewVulnerabilitySourceServiceClient(c.rpc)}
}

// GetVulnerabilities returns vulnerability counts for one batch of products.
func (c *VulnerabilitySourceClient) GetVulnerabilities(
	ctx context.Context, req *pbc.GetVulnerabilitiesRequest,
) (*pbc.GetVulnerabilitiesResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetVulnerabilities(clientCallContext(ctx), req)
	return finishCall(ctx, "GetVulnerabilities", resp, err)
}

// PolicySourceClient calls PolicySourceService on the parent Client's transport.
type PolicySourceClient struct {
	inner pbcconnect.PolicySourceServiceClient
}

// PolicySource returns the policy client that shares this client's transport.
func (c *Client) PolicySource() *PolicySourceClient {
	return &PolicySourceClient{inner: pbcconnect.NewPolicySourceServiceClient(c.rpc)}
}

// EvaluatePolicies returns rule outcomes for one batch of resources.
func (c *PolicySourceClient) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.EvaluatePolicies(clientCallContext(ctx), req)
	return finishCall(ctx, "EvaluatePolicies", resp, err)
}

// OwnershipSourceClient calls OwnershipSourceService on the parent Client's transport.
type OwnershipSourceClient struct {
	inner pbcconnect.OwnershipSourceServiceClient
}

// OwnershipSource returns the ownership client that shares this client's transport.
func (c *Client) OwnershipSource() *OwnershipSourceClient {
	return &OwnershipSourceClient{inner: pbcconnect.NewOwnershipSourceServiceClient(c.rpc)}
}

// ResolveOwnership returns ownership records for one batch of resources.
func (c *OwnershipSourceClient) ResolveOwnership(
	ctx context.Context, req *pbc.ResolveOwnershipRequest,
) (*pbc.ResolveOwnershipResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.ResolveOwnership(clientCallContext(ctx), req)
	return finishCall(ctx, "ResolveOwnership", resp, err)
}

// UnitMetricSourceClient calls UnitMetricSourceService on the parent Client's transport.
type UnitMetricSourceClient struct {
	inner pbcconnect.UnitMetricSourceServiceClient
}

// UnitMetricSource returns the unit metric client that shares this client's transport.
func (c *Client) UnitMetricSource() *UnitMetricSourceClient {
	return &UnitMetricSourceClient{inner: pbcconnect.NewUnitMetricSourceServiceClient(c.rpc)}
}

// GetUnitMetrics returns raw functional-unit counts for a half-open window.
func (c *UnitMetricSourceClient) GetUnitMetrics(
	ctx context.Context, req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetUnitMetrics(clientCallContext(ctx), req)
	return finishCall(ctx, "GetUnitMetrics", resp, err)
}

// ScopedCostSourceClient calls ScopedCostSourceService on the parent Client's transport.
type ScopedCostSourceClient struct {
	inner pbcconnect.ScopedCostSourceServiceClient
}

// ScopedCostSource returns the scoped cost client that shares this client's transport.
func (c *Client) ScopedCostSource() *ScopedCostSourceClient {
	return &ScopedCostSourceClient{inner: pbcconnect.NewScopedCostSourceServiceClient(c.rpc)}
}

// GetScopedCost returns actual costs and an optional forecast for a half-open window.
func (c *ScopedCostSourceClient) GetScopedCost(
	ctx context.Context, req *pbc.GetScopedCostRequest,
) (*pbc.GetScopedCostResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetScopedCost(clientCallContext(ctx), req)
	return finishCall(ctx, "GetScopedCost", resp, err)
}

// CostEventSourceClient calls CostEventSourceService on the parent Client's transport.
type CostEventSourceClient struct {
	inner pbcconnect.CostEventSourceServiceClient
}

// CostEventSource returns the cost event client that shares this client's transport.
func (c *Client) CostEventSource() *CostEventSourceClient {
	return &CostEventSourceClient{inner: pbcconnect.NewCostEventSourceServiceClient(c.rpc)}
}

// ListCostEvents returns one chronologically ordered page of normalized cost events.
func (c *CostEventSourceClient) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.ListCostEvents(clientCallContext(ctx), req)
	return finishCall(ctx, "ListCostEvents", resp, err)
}
