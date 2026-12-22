package pluginsdk

import (
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// capabilityTrue is the string value used for enabled capabilities in legacy metadata.
const capabilityTrue = "true"

// legacyCapabilityNames maps PluginCapability enums to their legacy string names.
// This map is the single source of truth for enum-to-legacy conversions.
//
// Exhaustive Nolint Rationale:
// This map intentionally excludes PLUGIN_CAPABILITY_UNSPECIFIED (value 0) because
// it is the protobuf default sentinel value, not a real capability. All other
// PluginCapability values (1-26) MUST be included in this map.
//
// When adding new capabilities to the proto definition:
// 1. Add a corresponding entry to this map with a "supports_" prefix
// 2. Update IsValidCapability bounds in plugin_info.go (maxValidCapability constant)
// 3. Add capability inference in inferCapabilities() if auto-detectable
//
//nolint:exhaustive,gochecknoglobals // UNSPECIFIED intentionally excluded (protobuf default)
var legacyCapabilityNames = map[pbc.PluginCapability]string{
	pbc.PluginCapability_PLUGIN_CAPABILITY_HISTORICAL_CARBON:       "supports_historical_carbon",
	pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATIONS:         "supports_recommendations",
	pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN:                 "supports_dry_run",
	pbc.PluginCapability_PLUGIN_CAPABILITY_BUDGETS:                 "supports_budgets",
	pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS: "supports_dismiss_recommendations",
	pbc.PluginCapability_PLUGIN_CAPABILITY_BATCH_COST:              "supports_batch_cost",
	pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS:         "supports_projected_costs",
	pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS:            "supports_actual_costs",
	pbc.PluginCapability_PLUGIN_CAPABILITY_PRICING_SPEC:            "supports_pricing_spec",
	pbc.PluginCapability_PLUGIN_CAPABILITY_ESTIMATE_COST:           "supports_estimate_cost",
	pbc.PluginCapability_PLUGIN_CAPABILITY_CARBON:                  "supports_carbon",
	pbc.PluginCapability_PLUGIN_CAPABILITY_ENERGY:                  "supports_energy",
	pbc.PluginCapability_PLUGIN_CAPABILITY_WATER:                   "supports_water",
	pbc.PluginCapability_PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES:  "supports_resolve_resource_types",
	pbc.PluginCapability_PLUGIN_CAPABILITY_USAGE_STATS:             "supports_usage_stats",
	pbc.PluginCapability_PLUGIN_CAPABILITY_ALLOCATION:              "supports_allocation",
	pbc.PluginCapability_PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS:    "supports_contract_commitments",
	pbc.PluginCapability_PLUGIN_CAPABILITY_INVOICE_DATA:            "supports_invoice_data",
	pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_SCORING:  "supports_recommendation_scoring",
	pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE:              "supports_cost_parse",
	pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE:        "supports_lifecycle_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS:    "supports_license_entitlements",
	pbc.PluginCapability_PLUGIN_CAPABILITY_VULNERABILITY_SOURCE:    "supports_vulnerability_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE:           "supports_policy_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_OWNERSHIP_SOURCE:        "supports_ownership_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_SKU_PRICES:              "supports_sku_prices",
	pbc.PluginCapability_PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE:      "supports_unit_metric_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_SCOPED_COST_SOURCE:      "supports_scoped_cost_source",
	pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY:  "supports_recommendation_history",
	pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE:       "supports_cost_event_source",
}

// CapabilityToLegacyName converts a PluginCapability enum to its legacy string name.
// Returns empty string if the capability has no legacy equivalent.
func CapabilityToLegacyName(capability pbc.PluginCapability) string {
	return legacyCapabilityNames[capability]
}

// CapabilitiesToLegacyMetadata converts a slice of PluginCapability values into a
// legacy metadata map. For each capability that has a legacy name, the returned
// map contains an entry with that name set to "true". Capabilities without a
// legacy mapping (including invalid enum values) are omitted, and conversion
// warnings are discarded.
//
// Deprecated: Use [CapabilitiesToLegacyMetadataWithWarnings] to obtain both the
// metadata and conversion warnings. This function will be removed in v1.0.
func CapabilitiesToLegacyMetadata(capabilities []pbc.PluginCapability) map[string]string {
	metadata, _ := CapabilitiesToLegacyMetadataWithWarnings(capabilities)
	return metadata
}

// CapabilityConversionWarning represents a warning about unmapped capabilities.
type CapabilityConversionWarning struct {
	Capability pbc.PluginCapability
	Reason     string
}

// CapabilitiesToLegacyMetadataWithWarnings converts capabilities and reports unmapped ones.
// Use this when you need to log warnings about capabilities that cannot be represented
// in the legacy format.
func CapabilitiesToLegacyMetadataWithWarnings(
	capabilities []pbc.PluginCapability,
) (map[string]string, []CapabilityConversionWarning) {
	if len(capabilities) == 0 {
		return nil, nil
	}
	metadata := make(map[string]string, len(capabilities))
	var warnings []CapabilityConversionWarning
	for _, capability := range capabilities {
		if name := CapabilityToLegacyName(capability); name != "" {
			metadata[name] = capabilityTrue
		} else if capability != pbc.PluginCapability_PLUGIN_CAPABILITY_UNSPECIFIED {
			// Capability has no legacy mapping - this indicates either:
			// 1. An invalid enum value (outside valid range)
			// 2. A new capability not yet added to legacyCapabilityNames
			reason := "capability has no legacy metadata mapping"
			if !IsValidCapability(capability) {
				reason = "invalid capability enum value (outside valid range)"
			}
			warnings = append(warnings, CapabilityConversionWarning{
				Capability: capability,
				Reason:     reason,
			})
		}
	}
	return metadata, warnings
}
