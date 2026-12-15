# Idea Intake: Go client parity with the TypeScript plugin client

- **Slug**: client-parity
- **Created**: 2026-12-14
- **Source**: pasted text (GitHub issue #735, supplied in the session; no URL was fetched)
- **Type**: improvement

## Idea (as captured)

> feat(pluginsdk): unify Go client wrappers across all plugin services and pagination iterators
>
> Bring Go's `pluginsdk.Client` (`sdk/go/pluginsdk/client.go`) to parity with `@rshade/finfocus-client`:
>
> - Add the 4 missing `CostSourceService` RPCs (`GetPluginInfo`, `DryRun`, `ResolveResourceTypes`,
>   `GetCarbonEmissions`).
> - Add typed Go client wrappers for the other 9 plugin-served services (`UsageSource`, `Allocator`,
>   `SupplementalDataset`, `RecommendationScorer`, `CostParse`, `SupportLifecycleSource`,
>   `LicenseEntitlementSource`, `VulnerabilitySource`, `PolicySource`).
> - Add pagination iterators for `SupplementalDatasetService`, `GetLicenseEntitlements`,
>   `GetRecommendations`, and `GetCarbonEmissions`.
> - Include unit/integration tests and benchmarks.
>
> Boundary (`CONTEXT.md`): pure SDK client DX. Keep changes in pluginsdk and feature docs. Share the
> configured transport, preserve error wrapping, ensure opaque token iteration, avoid mutating input,
> guard against stuck tokens.

## Restated

Go hosts can call every plugin-served RPC, and can walk the listed paged results, through the one
`pluginsdk.Client` they already configure. The TypeScript client already offers that surface.

## Origin & Context

- **Raised by**: issue #735, claimed on branch `618-client-parity` before this session
- **Trigger**: the Go client covered a subset of `CostSourceService`, while `@rshade/finfocus-client`
  already wrapped the other plugin services and several page walks

## First-Glance Unknowns

- [NEEDS CLARIFICATION: Which paged RPCs rewrite a zero page size, and which keep the caller's value?]
- [NEEDS CLARIFICATION: Does a repeated page token include the token the caller already put on the
  request, or only tokens that appear twice as a next token?]
- [NEEDS CLARIFICATION: Are `PluginRegistryService` and `ObservabilityService` in the nine services?]
