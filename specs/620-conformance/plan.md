# Implementation Plan: Conformance Gaps for Usage, Cost RPCs, and Connect

**Branch**: `620-conformance` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/620-conformance/spec.md`

## Summary

Add six Standard RPC-correctness checks, `RunUsageSourceConformance` over bufconn and Connect,
and `RunConnectTransportConformance` for status parity. Strict capability probes cover dry run,
dismiss, and historical carbon. Batch cost and resource-type resolution accept a successful SDK
fallback. History stays ungated until #738. Disposable ids avoid live dismissals. The testing
package converts gRPC status to Connect errors itself and does not import pluginsdk.

## Technical Context

**Language/Version**: Go 1.27.1

**Primary Dependencies**: existing bufconn harness, `google.golang.org/grpc`,
`connectrpc.com/connect/v2`, generated `pbc` and `pbcconnect`

**Storage**: N/A

**Testing**: `go test` for `sdk/go/testing` and the pluginsdk tests that call
`RunStandardConformance`

**Target Platform**: library (Go conformance harness)

**Project Type**: protocol specification repository with Go and TypeScript SDKs

**Performance Goals**: the new checks are single RPCs. They are not added to the performance or
concurrency categories. No new allocation budget on the hot validators.

**Constraints**: no proto change, testing must not import pluginsdk, Apache 2.0 header on new
source files, do not edit `AGENTS.md`, `CLAUDE.md`, or `GEMINI.md`, do not edit `CHANGELOG.md`

**Scale/Scope**: six Standard checks, one usage runner, one Connect pass, three docs

## Constitution Check

*GATE: Passed before implementation. Re-checked after design.*

- **Proto first**: No proto change. The RPCs already exist. Gate satisfied by not inventing a
  history capability.
- **SDK parity**: No new RPC or message field. The TypeScript client is unchanged. The work is
  a Go certification tool.
- **Test-first**: Tests cover the mock suite, a declared carbon miss, dismiss NotFound, the
  usage reference and an unspecified mode, and Connect parity on the mock.
- **Backward compatibility**: Legacy empty capability lists still run the real checks.
  Unimplemented carbon, dismiss, and history pass for the mock. Batch and resolve success still
  passes when those capabilities are absent.
- **Headers**: New Go files carry the Apache 2.0 header.
- **Documentation integrity**: `docs/conformance.md`, `docs/usage-source.md`, and
  `sdk/go/testing/README.md` name the entry points. `CHANGELOG.md` stays under release-please.
- **Agent context**: `update-agent-context.sh` was not run. Shared agent files are left for the
  session owner.

## Project Structure

### Documentation (this feature)

```text
specs/620-conformance/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/conformance-gaps.md
└── tasks.md
```

### Source Code

```text
sdk/go/testing/
├── capabilities.go                      # strict probes for three capabilities
├── concurrency.go                       # method name constants
├── rpc_correctness.go                   # register the six checks
├── costsource_gap_conformance.go        # six checks and structural validators
├── usage_source_conformance.go          # RunUsageSourceConformance
├── connect_status.go                    # local status conversion and rpcCode
├── connect_transport_conformance.go     # RunConnectTransportConformance
└── export_test.go                       # RunUsageScenariosForTest
```

**Structure Decision**: New checks live in new files so `rpc_correctness.go` stays within the
length linters. Connect adapters live next to the runners. Docs stay in the three files the
issue named.
