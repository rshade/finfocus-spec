# Tasks: Support Lifecycle, License Model, and Source Services

**Input**: Design documents from `specs/609-itam-support-lifecycle/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/wire-contract.md,
contracts/sdk-contract.md, quickstart.md

**Tests**: Required. The constitution is test-first: every story writes its tests before the code, and the
tests fail until the code exists. Tests are table-driven, with no redundant cases.

**Organization**: Tasks are grouped by user story. All proto changes land in Phase 2 in one pass, because
generated code is shared and a second `make generate` would conflict. Each story then adds SDK code, tests,
and docs for its own slice.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 to US5, from spec.md
- Every new Go and TypeScript file carries the Apache 2.0 header used by its neighbors
- Never edit `sdk/go/proto/` or generated TypeScript by hand. Never add comments that restate code.

## Phase 1: Setup

- [X] T001 Re-verify on `origin/main` that the planned tags are free: `GetProjectedCostResponse` 19 to 25,
  `EstimateCostResponse` 9 to 15, `Recommendation` 22, `ResourceRecommendationInfo` 9 and 10,
  `GetPluginInfoResponse` 9 and 10, `PluginCapability` 21 to 23. Record the result at the top of
  `specs/609-itam-support-lifecycle/research.md` R1 if anything moved.
- [X] T002 Run `npm ci` in the repo root and in `sdk/typescript`, and `make generate` once to confirm the
  baseline is clean (`git status` shows nothing under `sdk/`).

---

## Phase 2: Foundational (blocks every story)

**Purpose**: All wire changes, generated code, and capability plumbing.

- [X] T003 Add enums `SupportPhase` (UNSPECIFIED, STANDARD, EXTENDED, END_OF_LIFE), `LicenseModel` (UNSPECIFIED,
  INCLUDED, BRING_YOUR_OWN, NONE), `LicenseMetric` (UNSPECIFIED, CORE, PROCESSOR, USER, DEVICE, OTHER) and
  `PLUGIN_CAPABILITY_LIFECYCLE_SOURCE = 21`, `PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS = 22`,
  `PLUGIN_CAPABILITY_VULNERABILITY_SOURCE = 23` in `proto/finfocus/v1/enums.proto`, with comments.
- [X] T004 Add messages `SupportPhaseWindow` (phase, optional start inclusive, optional end exclusive,
  `optional double monthly_cost`), `SupportLifecycle` (product, version, current_phase, `phases` = 4, optional
  `as_of` = 5), `VulnerabilitySummary` (`optional int32` critical, high, medium, low; optional `as_of`),
  `ProductLookup` (resource, product, version) in `proto/finfocus/v1/costsource.proto`, per
  `contracts/wire-contract.md`.
- [X] T005 Add `support_lifecycle` = 19, `license_model` = 20, `license_included_monthly_cost` = 21,
  `bring_your_own_monthly_cost` = 22, `license_product` = 23, `license_edition` = 24, `license_publisher` = 25
  to `GetProjectedCostResponse`, the same seven at 9 to 15 on `EstimateCostResponse`, and update the stale
  "MUST use field 9 or later" comment, in `proto/finfocus/v1/costsource.proto`.
- [X] T006 Add `Recommendation.target_license_model` = 22, `ResourceRecommendationInfo.support_lifecycle` = 9 and
  `vulnerabilities` = 10, and `GetPluginInfoResponse.supported_lifecycle` = 9 and
  `supported_vulnerabilities` = 10 (both `map<string, ProviderResources>`) in
  `proto/finfocus/v1/costsource.proto`.
- [X] T007 [P] Create `proto/finfocus/v1/support_lifecycle.proto`: `SupportLifecycleSourceService.GetSupportLifecycles`,
  request (`repeated ProductLookup items`), `SupportLifecycleResult` (`oneof` lifecycle or `ResourceError`),
  response (`repeated SupportLifecycleResult results`).
- [X] T008 [P] Create `proto/finfocus/v1/vulnerability.proto`: `VulnerabilitySourceService.GetVulnerabilities`,
  request, `VulnerabilityResult` (`oneof` summary or `ResourceError`), response.
- [X] T009 [P] Create `proto/finfocus/v1/license_entitlement.proto`: `LicenseEntitlement` (publisher, product,
  edition, metric, owned, `optional double consumed`, `optional double available`, `agreement_id` = 8),
  `GetLicenseEntitlementsRequest` (publisher, product, edition, as_of, page_size, page_token), response
  (entitlements, next_page_token, total_count), `LicenseEntitlementSourceService`.
- [X] T010 Run `make generate`, `make buf-lint`, and `buf breaking` against an archive of `origin/main`
  (`git archive origin/main proto buf.yaml` into a scratch directory). Keep `buf.build/connectrpc/go:v1.21.0`
  pinned and do not commit a `connectrpc.com/connect/v2` rewrite. Depends on T003 to T009.
- [X] T011 Capability plumbing in `sdk/go/pluginsdk/capability_compat.go` and `sdk/go/pluginsdk/sdk.go`: raise
  `maxValidCapability` to 23, `optionalCapabilities` from 12 to 15, add three `legacyCapabilityNames`
  (`supports_lifecycle_source`, `supports_license_entitlements`, `supports_vulnerability_source`), extend
  `warnInferredOnlyCapabilities`, and update the `IsValidCapability` bounds test.
- [X] T012 [P] Add the three capability names to `schemas/plugin_manifest.schema.json` and
  `schemas/plugin_registry.schema.json`; make `TestSchemaDrift` in `sdk/go/registry/` pass.
- [X] T013 In `sdk/go/pluginsdk/sdk.go` declare the provider interfaces (`SupportLifecycleSourceProvider`,
  `VulnerabilitySourceProvider`, `LicenseEntitlementProvider`) and add `lifecycle`, `vulnerabilities`, and
  `licenses` fields to `optionalServices`. Adapters, `registerConnect`, and `healthServiceNames` entries are
  added by each story (T033, T052, T061), so this phase builds without validators that do not exist yet.
- [X] T014 [P] Generalize `IsBatchTooLarge` (`sdk/go/testing/scorer_limits.go`, re-exported in
  `sdk/go/pluginsdk/scorer.go`) to recognize the two new services' `ErrorInfo` domains; add `MaxSourceBatchSize`
  (100) and a shared `ValidateBatchSize` helper in `sdk/go/testing/source_batch.go`, with a table test.
- [X] T015 [P] Regenerate and confirm the TypeScript bindings compile: `cd sdk/typescript/packages/client && npm run
  build`.

**Checkpoint**: Wire contract final, `go build ./...` passes, `make test` passes.

---

## Phase 3: User Story 1 - A host sees when a price will jump (P1) MVP

**Goal**: A cost response carries a typed support lifecycle that validates, with helpers that answer "which
phase at time T" and "when does support end".

**Independent Test**: Quickstart scenarios 1 and 2: a mock plugin returns a lifecycle, it validates, the
helpers answer for dated and dateless windows, and a dry-run response with a lifecycle is rejected.

### Tests (write first, confirm they fail)

- [X] T016 [P] [US1] `sdk/go/testing/support_lifecycle_test.go`: table tests for `ValidateSupportLifecycle`:
  nil window, unspecified or unknown window phase, dates contradicting list order, end not after start,
  NaN/Inf/negative `monthly_cost`, invalid `as_of`, more than 16 windows, product or version over 128 bytes,
  product not matching `a-z0-9._-`, an empty lifecycle, and a product-only hint (valid). Windows with no dates
  are valid.
- [X] T017 [P] [US1] Create the shared case file `sdk/go/testing/testdata/support_lifecycle_cases.json` and
  `sdk/go/pluginsdk/support_lifecycle_test.go`: `SupportPhaseAt`, `NextSupportTransition`,
  `TimeToEndOfLife`, `SupportPhaseMismatch` over the shared case file
  `sdk/go/testing/testdata/support_lifecycle_cases.json` (dated, dateless, overlapping contain, unset-end rule,
  unknown, never-zero-for-unknown). Warn-once test for unknown phase values using `captureWarnerLog`.
- [X] T018 [P] [US1] Validator tests in `sdk/go/pluginsdk/validation_test.go`: projected and estimate responses
  with a lifecycle, a dry-run response carrying one is rejected, and a response marshalled without any new
  field still unmarshals and validates (FR-034). Add `BenchmarkValidateGetProjectedCostResponse_Valid`
  A/B variants; the valid path stays 0 allocs/op.
- [X] T019 [P] [US1] `sdk/typescript/packages/client/test/support-lifecycle.test.ts`: helpers read the same Go
  case file through `new URL('../../../../go/testing/testdata/support_lifecycle_cases.json', import.meta.url)`;
  builder clones its input.

### Implementation

- [X] T020 [US1] `sdk/go/testing/support_lifecycle.go`: `ValidateSupportLifecycle`, sentinels
  (`ErrInvalidSupportLifecycle`, `ErrSupportLifecycleWithDryRun`), 128-byte and 16-window limits, error text
  naming `support_lifecycle.phases[i].end`. Zero allocations on valid input; no clock reads.
- [X] T021 [US1] `sdk/go/pluginsdk/support_lifecycle.go`: aliases, `SupportPhaseAt`, `NextSupportTransition`,
  `TimeToEndOfLife`, `SupportPhaseMismatch`, `CheckSupportLifecycleConsistency`, `SupportTransition`.
  Effective-end rule: an unset end on the last window is open-ended; an unset end on an earlier window runs to
  the next start when set, otherwise unknown. Unknown phase reads as unspecified via `unknownValueWarner`.
- [X] T022 [US1] Wire into `ValidateGetProjectedCostResponse` and `ValidateGetEstimateCostResponse`
  (`sdk/go/pluginsdk/validation.go`, `sdk/go/testing/validation.go`) behind one inlined `!= nil` guard with the
  wrap in `validateProjectedSupportLifecycle` / `validateEstimateSupportLifecycle`. Check frame size with
  `go build -gcflags=-S` and A/B the `_Valid` benchmark against a `main` worktree.
- [X] T023 [US1] Options `WithProjectedCostSupportLifecycle` and `WithEstimateSupportLifecycle` in
  `sdk/go/pluginsdk/support_lifecycle.go` (deep copy via `proto.CloneOf`, no validation).
- [X] T024 [US1] `MockPlugin` fields (`SupportLifecycle`) in `sdk/go/testing/mock_plugin.go`: deep copy, never
  on dry-run; add a resource in each phase. Add `RPCCorrectness_GetProjectedCostSupportLifecycle` (Standard)
  in `sdk/go/testing/support_lifecycle_conformance.go` and register it; update the conformance count tests.
- [X] T025 [P] [US1] TypeScript: `sdk/typescript/packages/client/src/utils/support-lifecycle.ts`
  (`supportPhaseAt`, `nextSupportTransition`, `timeToEndOfLife`, `supportPhaseMismatch`, returning `undefined`
  for unknown; iterate dates by `Date`) and `src/builders/support-lifecycle.ts` (`SupportLifecycleBuilder`).
  Export from the client index and `test/index-exports.test.ts`. Target ES2018 (no `Object.hasOwn`).
- [X] T026 [P] [US1] Examples: `examples/support-lifecycle/` AWS (EKS), Azure (AKS LTS), GCP, Kubernetes
  lifecycle responses as JSON, loaded through protojson in a Go test (`examples/` validation, constitution II).
- [X] T027 [P] [US1] `docs/support-lifecycle.md`: field meanings, the unset-end rule, the two AWS extended
  tiers told apart by list order and dates, the past-support-end flag, never-summed rule.

**Checkpoint**: US1 is independently shippable. `make test`, `golangci-lint run ./...`, TS tests pass.

---

## Phase 4: User Story 2 - A source fills dates a pricing plugin does not have (P2)

**Goal**: A price-free lifecycle source service answers a batch with per-item results; hosts skip sources by
coverage; the merge rule is documented and testable.

**Independent Test**: Quickstart scenarios 3 and 4: a mock source answers a mixed batch (known, unknown,
failed), the batch cap rejects 101, and coverage skipping follows `supported_lifecycle`.

### Tests

- [X] T028 [P] [US2] `sdk/go/testing/support_lifecycle_source_test.go`: request and response validators: empty
  batch, 101 items, invalid item, result with both record and error, error with OK code or
  `resource_type_unsupported`, a source answer with a set `current_phase` or any `monthly_cost`, result count
  not equal to item count, unknown (neither set) valid.
- [X] T029 [P] [US2] `sdk/go/pluginsdk/support_lifecycle_source_test.go`: gRPC and Connect `Serve` paths:
  registration only when the provider is implemented, health listing, `Unimplemented` mapping without
  `rpc error:` prefix, `IsBatchTooLarge` with reason `BATCH_TOO_LARGE`, a service-only plugin gets the
  inferred-only capability warning.
- [X] T030 [P] [US2] Coverage tests in `sdk/go/testing/supported_resources_test.go` and
  `sdk/go/pluginsdk/plugin_info_test.go`: `supported_lifecycle` accepted without the providers-subset rule,
  rejected for bad entries; `AdvertisesLifecycle` true when no map or no key, false when key present and no
  entry matches. Add `PluginInfo.Validate` and `Serve` rejection paths.
- [X] T031 [P] [US2] `sdk/typescript/packages/client/test/support-lifecycle-source.test.ts` (msw): batch call,
  per-item result decoding.

### Implementation

- [X] T032 [US2] `sdk/go/testing/support_lifecycle_source.go`: `ValidateProductLookup`,
  `ValidateGetSupportLifecyclesRequest`, `ValidateGetSupportLifecyclesResponse`,
  `ValidateSourceSupportLifecycle`, sentinels; reuse `ValidateBatchSize` (T014).
- [X] T033 [US2] `sdk/go/pluginsdk/support_lifecycle_source.go`: unexported gRPC and Connect adapters (using
  `toConnectError`), delegating validators, `registerConnect` and `healthServiceNames` entries.
- [X] T034 [US2] Coverage: `WithSupportedLifecycle` and `WithSupportedVulnerabilities` options, validation
  variant of `ValidateSupportedResources` that skips the providers-subset rule, `AdvertisesLifecycle` and
  `AdvertisesVulnerabilities`, and the `GetPluginInfo` wiring (`sdk/go/pluginsdk/plugin_info.go`,
  `supported_resources.go`, `sdk/go/testing/supported_resources.go`).
- [X] T035 [US2] `MockSupportLifecycleSource` in `sdk/go/testing/support_lifecycle_mock.go` (coverage map,
  unknown product, per-item error) and `RunSupportLifecycleSourceConformance` in
  `sdk/go/testing/support_lifecycle_source_conformance.go` over the shared `bufconnHarness`: alignment,
  unknown-is-normal, batch cap, coverage skipping, per-item error, `Unimplemented`.
- [X] T036 [P] [US2] TypeScript `SupportLifecycleSourceClient` in
  `sdk/typescript/packages/client/src/clients/support-lifecycle-source.ts`, exported from the index.
- [X] T037a [P] [US2] Add `sdk/go/testing/testdata/support_lifecycle_merge_cases.json` (plugin windows, source
  windows, expected merged result: match by phase and occurrence, plugin phase and cost win, unmatched source
  window appended with cost unset, a merge that breaks ordering not applied, a later implied phase flagged)
  and a Go test and a TypeScript test that replay it with a small test-only reference merge, so FR-016 is
  executable. The SDK ships no merge helper; core owns the join.
- [X] T037 [P] [US2] Extend `docs/support-lifecycle.md` with the source service and the merge rule (match by
  phase and occurrence, plugin wins on phase and cost, a later implied phase raises the flag, unmatched source
  windows are appended with cost unset); add a short merge example to `examples/support-lifecycle/`.

**Checkpoint**: US1 and US2 work independently. `make test` passes.

---

## Phase 5: User Story 3 - A host knows which license model was priced (P2)

**Goal**: Cost responses carry the license model, the two prices, and the three hints; a recommendation can
carry a typed license target; plugin developers get a helper, a mock, an example, and guidance.

**Independent Test**: Quickstart scenarios 5 and 6.

### Tests

- [X] T038 [P] [US3] `sdk/go/testing/license_test.go`: `ValidateLicenseFields`: unknown model value,
  NaN/Inf/negative price, either price alone, hint over 128 bytes for publisher, product, and edition, any
  license field on a dry-run response, prices with `LICENSE_MODEL_NONE` allowed.
- [X] T039 [P] [US3] `sdk/go/testing/recommendation_license_test.go`: `ValidateRecommendationLicense`:
  UNSPECIFIED valid on every action, a set target valid on MODIFY and MIGRATE only, unknown value rejected.
- [X] T040 [P] [US3] `sdk/go/pluginsdk/license_test.go`: a response without the new license fields still
  decodes and validates (FR-034), options deep-copy, `NewLicenseRecommendation` builds a
  valid recommendation (impact populated), `ValidateRecommendation` guard keeps the unset path at 0 allocs
  (`BenchmarkValidateRecommendation`).
- [X] T041 [P] [US3] `sdk/typescript/packages/client/test/license.test.ts`: the generated
  `GetProjectedCostResponse`, `EstimateCostResponse`, and `Recommendation` types round-trip the new fields
  (presence of the optional doubles, zero distinct from unset). The client has no cost-response builders, so
  none are added.

### Implementation

- [X] T042 [US3] `sdk/go/testing/license.go` and `sdk/go/testing/recommendation_license.go`: validators and
  sentinels (`ErrInvalidLicenseFields`, `ErrLicenseWithDryRun`, `ErrInvalidRecommendationLicense`).
- [ ] T043 [US3] Wire the license rule into the projected and estimate validators and `ValidateRecommendation`
  behind single guards with wrapper helpers; A/B benchmarks against `main` (as T022). OPEN: the cumulative
  projected `_Valid` delta vs main is +10.1 to +14.4 percent across runs (budget 10); see the Phase 5 report.
- [X] T044 [US3] `sdk/go/pluginsdk/license.go`: `WithProjectedCostLicense` and `WithEstimateLicense`
  (model, included, byol, publisher, product, edition) and `NewLicenseRecommendation`.
- [X] T045 [US3] `MockPlugin` license fields (`LicenseModel`, `LicenseIncludedMonthlyCost`,
  `BringYourOwnMonthlyCost`, `LicensePublisher`, `LicenseProduct`, `LicenseEdition`) in
  `sdk/go/testing/mock_plugin.go`; a mock license recommendation in the recommendations path.
- [X] T046 [P] [US3] `docs/license-model.md`: fields, whole-resource monthly basis, the saving core computes
  from the two prices, guidance for plugin developers on emitting `target_license_model` and `impact`, and a
  caution that a displayed saving is conditional on an available entitlement.
- [X] T047 [P] [US3] Examples under `examples/support-lifecycle/`: an AWS RDS license-included versus BYOL pair,
  an Azure Hybrid Benefit pair, and one GCP and one Kubernetes case showing `LICENSE_MODEL_NONE`.

**Checkpoint**: US1 to US3 work. `make test` passes.

---

## Phase 6: User Story 4 - A host reads the licenses an organization owns (P3)

**Goal**: A separate `LicenseEntitlementSourceService` pages entitlement records with filters.

**Independent Test**: Quickstart scenario 7.

### Tests

- [X] T048 [P] [US4] `sdk/go/testing/license_entitlement_test.go`: request validator (negative page size, filter
  length), response validator (non-finite or negative quantity, `consumed` and `available` optional, duplicate
  key `(publisher, product, edition, metric, agreement_id)` by pairwise up to 64 and map above, 0 allocs up to
  64, no arithmetic check), `as_of` unset means now and a malformed `as_of` is rejected,
  `CheckLicenseEntitlementArithmetic`, `PaginateLicenseEntitlements` (page size 0 means
  50, above 1000 clamps, exact `total_count`, stable order, token scoped to filters and page size).
- [X] T049 [P] [US4] `sdk/go/pluginsdk/license_entitlement_test.go`: a request without filters still works
  (FR-034), gRPC and Connect registration, health listing, `Unimplemented`, capability inference to
  `LICENSE_ENTITLEMENTS`.
- [X] T050 [P] [US4] `sdk/typescript/packages/client/test/license-entitlement-source.test.ts`: client, iterator
  stops on a repeated token, default page size only when missing or zero.

### Implementation

- [X] T051 [US4] `sdk/go/testing/license_entitlement.go`: validators, `PaginateLicenseEntitlements` (reusing
  `validateDatasetRequest`-style paging helpers and `findDuplicate` with a top-level key func),
  `CheckLicenseEntitlementArithmetic`, sentinels.
- [X] T052 [US4] `sdk/go/pluginsdk/license_entitlement.go`: adapters (using `toConnectError`), aliases,
  `registerConnect` and `healthServiceNames` entries.
- [X] T053 [US4] `MockLicenseEntitlementSource` (`sdk/go/testing/license_entitlement_mock.go`) and
  `RunLicenseEntitlementConformance` (`sdk/go/testing/license_conformance.go`): paging, filters, empty result,
  `Unimplemented`.
- [X] T054 [P] [US4] TypeScript `LicenseEntitlementSourceClient` with `getLicenseEntitlements` and a
  `licenseEntitlements` iterator in `sdk/typescript/packages/client/src/clients/license-entitlement-source.ts`.
- [X] T055 [P] [US4] Extend `docs/license-model.md` with the entitlements service and the unique key.

**Checkpoint**: US4 independently verifiable.

---

## Phase 7: User Story 5 - A scorer ranks an upgrade by support and vulnerabilities (P3)

**Goal**: The scorer's resource info carries the lifecycle and a vulnerability summary; a vulnerability source
service supplies the summary.

**Independent Test**: Quickstart scenarios 8 and 9.

### Tests

- [X] T056 [P] [US5] `sdk/go/testing/vulnerability_test.go`: `ValidateVulnerabilitySummary` (negative counts,
  invalid `as_of`, band counts optional so unknown is not zero), request and response validators,
  per-item result rules, batch cap.
- [X] T057 [P] [US5] `sdk/go/testing/scoring_test.go`: `ValidateScoreRecommendationsRequest` stays
  envelope-only for a malformed lifecycle or summary; the cache-key doc rule is asserted in
  `sdk/go/testing/scorer_conformance_test.go` (two requests differing only by `as_of` share a key).
- [X] T058 [P] [US5] `sdk/go/pluginsdk/vulnerability_source_test.go`: gRPC and Connect registration, health,
  `Unimplemented`, `supported_vulnerabilities` coverage skip.
- [X] T059 [P] [US5] `sdk/typescript/packages/client/test/vulnerability-source.test.ts`.

### Implementation

- [X] T060 [US5] `sdk/go/testing/vulnerability.go`: validators and sentinels; reuse `ValidateBatchSize`.
- [X] T061 [US5] `sdk/go/pluginsdk/vulnerability_source.go`: adapters (using `toConnectError`), aliases,
  `registerConnect` and `healthServiceNames` entries.
- [X] T062 [US5] `MockVulnerabilitySource` (`sdk/go/testing/vulnerability_mock.go`) and
  `RunVulnerabilitySourceConformance` (`sdk/go/testing/vulnerability_conformance.go`).
- [X] T063 [US5] Scorer conformance: send a recommendation whose resource info carries both new fields and
  check the scorer accepts it, in `sdk/go/testing/scorer_conformance.go`; assert in one test that
  `resource.support_lifecycle` and `resource.vulnerabilities` are accepted `omitted_fields` paths (paths
  resolve by protoreflect, so no list needs updating).
- [X] T064 [P] [US5] TypeScript `VulnerabilitySourceClient` in
  `sdk/typescript/packages/client/src/clients/vulnerability-source.ts`.
- [X] T065 [P] [US5] `docs/vulnerability-source.md` (CVSS v3 bands, counts only, unknown not zero) and update
  `docs/recommendation-scoring.md` (new fields, cache key ignores both `as_of`, host fills from the merged
  lifecycle).

**Checkpoint**: all five stories independently verifiable.

---

## Phase 8: Polish and Cross-Cutting

- [X] T066 [P] Update `PLUGIN_DEVELOPER_GUIDE.md`, `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`,
  `README.md`, the client README (compile-check TypeScript blocks one per file as `.mts`), and `CLAUDE.md`
  Recent Changes by hand. Do not run `.specify/scripts/bash/update-agent-context.sh`.
- [X] T066a [P] Add benchmarks (0 allocs/op on valid input) for `SupportPhaseAt`, `NextSupportTransition`,
  `ValidateSupportLifecycle`, `ValidateGetSupportLifecyclesResponse` and `ValidateGetVulnerabilitiesResponse`
  at 64 items, and `ValidateGetLicenseEntitlementsResponse` at 64 records, in the matching `_test.go` files
  (constitution VIII).
- [ ] T066b Post the corrected bodies of issues #692, #693, and #694 from this spec so SC-007 holds. This edits
  live issues: ask the owner before running `gh issue edit`.
- [X] T067 [P] Add one `examples/` JSON validation test covering every file in `examples/support-lifecycle/`.
- [X] T068 Run the full gate in the worktree: `make generate && git diff --exit-code -- sdk/`, `make buf-lint`,
  `buf breaking` against an `origin/main` archive, `make test`, `go test -v -tags=integration ./sdk/go/testing/`,
  `go test -v -run TestConformance ./sdk/go/testing/`, `golangci-lint run ./...`, `make lint-markdown`,
  `make lint-yaml`, `make validate-npm`, and in `sdk/typescript`: `npm run build`, `npm test`, lint. Also
  confirm godoc on every new exported Go symbol (80% coverage gate) and that the README code blocks compile
  (constitution XIV).
- [X] T069 Run the benchmark A/B for `BenchmarkValidateGetProjectedCostResponse_Valid`,
  `BenchmarkValidateGetEstimateCostResponse_Valid`, `BenchmarkValidateRecommendation` against a `main` worktree
  with prebuilt test binaries; record results in `specs/609-itam-support-lifecycle/research.md` R7. Pass
  criteria: 0 allocs/op and at most 10 percent slower than `main` on every `_Valid` benchmark; otherwise split
  the guard and measure again.
- [X] T070 Walk every scenario in `quickstart.md` and tick them off in `checklists/requirements.md` notes.
- [X] T071 Do not hand-edit `CHANGELOG.md`; write `PR_MESSAGE.md` (gitignored) with a conventional-commit
  header of at most 72 characters (`feat(proto): ...`, scope from the commitlint enum, never `specs`), body
  lines at most 100, ending `Closes #692`, `Closes #693`, `Closes #694`; validate with
  `cat PR_MESSAGE.md | npx commitlint`.

---

## Dependencies and Order

- Phase 1 then Phase 2. Phase 2 blocks everything.
- US1 has no story dependencies (MVP). US2 depends on US1's validator for `SupportLifecycle`. US3 depends only
  on Phase 2. US4 depends on Phase 2. US5 depends on US1 (lifecycle validator) and US2 (`ValidateBatchSize`,
  coverage helpers for vulnerabilities).
- Within a story: tests first (they fail), then validators, then pluginsdk wiring, then mocks and conformance,
  then TypeScript and docs.
- Same-file serialization: tasks that edit `sdk/go/testing/mock_plugin.go`, `sdk/go/pluginsdk/validation.go`,
  `sdk/go/pluginsdk/sdk.go`, `costsource.proto`, or `docs/` shared files are not marked [P] against each other.

## Parallel Examples

- US1 tests T016, T017, T018, T019 run together; T025, T026, T027 run together after T021.
- After Phase 2, US3 and US4 can run in parallel with US1 and US2 (different files), except the shared
  `mock_plugin.go` edits (T024, T045).

## Implementation Strategy

- MVP: Phase 1, Phase 2, US1. It ships the lifecycle on cost responses with helpers.
- Then US3 (license model, high plugin value), US2, US4, US5. The spec ships as one minor version, so the
  release waits for all five; each checkpoint keeps `main` green.
