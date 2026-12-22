---
paths:
  - "proto/finfocus/v1/{costsource,enums,options,registry}.proto"
  - "sdk/go/pluginsdk/{plugin_info,plugin_settings,capability_compat,capabilities,supported_resources,supports,manifest,method_options,cli,unknown_value_warner,dry_run}*.go"
  - "sdk/go/testing/{capabilit,plugin_settings,supported_resources,supports_capability}*.go"
  - "sdk/go/testing/testdata/resource_type_patterns.json"
  - "sdk/go/registry/**"
  - "schemas/plugin_*.schema.json"
  - "examples/plugins/**"
  - "sdk/typescript/packages/client/src/utils/supported-resources.ts"
---

# Plugin Info, Capabilities, and Manifests

## Capability Discovery

- `NewPluginInfo` infers capabilities from the interfaces the plugin implements (`DryRunHandler`,
  `RecommendationsProvider`, `BudgetsProvider`, `DismissProvider`, and the optional service providers) and always
  adds the 4 base pricing capabilities.
- `RecommendationHistorySupport` adds `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` only when
  `SupportsRecommendationHistory` returns true. `RecommendationHistoryProvider` alone, and an embedded
  `UnimplementedCostSourceServiceServer`, leave it unset.
- `WithCapabilities()` completely replaces the inferred list.
- The SDK fills both the `capabilities` enum list and the legacy `metadata` map (`"supports_dry_run": "true"`).
  Convert by hand with `CapabilitiesToLegacyMetadataWithWarnings`; `CapabilitiesToLegacyMetadata` is deprecated.
- Static metadata goes in `ServeConfig.PluginInfo`; implement `PluginInfoProvider` only for values computed at
  runtime. Clients treat `Unimplemented` from `GetPluginInfo` as a legacy plugin.

## DryRun

- `DryRun` and the `dry_run` flag on the cost RPCs report field support without external API calls (under 100 ms
  p99). Helpers are in `sdk/go/pluginsdk/dry_run.go`; usage is in `sdk/go/pluginsdk/README.md` and the design in
  `specs/032-plugin-dry-run/`.

## Plugin Manifest Pattern (595-manifest-writer-validator)

- `SaveManifest` writes the canonical form (`manifest_codec.go`): protojson `UseProtoNames`, enums shortened
  by the descriptor's zero-value prefix (`INSTALLATION_METHOD_BINARY` → `binary`), re-encoded with
  `encoding/json` for sorted keys and stable bytes. protojson randomizes whitespace on purpose, so never
  ship its raw output as a file format.
- YAML is built from the canonical JSON as a `yaml.Node` tree. Clearing `Style` on a `!!str` node drops
  its quotes, so `blockStyle` keeps quotes whenever `yaml.Marshal` of the value would quote it
  (`"1.0"`, `"no"`, timestamps). Golden files in `pluginsdk/testdata/` pin the bytes (`-update`).
- `LoadManifest` normalizes keys and enums against the message descriptor, so it reads the canonical
  form, protojson camelCase, and yaml.v3's lowercased Go field names (`specversion`). It does not validate.
- `registry` derives `AllServiceMethods` and the protocol half of `AllPluginCapabilities` from descriptors
  at init. `TestSchemaDrift` compares them, `AllManifestBillingModes`, and `MaxResourceTypeLength` (256)
  with the schemas; adding a `CostSourceService` RPC or `PluginCapability` value fails it until the
  manifest schema enum gains the value.
- `IsValidPluginCapability` scans `pluginCapabilitiesByLength` (values grouped by length at init), not all 32
  values: a flat scan doubled the miss cost (3.2 to 6.2 ns) and tripped the CI benchmark alert; grouped it is
  2.4 ns, 0 allocs. The same CI alert also flags untouched packages (currency) at about 2x; A/B against main
  with prebuilt binaries before believing it.
- The registry index schema's `capabilities` enum is a superset (it keeps registry-only values such as
  `tagging`); the drift test checks containment there, equality for the manifest schema.
- `TestExampleManifests` runs all six `examples/plugins/` manifests through the schema and the SDK validator.
  A container image `download_url` needs a scheme (`oci://registry/...`) for the schema's `uri` format.
  Per-resource sustainability metrics are a `SupportsResponse.supported_metrics` concern, not a manifest field;
  a manifest declares `carbon`, `energy`, and `water` capabilities instead.

## Plugin Settings Pattern (601-plugin-info-settings)

- `GetPluginInfoResponse.settings` is field 7. `PluginSettingType` is UNSPECIFIED, STRING, INT, BOOL,
  ENUM, URL, DURATION. `PluginSetting` fields are key=1, type=2, required=3, secret=4, default_value=5,
  description=6, env=7, enum_values=8.
- Hosts read the list and inject each value under `env`. The SDK does not read the environment and does
  not read the manifest `configuration` object. Settings are never copied into legacy metadata.
- Rules live in `sdk/go/testing/plugin_settings.go` (`ValidatePluginSettings`). `pluginsdk` aliases
  `ErrInvalidPluginSettings` and calls it. `PluginInfo.Validate` runs it only when `len(Settings) > 0`.
  An empty or nil list is valid and stays at 0 allocs/op.
- A bad list fails `Serve` before listen (`errors.Is` `ErrInvalidPluginSettings`). A bad provider list
  returns `codes.Internal` with the message `plugin settings are invalid`. The log holds the rule text.
- `WithSettings` clones with `proto.CloneOf`. `secret` is advisory. Validation text may quote `key` and
  `env`. It never quotes `default_value`, `description`, or an enum value.

## Capability-Scoped Supports Pattern (606-supports-request-capability)

- `SupportsRequest.capability` (field 2, `PluginCapability`) names the operation the host is about to call.
  `UNSPECIFIED` means any capability: the answer is exactly what it was before the field existed, and hosts treat
  it as covering every capability. An old plugin ignores the field, so it gives its "any" answer to a specific
  request.
- Plugins read it with `pluginsdk.RequestedCapability(req)`. Unknown values, including negative ones, come back
  as `UNSPECIFIED`. Each distinct value is warned about once per process through an
  `unknownValueWarner` (`unknown_value_warner.go`), capped at `maxUnknownValuesTracked` (64) so callers cannot
  grow it without limit. Tests that touch it reset it through `captureUnknownCapabilityLog`.
  `NormalizeUsageProfile` warns on every call, but Supports runs on every routing decision, so that pattern
  would flood logs here. The known and unspecified paths cost 0 allocs at about 1 ns; the unknown path is exempt,
  because an `int32` boxed as a `sync.Map` key allocates for values of 256 and above.
- `TestRequestedCapabilityWarnsOncePerValue` swaps zerolog's global `log.Logger` (with `nolint:reassign`, since
  it has no setter) and resets the warner first, or it fails under `-count=2`.
- Hosts use `Client.SupportsFor(ctx, resource, capability)`, and `Supports` delegates with `UNSPECIFIED`. A
  variadic option on `Supports` was rejected, because it would break callers that store the method as a typed
  func value (the 598 reason). The client sends the value unchanged; it does not normalize.
- The SDK never answers per capability for a plugin: the default answer, registry rejection, and error mapping
  are unchanged. The capability appears only in the "Supports handler error" log (`FieldCapability`).
- `RPCCorrectness_SupportsCapability` (Standard, `sdk/go/testing/supports_capability.go`) sends an unspecified
  request, then each declared capability in the private `resourceScopedCapabilities` list. That list is mirrored
  in the guide's "Answering per capability" section; update both together. A plugin with no declared
  capabilities, or an unimplemented `GetPluginInfo`, is asked projected and actual cost. Answers are never judged.
- `MockPlugin.UnsupportedCapabilities` answers false only after the provider and resource checks pass. External
  tests run one check provider-neutrally through `SetSampleResourceForTest` (`export_test.go`). It is test-only
  (an `_test.go` file, never in the exported API) because the harness sample is unexported.
- `"Capability discovery failed"` is now the constant `detailsCapabilityDiscoveryFailed` (`capabilities.go`).
  A third copy tripped goconst.

## Supported Resources Pattern (607-plugin-info-supported-resources)

- `GetPluginInfoResponse.supported_resources` is field 8, `map<string, ProviderResources>` reused from
  `registry.proto` (costsource.proto imports it; same package and go_package, so no alias). A host skips a
  plugin only when the map has a key for the resource's cloud and no entry matches; Supports stays final.
  Empty map or missing key means no hint. Registry and manifest `supported_resources` rules are unchanged.
- Grammar: `*` matches any run including `/` and `:`, `?` one code point, case-sensitive, anchored, no
  classes or escapes: a strict subset of core's router glob (`filepath.Match` after swapping out `/`).
  `MatchResourceTypePattern` is iterative with one backtrack point and compares a literal by its encoded
  bytes, so invalid UTF-8 never matches a different byte. The TS port iterates `Array.from` code points.
- `sdk/go/testing/testdata/resource_type_patterns.json` is the one Go/TS case table (33 cases; three
  above U+FFFF, so a TS matcher counting UTF-16 units fails). The vitest test reads it through
  `new URL('../../../../go/testing/testdata/...', import.meta.url)`; add new grammar cases there,
  never to one SDK only.
- `ValidateSupportedResources(resources, providers)` (`testing/supported_resources.go`) checks unknown keys
  (lowest reported), then the providers subset, then each present key in `ValidProviders` order. Error
  texts are pinned in `TestValidateSupportedResources`; an invalid-character error quotes the entry
  (`%q`), a too-long one does not. Duplicates reuse `findDuplicate` with the top-level `identityString`
  (0 allocs up to 64 entries). The problem is returned as a small enum and formatted only on failure,
  which keeps the valid path allocation-free.
- `pluginsdk`: aliases `ErrInvalidSupportedResources` and `MaxSupportedResourceTypes`; `PluginInfo.Validate`
  runs the rule only when the map is non-empty. `rejectBadSupportedResources` (next to
  `rejectBadSettings`) runs on both plugin-info paths, logs `plugin supported resources are invalid`, and
  returns `Internal` / `plugin reported invalid supported resources`. `WithSupportedResources` keeps nil
  values so Validate reports them; `cloneSupportedResources` returns nil for an empty map.
- `RPCCorrectness_SupportedResourcesMatchSupports` (Standard, `supported_resources_conformance.go`) reads
  `providers` and the map from `capabilityProfile`, so no extra GetPluginInfo call. It asks Supports
  through `supportsAnswer` (606's `askSupportsFor` now wraps it). Its tests need a GetPluginInfo stub for
  the "no key for the sample cloud" case, because the mock reports its `SupportedProviders` as providers
  and a key outside them fails validation first.
- `tsconfig.base.json` targets `lib: ES2018`: `Object.hasOwn` (ES2022) passes vitest but fails the build.

## Method Options Pattern (764 follow-up, proto method options)

- `options.proto` adds the `MethodOptions` extension `(finfocus.v1.capability) = 50764`. The 24 capability-gated
  RPCs carry it; Name, Supports, GetPluginInfo, observability, and registry RPCs do not. The option only names the
  gate: SDK inference policy (explicit history and carbon, INVOICE_DATA needing both invoice RPCs) is unchanged.
- Every RPC sets `idempotency_level = IDEMPOTENT` except the four writes (DismissRecommendation, InstallPlugin,
  UpdatePlugin, RemovePlugin). connect-go now emits `connect.IdempotencyIdempotent`; that does not enable HTTP GET,
  which Connect uses only for `NO_SIDE_EFFECTS`. `buf.yaml` excepts `RPC_SAME_IDEMPOTENCY_LEVEL`, so a later change
  to a level passes `buf breaking`: review it by hand.
- A new RPC needs both options decided. `pluginsdk/method_options_test.go` fails until the RPC is in
  `capabilityProviders` (with the provider interface that serves it) or `unscopedRPCs`, and until a non-idempotent
  RPC is in `writeRPCs`. Python derives `services.CAPABILITIES` and `services.WRITES` from the same options.
