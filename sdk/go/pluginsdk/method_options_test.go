package pluginsdk_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// writeRPCs change plugin or host state and stay IDEMPOTENCY_UNKNOWN.
func writeRPCs() map[string]bool {
	return map[string]bool{
		"DismissRecommendation": true,
		"InstallPlugin":         true,
		"UpdatePlugin":          true,
		"RemovePlugin":          true,
	}
}

// unscopedRPCs are served by every plugin or by the registry, so no capability gates them.
func unscopedRPCs() map[string]bool {
	return map[string]bool{
		"Name": true, "Supports": true, "GetPluginInfo": true,
		"HealthCheck": true, "GetMetrics": true, "GetServiceLevelIndicators": true,
		"DiscoverPlugins": true, "GetPluginManifest": true, "ValidatePlugin": true, "InstallPlugin": true,
		"UpdatePlugin": true, "RemovePlugin": true, "ListInstalledPlugins": true, "CheckPluginHealth": true,
	}
}

// capabilityProviders ties each capability annotation to the interface inferCapabilities checks.
type providerRow struct {
	capability pbc.PluginCapability
	provider   reflect.Type
	rpcs       []string
}

func capabilityProviders() []providerRow {
	return []providerRow{
		{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS, reflect.TypeFor[pluginsdk.Plugin](),
			[]string{"GetProjectedCost"}},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS,
			reflect.TypeFor[pluginsdk.Plugin](),
			[]string{"GetActualCost"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_PRICING_SPEC,
			reflect.TypeFor[pluginsdk.Plugin](),
			[]string{"GetPricingSpec"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_ESTIMATE_COST,
			reflect.TypeFor[pluginsdk.Plugin](),
			[]string{"EstimateCost"},
		},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATIONS, reflect.TypeFor[pluginsdk.RecommendationsProvider](),
			[]string{"GetRecommendations"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY,
			reflect.TypeFor[pluginsdk.RecommendationHistoryProvider](), []string{"GetRecommendationHistory"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS, reflect.TypeFor[pluginsdk.DismissProvider](),
			[]string{"DismissRecommendation"}},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_BUDGETS,
			reflect.TypeFor[pluginsdk.BudgetsProvider](),
			[]string{"GetBudgets"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN,
			reflect.TypeFor[pluginsdk.DryRunHandler](),
			[]string{"DryRun"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_BATCH_COST,
			reflect.TypeFor[pluginsdk.BatchCostHandler](),
			[]string{"BatchCost"},
		},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES,
			reflect.TypeFor[pluginsdk.ResolveResourceTypesProvider](), []string{"ResolveResourceTypes"}},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_HISTORICAL_CARBON,
			reflect.TypeFor[pluginsdk.HistoricalCarbonProvider](),
			[]string{"GetCarbonEmissions"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_USAGE_STATS,
			reflect.TypeFor[pluginsdk.UsageSourceProvider](),
			[]string{"GetStats"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_ALLOCATION,
			reflect.TypeFor[pluginsdk.AllocatorProvider](),
			[]string{"Allocate"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS,
			reflect.TypeFor[pluginsdk.ContractCommitmentProvider](),
			[]string{"GetContractCommitments"},
		},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_INVOICE_DATA, reflect.TypeFor[pluginsdk.InvoiceDatasetProvider](),
			[]string{"GetBillingPeriods", "GetInvoiceDetails"}},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_SKU_PRICES,
			reflect.TypeFor[pluginsdk.SkuPriceProvider](),
			[]string{"GetSkuPrices"},
		},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_SCORING,
			reflect.TypeFor[pluginsdk.RecommendationScorerProvider](), []string{"ScoreRecommendations"}},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE,
			reflect.TypeFor[pluginsdk.CostParseProvider](),
			[]string{"Parse"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE,
			reflect.TypeFor[pluginsdk.SupportLifecycleSourceProvider](),
			[]string{"GetSupportLifecycles"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS,
			reflect.TypeFor[pluginsdk.LicenseEntitlementProvider](),
			[]string{"GetLicenseEntitlements"},
		},
		{
			pbc.PluginCapability_PLUGIN_CAPABILITY_VULNERABILITY_SOURCE,
			reflect.TypeFor[pluginsdk.VulnerabilitySourceProvider](),
			[]string{"GetVulnerabilities"},
		},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE, reflect.TypeFor[pluginsdk.PolicySourceProvider](),
			[]string{"EvaluatePolicies"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_OWNERSHIP_SOURCE, reflect.TypeFor[pluginsdk.OwnershipSourceProvider](),
			[]string{"ResolveOwnership"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE,
			reflect.TypeFor[pluginsdk.UnitMetricSourceProvider](), []string{"GetUnitMetrics"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_SCOPED_COST_SOURCE,
			reflect.TypeFor[pluginsdk.ScopedCostSourceProvider](), []string{"GetScopedCost"}},
		{pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE, reflect.TypeFor[pluginsdk.CostEventSourceProvider](),
			[]string{"ListCostEvents"}},
	}
}

func finfocusMethods(t *testing.T) []protoreflect.MethodDescriptor {
	t.Helper()
	var methods []protoreflect.MethodDescriptor
	protoregistry.GlobalFiles.RangeFilesByPackage("finfocus.v1", func(file protoreflect.FileDescriptor) bool {
		for i := range file.Services().Len() {
			service := file.Services().Get(i)
			for j := range service.Methods().Len() {
				methods = append(methods, service.Methods().Get(j))
			}
		}
		return true
	})
	require.NotEmpty(t, methods)
	return methods
}

func TestMethodIdempotencyLevels(t *testing.T) {
	writes := writeRPCs()
	for _, method := range finfocusMethods(t) {
		want := descriptorpb.MethodOptions_IDEMPOTENT
		if writes[string(method.Name())] {
			want = descriptorpb.MethodOptions_IDEMPOTENCY_UNKNOWN
		}
		got := method.Options().(*descriptorpb.MethodOptions).GetIdempotencyLevel()
		assert.Equal(t, want, got, method.FullName())
	}
}

func TestMethodCapabilitiesMatchProviders(t *testing.T) {
	want := make(map[string]pbc.PluginCapability)
	for _, row := range capabilityProviders() {
		for _, rpc := range row.rpcs {
			_, direct := row.provider.MethodByName(rpc)
			_, handler := row.provider.MethodByName("Handle" + rpc)
			assert.True(t, direct || handler, "%s does not declare %s", row.provider, rpc)
			want[rpc] = row.capability
		}
	}
	seen := make(map[string]bool)
	unscoped := unscopedRPCs()
	for _, method := range finfocusMethods(t) {
		name := string(method.Name())
		seen[name] = true
		got := proto.GetExtension(method.Options(), pbc.E_Capability).(pbc.PluginCapability)
		if unscoped[name] {
			assert.Equal(t, pbc.PluginCapability_PLUGIN_CAPABILITY_UNSPECIFIED, got, method.FullName())
			continue
		}
		require.Contains(t, want, name, "%s needs a capability annotation and a capabilityProviders row",
			method.FullName())
		assert.Equal(t, want[name], got, method.FullName())
	}
	for rpc := range want {
		assert.True(t, seen[rpc], "capabilityProviders lists unknown RPC %s", rpc)
	}
}
