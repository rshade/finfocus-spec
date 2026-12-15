# Tasks: JSON-LD for carbon, recommendation, and allocation records

**Input**: Design documents from `specs/617-jsonld-records/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/jsonld-records.md

**Tests**: Required by the specification (FR-012 and the acceptance scenarios).

**Organization**: One story at a time. Later stories depend on the shared field helpers.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: US1 carbon, US2 recommendation, US3 allocation, US4 NDJSON

## Phase 1 - Shared helpers

- [x] T001 Add personal-field hashing, finite-number checks, and reported-cost helpers in
  `sdk/go/jsonld/records_fields.go`
- [x] T002 Add document type constants in `sdk/go/jsonld/vocabulary.go` without changing billing types

## Phase 2 - User Story 1 (carbon)

- [x] T003 [US1] Serialize `CarbonEmissionRecord` in `sdk/go/jsonld/carbon_emission.go` with the
  empty-id hash and quantitative emissions
- [x] T004 [US1] Cover explicit zero, omitted nil value, id stability, UTF-8, and NaN in
  `sdk/go/jsonld/records_test.go`

## Phase 3 - User Story 2 (recommendation)

- [x] T005 [US2] Serialize recommendations in `sdk/go/jsonld/recommendation.go`,
  `recommendation_action.go`, `recommendation_resource.go`, and `recommendation_impact.go`
- [x] T006 [US2] Hash personal text by default and keep `WithRawPersonalFields` from revealing
  requester details
- [x] T007 [US2] Emit impact-metric deltas only when both sides share a unit, and test the one-sided
  and unit-mismatch cases in `sdk/go/jsonld/records_test.go`

## Phase 4 - User Story 3 (allocation)

- [x] T008 [US3] Serialize `AllocationRow` in `sdk/go/jsonld/allocation_row.go` with a clear subject,
  always-written costs, and an id that ignores costs and the note
- [x] T009 [US3] Cover zero costs, the hashed note, and id stability in
  `sdk/go/jsonld/records_test.go`

## Phase 5 - User Story 4 (NDJSON)

- [x] T010 [US4] Add NDJSON writers in `sdk/go/jsonld/ndjson.go` that compact pretty output and keep
  the JSON-array stream unchanged
- [x] T011 [US4] Cover line shape, nil records, max records, max size, cancel, and a short write in
  `sdk/go/jsonld/records_test.go`

## Phase 6 - Documentation and evidence

- [x] T012 [P] Add benchmarks in `sdk/go/jsonld/records_benchmark_test.go` and record the measured
  numbers in `sdk/go/jsonld/README.md`
- [x] T013 [P] Document the new types, privacy switch, and NDJSON in `sdk/go/jsonld/doc.go` and
  `sdk/go/jsonld/README.md`
- [x] T014 [P] Add generated examples and descriptions under `examples/jsonld/`

## Phase 7 - Verification

- [x] T015 Run `go test ./sdk/go/jsonld/ -count=1` and `golangci-lint run ./sdk/go/jsonld/...`
- [x] T016 Confirm shared agent files and `CHANGELOG.md` were not edited

## Dependencies

- US2, US3, and US4 depend on T001.
- T010 depends on T003, T005, and T008.
- T014 depends on the serializers so the examples can be generated from them.

## Parallel example

T012, T013, and T014 touch different files and can run together after the serializers exist.
