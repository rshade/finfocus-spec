# Tasks: Policy Source Service

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), [contracts/policy-source.md](./contracts/policy-source.md)

Tests are written first and must fail before the code that satisfies them (constitution V).
Every new source file carries the Apache 2.0 header.

## Phase 1: Failing tests (constitution V)

These fail to compile until the protocol exists.

- [X] T001 [US1] Write failing tests in `sdk/go/pluginsdk/policy_source_test.go`: 3 results in request order
  over gRPC and Connect; status code preserved; a plugin without a provider answers Unimplemented; health
  check lists the service; capability inferred only for a provider, legacy `supports_policy_source`; the
  inferred-capabilities warning
- [X] T002 [US2] Write failing table tests in `sdk/go/testing/policy_source_test.go` covering every row of
  data-model.md, each message naming `resources[i]` or `results[i].evaluation.outcomes[j]`; batch sizes 0,
  1, 100, 101 with the `BATCH_TOO_LARGE` reason; unlisted provider accepted; 0-alloc test and benchmark;
  duplicate detection above 64 outcomes
- [X] T003 [US3] Write failing tests in `sdk/go/testing/policy_source_mock_test.go`: mock passes conformance;
  unlisted type is unknown; answers are copies
- [X] T004 [P] [US3] Write failing `sdk/typescript/packages/client/test/policy-source.test.ts` and extend
  `test/index-exports.test.ts`

## Phase 2: Foundational (protocol)

- [X] T005 Create `proto/finfocus/v1/policy_source.proto` with `PolicySourceService`,
  `EvaluatePoliciesRequest/Response`, `PolicyResult`, `PolicyEvaluation`, `PolicyRuleOutcome`,
  `PolicyOutcome`, `PolicySeverity` per data-model.md, with comments stating each rule (FR-001, FR-003,
  FR-004, FR-005, FR-006, FR-007, FR-008) and the transport-size note from research R3
- [X] T006 Add `PLUGIN_CAPABILITY_POLICY_SOURCE = 24` to `proto/finfocus/v1/enums.proto`
- [X] T007 Run `make generate`; confirm Go and TypeScript bindings and `buf breaking` against `origin/main`

## Phase 3: User Story 1 - report policy results (P1, MVP)

**Goal**: a plugin implementing the provider is served over gRPC and Connect and advertises the capability.
**Independent test**: `go test ./sdk/go/pluginsdk/ -run Polic`

- [X] T008 [US1] Add `PolicySourceProvider` and register it in `optionalServices` (gRPC, Connect, health) in
  `sdk/go/pluginsdk/sdk.go`; add transport adapters in `sdk/go/pluginsdk/policy_source.go`
- [X] T009 [US1] Infer the capability (`optionalCapabilities` 16, `maxValidCapability` 24) in
  `sdk/go/pluginsdk/plugin_info.go`, add the legacy name in `capability_compat.go`, and the warning in
  `usage_source.go`
- [X] T010 [P] [US1] Add `policy_source` to the capability enum in `schemas/plugin_manifest.schema.json` and
  `schemas/plugin_registry.schema.json` (FR-014)

## Phase 4: User Story 2 - reject malformed requests and answers (P2)

**Goal**: hosts and plugins share one set of checks.
**Independent test**: `go test ./sdk/go/testing/ -run Polic`

- [X] T011 [US2] Move the production descriptor limits to
  `sdk/go/internal/descriptorlimits` (research R2), and give the batch-size helper a field name plus
  `PolicySourceErrorDomain` in `sdk/go/testing/source_batch.go` (research R3)
- [X] T012 [US2] Implement validators and sentinels in `sdk/go/testing/policy_source.go`
- [X] T013 [US2] Alias and delegate them in `sdk/go/pluginsdk/policy_source.go`

## Phase 5: User Story 3 - write and certify a plugin (P3)

**Goal**: a mock, a conformance section, a guide, and a TypeScript client.
**Independent test**: `RunPolicySourceConformance` passes; `npm test` passes.

- [X] T014 [US3] Implement `MockPolicySource` in `sdk/go/testing/policy_source_mock.go`
- [X] T015 [US3] Implement the harness and `RunPolicySourceConformance` (scenarios in research R4) in
  `sdk/go/testing/policy_source_conformance.go`
- [X] T016 [US3] Add `sdk/typescript/packages/client/src/clients/policy-source.ts`, export it and
  `POLICY_SOURCE_ERROR_DOMAIN`, and recognize that domain in the batch-too-large check
- [X] T017 [US3] Write `docs/policy-source.md`: contract, minimal Go example, no pass for an unevaluated
  resource, host removes credential-named keys and secret values (FR-013). The example calls
  `ValidateEvaluatePoliciesRequest` first, because `Serve` does not

## Phase 6: Polish

- [X] T018 [P] Update `README.md`, `docs/README.md`, `PLUGIN_DEVELOPER_GUIDE.md`,
  `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`, `sdk/typescript/README.md`
- [X] T019 [P] Add a "Policy Source Pattern" section to `CLAUDE.md`
- [X] T020 Compile the guide's Go example and the TypeScript README example, then run every gate in
  quickstart.md and the pick-issue Phase 4 list

## Dependencies

T001 to T004 come first, then T005 to T007, which block the code. User story 2 (T011 to T013) shares only
`pluginsdk/policy_source.go` with story 1. Story 3 depends on story 2's validators. Phase 6 is last.
