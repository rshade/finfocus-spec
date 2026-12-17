# Research: Region and billing-mode pre-filters

## Decision 1: Empty list means no hint

- **Decision**: On `supported_resources`, empty `billing_modes` and empty `regions` mean the host does not filter on
  that dimension. A non-empty list is an exact allow-list.
- **Rationale**: That is how "no hint" already works for a missing cloud key, and it keeps kind-only announcements valid
  (FR-008).
- **Alternatives considered**: Empty means "covers nothing" (would skip every request that names the dimension).
  Rejected because it changes kind-only plugins the moment a host passes a region.

## Decision 2: Fail open only when the request omits the dimension

- **Decision**: An empty region string, and an empty billing-mode argument, do not exclude the plugin. A non-empty value
  is compared exactly, including a billing mode that is not in the manifest set.
- **Rationale**: The issue says unknown request dimensions fail open, and an explicit billing mode is accepted. The
  resource has a region and no billing mode, so the mode is a separate argument.
- **Alternatives considered**: Treat an unrecognized mode as omitted. Rejected because the host did supply a mode.

## Decision 3: Manifest vocabulary, not a new one

- **Decision**: Billing modes must be `registry.IsValidManifestBillingMode` (38 values, schema-tested). Regions are 2 to
  30 Unicode characters (`utf8.RuneCountInString`), unique, at most `MaxSupportedResourceTypes` (1024). No `*` or `?`.
  Case-sensitive.
- **Rationale**: The manifest already validates the same `ProviderResources` fields. The descriptor region limit of 64
  bytes is a different surface. A plugin that needs a longer region leaves `regions` empty.
- **Alternatives considered**: Reuse the 64-byte descriptor limit. Rejected because the manifest and the announcement
  would disagree about the same field.

## Decision 4: One rule in `sdk/go/testing`, both SDKs call it

- **Decision**: `AdvertisesSupportedResource` lives in `testing`. `pluginsdk.AdvertisesResource` delegates. TypeScript
  mirrors the same shared JSON table. `AdvertisesResourceType` and `advertisesResourceType` stay type-only.
- **Rationale**: `testing` cannot import `pluginsdk`. The 607 matcher already uses this split. A shared table stops the
  two SDKs from drifting.
- **Alternatives considered**: Fold the filters into `AdvertisesResourceType` by adding arguments. Rejected because that
  changes the type-only signature the issue says to keep.

## Decision 5: Extend the existing Standard check

- **Decision**: `RPCCorrectness_SupportedResourcesMatchSupports` also fails `ErrSupportedResourcesHideRegion` when the
  sample region is set, `regions` is non-empty, and the region is absent, after the type check. Billing mode uses
  `SuiteConfig.BillingMode` / `WithBillingMode`, default empty, and then `ErrSupportedResourcesHideBillingMode`. No new
  registered check, so the Standard count is unchanged. A declined `Supports` still passes.
- **Rationale**: The sample always has a region. It never has a billing mode, so inventing one would fail plugins that
  listed a different mode. Issue 585 used the same "do not invent" limit.
- **Alternatives considered**: A second registered check. Rejected because it changes the Standard count for every
  plugin.

## Decision 6: Lifecycle and vulnerability stay empty

- **Decision**: `validateProviderResources` takes `filters bool`. Only `ValidateSupportedResources` passes true. The
  other two validators keep the "must be empty" errors and their current order.
- **Rationale**: The issue says to preserve those restrictions. Their tests pin the error text.

## Decision 7: Comments only on the proto

- **Decision**: No field-number change. `make generate` refreshes the generated comments. Generated files are not
  hand-edited.
- **Rationale**: The fields already exist. A comment change is wire-compatible, so `buf breaking` needs no exception.

## Agent context

`CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` are not edited in this change. The session owner updates them.
