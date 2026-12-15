# Idea Intake: Close conformance suite gaps

- **Slug**: conformance-suite-gaps
- **Created**: 2026-12-14
- **Source**: pasted text (GitHub issue #736, already claimed; branch `620-conformance`)
- **Type**: improvement

## Idea (as captured)

> feat(testing): close conformance suite gaps across UsageSource, CostSource RPCs, and Connect
> transport
>
> Close remaining conformance gaps in `sdk/go/testing`:
>
> - Add `RunUsageSourceConformance` runner (matching the other auxiliary plugin services).
> - Wire `GetCarbonEmissions`, `GetRecommendationHistory`, `DismissRecommendation`, `DryRun`,
>   `BatchCost`, and `ResolveResourceTypes` into `RunStandardConformance`.
> - Add a Connect/HTTP transport verification pass alongside `bufconn` gRPC.
>
> Boundary Check (`CONTEXT.md`): OK — test harness / Constitution Principle V.
>
> Keep changes scoped to sdk/go/testing and docs. No proto changes. Gate optional RPCs by
> advertised capabilities, keep history compatible pending #738, avoid live state mutation by
> using disposable recommendations. Exercise real Connect handlers through httptest. No import
> of pluginsdk from testing.

## Restated

Certification for a FinFocus plugin does not yet exercise the usage-source service, six
CostSource operations, or the Connect transport. The idea is to add those checks inside the
existing test harness.

## Origin & Context

- **Raised by**: issue #736, routed as roadmap/future work in this session
- **Trigger**: the conformance suite covers the original cost RPCs and several auxiliary
  services, and these remaining operations are still absent

## First-Glance Unknowns

- [NEEDS CLARIFICATION: which optional RPCs must return Unimplemented when the capability is
  not advertised, and which the SDK answers anyway]
- [NEEDS CLARIFICATION: how recommendation history stays compatible with issue #738, which
  has not added a history capability]
- [NEEDS CLARIFICATION: whether the Connect pass is a second full certification suite or a
  transport comparison beside the gRPC suite]
