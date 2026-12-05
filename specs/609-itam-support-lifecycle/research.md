# Research: Support Lifecycle, License Model, and Source Services

All unknowns from the spec's Assumptions are settled here. Tags and capability values were read from
`origin/main` (`fea80a1`) on 2026-12-04.

## R1. Field tags and capability values

- **Decision**: Use the next free tags in contiguous blocks.

  | Message | New fields | Tags |
  | --- | --- | --- |
  | `GetProjectedCostResponse` (ends at `on_demand_equivalent_monthly_cost = 18`) | `support_lifecycle`, `license_model`, `license_included_monthly_cost`, `bring_your_own_monthly_cost`, `license_product`, `license_edition`, `license_publisher` | 19 to 25 |
  | `EstimateCostResponse` (ends at `on_demand_equivalent_monthly_cost = 8`) | the same seven | 9 to 15 |
  | `Recommendation` (ends at `spot_interruption_risk_score = 21`) | `target_license_model` | 22 |
  | `ResourceRecommendationInfo` (ends at `utilization = 8`) | `support_lifecycle`, `vulnerabilities` | 9, 10 |
  | `GetPluginInfoResponse` (ends at `supported_resources = 8`) | `supported_lifecycle`, `supported_vulnerabilities` | 9, 10 |
  | `PluginCapability` (ends at `HISTORICAL_CARBON = 20`) | `LIFECYCLE_SOURCE`, `LICENSE_ENTITLEMENTS`, `VULNERABILITY_SOURCE` | 21, 22, 23 |

- **Rationale**: Read with `grep` on `proto/finfocus/v1/costsource.proto` and `enums.proto`. No held-by-comment
  numbers conflict (the 557 and 586 holds are 16, 17, 6, and 7, already used).
- **Alternatives considered**: Leaving gaps for later. Rejected: the 585 and 557 comment holds are for known
  future fields, and none is known here.
- **Re-check**: Re-read these at implementation time. Other proto work may land first.

## R2. Where the types live

- **Decision**: `SupportPhase`, `LicenseModel`, and `LicenseMetric` go in `enums.proto` with `GrowthType`
  and `PluginCapability`. `SupportPhaseWindow`, `SupportLifecycle`, `VulnerabilitySummary`, and
  `ProductLookup` go in `costsource.proto`, because the cost responses and the scorer info are there and
  proto imports do not cycle. `LicenseEntitlement`, its request and response, and `LicenseEntitlementSourceService` go
  in a new
  `license_entitlement.proto`.
  The two source services get `support_lifecycle.proto` and `vulnerability.proto`, importing
  `costsource.proto` as `usage.proto` and `scoring.proto` do.
- **Rationale**: Follows spec 053 through 608: enums beside related enums, messages beside their carrier.
- **Alternatives considered**: One `itam.proto`. Rejected: it would not match the one-service-per-file
  pattern, and generated code would grow one large file.

## R3. Service, RPC, and provider names

- **Decision**:

  | Item | Name |
  | --- | --- |
  | Lifecycle service, RPC | `SupportLifecycleSourceService.GetSupportLifecycles` |
  | Lifecycle provider interface | `SupportLifecycleSourceProvider` |
  | Vulnerability service, RPC | `VulnerabilitySourceService.GetVulnerabilities` |
  | Vulnerability provider interface | `VulnerabilitySourceProvider` |
  | Entitlements RPC | `LicenseEntitlementSourceService.GetLicenseEntitlements` |
  | Entitlements provider interface | `LicenseEntitlementProvider` |
  | Shared lookup item | `ProductLookup` (`resource`, `product`, `version`) |
  | Capabilities | `PLUGIN_CAPABILITY_LIFECYCLE_SOURCE`, `..._LICENSE_ENTITLEMENTS`, `..._VULNERABILITY_SOURCE` |
  | Legacy metadata | `supports_lifecycle_source`, `supports_license_entitlements`, `supports_vulnerability_source` |

- **Rationale**: "Lifecycle" alone collides with `LifecycleEvent` and
  `FocusContractCommitmentLifecycleStatus`, so every name carries "Support" or the capability name says
  "source". The provider interfaces mirror `UsageSourceProvider` and `InvoiceDatasetProvider`.
- **Alternatives considered**: One combined "product intelligence" service for lifecycle and vulnerabilities.
  Rejected: the two sources have different owners (a catalog versus a scanner) and a plugin should be able
  to serve one without the other.

## R4. Where the rules live

- **Decision**: Shared rules and sentinels live in `sdk/go/testing`, and `pluginsdk` aliases the sentinels and
  delegates, as 586, 603, and 604 did. New files: `support_lifecycle.go`, `license.go`,
  `license_entitlement.go`, `vulnerability.go`, `recommendation_license.go`. Sentinels:
  `ErrInvalidSupportLifecycle`, `ErrSupportLifecycleWithDryRun`, `ErrSourceLifecycleHasCost`,
  `ErrInvalidLicenseField`, `ErrLicenseFieldsWithDryRun`, `ErrInvalidLicenseEntitlement`,
  `ErrInvalidVulnerabilitySummary`, `ErrRecommendationLicenseInvalid`.
- **Rationale**: `sdk/go/testing` cannot import `pluginsdk`, and the harness validators must enforce the same
  rules as production code, so conformance checks the new fields too (unlike 053).
- **Alternatives considered**: Rules in `pluginsdk` only. Rejected: the conformance harness could not check
  them.

## R5. Helper names and semantics

- **Decision**: In `pluginsdk` (Go) and `utils/support-lifecycle.ts` (TypeScript):
  - `SupportPhaseAt(l, t) (SupportPhase, bool)`: the phase of the one window that contains `t`, using the
    effective-end rule in the spec; false when no window, or more than one, contains it.
  - `NextSupportTransition(l, t) (SupportTransition, bool)`: the next window after `t`, with its start and
    monthly cost; false when unknown.
  - `TimeToEndOfLife(l, t) (time.Duration, bool)`: time until the first END_OF_LIFE window start; false when
    unknown. Never returns zero for unknown.
  - `SupportPhaseMismatch(l, t) (reported, implied SupportPhase, mismatch bool)`: false when the implied
    phase is unknown. Hosts flag a later implied phase as past support end.
  - `CheckSupportLifecycleConsistency(l, t) []string`: advisory warnings built on it, like
    `CheckOnDemandEquivalentConsistency`; never changes a response.
  - A merge helper is out of scope: core joins (spec clarifications).
- **Rationale**: A `(value, ok)` pair is the Go idiom for unknown, and TypeScript returns `undefined`.
  Taking `now` keeps the helpers pure and testable (FR-009).
- **Alternatives considered**: Returning a zero duration for unknown. Rejected by the owner: unknown must not
  read as zero.

## R6. Two AWS extended tiers, caps, and dry-run

- **Decision**: Two EXTENDED windows are told apart by list order and by dates when present. No tier label.
  Caps: 128 bytes for `product`, `version`, `license_publisher`, `license_product`, `license_edition`; 16
  windows; 100 items per
  source request. The SDK exports `MaxSourceBatchSize` (100) and rejects a larger batch with
  `InvalidArgument` and an `ErrorInfo` reason `BATCH_TOO_LARGE` (the 591 pattern). Advertising a plugin's own
  smaller limit through plugin info metadata is not part of this change. The projected validator rejects
  lifecycle and license fields on a dry-run response, as it does for price options.
- **Rationale**: Order is already required by the validator, so it carries the tier without a new field; a
  label can be added later without breaking anyone. The caps bound validation cost.
- **Alternatives considered**: A `tier` string on windows. Deferred: no consumer needs it yet.

## R7. Validator performance guard

- **Decision**: Add one inlined call-site guard in `ValidateGetProjectedCostResponse` and
  `ValidateEstimateCostResponse` that is true only when any new field is set, then call a wrapper helper
  outside the public validator (`validateProjectedITAM`, `validateEstimateITAM`) for the rest. Keep
  `fmt.Errorf` wraps in the helpers. `ValidateRecommendation` gains one guard on
  `target_license_model != UNSPECIFIED`, as 604 did for spot.
- **Rationale**: Notes from 557, 586, 603, and 604 show a non-inlined call or a frame growth changes the
  6 ns benchmark by 10 to 33 percent. A/B against a `main` worktree with prebuilt binaries, and check the frame
  size with `go build -gcflags=-S`.
- **Alternatives considered**: One guard per field. Rejected: seven guards on a 6 ns path.
- **Risk**: If one guard still exceeds tolerance, split the guard by response type and measure again. The plan
  allows a fixed budget of one A/B round before escalating.

- **Measured (2026-12-04, Story 1 slice, medians of 10 runs).** A/B against `origin/main` (`a34407d`) built as a
  detached worktree with prebuilt test binaries. One guard per response was enough; no split was needed.

  | Benchmark | main | branch | change | allocs/op (main, branch) |
  | --- | --- | --- | --- | --- |
  | `BenchmarkValidateGetProjectedCostResponse_Valid` | 6.61 ns | 7.00 ns | +5.96% | 0, 0 |
  | `BenchmarkValidateEstimateCostResponse_Valid` | 3.22 ns | 3.44 ns | +6.67% | 0, 0 |
  | `BenchmarkValidateGetProjectedCostResponse_WithSupportLifecycle` | n/a | 36.4 ns | n/a | 0 |

  Frame sizes (`go build -gcflags=-S`) are unchanged: `ValidateGetProjectedCostResponse` `$136-8` and
  `ValidateEstimateCostResponse` `$24-8`, as on `main`. Both `_Valid` changes are under the 10 percent gate.
  The projected validator carries a documented `gocognit` exception for the added guard. The region-prices
  call site now returns through an `if err` so the lifecycle check can follow it; its behavior is unchanged.

- **Measured (Phase 8, full feature, 2026-12-05).** Detached `origin/main` (`a34407d`) worktree and the branch,
  each with prebuilt `pluginsdk` test binaries (`go test -c`). Control is the branch with the two cost guards in
  `validation.go` replaced by `if false &&` through a `-overlay`, so layout is kept and the guard code is not
  run. 15 rounds, order rotated each round, `-benchtime=1s`. Medians, with min to max in brackets.

  | Benchmark | main | branch | change | control | control change | allocs/op (main, branch, control) |
  | --- | --- | --- | --- | --- | --- | --- |
  | `BenchmarkValidateGetProjectedCostResponse_Valid` | 6.59 ns (6.57 to 6.70) | 6.86 ns (6.81 to 6.96) | +4.0% | 6.67 ns | +1.1% | 0, 0, 0 |
  | `BenchmarkValidateEstimateCostResponse_Valid` | 3.23 ns (3.21 to 3.31) | 3.48 ns (3.46 to 3.57) | +7.7% | 3.43 ns | +6.1% | 0, 0, 0 |
  | `BenchmarkValidateRecommendation` | 7.67 ns (7.56 to 7.76) | 7.66 ns (7.60 to 7.84) | -0.1% | 7.70 ns | +0.4% | 0, 0, 0 |

  Frame sizes (`go build -gcflags=-S`) match `main` on all three: `ValidateGetProjectedCostResponse` `$136-8`,
  `ValidateEstimateCostResponse` `$24-8`, `ValidateRecommendation` `$112-8`. The control keeps the same frames.
  All three are under the 10 percent gate, so no structural change was made. A prior run measured +10.5 and +10.1
  percent; that did not reproduce here, which fits the layout noise recorded above. The estimate path's ranges do
  not overlap, so its 7.7 percent is real, and most of it is layout (the compiled-out control is +6.1 percent).

## R8. Coverage matching for the two source services

- **Decision**: Two new plugin info fields, `supported_lifecycle` (9) and `supported_vulnerabilities` (10),
  each `map<string, ProviderResources>`. A host skips a source only when its own map has a key for the
  resource's provider and no entry matches. The matcher and `ValidateSupportedResources` are reused with the
  providers-subset check and the "Supports declines" sentence left out for source maps. A source with no map
  covers everything. The entitlements service has no coverage field.
- **Rationale**: Owner decision 2026-12-04: three separate fields, so a mixed plugin has distinct coverage
  and the released `supported_resources` is untouched (no break, no `buf breaking` exception).
- **Alternatives considered**: A product list. Deferred: core can only use it when a hint exists.

## R9. Entitlements RPC details

- **Decision**: Request: `publisher`, `product`, `edition` filters (exact, case-sensitive), `as_of`,
  `page_size`, `page_token`. Response: `entitlements`, `next_page_token`, `total_count`. Paging, token, and
  total rules reuse `validateDatasetRequest`, `paginateRecords`, and `validatePagedResponse`. Unique key:
  publisher, product, edition, metric, and agreement id (a pairwise check up to 64 and a map above, through
  `findDuplicate`). `as_of` unset means now. No arithmetic check; an opt-in
  `CheckLicenseEntitlementArithmetic` warns when `available != owned - consumed` and both are set.
  `consumed` and `available` are `optional double`, so unknown is not zero.
- **Rationale**: A source may reserve or overallocate, so the identity is not a rule. Reusing the helpers
  keeps zero-allocation validation up to 64 records.
- **Alternatives considered**: Windowing by `start` and `end` as commitments do. Rejected: entitlements are a
  position at a moment, not a period.

## R10. Vulnerability summary semantics

- **Decision**: `VulnerabilitySummary` carries `optional int32 critical`, `high`, `medium`, `low`, and an
  optional `as_of` timestamp. The bands are the CVSS v3 qualitative ratings. The validator checks only
  non-negative counts. The source answers an unknown product with an empty summary and no error.
- **Rationale**: `optional` separates "none known" (0) from "unknown" (unset), as in 545.
- **Alternatives considered**: A `map<string,int32>` keyed by severity. Rejected: not type safe and not
  discoverable.

## R11. Recommendation license target

- **Decision**: `Recommendation.target_license_model` (22). `ValidateRecommendationLicense` rejects an unknown
  value, and a known non-UNSPECIFIED value on an action other than MODIFY or MIGRATE (the actions the 604 spot
  fields allow). UNSPECIFIED is valid on every action. `NewLicenseRecommendation` builds a
  valid MODIFY recommendation from plugin-supplied values and never computes the saving. The scorer request
  validator does not apply the rule (the 604 precedent).
- **Rationale**: Same shape as the 604 spot fields. A typed field lets hosts filter license suggestions.

## R12. Test-first order and examples

- **Decision**: Write the failing tests and the conformance scenarios for each story before the proto change
  that makes them compile, in story order P1, P2, P3. Examples live in `examples/support-lifecycle/` as
  protojson, one file per provider (AWS EKS and RDS, Azure AKS and SQL Hybrid Benefit, GCP GKE and Cloud SQL,
  Kubernetes), and a Go test loads each through protojson and runs the validators, as `TestExampleManifests`
  does for manifests.
- **Rationale**: A test-first gate means stories share compiled test packages (557 note), so no story's tests
  run until all stories' symbols exist. The plan accepts that and orders stories so P1 stands alone.

## R13. Design review points

Two reviewers read the design. Most findings were folded into the spec. Two touched earlier choices and were
decided with the owner.

- **Coverage. DECIDED (owner, 2026-12-04).** `supported_resources` (released in 607) keeps meaning
  "prices". New `supported_lifecycle` and `supported_vulnerabilities` fields carry source coverage. Additive.
- **Entitlements service. DECIDED (owner, 2026-12-04).** A separate `LicenseEntitlementSourceService`
  (`license_entitlement.proto`); `SupplementalDatasetService` is unchanged. This is a fourth new service
  surface: provider interface, adapters, health entry, mock, conformance, and TS client.
- **Staging.** A reviewer argued the three source and dataset contracts should ship after their plugin spikes
  (flexera 42, 43, 46). The owner chose one minor version. No change.
