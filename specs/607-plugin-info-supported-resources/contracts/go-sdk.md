# Contract: Go SDK

## `sdk/go/testing` (`plugintesting`)

```go
// MaxSupportedResourceTypes is the most resource_types entries one cloud may list.
const MaxSupportedResourceTypes = 1024

// ErrInvalidSupportedResources is wrapped by every ValidateSupportedResources failure.
var ErrInvalidSupportedResources = errors.New("invalid supported resources")

// ErrSupportedResourcesHideType is reported by the conformance check when Supports
// accepts the sample resource but the advertised list for its cloud matches none of it.
var ErrSupportedResourcesHideType = errors.New("supported resources hide a supported resource type")

// ValidateSupportedResources checks a plugin-info supported_resources map against the
// rules in data-model.md. providers is the plugin's providers list.
func ValidateSupportedResources(resources map[string]*pbc.ProviderResources, providers []string) error

// MatchResourceTypePattern reports whether resourceType matches pattern: "*" matches any
// run of characters, "?" matches one, everything else matches itself. 0 allocs/op.
func MatchResourceTypePattern(pattern, resourceType string) bool
```

Conformance: `RPCCorrectness_SupportedResourcesMatchSupports`, Category RPC correctness,
MinLevel Standard, registered by `RPCCorrectnessTests()`.

Mock: `MockPlugin.AdvertisedResourceTypes map[string][]string` (nil = no list).

## `sdk/go/pluginsdk`

```go
// Aliases of the plugintesting rule.
const MaxSupportedResourceTypes = plugintesting.MaxSupportedResourceTypes
var ErrInvalidSupportedResources = plugintesting.ErrInvalidSupportedResources

type PluginInfo struct {
    // ...existing fields...

    // SupportedResources lists, per cloud, the resource types this plugin prices.
    // Empty means no hint. Never copied into Metadata.
    SupportedResources map[string]*pbc.ProviderResources
}

// WithSupportedResources sets the whole map. Each value is cloned; nil values are kept so
// Validate reports them.
func WithSupportedResources(resources map[string]*pbc.ProviderResources) PluginInfoOption

// WithSupportedResourceTypes adds resource-type patterns for one cloud, appending to any
// already set for it. The slice is copied.
func WithSupportedResourceTypes(provider string, patterns ...string) PluginInfoOption

// MatchResourceTypePattern delegates to plugintesting.MatchResourceTypePattern.
func MatchResourceTypePattern(pattern, resourceType string) bool

// AdvertisesResourceType reports whether a host should ask this plugin's Supports about a
// resource: true when info is nil, has no list, or has no key for provider, or when an
// entry for provider matches resourceType. False only when the plugin lists types for
// provider and none matches. It does not validate the list. 0 allocs/op.
func AdvertisesResourceType(info *pbc.GetPluginInfoResponse, provider, resourceType string) bool
```

Behavior:

- `PluginInfo.Validate` calls `plugintesting.ValidateSupportedResources(info.SupportedResources,
  info.Providers)` only when the map is non-empty; the error is wrapped with the plugin name.
  `Serve` fails before listening when it fails.
- Configured plugin info returns a deep copy of a non-empty map. A plugin built from
  `PluginInfoProvider` has its returned map validated against its returned providers. Either
  failure logs `plugin supported resources are invalid` with the rule and returns
  `codes.Internal` with the message `plugin reported invalid supported resources`.
