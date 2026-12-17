# Idea Intake: Region and billing-mode pre-filters

- **Slug**: region-billing-filters
- **Created**: 2026-12-14
- **Source**: pasted issue #740 (feat(proto): enable regions and billing_modes pre-filtering in
  GetPluginInfoResponse.supported_resources). No URL was fetched.
- **Type**: improvement

## Idea (as captured)

> Lift the reserved-empty restriction on `ProviderResources.regions` (field 3) and `ProviderResources.billing_modes`
(field 2) inside `GetPluginInfoResponse.supported_resources` (`proto/finfocus/v1/costsource.proto:2398`) so hosts can
pre-filter by region and billing mode before calling `Supports()` (which remains authoritative).
>
> Scope: proto comments and validation updates, Go and TypeScript helpers, conformance checks, documentation updates.
>
> Boundary check (`CONTEXT.md`): OK — stateless routing hint; orchestration remains in `finfocus-core`.
>
> Additional notes: Support optional filters for supported_resources only. Preserve lifecycle and vulnerability
restrictions, keep type-only APIs intact, fail open for unknown request dimensions, accept explicit billing mode hint.
Confirm Supports stays authoritative.

## Restated

A pricing plugin may name the regions and billing modes it covers, per cloud, so a host can skip it before asking
whether it supports a resource. The ask stays the final answer. The same lists on lifecycle and vulnerability coverage
stay empty.

## Origin & Context

- **Raised by**: roadmap issue #740, listed in `ROADMAP.md` under future research
- **Trigger**: `GetPluginInfoResponse.supported_resources` reuses `ProviderResources`, whose region and billing-mode
  lists are already used on plugin manifests, but plugin info currently requires those lists to be empty

## First-Glance Unknowns

- [NEEDS CLARIFICATION: Does an empty list mean "all values" or "no values"?]
- [NEEDS CLARIFICATION: What happens when the host does not know the region or the billing mode?]
- [NEEDS CLARIFICATION: Do lifecycle and vulnerability coverage gain the same lists?]
