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

	"github.com/rs/zerolog"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// usageSourceGRPCServer adapts a UsageSourceProvider to the generated gRPC
// server interface, so plugins need not embed the Unimplemented server.
type usageSourceGRPCServer struct {
	pbc.UnimplementedUsageSourceServiceServer

	provider UsageSourceProvider
}

func (s *usageSourceGRPCServer) GetStats(
	ctx context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	return s.provider.GetStats(ctx, req)
}

// usageSourceConnectHandler adapts a UsageSourceProvider to the generated
// Connect handler interface, preserving gRPC status codes via toConnectError.
type usageSourceConnectHandler struct {
	provider UsageSourceProvider
}

func (h *usageSourceConnectHandler) GetStats(
	ctx context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	resp, err := h.provider.GetStats(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// warnInferredOnlyCapabilities logs one warning per service-only provider
// (usage source, allocator, recommendation scorer, parser) the plugin implements when it relies on inferred
// capabilities. Inference always adds the four pricing capabilities from the
// required Plugin interface, so a usage-only or allocation-only plugin would
// otherwise advertise pricing it does not offer. Plugins that implement
// PluginInfoProvider or set explicit capabilities are not warned.
func warnInferredOnlyCapabilities(logger *zerolog.Logger, plugin Plugin, info *PluginInfo) {
	if _, ok := plugin.(PluginInfoProvider); ok {
		return
	}
	if info != nil && len(info.Capabilities) > 0 {
		return
	}
	if _, ok := plugin.(UsageSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_USAGE_STATS.String()).
			Msg("usage source relies on inferred capabilities, which include pricing capabilities; " +
				"usage-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(AllocatorProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_ALLOCATION.String()).
			Msg("allocator relies on inferred capabilities, which include pricing capabilities; " +
				"allocation-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(RecommendationScorerProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_SCORING.String()).
			Msg("recommendation scorer relies on inferred capabilities, which include pricing capabilities; " +
				"scorer-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(CostParseProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE.String()).
			Msg("parser relies on inferred capabilities, which include pricing capabilities; " +
				"parser-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(SupportLifecycleSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE.String()).
			Msg("lifecycle source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(LicenseEntitlementProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS.String()).
			Msg("license entitlement source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(VulnerabilitySourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_VULNERABILITY_SOURCE.String()).
			Msg("vulnerability source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(PolicySourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE.String()).
			Msg("policy source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(OwnershipSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_OWNERSHIP_SOURCE.String()).
			Msg("ownership source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(UnitMetricSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE.String()).
			Msg("unit metric source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(ScopedCostSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_SCOPED_COST_SOURCE.String()).
			Msg("scoped cost source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
	if _, ok := plugin.(CostEventSourceProvider); ok {
		logger.Warn().
			Str("capability", pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE.String()).
			Msg("cost event source relies on inferred capabilities, which include pricing capabilities; " +
				"source-only plugins should set PluginInfo.Capabilities explicitly")
	}
}
