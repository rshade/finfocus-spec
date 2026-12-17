# Contract: Go helpers

```go
// AdvertisesResource reports whether a host should ask Supports.
// An empty region or billingMode does not exclude the plugin.
// AdvertisesResourceType ignores both and stays the type-only decision.
func AdvertisesResource(info *pbc.GetPluginInfoResponse, provider, resourceType, region, billingMode string) bool

func WithSupportedBillingModes(provider string, modes ...string) PluginInfoOption
func WithSupportedRegions(provider string, regions ...string) PluginInfoOption
```

`ValidateSupportedResources` accepts the optional lists and returns the existing `ErrInvalidSupportedResources`. New
texts:

- `supported_resources["custom"].billing_modes[0]: "hourly" is not a billing mode`
- `supported_resources["custom"].billing_modes: more than 38 billing_modes`
- `supported_resources["custom"].billing_modes[1]: duplicate of billing_modes[0]`
- `supported_resources["custom"].regions[0]: must be 2 to 30 characters`
- `supported_resources["custom"].regions: more than 1024 regions`
- `supported_resources["custom"].regions[1]: duplicate of regions[0]`

Lifecycle and vulnerability keep `must be empty`.

Conformance sentinels, used only by the existing Standard check:

- `ErrSupportedResourcesHideRegion`
- `ErrSupportedResourcesHideBillingMode`

`WithBillingMode` sets the suite hint. Empty is the default and does not judge billing modes.

The mock's `AdvertisedBillingModes` and `AdvertisedRegions` are copied onto `supported_resources` as configured, not
validated.
