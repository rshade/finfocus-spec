# Feature Specification: Black-Box TCP & Binary Conformance Runner

**Feature Branch**: `629-blackbox-conformance`

**Created**: 2026-12-17

**Status**: Complete

**Input**: User description: "feat(testing): add black-box TCP binary conformance runner in sdk/go/testing" (issue #762,
Stage 1 of spike #732)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Certify any compiled plugin binary via startup protocol (Priority: P1)

A plugin author or CI pipeline wants to certify a compiled FinFocus plugin binary (written in Go, TypeScript,
Python, or any language) against the official conformance suite without embedding Go interfaces or importing Go
implementation packages. The runner launches the binary, parses its `PORT=<n>` stdout handshake, connects over
loopback TCP gRPC, runs the requested conformance level (`Basic`, `Standard`, or `Advanced`), gracefully shuts
down the child process with `SIGTERM`, and returns the standard `ConformanceResult`.

**Why this priority**: This unlocks true end-to-end certification of compiled binaries and lays the foundation
for certifying non-Go plugins from a single canonical test suite.

**Independent Test**: Compile a standalone plugin binary implementing `PORT=<n>` startup and graceful `SIGTERM`
shutdown, pass its path to `RunBinaryConformance`, and verify Basic, Standard, and Advanced suites pass.

**Acceptance Scenarios**:

1. **Given** a compiled plugin binary following `docs/PLUGIN_STARTUP_PROTOCOL.md`, **When** `RunBinaryConformance`
   runs at `ConformanceLevelBasic`, `ConformanceLevelStandard`, or `ConformanceLevelAdvanced`, **Then** it starts
   the binary, parses `PORT=<n>`, executes the full suite over TCP gRPC, stops the binary cleanly, and returns a
   passing `ConformanceResult`.
2. **Given** a binary that fails to emit `PORT=<n>`, emits an invalid port, exits early, times out on startup,
   ignores `SIGTERM`, or exits non-zero on shutdown, **When** `BinaryHarness` or `RunBinaryConformance` runs,
   **Then** it cleans up any child process and returns a typed error naming the failure mode plus captured stderr.
3. **Given** a binary that writes additional lines to stdout after `PORT=<n>`, **When** the harness runs long
   conformance suites, **Then** stdout and stderr draining prevents pipe buffer deadlocks.

---

### User Story 2 - Run conformance against an already-running TCP endpoint or gRPC connection (Priority: P2)

A developer running a plugin in a container, debugger, or language-specific test runner wants to execute
conformance directly against a `host:port` TCP address or an existing `grpc.ClientConnInterface` without the test
runner managing the child process lifecycle.

**Why this priority**: Separates transport execution from process management so external test orchestrators
(Docker, Vitest, pytest) can drive the exact same suite.

**Independent Test**: Start a gRPC plugin server on a loopback TCP listener, call `RunConformanceOnAddress` and
`RunConformanceWithConn`, and verify identical results to `RunConformance`.

**Acceptance Scenarios**:

1. **Given** a `grpc.ClientConnInterface`, **When** `RunConformanceWithConn`, `Suite.RunConn`, or
   `Suite.RunCategoryConn` runs, **Then** all Spec Validation, RPC Correctness, Performance, and Concurrency
   checks execute identically to the in-memory `bufconn` path without duplicating test logic.
2. **Given** a `host:port` address, **When** `RunConformanceOnAddress` runs, **Then** it dials via TCP with a
   bounded dial timeout, waits for `connectivity.Ready`, runs the suite, and closes the connection.
3. **Given** `nil` connections or empty/blank addresses, **When** called, **Then** the runner fails fast with
   `ErrNilConnection` or `ErrEmptyAddress`.

---

### User Story 3 - Certify optional services over TCP connections (Priority: P3)

A plugin developer building an optional service (`PolicySourceService`, `CostEventSourceService`,
`AllocatorService`, `RecommendationScorerService`, `CostParseService`, `UsageSourceService`, supplemental,
lifecycle, license, or vulnerability services) in any language wants to run that service's conformance suite
over `BinaryHarness.Conn()` or any `grpc.ClientConnInterface`.

**Why this priority**: Spike #732 targets multi-language plugins across core and optional services; reusing a
single `BinaryHarness` connection keeps every optional conformance suite portable.

**Independent Test**: Expose all optional mock services on a loopback TCP `grpc.Server`, dial with `DialTCP`,
and pass all eleven `Run*ConformanceWithConn` runners.

**Acceptance Scenarios**:

1. **Given** a `grpc.ClientConnInterface` connected to a server implementing an optional service, **When** the
   corresponding `Run*ConformanceWithConn` function is called, **Then** all contract scenarios run over TCP.
2. **Given** a `nil` connection passed to any `Run*ConformanceWithConn`, **When** called, **Then** the subtest
   fails fast with a clear message before issuing RPCs.

### Edge Cases

- `BinaryHarness.Stop()` MUST close the gRPC `ClientConn` before sending `SIGTERM` so server `GracefulStop()` is
  not blocked by open HTTP/2 connections.
- `BinaryHarness.Start(ctx)` uses the caller `ctx` only as a startup deadline; child process lifetime MUST use an
  independent cancellable context owned by `BinaryHarness` so canceling a startup timeout context does not kill
  a running plugin after `Start` returns.
- `BinaryHarness.Stop()` is idempotent and safe to call even if `Start` failed or was never called.
- `ParsePortAnnouncement` rejects leading whitespace, trailing tokens, zero, leading zeros, negative numbers, and
  ports > 65535 while trimming a trailing `\n` or `\r\n` (a lone `\r` is rejected) with zero heap allocations on
  valid announcements.
- On Unix, `BinaryHarness` runs the plugin in its own process group and signals the group, so a plugin started by
  a launcher that does not `exec` is cleaned up too.
- `sdk/go/testing` MUST NOT import `sdk/go/pluginsdk`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `TestHarness` MUST support creation from an external `grpc.ClientConnInterface` via
  `NewTestHarnessWithConn`, and `ConformanceSuite` MUST provide `RunConn` and `RunCategoryConn` sharing execution
  logic with `Run` and `RunCategory`.
- **FR-002**: `sdk/go/testing` MUST provide `RunConformanceWithConn`, `RunConformanceOnAddress`,
  `RunConformanceOnAddressContext`, `DialTCP`, and `ParsePortAnnouncement`.
- **FR-003**: `sdk/go/testing` MUST provide `BinaryConfig`, `BinaryHarness` (`NewBinaryHarness`, `Start`, `Stop`,
  `Conn`, `Client`, `Address`, `Port`, `Stderr`), `RunBinaryConformance`, and `RunBinaryConformanceContext`.
- **FR-004**: `BinaryHarness` MUST implement the `PORT=<n>` stdout startup handshake per
  `docs/PLUGIN_STARTUP_PROTOCOL.md`, drain stdout/stderr asynchronously with bounded stderr capture (64 KiB), wait
  for `connectivity.Ready` while monitoring early child exit, send `SIGTERM` on `Stop()`, and escalate to `SIGKILL`
  after `ShutdownTimeout`.
- **FR-005**: All eleven optional service conformance files in `sdk/go/testing` MUST expose a
  `Run*ConformanceWithConn` entry point sharing scenario logic with their in-process `bufconn` counterparts.
- **FR-006**: `sdk/go/pluginsdk` MUST re-export `BinaryConfig`, `RunConformanceWithConn`,
  `RunConformanceOnAddress`, and `RunBinaryConformance`.
- **FR-007**: `docs/conformance.md` and `sdk/go/testing/README.md` MUST document black-box TCP and binary
  conformance usage and the cross-language startup contract.

### Success Criteria *(mandatory)*

- **SC-001**: A compiled Go mock plugin binary passes `RunBinaryConformance` at Basic, Standard, and Advanced levels.
- **SC-002**: A compiled `pluginsdk.Run` example plugin binary passes `pluginsdk.RunBinaryConformance` end-to-end.
- **SC-003**: `BenchmarkParsePortAnnouncement` runs at `0 allocs/op` on valid announcements.
- **SC-004**: All failure modes (empty path, missing binary, invalid port, early exit, exit after port, startup
  timeout, ignored SIGTERM, non-zero shutdown exit) return expected sentinel errors and leak no processes.
- **SC-005**: `go test -race -count=1 ./...`, `golangci-lint run`, and repo schema/markdown/yaml validators pass.
