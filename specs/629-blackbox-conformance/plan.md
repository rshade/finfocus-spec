# Implementation Plan: Black-Box TCP & Binary Conformance Runner

**Branch**: `629-blackbox-conformance` | **Date**: 2026-12-17 | **Spec**: [spec.md](./spec.md)

## Summary

Add a black-box TCP and binary conformance runner in `sdk/go/testing` (Stage 1 of spike #732, issue #762) so
compiled plugin binaries in any language can be launched via the `PORT=<n>` protocol and certified end-to-end over
gRPC TCP (`grpc.ClientConnInterface`), alongside direct address/connection runners and `*WithConn` variants for
all eleven optional service conformance suites.

## Technical Context

**Language/Version**: Go 1.27.1 (`go.mod`)
**Primary Dependencies**: `google.golang.org/grpc`, `google.golang.org/grpc/connectivity`, `os/exec`, `syscall`
**Storage**: N/A
**Testing**: `go test -race`, compiled `testdata` mock and `pluginsdk.Run` binaries, `golangci-lint`
**Target Platform**: Linux / POSIX plugin binaries and local loopback TCP gRPC servers
**Project Type**: Go SDK conformance testing framework
**Performance Goals**: Zero allocations on `ParsePortAnnouncement`; loopback TCP latency well under Standard/Advanced
thresholds
**Constraints**: `sdk/go/testing` MUST NOT import `sdk/go/pluginsdk`; zero `.proto` changes
**Scale/Scope**: Core `CostSourceService` (Basic/Standard/Advanced) plus all 11 optional plugin services

## Constitution Check

| Principle | Result |
| --- | --- |
| I Proto first | N/A. Pure SDK testing runner; zero `.proto` changes needed. |
| II Multi-provider | Pass. Provider-agnostic black-box gRPC transport. |
| III, IV Separation | Pass. `sdk/go/testing` stays isolated from `sdk/go/pluginsdk`. |
| V Test first | Pass. Unit, lifecycle, failure-mode, optional-service, and compiled binary tests cover all paths. |
| VI Compatibility | Pass. Existing `Run`, `RunCategory`, and `RunConformance` signatures unchanged. |
| VII, XIV Documentation | Pass. `docs/conformance.md`, `sdk/go/testing/README.md`, and agent docs updated together. |
| VIII Performance | Pass. Zero-alloc `ParsePortAnnouncement` benchmarked; shared `ConformanceSuite` execution. |
| XI Headers | Pass. Apache 2.0 header included in every new Go source file. |

## Project Structure

```text
sdk/go/testing/harness.go                           # NewTestHarnessWithConn
sdk/go/testing/conformance.go                       # buildConformanceSuite, RunConn, RunCategoryConn, RunConformanceWithConn
sdk/go/testing/binary_runner.go                     # ParsePortAnnouncement, DialTCP, BinaryConfig, BinaryHarness, RunBinary*
sdk/go/testing/*_conformance.go (11 files)          # Run*ConformanceWithConn entry points
sdk/go/testing/testdata/mockplugin/main.go          # Standalone compiled mock plugin binary for E2E & failure tests
sdk/go/testing/binary_runner_test.go                # Unit, failure-mode, benchmark, optional-service, and E2E binary tests
sdk/go/pluginsdk/conformance.go                     # BinaryConfig, RunConformanceWithConn, RunConformanceOnAddress, RunBinaryConformance
sdk/go/pluginsdk/testdata/exampleplugin/main.go     # Standalone compiled pluginsdk.Run binary
sdk/go/pluginsdk/binary_conformance_test.go         # E2E pluginsdk.Run conformance test
docs/conformance.md                                 # Black-box TCP and binary conformance documentation
sdk/go/testing/README.md                            # Quickstart examples
docs/README.md                                      # Documentation index entry
```
