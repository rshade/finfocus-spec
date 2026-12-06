# Specification Quality Checklist: Support Lifecycle, License Model, and Source Services

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-04
**Feature**: [spec.md](../spec.md)

## Content Quality

- [x] No implementation details (languages, frameworks, APIs). This is a protocol spec, so it names wire
  fields and RPCs as the product, as specs 585 through 608 do. It names no language or framework beyond the
  Go and TypeScript SDKs the constitution requires.
- [x] Focused on user value and business needs
- [x] Written for non-technical stakeholders as far as a protocol spec allows
- [x] All mandatory sections completed

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [x] Success criteria are technology-agnostic
- [x] All acceptance scenarios are defined
- [x] Edge cases are identified
- [x] Scope is clearly bounded
- [x] Dependencies and assumptions identified

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria
- [x] User scenarios cover primary flows
- [x] Feature meets measurable outcomes defined in Success Criteria
- [x] No implementation details leak into specification

## Notes

- Defaults chosen here, open to overrule in clarify: the AWS extended-tier handling, the 128-byte and
  16-window and 100-item caps, dry-run rejection, the modify-only license target, and counts-only
  vulnerabilities.

### Quickstart walk (Phase 8, 2026-12-05)

Each scenario in `quickstart.md` was run or located in the worktree. The boxes above are unchanged.

- 1 Proto and generated code: `make buf-lint` passes. `buf breaking` against a `git archive origin/main proto
  buf.yaml` passes. `make generate` leaves every file under `sdk/go/proto` and the TypeScript generated tree
  byte-identical (sha256 before and after).
- 2 Lifecycle read-back (US1): `go test -run 'SupportLifecycle|SupportPhaseAt|TimeToEndOfLife'` on `pluginsdk` and
  `testing` passes (151 tests). The rows in `TestValidateSupportLifecycle` cover overlap ("end after the next
  start"), unordered windows ("start before the previous start"), and negative cost ("monthly cost negative").
- 3 Source fills dates (US2): `-run SupportLifecycleSource` passes (23 tests). Coverage skip is
  `TestAdvertisesSourceCoverage`. The priced-window rejection is the "lifecycle window with a monthly cost"
  row of `TestValidateGetSupportLifecyclesResponse`, which includes a zero cost.
- 4 License and recommendation (US3): `-run License` passes (152 tests), including
  `TestWithProjectedCostLicenseSetsFields`, `TestLicenseResponseRejectsNegativePriceAndNamesField`,
  `TestValidateRecommendationLicenseTargetRejectedOnOtherActions`, and `TestNewLicenseRecommendationIsValid`.
- 5 Entitlements (US4): `-run LicenseEntitlement` passes (75 tests). Paging is
  `TestLicenseEntitlementPagesThroughWalk`, the unfiltered and filtered calls are
  `TestLicenseEntitlementWithoutFilters`, `Unimplemented` without the service is
  `TestLicenseEntitlementNotRegistered`, and the arithmetic warning is `TestCheckLicenseEntitlementArithmetic`.
- 6 Vulnerabilities and scorer input (US5): `-run 'Vulnerab|ScorerResourceInfo'` passes (49 tests).
  `TestVulnerabilitySummaryUnsetCountIsUnknown` covers unset versus zero, and a negative count fails
  `TestValidateVulnerabilitySummary`.
- 7 TypeScript parity: `npm run build`, `npm test`, and `npm run lint` in `sdk/typescript` pass for all three
  workspaces, including the client's `index-exports.test.ts` and the shared case table.
- 8 Examples and docs: `-run TestSupportLifecycleExamples` passes (17 tests), including
  `TestSupportLifecycleExamplesEveryFile`, which covers all ten JSON files, `license/` included.
  `make lint-markdown` passes.
- 9 Performance and full gate: the `_Valid` A/B is in `research.md` R7, with 0 allocs/op on every valid
  path and all three under 10 percent. `make test` passes. The root `golangci-lint run ./...` and `make lint-go`
  are covered in the Phase 8 report.

SC-007 depends on T066b (correcting the live issue bodies). That task needs the owner, so SC-007 is open.
