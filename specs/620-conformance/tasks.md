# Tasks: Conformance Gaps for Usage, Cost RPCs, and Connect

**Input**: Design documents from `/specs/620-conformance/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/conformance-gaps.md

**Tests**: Required by the spec (mock suite, declared carbon miss, usage runner, Connect parity).

## Phase 1: Shared status and names

- [x] T001 Add method name constants for the six operations in `sdk/go/testing/concurrency.go`.
- [x] T002 Add `statusToConnect` and `rpcCode` in `sdk/go/testing/connect_status.go`.

## Phase 2: Standard checks (US1)

- [x] T003 Add strict probes for dry run, dismiss, and historical carbon in
  `sdk/go/testing/capabilities.go`.
- [x] T004 Implement the six checks in `sdk/go/testing/costsource_gap_conformance.go`.
- [x] T005 Register them from `RPCCorrectnessTests` in `sdk/go/testing/rpc_correctness.go`.
- [x] T006 Decline DryRun on `capabilityPlugin` when the capability is not implemented, in
  `capability_conformance_test.go`.
- [x] T007 Cover a declared carbon miss, dismiss NotFound, and an advertised batch
  Unimplemented in `costsource_gap_conformance_test.go`.

## Phase 3: Usage runner (US2)

- [x] T008 Implement `RunUsageSourceConformance` in `sdk/go/testing/usage_source_conformance.go`.
- [x] T009 Export `RunUsageScenariosForTest` from `sdk/go/testing/export_test.go`.
- [x] T010 Cover the reference source and an unspecified mode in
  `usage_source_conformance_test.go`.

## Phase 4: Connect pass (US3)

- [x] T011 Implement `RunConnectTransportConformance` in
  `sdk/go/testing/connect_transport_conformance.go`.
- [x] T012 Cover the reference mock in `connect_transport_conformance_test.go`.

## Phase 5: Documentation (FR-011)

- [x] T013 Name the checks and the Connect pass in `docs/conformance.md`.
- [x] T014 Name `RunUsageSourceConformance` in `docs/usage-source.md` and
  `sdk/go/testing/README.md`.

## Phase 6: Verification

- [x] T015 Run the focused `go test` set for `sdk/go/testing` and the pluginsdk Standard
  conformance callers. Fix failures. Leave `make validate` to the session owner.
