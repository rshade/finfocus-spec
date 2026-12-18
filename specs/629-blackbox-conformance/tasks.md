# Tasks: Black-Box TCP & Binary Conformance Runner (`629-blackbox-conformance`)

## Phase 1: Core Connection Abstraction

- [x] T001 Claim issue #762 on GitHub (`processing:roadmap`)
- [x] T002 Add `NewTestHarnessWithConn` to `sdk/go/testing/harness.go`
- [x] T003 Add `RunConn`, `RunCategoryConn`, and `RunConformanceWithConn` to `sdk/go/testing/conformance.go`

## Phase 2: Black-Box TCP & Binary Runner

- [x] T004 Implement `ParsePortAnnouncement`, `DialTCP`, `RunConformanceOnAddress*`, `BinaryConfig`, `BinaryHarness`,
  and `RunBinaryConformance*` in `sdk/go/testing/binary_runner.go`

## Phase 3: Optional Service `*WithConn` Runners

- [x] T005 Add `Run*ConformanceWithConn` across all 11 optional service conformance files in `sdk/go/testing/`
- [x] T006 Re-export `BinaryConfig`, `RunConformanceWithConn`, `RunConformanceOnAddress`, and `RunBinaryConformance`
  in `sdk/go/pluginsdk/conformance.go`

## Phase 4: Tests, Benchmarks & Documentation

- [x] T007 Add `sdk/go/testing/testdata/mockplugin/main.go` and `sdk/go/testing/binary_runner_test.go`
- [x] T008 Add `sdk/go/pluginsdk/testdata/exampleplugin/main.go` and `sdk/go/pluginsdk/binary_conformance_test.go`
- [x] T009 Update `docs/conformance.md`, `sdk/go/testing/README.md`, `docs/README.md`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`
- [x] T010 Run full Go tests, benchmarks, `golangci-lint`, markdown/yaml/schema validators, and generate `PR_MESSAGE.md`
