# Idea Research: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Created**: 2026-12-04
- **Evidence confidence (overall)**: medium. The in-repo and plugin evidence is high (read from
  `origin/main` on 2026-12-04). The external date-source evidence is low, because the Flexera input
  spike has no verdict and no external catalog was fetched.

## Users & Demand

- Two public pricing plugins already price extended support, each from a declared tag, never from a
  date. aws-public prices EKS (`support_type=extended`), and RDS and ElastiCache (merged 2026-12-04,
  aws-public PR 520). azure-public prices the AKS Long Term Support plan from Premium tier or
  `support=lts` (`internal/pricing/aks.go:187-230`). — [source: aws-public PR 520; azure-public
  `origin/main`] (confidence: high, cited)
- Two public pricing plugins already price by license model. aws-public selects the RDS
  `licenseModel` (bring-your-own-license or license included) and reports the license share as
  `cost_breakdown.license` (aws-public PR 521, merged 2026-12-04). azure-public prices Azure Hybrid
  Benefit for VMs (`internal/pricing/cost.go:327`), and SQL Database is planned
  (azure-public#119). — [source: aws-public PR 521; azure-public `origin/main`] (confidence: high,
  cited)
- Neither plugin can say which phase or license model it priced, when the phase changes, or what
  the next phase costs. PR 520 writes "extended support not priced: …" into `billing_detail`,
  which is free text. — [source: aws-public PR 520 body] (confidence: high, cited)
- The downstream issues in the epic are gated on #692, #693, or #694, which this spike gates: core
  #2387 to #2393, finfocus-action#179, aws-public#512 and #513, azure-public#120, and flexera#44 to
  #46. — [source: epic rshade/finfocus#2384] (confidence: high, cited). This is
  planned demand from the owner's roadmap, not observed demand from outside users. No user
  request, support ticket, or usage metric was found. — (confidence: medium, cited absence)

## Prior Art

- **Price-free source services joined by core.** `UsageSourceService` (`usage.proto:24-36`)
  "carr[ies] no prices; hosts price the returned priceable resources through CostSourceService
  plugins and join them with usage rows". Core does that join in `internal/engine/cluster.go`
  (`UsageSource`, `ResourcePricer`). Since 051 the spec has added five optional services: usage,
  allocator, supplemental datasets, scorer, and parse. A sixth, lifecycle source, follows an
  established pattern (constitution X) rather than inventing one. — [source: `proto/finfocus/v1/*.proto`,
  finfocus `origin/main`] (confidence: high, cited)
- **What a new optional service touches, in this repo.** The usage source PR (#508, `d314c2a`)
  added a service across the proto, the Go provider interface and adapters, gRPC and Connect
  registration, a capability value, validators, a test harness, the TypeScript client, and docs (spec 051
  added no mock source and left the conformance suites unextended; the later source services did add
  both). A response-field
  PR (on-demand equivalent, #647, `5fe5c9b`) touched far fewer places. No cost ratio is claimed:
  the file counts include tooling and generated code, so they do not measure effort. Constitution
  XIII requires the Go and TypeScript SDKs to move together in either case. — [source: `git show
  --stat`] (confidence: high, cited)
- **Advisory side-lists on cost responses.** `price_options` (16) and `region_prices` (17) are
  advisory lists that are never summed into `cost_per_month`. `on_demand_equivalent_monthly_cost`
  (18) is an `optional double` where presence separates unknown from zero. A per-phase cost list
  fits the same advisory pattern. — [source: `costsource.proto:620-660`] (confidence: high, cited)
- **Existing fields that cannot carry it.**
  - `cost_breakdown` (15) holds components of the current price and must sum to `cost_per_month`,
    so it cannot hold a future phase's price.
  - `PriceOption` (`costsource.proto:681`) has `category`, `model`, `term`, and prices, but no
    dates. Its `category` is a FOCUS pricing category, not a support phase.
  - `expires_at` is cache staleness, `GrowthType` is a per-period rate, and FOCUS commitment
    periods describe commitments, not products.
  - `metadata` is untyped, and the epic forbids `metadata` stand-ins for planned fields.

  — [source: `costsource.proto`, `enums.proto:124`, `focus.proto`, finfocus#2384] (confidence: high,
  cited)
- **FOCUS has no license or support-phase column.** `focus.proto` has none. `SkuPriceDetails` (58)
  is a free-text provider bag on actual-cost rows only, not on projected or estimate responses. —
  [source: `focus.proto:284-296`] (confidence: high, cited)
- **#694 already assumed the cost-response placement.** Its original text (before this decision)
  said hosts fill `ResourceRiskContext` "from cost responses (#692)" and reused `SupportPhase`. — [source: issue #694] (confidence:
  high, cited)

## Market & Context

- **What users do today.** They see a higher `cost_per_month` when they tag a resource as extended
  support, plus a `cost_breakdown.extended_support` entry from aws-public. They see no date and no
  warning before the price changes. Cost of doing nothing: core #2387 to #2391 cannot ship, and
  aws-public#512 has nowhere to report phases. — [source: aws-public PR 520, finfocus#2384]
  (confidence: high, cited)
- **Public support calendars exist.** endoflife.date publishes product, version, and support-end
  dates for managed services (EKS, AKS, GKE, RDS engines, ElastiCache Redis). — [ASSUMPTION, not
  fetched: host not on the URL trust list] (confidence: medium)
- **GCP has the same phases.** GKE and Cloud SQL have extended support. No GCP pricing plugin is
  published, and the epic defers GCP. — [ASSUMPTION for the GCP products; finfocus#2384 "Not
  filed" for the plugin] (confidence: medium)

## Data & Constraints

- **Field numbers are free.** On `origin/main`, `GetProjectedCostResponse` ends at
  `on_demand_equivalent_monthly_cost = 18` (`costsource.proto:660`), and `EstimateCostResponse` ends
  at 8 (`:1549`). Tags 19 and 9 are free. The issue's line numbers have moved:
  `EstimateCostResponse` now starts at line 1473, not 1444, and `LifecycleEvent` is at line 2115,
  not 2086. — [source: `grep` on `origin/main`] (confidence: high, cited)
- **Capability values.** `PluginCapability` now runs to `HISTORICAL_CARBON = 20`, and
  `COST_PARSE = 19` exists, so the next free value is 21. Confirm it again when the spec is
  written. — [source: `enums.proto`] (confidence: high, cited)
- **Naming context.** `LifecycleEvent` (`costsource.proto:2115`) and
  `FocusContractCommitmentLifecycleStatus` (`focus.proto:59`) already use the word "Lifecycle". A bare
  `Lifecycle` message would not be a protobuf collision, but it would read as one of those, so the
  name carries "Support". `SupportLifecycle` and `SupportPhase` are free. — [source: `grep`]
  (confidence: high, cited)
- **Plugin boundaries on dates.**
  - aws-public's "Data Source of Truth" (`CONTEXT.md:38-48`) lists only the AWS Price List and
    CCF. A support calendar embedded at build time is allowed by Hard No 1 (no runtime network),
    but the owner must add it to that list (aws-public#512 "Boundary").
  - azure-public Hard No 4 forbids embedding the pricing catalog. aws-public#512 and
    azure-public#120 both call a small version calendar "a judgement call".

  — [source: plugin `CONTEXT.md` on `origin/main`] (confidence: high, cited)
- **Core boundary.** "Baked-in Provider Logic: the core engine MUST NOT contain hardcoded logic for
  specific cloud services" (finfocus `CONTEXT.md:33`). Mapping a resource type and engine version
  to a catalog product is provider logic. So the mapping lives in a plugin under every option,
  even when core does the join. — [source: finfocus `CONTEXT.md`] (confidence: high, cited)
- **Spec boundary.** Constitution III: the spec holds values and never calculates them. Phase
  prices and dates are values a plugin supplies. Choosing the current phase from the clock is a
  comparison that core makes (aws-public ROADMAP Guardrail 1, cited in aws-public#512).
  — [source: `.specify/memory/constitution.md`] (confidence: high, cited)

## Evidence Against the Idea

- **No external date source is confirmed yet.** flexera#42 is open with no verdict (checked
  2026-12-04). No lifecycle-source plugin is filed: the epic's "Not filed" section says a lifecycle
  source plugin "is an option inside #691, not an issue yet". A lifecycle-source service
  would start with zero implementers, which says nothing about whether the contract is right: the
  spec precedes the plugins in the epic's order. — [source: flexera#42, finfocus#2384] (confidence: high, cited)
- **No pricing plugin has dates yet.** Both pricing plugins price phases from tags. The spec
  does not care who supplies a date: a pricing plugin may compute one, and a source may supply one.
  — [source: aws-public#512, azure-public#120] (confidence: high, cited)
- **License entitlements have one named source.** Only Flexera (flexera#43, open, no verdict) is
  named as a source of license position. #693's original text (before this decision) carried a "Split if
  needed" clause for exactly this. — [source: #693,
  flexera#43] (confidence: high, cited)
- **All of the demand is the owner's roadmap.** No outside user has asked for this.
  — (confidence: medium, cited absence)

## Gaps & Open Questions

These gaps concern the plugins and sources. They do not gate the spec, which comes before the
plugins in the epic's order.

- [NEEDS CLARIFICATION: flexera#42's verdict. Can Technopedia look up support dates for a product
  and version without inventory evidence? Until it has one, Flexera cannot count as a date source.]
- [NEEDS CLARIFICATION: will the aws-public owner add a support calendar to "Data Source of Truth",
  and does the azure-public owner treat an AKS version calendar as bulk embedding? These decide
  whether pricing plugins can fill dates themselves.]
- [NEEDS CLARIFICATION: is an endoflife.date-backed lifecycle-source plugin wanted? If so, it would
  be a second date source and would satisfy the no-one-off rule for a service.]

## Sources

- <https://github.com/rshade/finfocus-spec/issues/691> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-spec/issues/692> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-spec/issues/693> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-spec/issues/694> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus/issues/2384> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-flexera/issues/42> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-flexera/issues/43> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-aws-public/issues/510> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-aws-public/issues/512> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-aws-public/pull/520> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-aws-public/pull/521> (host: github.com, policy: allowlisted)
- <https://github.com/rshade/finfocus-plugin-azure-public/issues/120> (host: github.com, policy: allowlisted)
- Local reads of `origin/main` in finfocus-spec, finfocus, finfocus-plugin-aws-public, and
  finfocus-plugin-azure-public (repo paths cited inline)
- endoflife.date (host not on the URL trust list): not fetched, recorded as an assumption
