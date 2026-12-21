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

	"google.golang.org/grpc"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// RunAllocatorScenariosForTest exposes the allocator conformance scenario
// runner to external tests, so broken allocators can be asserted to fail
// specific scenarios without a fake *testing.T.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var RunAllocatorScenariosForTest = runAllocatorScenarios

// RunContractCommitmentScenariosForTest exposes the contract commitment
// conformance scenario runner, so broken sources can be asserted to fail
// specific scenarios without a fake *testing.T.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var RunContractCommitmentScenariosForTest = runContractCommitmentScenarios

// CopiedVocabularyForTest returns the row kinds and metric names this package
// copies from pluginsdk (which it cannot import), in a fixed order, so an
// external drift test can compare them with the pluginsdk constants.
func CopiedVocabularyForTest() []string {
	return []string{
		kindWorkload, kindIdle, kindCluster,
		metricCPURequest, metricMemRequest, metricCPUAllocatable, metricMemAllocatable,
	}
}

// RunUsageScenariosForTest runs the usage scenarios against a gRPC client. External
// tests use it to assert that a broken source fails a named scenario without a fake
// *testing.T.
func RunUsageScenariosForTest(ctx context.Context, client pbc.UsageSourceServiceClient) map[string]error {
	return runUsageScenarios(ctx, grpcStats(client))
}

// CompareTransportCallsForTest runs one gRPC call and one Connect call the way the
// Connect pass does: a new timeout for each call, and ctx.Err read before cancel.
// A cancelled or expired context fails even when the status codes match.
func CompareTransportCallsForTest(
	newCtx func() (context.Context, context.CancelFunc),
	name string,
	grpcCall, webCall func(context.Context) error,
) error {
	return compareTransportCalls(newCtx, name, grpcCall, webCall)
}

// RunScorerScenariosForTest exposes the scorer conformance scenario runner,
// so broken scorers can be asserted to fail specific scenarios without a fake
// *testing.T.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var RunScorerScenariosForTest = runScorerScenarios

// RunScorerAdvertisedLimitsForTest exposes the advertised_limits scenario.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var RunScorerAdvertisedLimitsForTest = scorerCheckAdvertisedLimits

// RunScorerServedLimitsForTest exposes the advertised_limits scenario for a
// scorer that serves GetPluginInfo.
func RunScorerServedLimitsForTest(
	ctx context.Context, client pbc.RecommendationScorerServiceClient,
	server interface {
		GetPluginInfo(context.Context, *pbc.GetPluginInfoRequest) (*pbc.GetPluginInfoResponse, error)
	},
) error {
	return scorerCheckServedLimits(ctx, client, server)
}

// FindDuplicateForTest exposes the shared duplicate-key scan to external tests.
func FindDuplicateForTest[T any, K comparable](list []T, key func(T) K) (int, int, bool) {
	return findDuplicate(list, key)
}

// PairwiseDuplicateLimitForTest is the largest list findDuplicate scans pairwise.
const PairwiseDuplicateLimitForTest = pairwiseDuplicateLimit

// BillingPeriodIdentityForTest exposes the billing-period duplicate key.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var BillingPeriodIdentityForTest = billingPeriodIdentity

// SetSampleResourceForTest sets the descriptor a harness hands to checks, as
// ConformanceSuite does, so external tests can run one check provider-neutrally.
func SetSampleResourceForTest(h *TestHarness, resource *pbc.ResourceDescriptor) {
	h.sampleResource = resource
}

// SetBillingModeHintForTest sets the billing mode the supported_resources check
// compares with an advertised list. An empty mode leaves that list unjudged.
func SetBillingModeHintForTest(h *TestHarness, mode string) {
	h.billingModeHint = mode
}

// CheckConnForTest exposes the nil-connection rule every *WithConn runner applies.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var CheckConnForTest = checkConn

// The Register*ForTest functions serve an implementation on any gRPC server through the
// adapter its in-process harness uses, so TCP tests need no adapters of their own.

func RegisterAllocatorForTest(s *grpc.Server, impl AllocateServer) {
	pbc.RegisterAllocatorServiceServer(s, &allocateAdapter{impl: impl})
}

func RegisterScorerForTest(s *grpc.Server, impl ScoreServer) {
	pbc.RegisterRecommendationScorerServiceServer(s, &scoreAdapter{impl: impl})
}

func RegisterCostParseForTest(s *grpc.Server, impl ParseServer) {
	pbc.RegisterCostParseServiceServer(s, &parseAdapter{impl: impl})
}

func RegisterPolicySourceForTest(s *grpc.Server, impl PolicySourceServer) {
	pbc.RegisterPolicySourceServiceServer(s, &policySourceAdapter{impl: impl})
}

func RegisterCostEventSourceForTest(s *grpc.Server, impl CostEventSourceServer) {
	pbc.RegisterCostEventSourceServiceServer(s, &costEventSourceAdapter{impl: impl})
}

func RegisterLicenseEntitlementSourceForTest(s *grpc.Server, impl LicenseEntitlementSourceServer) {
	pbc.RegisterLicenseEntitlementSourceServiceServer(s, &licenseEntitlementSourceAdapter{impl: impl})
}

func RegisterSupportLifecycleSourceForTest(s *grpc.Server, impl SupportLifecycleSourceServer) {
	pbc.RegisterSupportLifecycleSourceServiceServer(s, &supportLifecycleSourceAdapter{impl: impl})
}

func RegisterVulnerabilitySourceForTest(s *grpc.Server, impl VulnerabilitySourceServer) {
	pbc.RegisterVulnerabilitySourceServiceServer(s, &vulnerabilitySourceAdapter{impl: impl})
}

// ReportOptionalConformanceForTest exposes how the *testing.T runners report a result.
//
//nolint:gochecknoglobals // Test-only export of an unexported function.
var ReportOptionalConformanceForTest = reportOptionalConformance
