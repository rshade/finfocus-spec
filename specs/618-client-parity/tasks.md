# Tasks: Go client parity

**Input**: Design documents from `specs/618-client-parity/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/go-client.md

**Tests**: Included. The issue requires unit tests, integration tests, and benchmarks.

**Organization**: Tasks follow the three user stories. All of them are done in this worktree.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3)

## Phase 1: Setup

**Purpose**: Confirm the change stays inside the existing module

- [x] T001 Confirm no proto, schema, or module dependency change in `go.mod` and `proto/finfocus/v1/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: One connect client and one error path for every new call

**Critical**: User stories depend on this phase

- [x] T002 Store `*connect.Client` on `Client` inside `NewClient` in `sdk/go/pluginsdk/client.go`
- [x] T003 Add `finishCall` and `errNilClientRequest` in `sdk/go/pluginsdk/client.go`

**Checkpoint**: New methods can share transport and error wrapping.

---

## Phase 3: User Story 1 - Remaining cost-source operations (Priority: P1)

**Goal**: `GetPluginInfo`, `DryRun`, `ResolveResourceTypes`, and `GetCarbonEmissions` on `Client`

**Independent Test**: Nil requests fail closed. A status from the plugin survives the wrap.

- [x] T004 [US1] Add the four methods in `sdk/go/pluginsdk/client.go` (FR-001, FR-003, FR-004, FR-005)
- [x] T005 [US1] Cover nil requests, `NotFound` status, and credential headers in
  `sdk/go/pluginsdk/client_services_test.go`

**Checkpoint**: Story 1 is callable on the existing client.

---

## Phase 4: User Story 2 - Nine service clients (Priority: P2)

**Goal**: Typed accessors that share the stored connect client

**Independent Test**: Fifteen RPCs succeed through one client. Usage and plugin info both send
the credential header. A gRPC client reaches plugin info and usage.

- [x] T006 [US2] Add the nine clients and unary methods in `sdk/go/pluginsdk/client_services.go`
  (FR-002, FR-003, FR-004)
- [x] T007 [US2] Serve all ten services on one `httptest` server and call them from one client in
  `sdk/go/pluginsdk/client_services_test.go`, including the gRPC smoke test

**Checkpoint**: Stories 1 and 2 share one transport.

---

## Phase 5: User Story 3 - Page walks (Priority: P3)

**Goal**: Opaque iterators for the six paged reads

**Independent Test**: Unit cases for order, opaque tokens, repeats, empty pages, cancel, and nil
inputs. Server cases for an unchanged caller request and the page-size split.

- [x] T008 [US3] Implement `RecordIterator` in `sdk/go/pluginsdk/page_iterator.go`
  (FR-008, FR-009, FR-010)
- [x] T009 [US3] Add the six constructors in `sdk/go/pluginsdk/page_iterator.go` (FR-006, FR-007)
- [x] T010 [P] [US3] Add iterator unit tests in `sdk/go/pluginsdk/page_iterator_test.go`
- [x] T011 [US3] Add server page-walk tests in `sdk/go/pluginsdk/client_services_test.go`
- [x] T012 [P] [US3] Add benchmarks in `sdk/go/pluginsdk/page_iterator_benchmark_test.go` (FR-011)

**Checkpoint**: Walks match the contract in `contracts/go-client.md`.

---

## Phase 6: Documentation

**Purpose**: FR-012 and constitution VII / XIV

- [x] T013 [P] Write `docs/go-client.md`
- [x] T014 [P] Update the method table and page-walk section in `sdk/go/pluginsdk/README.md` and
  the index row in `docs/README.md`

---

## Dependencies

- T002 and T003 block T004 and T006.
- T004 blocks T005. T006 blocks T007.
- T008 blocks T009. T009 blocks T011.
- T010 and T012 depend on T008 and can run beside T009.
- T013 and T014 depend on the method names from T004, T006, and T009.

## Parallel example

After T008, T010 and T012 can be written together. T013 and T014 touch different files.

## Implementation strategy

Ship story 1 first so hosts can drop `Inner()` for the four cost RPCs. Story 2 adds services
without a new dial. Story 3 adds walks on top of the unary methods, so a walk and a single page
share error wrapping.

## Notes

- Apache headers are on `client_services.go`, `page_iterator.go`, and the new test files.
- `ActualCostIterator`, registry, and observability were left out on purpose.
- Full `make validate` is the user's gate, not a task in this worktree session.
