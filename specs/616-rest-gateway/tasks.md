---
description: "Tasks for REST gateway coverage and call headers"
---

# Tasks: REST gateway coverage and call headers

**Input**: Design documents from `/specs/616-rest-gateway/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Required by the feature specification and issue #739.

**Organization**: Tasks are grouped by user story. Each story can be tested on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3)

## Path Conventions

- Middleware sources: `sdk/typescript/packages/middleware/`
- Host documentation: `sdk/typescript/README.md`

## Phase 1: Setup

**Purpose**: Record the feature directory for this checkout

- [x] T001 Write `.specify/feature.json` with `feature_directory` `specs/616-rest-gateway`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The credential and trace helpers every later story uses

**Critical**: User story work that sends headers depends on this module

- [x] T002 Add `sdk/typescript/packages/middleware/src/call-headers.ts` with the Apache 2.0 header, the published
  limits, and redacted string and JSON forms
- [x] T003 Export the header module from `sdk/typescript/packages/middleware/src/index.ts`
- [x] T004 Append `callHeaderInterceptor()` after caller interceptors in
  `sdk/typescript/packages/middleware/src/transport.ts`

**Checkpoint**: A credential set can be built and applied to a Connect header without the gateway

---

## Phase 3: User Story 1 - Reach every service over JSON (Priority: P1)

**Goal**: The eight remaining services are optional gateway clients

**Independent Test**: Post `{}` to each new method with the client configured (200) and omitted (404)

### Tests for User Story 1

- [x] T005 [P] [US1] Add the configured, omitted, and unknown-method cases in
  `sdk/typescript/packages/middleware/test/gateway-services.test.ts`

### Implementation for User Story 1

- [x] T006 [US1] Register the eight clients in `sdk/typescript/packages/middleware/src/gateway.ts` and keep
  `costSourceClient` required

**Checkpoint**: User Story 1 works with forwarding left off

---

## Phase 4: User Story 2 - Send the published call headers (Priority: P2)

**Goal**: Callers can build, read, and send credential and trace headers

**Independent Test**: The Node transport test observes both headers, and invalid inputs fail without quoting secrets

### Tests for User Story 2

- [x] T007 [P] [US2] Add limit, case, duplicate, redaction, and trace cases in
  `sdk/typescript/packages/middleware/test/call-headers.test.ts`
- [x] T008 [US2] Add the Node transport header test in `sdk/typescript/packages/middleware/test/call-headers.test.ts`

### Implementation for User Story 2

- [x] T009 [US2] Implement create, read, and apply behavior in `sdk/typescript/packages/middleware/src/call-headers.ts`
  so messages omit names, values, and rejected trace ids
- [x] T010 [US2] Keep `Credentials` construction inside the class so declaration emit does not leak a unique-symbol
  factory

**Checkpoint**: User Story 2 passes without any gateway forwarding

---

## Phase 5: User Story 3 - Forward incoming call headers only when asked (Priority: P3)

**Goal**: Opt-in forwarding with a safe default

**Independent Test**: Forwarding off ignores headers. Forwarding on copies a valid pair and rejects a repeated
credential header before upstream runs

### Tests for User Story 3

- [x] T011 [P] [US3] Add the four forwarding cases in `sdk/typescript/packages/middleware/test/gateway-services.test.ts`

### Implementation for User Story 3

- [x] T012 [US3] Add `forwardCallHeaders` to `sdk/typescript/packages/middleware/src/gateway.ts`, defaulting off, and
  return HTTP 400 with code `invalid_argument` for a malformed set

**Checkpoint**: All three stories pass together

---

## Phase 6: Documentation and verification

**Purpose**: Host-facing docs and the focused checks

- [x] T013 [P] Document the eight clients, `forwardCallHeaders`, and the header helpers in `sdk/typescript/README.md`,
  including the Fetch `Headers` duplicate limitation
- [x] T014 Run `tsc --noEmit` and `vitest run` from `sdk/typescript/packages/middleware` and fix every failure in this
  feature

---

## Dependencies

- T002 blocks T004, T007, T008, T009, and T012
- T006 depends on T005's routes existing in the same change
- T012 depends on T002 and T006
- T013 and T014 are last

## Parallel example

T005 and T007 edit different test files and can be written together. T008 extends the file T007 creates, so it follows
T007.

## Implementation notes

- No proto edit and no `make generate`
- Do not edit `sdk/go/proto` or `sdk/typescript/**/generated`
- Do not change Go credential or trace behavior
- `setup-plan.sh` and `update-agent-context.sh` stay unused
