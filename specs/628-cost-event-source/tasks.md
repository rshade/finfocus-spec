# Tasks: Cost Event Source Service

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), [contracts/cost-event-source.md](./contracts/cost-event-source.md)

## Phase 1: Design Spec & Protocol (Proto-First)

- [X] T001 Write design spec artifacts under `specs/628-cost-event-source/`
- [X] T002 Add `PLUGIN_CAPABILITY_COST_EVENT_SOURCE = 26` to `proto/finfocus/v1/enums.proto`
- [X] T003 Create `proto/finfocus/v1/cost_event.proto` with `CostEventSourceService.ListCostEvents`,
  `CostEvent`, `CostEventType`, `CostEventSeverity`, `ListCostEventsRequest`, `ListCostEventsResponse`
- [X] T004 Run `make generate` and verify `buf lint` and `buf breaking` against `origin/main`

## Phase 2: Failing Tests First (Constitution V)

- [X] T005 Write `sdk/go/testing/cost_event_test.go` covering `ValidateCostEvent`,
  `ValidateListCostEventsRequest`, `CostEventMatchesFilter`, `PaginateCostEvents`,
  `ValidateListCostEventsResponse`, zero-allocation checks, and benchmarks
- [X] T006 Write `sdk/go/testing/cost_event_mock_test.go` covering `MockCostEventSource` and
  `RunCostEventSourceConformance` (populated + empty)
- [X] T007 Verify new tests fail to compile before implementation

## Phase 3: Go Testing Implementation

- [X] T008 Implement validators, filter matching, and scoped cursor pagination in `sdk/go/testing/cost_event.go`
- [X] T009 Implement `MockCostEventSource` in `sdk/go/testing/cost_event_mock.go`
- [X] T010 Implement `CostEventSourceHarness` and `RunCostEventSourceConformance` in
  `sdk/go/testing/cost_event_conformance.go`
- [X] T011 Run `sdk/go/testing` tests and benchmarks; verify `0 allocs/op` on valid paths

## Phase 4: Schemas, Registry & Go Plugin SDK

- [X] T012 Update `schemas/plugin_manifest.schema.json`, `schemas/plugin_registry.schema.json`, and
  `sdk/go/registry/domain_test.go`
- [X] T013 Add `CostEventSourceProvider` registration, gRPC/Connect adapters, validators, capability inference,
  legacy compatibility, inferred-only warning, `CostEventSourceClient`, and `IterateCostEvents` in `sdk/go/pluginsdk/`
- [X] T014 Add and update tests in `sdk/go/pluginsdk/` (`cost_event_test.go`, `cost_event_iterator_test.go`,
  `conformance_test.go`, `parse_info_test.go`, `client_services_test.go`)

## Phase 5: TypeScript SDK & Middleware Parity

- [X] T015 Add `followCursorPages` in `sdk/typescript/packages/client/src/clients/pagination.ts`
- [X] T016 Add `CostEventSourceClient` in `sdk/typescript/packages/client/src/clients/cost-event-source.ts` and
  re-export in `src/index.ts`
- [X] T017 Register `CostEventSourceService` in `sdk/typescript/packages/middleware/src/gateway.ts`
- [X] T018 Add TypeScript client and gateway tests and run `npm run build && npm run test` in `sdk/typescript`

## Phase 6: Documentation & Verification

- [X] T019 Write `docs/cost-event-source.md` and update `docs/README.md`, `docs/go-client.md`, `README.md`,
  `PLUGIN_DEVELOPER_GUIDE.md`, `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`,
  `sdk/typescript/README.md`, `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md`
- [X] T020 Run full validation (`buf lint`, `buf breaking`, `go test ./...`, `golangci-lint run`,
  `npm run test`, TypeScript tests, benchmarks) and mark `specs/628-cost-event-source/` Complete
