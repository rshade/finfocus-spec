# Quickstart: Region and billing-mode pre-filters

## 1. Announce filters

```go
info := pluginsdk.NewPluginInfo("widget-pricer", "v1.0.0",
    pluginsdk.WithProviders("custom"),
    pluginsdk.WithSupportedResourceTypes("custom", "custom:widget:*"),
    pluginsdk.WithSupportedBillingModes("custom", "per_hour", "spot"),
    pluginsdk.WithSupportedRegions("custom", "us-east-1"),
)
```

An empty mode list or an empty region list clears that hint. Lifecycle and vulnerability options do not grow matching
setters.

## 2. Decide whether to ask

```go
if !pluginsdk.AdvertisesResource(info, resource.GetProvider(), resource.GetResourceType(),
    resource.GetRegion(), billingMode) {
    return false, nil // The announcement excludes this request.
}
resp, err := client.Supports(ctx, &pbc.SupportsRequest{Resource: resource})
```

Pass `""` for a dimension the host does not know. `AdvertisesResourceType` remains the kind-only call.

## 3. Tests

```bash
go test ./sdk/go/testing/ -count=1 -run 'SupportedResource|ValidateSupported|ValidateSourceCoverage|MockPluginAdvertised|WithBillingMode'
go test ./sdk/go/pluginsdk/ -count=1 -run 'SupportedResource|Advertises'
```

From `sdk/typescript/packages/client`, after `npm ci` in `sdk/typescript`:

```bash
npx vitest run test/supported-resources.test.ts test/index-exports.test.ts
```

`make generate` refreshes comments after the proto edit. Do not edit files under `sdk/go/proto/` or
`sdk/typescript/packages/client/src/generated/`.
