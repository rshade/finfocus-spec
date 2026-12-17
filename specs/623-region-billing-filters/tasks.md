# Tasks: Region and billing-mode pre-filters

**Input**: Design documents from `specs/623-region-billing-filters/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

## Phase 1: Contract

- [x] T001 Update `supported_resources`, `supported_lifecycle`, and `supported_vulnerabilities` comments in
      `proto/finfocus/v1/costsource.proto` (FR-001, FR-003, FR-004, FR-007)
- [x] T002 Run `make generate` and do not hand-edit generated bindings

## Phase 2: User Story 2 — publish or reject a filter (P2)

- [x] T003 Accept optional billing modes and regions in `sdk/go/testing/supported_resources.go` for pricing coverage
      only, and keep the empty-list errors for the other two maps (FR-006, FR-007, FR-008)
- [x] T004 Add `WithSupportedBillingModes` and `WithSupportedRegions` in `sdk/go/pluginsdk/supported_resources.go`
      (FR-010)
- [x] T005 Cover accept, reject, copy, and alloc paths in `sdk/go/testing/supported_resources_test.go` and
      `sdk/go/pluginsdk/supported_resources_test.go`

## Phase 3: User Story 1 — skip only a real exclusion (P1)

- [x] T006 Add `AdvertisesSupportedResource` in `sdk/go/testing/supported_resources.go` and
      `pluginsdk.AdvertisesResource`, leaving `AdvertisesResourceType` type-only (FR-002, FR-003, FR-005)
- [x] T007 Add `sdk/go/testing/testdata/supported_resource_filters.json` and the Go and TypeScript readers (FR-011)
- [x] T008 Export `advertisesResource` from `sdk/typescript/packages/client/src/index.ts`

## Phase 4: User Story 3 — conformance (P3)

- [x] T009 Extend `RPCCorrectness_SupportedResourcesMatchSupports` with region hiding and an optional billing-mode hint
      via `WithBillingMode` (FR-009)
- [x] T010 Copy `AdvertisedBillingModes` and `AdvertisedRegions` on the mock in `sdk/go/testing/mock_plugin.go`

## Phase 5: Docs

- [x] T011 Update `PLUGIN_DEVELOPER_GUIDE.md`, `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`,
      `sdk/typescript/README.md`, `docs/support-lifecycle.md`, and `docs/vulnerability-source.md` (FR-004, FR-005,
      FR-007)
- [x] T012 Leave `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` unchanged

## Dependencies

T001 before T002. T003 before T006 and T009. T006 before T007. T010 before the conformance cases that use the mock
fields.

## Parallel opportunities

T004, T008, and T011 can proceed once T003 and T006 exist. T009 and T010 touch different files and can proceed together
after T003.
