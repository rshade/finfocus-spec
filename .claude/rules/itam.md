---
paths:
  - "proto/finfocus/v1/{support_lifecycle,license_entitlement,vulnerability}.proto"
  - "sdk/go/pluginsdk/{support_lifecycle,license,vulnerability,itam}*.go"
  - "sdk/go/testing/{support_lifecycle,license,vulnerability,source_batch,source_conformance,recommendation_license}*.go"
  - "sdk/go/testing/testdata/support_lifecycle_cases.json"
  - "examples/support-lifecycle/**"
  - "sdk/typescript/packages/client/src/utils/support-lifecycle.ts"
  - "sdk/typescript/packages/client/src/clients/{pagination,license-entitlement-source}.ts"
  - "docs/{support-lifecycle,license-model,vulnerability-source}.md"
---

# Support Lifecycle, Licenses, and Vulnerabilities

## Support Lifecycle Pattern (609-itam-support-lifecycle, US1)

- `SupportLifecycle` (`support_lifecycle` on projected field 19 and estimate field 9) is advisory: never summed
  into or compared with `cost_per_month`, `cost_breakdown`, `price_options`, or `region_prices`. Rules:
  `plugintesting.ValidateSupportLifecycle` (`sdk/go/testing/support_lifecycle.go`), called from both cost
  validators through `validateProjectedITAM` / `validateEstimateITAM`; `pluginsdk` aliases the sentinel.
- Readers (`SupportPhaseAt`, `NextSupportTransition`, `TimeToEndOfLife`, `SupportPhaseMismatch`) take the time
  as an argument and never read a clock. They return `(value, ok)`; an unsettled time is unknown, never zero.
- An unset `end` on an earlier window runs to the next `start`; on the last window it is open. Two `EXTENDED`
  windows are told apart by list order, not by a tier label (AWS extended tiers).
- `NextSupportTransition` sets `MonthlyCost` to the window's own pointer, not a copy. A copy allocated 8 B per
  call and broke the 0-allocs/op contract on a reader that has no reason to copy.
- The shared cases live in `sdk/go/testing/testdata/support_lifecycle_cases.json`. Go and TypeScript readers
  must answer the same rows; add new readers' cases there, not in one SDK only.

## License Model Pattern (609-itam-support-lifecycle, US3)

- `LicenseFields` and `ValidateLicenseFields` (`sdk/go/testing/license.go`) hold the rule for both cost
  responses; `ValidateProjectedLicense` and `ValidateEstimateLicense` read a response. Prices are optional
  doubles (non-nil is present, zero is real), hints are at most 128 bytes, and any field on a dry-run
  projected response is `ErrLicenseWithDryRun`. The rule is advisory: no price is summed or compared with
  `cost_per_month`.
- `ValidateRecommendationLicense` (`recommendation_license.go`): UNSPECIFIED is valid on every action, a
  known target only on MODIFY or MIGRATE. `ValidateRecommendation` merges the spot and license checks into
  one guard (`validateRecommendationFocusFields`).
- The projected and estimate validators use one call-site guard that also covers `support_lifecycle`
  (`validateProjectedITAM` / `validateEstimateITAM` hold the wraps). Measured with `_Valid` A/B against main,
  the layout of the binary moves the result by about 4 points between otherwise identical builds, so compare
  several 15-round runs, not one.
- License examples live in `examples/support-lifecycle/license/`, a subdirectory, because the lifecycle
  example test globs only the top level and requires a lifecycle in each file.

## License Entitlement Pattern (609-itam-support-lifecycle, US4)

- `LicenseEntitlementSourceService` is its own service (not `SupplementalDatasetService`), not resource-scoped, no
  coverage field. Rules: `sdk/go/testing/license_entitlement.go`; `pluginsdk` aliases and delegates; wiring is in
  `optionalServices` (`licenses`), `registerConnect`, `healthServiceNames`, and the gRPC register in `serveGRPC`.
- Page tokens are scoped: `paginateScopedRecords` (`supplemental.go`) binds a token to a scope string. The scope is
  `%d %q %q %q` of the effective page size, publisher, product, and edition, and `\x00` separates it from the
  offset. An unset `as_of` is never in the scope. Plain `paginateRecords` (scope "") still issues bare offsets.
- The walk is shared: `followPages` lives in `sdk/typescript/packages/client/src/clients/pagination.ts`, used by the
  supplemental and license-entitlement clients.
- Metric `UNSPECIFIED` is valid (FR-024); `data-model.md` says "not UNSPECIFIED", which disagrees. Publisher and
  product are required.

## Lifecycle and Vulnerability Source Pattern (609-itam-support-lifecycle, US2 and US5)

- `SupportLifecycleSourceService` and `VulnerabilitySourceService` are price-free batch services over
  `ProductLookup` items (1 to 100). Each has a provider interface, a capability (21 and 23), a `Mock*Source`,
  and `Run*Conformance`. `Serve` infers the capability and registers the service on gRPC and Connect.
- Rules are in `sdk/go/testing` (`support_lifecycle_source.go`, `vulnerability.go`); `pluginsdk` delegates. A
  source answer may carry dates but never a phase or a cost (`ValidateSourceSupportLifecycle`).
- Vulnerability counts are `optional int32`. Unset is unknown, zero is none known. Read presence with a nil
  check, never a getter, or unknown reads as a clean resource.
- Coverage uses separate maps (`supported_lifecycle` 9, `supported_vulnerabilities` 10) so the released
  `supported_resources` is unchanged. Each reuses the `supported_resources` grammar but drops the providers subset
  rule. `AdvertisesLifecycle` and `AdvertisesVulnerabilities` skip a source only on a provider key with no match.
- Scorer input carries the lifecycle (`ResourceRecommendationInfo.support_lifecycle`, 9) and counts
  (`vulnerabilities`, 10). The scorer validator checks the envelope only; one bad entry never fails a batch.
- The license entitlement service is separate from `SupplementalDatasetService` and not resource-scoped; see
  the License Entitlement Pattern above.

## ITAM Benchmark Guard Pattern (609-itam-support-lifecycle, Phase 8)

- One call-site guard per cost response (`validateProjectedITAM`, `validateEstimateITAM`) covers license,
  lifecycle, and the dry-run rule. Per-field guards were rejected in R7 for the 6 ns path.
- Layout noise is larger than the rule cost. A `_Valid` benchmark moved by several points between builds that
  differ only in a new proto field. Compare A/B against a detached `origin/main` worktree with prebuilt test
  binaries, alternate runs, and take medians. Also build a compiled-out control, so layout and code cost can be
  separated. Measured numbers are in `specs/609-itam-support-lifecycle/research.md` R7.
- Confirm frame sizes with `go build -gcflags=-S` and grep the `TEXT` line of each validator. A grown frame is
  a real cost even when the benchmark noise hides it.
- The lifecycle readers, lifecycle, vulnerability, and entitlement response validators each have a benchmark at
  0 allocs/op next to their rule (`support_lifecycle_test.go`, `vulnerability_test.go`, `license_entitlement_test.go`).
