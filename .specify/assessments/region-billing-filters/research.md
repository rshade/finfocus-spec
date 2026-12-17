# Research: Region and billing-mode pre-filters

- **Slug**: region-billing-filters
- **Created**: 2026-12-14
- **Sources**: local tree only. No pages were fetched.

## What the code does today

- `ProviderResources` in `proto/finfocus/v1/registry.proto` already has `billing_modes` (field 2) and `regions` (field
  3). Plugin manifests accept both. Billing modes are the 38-value manifest enum in `sdk/go/registry/billing_modes.go`.
  Regions are 2 to 30 characters. The manifest validator checks both.
- `GetPluginInfoResponse.supported_resources` (field 8) reuses that message. Its comment, and
  `ValidateSupportedResources`, require both lists to be empty. That was an explicit reservation in spec 607 so the
  lists could gain a meaning later without a wire change.
- A host may skip a plugin only when the map has a key for the cloud and no resource-type entry matches.
  `AdvertisesResourceType` (Go and TypeScript) implements that decision and does not allocate. `Supports` stays final.
  The Standard check `RPCCorrectness_SupportedResourcesMatchSupports` fails a list that hides a type `Supports` accepts.
- `supported_lifecycle` and `supported_vulnerabilities` use the same message and the same empty-list rule. They are type
  coverage for other services, not prices.
- A request resource has a region (`ResourceDescriptor.region`). It has no billing mode. A billing mode is a property of
  a price, so a host that knows one must pass it itself.
- The descriptor's own region field allows up to 64 bytes. The manifest's region list allows 2 to 30 characters. Those
  are different limits on different surfaces.

## Prior art

Spec 607 documented the empty-list reservation as forward compatible. Spec 595 already validates the same two lists on
manifests. Spec 609 kept the empty-list rule for the two source maps and said the released pricing map was unchanged.

## Evidence that the problem is real

Hosts that route many plugins call `Supports` for plugins that could have been excluded by region or billing mode. The
lists exist on the wire and on the manifest. The plugin-info comment is the only thing holding them empty. Issue #740
and `ROADMAP.md` ask for that restriction to be lifted, with `Supports` still authoritative.

## What this research does not claim

No measurement of how many plugins would fill the lists, and no host trace of wasted `Supports` calls. The cost of
inaction is extra `Supports` calls and a reserved field that manifests already use.
