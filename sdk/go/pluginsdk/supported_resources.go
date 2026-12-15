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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// MaxSupportedResourceTypes is the most resource_types entries one cloud may list
// in supported_resources. It aliases plugintesting.MaxSupportedResourceTypes.
const MaxSupportedResourceTypes = plugintesting.MaxSupportedResourceTypes

// ErrInvalidSupportedResources is wrapped by every supported_resources validation
// failure. It aliases plugintesting.ErrInvalidSupportedResources.
var ErrInvalidSupportedResources = plugintesting.ErrInvalidSupportedResources

// WithSupportedResources sets the per-cloud resource types the plugin prices,
// advertised as GetPluginInfoResponse.supported_resources. The map is copied and
// each value cloned, so later changes by the caller do not leak in; nil values are
// kept so Validate reports them.
func WithSupportedResources(resources map[string]*pbc.ProviderResources) PluginInfoOption {
	return func(info *PluginInfo) {
		info.SupportedResources = cloneSupportedResources(resources)
	}
}

// WithSupportedResourceTypes adds resource-type patterns for one cloud, appending
// to any already set for it. The patterns are copied.
func WithSupportedResourceTypes(provider string, patterns ...string) PluginInfoOption {
	return func(info *PluginInfo) {
		entry := ensureSupportedEntry(info, provider)
		entry.ResourceTypes = append(entry.ResourceTypes, patterns...)
	}
}

// WithSupportedBillingModes replaces the billing modes advertised for one cloud.
// An empty list clears that dimension, which is no hint. The modes are copied.
func WithSupportedBillingModes(provider string, modes ...string) PluginInfoOption {
	return func(info *PluginInfo) {
		ensureSupportedEntry(info, provider).BillingModes = copyFilter(modes)
	}
}

// WithSupportedRegions replaces the regions advertised for one cloud. An empty
// list clears that dimension, which is no hint. The regions are copied.
func WithSupportedRegions(provider string, regions ...string) PluginInfoOption {
	return func(info *PluginInfo) {
		ensureSupportedEntry(info, provider).Regions = copyFilter(regions)
	}
}

func ensureSupportedEntry(info *PluginInfo, provider string) *pbc.ProviderResources {
	if info.SupportedResources == nil {
		info.SupportedResources = make(map[string]*pbc.ProviderResources)
	}
	entry := info.SupportedResources[provider]
	if entry == nil {
		entry = &pbc.ProviderResources{}
		info.SupportedResources[provider] = entry
	}
	return entry
}

// copyFilter copies values and returns nil for an empty list, so a cleared
// dimension stays absent rather than an empty hint.
func copyFilter(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	return append([]string(nil), values...)
}

// MatchResourceTypePattern reports whether resourceType matches a
// supported_resources pattern. It delegates to
// plugintesting.MatchResourceTypePattern, which documents the grammar.
func MatchResourceTypePattern(pattern, resourceType string) bool {
	return plugintesting.MatchResourceTypePattern(pattern, resourceType)
}

// AdvertisesResourceType reports whether a host should ask this plugin's Supports
// about a resource. It is true when info is nil, lists no supported resources, or
// has no key for provider, and when an entry for provider matches resourceType. It
// is false only when the plugin lists types for provider and none matches. Supports
// stays final either way. It does not validate the list and does not allocate.
func AdvertisesResourceType(info *pbc.GetPluginInfoResponse, provider, resourceType string) bool {
	return advertisesCoverage(info.GetSupportedResources(), provider, resourceType)
}

// AdvertisesResource reports whether a host should ask this plugin's Supports about
// a resource, including optional region and billing-mode filters. It is true when
// info is nil, lists no supported resources, or has no key for provider. It is false
// when the cloud is listed and no resource type matches, or the request names a
// region or billing mode that a non-empty list excludes. An empty region or
// billingMode does not exclude the plugin. Supports stays final. It delegates to
// plugintesting.AdvertisesSupportedResource and does not allocate.
// AdvertisesResourceType ignores both dimensions.
func AdvertisesResource(
	info *pbc.GetPluginInfoResponse, provider, resourceType, region, billingMode string,
) bool {
	return plugintesting.AdvertisesSupportedResource(
		info.GetSupportedResources(), provider, resourceType, region, billingMode,
	)
}

// WithSupportedLifecycle sets the resource types the plugin's lifecycle source covers,
// advertised as GetPluginInfoResponse.supported_lifecycle. The map is copied the way
// WithSupportedResources copies it. The providers subset rule does not apply: a
// source may cover keys the plugin does not price.
func WithSupportedLifecycle(resources map[string]*pbc.ProviderResources) PluginInfoOption {
	return func(info *PluginInfo) {
		info.SupportedLifecycle = cloneSupportedResources(resources)
	}
}

// WithSupportedVulnerabilities sets the resource types the plugin's vulnerability
// source covers, advertised as GetPluginInfoResponse.supported_vulnerabilities. It
// follows WithSupportedLifecycle.
func WithSupportedVulnerabilities(resources map[string]*pbc.ProviderResources) PluginInfoOption {
	return func(info *PluginInfo) {
		info.SupportedVulnerabilities = cloneSupportedResources(resources)
	}
}

// AdvertisesLifecycle reports whether a host should ask a lifecycle source about a
// resource. The rule is AdvertisesResourceType's applied to supported_lifecycle: a
// source is skipped only when it lists types for provider and none matches. A source
// with no map or no key for provider is consulted, and its per-item answer is final.
func AdvertisesLifecycle(info *pbc.GetPluginInfoResponse, provider, resourceType string) bool {
	return advertisesCoverage(info.GetSupportedLifecycle(), provider, resourceType)
}

// AdvertisesVulnerabilities reports whether a host should ask a vulnerability source
// about a resource. It follows AdvertisesLifecycle for supported_vulnerabilities.
func AdvertisesVulnerabilities(info *pbc.GetPluginInfoResponse, provider, resourceType string) bool {
	return advertisesCoverage(info.GetSupportedVulnerabilities(), provider, resourceType)
}

func advertisesCoverage(resources map[string]*pbc.ProviderResources, provider, resourceType string) bool {
	if len(resources) == 0 {
		return true
	}
	entry, ok := resources[provider]
	if !ok {
		return true
	}
	for _, pattern := range entry.GetResourceTypes() {
		if plugintesting.MatchResourceTypePattern(pattern, resourceType) {
			return true
		}
	}
	return false
}

// cloneSupportedResources deep-copies a supported_resources map, keeping nil values.
func cloneSupportedResources(in map[string]*pbc.ProviderResources) map[string]*pbc.ProviderResources {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]*pbc.ProviderResources, len(in))
	for provider, resources := range in {
		if resources == nil {
			out[provider] = nil
			continue
		}
		out[provider] = proto.CloneOf(resources)
	}
	return out
}

// rejectBadSupportedResources logs a malformed list and returns a client error
// that does not quote it. An empty list is valid.
func (s *Server) rejectBadSupportedResources(
	resources map[string]*pbc.ProviderResources,
	providers []string,
) error {
	if len(resources) == 0 {
		return nil
	}
	return s.rejectInvalidCoverage("resources", plugintesting.ValidateSupportedResources(resources, providers))
}

// rejectBadSupportedLifecycle applies the same logging and client error as
// rejectBadSupportedResources to supported_lifecycle, without the providers rule.
func (s *Server) rejectBadSupportedLifecycle(resources map[string]*pbc.ProviderResources) error {
	if len(resources) == 0 {
		return nil
	}
	return s.rejectInvalidCoverage("lifecycle", plugintesting.ValidateSupportedLifecycle(resources))
}

// rejectBadSupportedVulnerabilities applies the same rule to supported_vulnerabilities.
func (s *Server) rejectBadSupportedVulnerabilities(resources map[string]*pbc.ProviderResources) error {
	if len(resources) == 0 {
		return nil
	}
	return s.rejectInvalidCoverage("vulnerabilities", plugintesting.ValidateSupportedVulnerabilities(resources))
}

// rejectInvalidCoverage logs a failed coverage map validation and returns the Internal
// status a host sees. The status names the map but never quotes its entries.
func (s *Server) rejectInvalidCoverage(noun string, err error) error {
	if err == nil {
		return nil
	}
	s.logger.Error().Err(err).Msgf("plugin supported %s are invalid", noun)
	return status.Errorf(codes.Internal, "plugin reported invalid supported %s", noun)
}
