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
		if info.SupportedResources == nil {
			info.SupportedResources = make(map[string]*pbc.ProviderResources)
		}
		entry := info.SupportedResources[provider]
		if entry == nil {
			entry = &pbc.ProviderResources{}
			info.SupportedResources[provider] = entry
		}
		entry.ResourceTypes = append(entry.ResourceTypes, patterns...)
	}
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
	resources := info.GetSupportedResources()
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
	err := plugintesting.ValidateSupportedResources(resources, providers)
	if err == nil {
		return nil
	}
	s.logger.Error().Err(err).Msg("plugin supported resources are invalid")
	return status.Error(codes.Internal, "plugin reported invalid supported resources")
}
