# Implementation Plan: Go client parity

**Branch**: `618-client-parity` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/618-client-parity/spec.md`

## Summary

Bring `pluginsdk.Client` up to the TypeScript plugin client for every plugin-served service the
issue names. Store the connect client `NewClient` already builds, add the four missing
cost-source methods, and add nine typed accessors that reuse it. One `RecordIterator` walks
recommendations, carbon, the three supplemental reads, and license entitlements. Decisions are in
[research.md](./research.md), state in [data-model.md](./data-model.md), and the host surface in
[contracts/go-client.md](./contracts/go-client.md).

Clarification was not required. The agent-context script was not run. The user updates
`AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` separately, so this plan does not call
`.specify/scripts/bash/update-agent-context.sh`.

## Technical Context

**Language/Version**: Go 1.27.1

**Primary Dependencies**: connectrpc.com/connect/v2, connecthttp, google.golang.org/protobuf
(no new dependency)

**Storage**: N/A (stateless client)

**Testing**: `go test` against `httptest` and connect handlers, plus benchmarks with `b.Loop`

**Target Platform**: Go hosts that call a plugin process

**Project Type**: SDK library

**Performance Goals**: Benchmarks for the new iterator. A one-page walk may allocate nothing. A
multi-page walk may allocate the seen-token map. No zero-alloc gate.

**Constraints**: No protobuf change. Preserve `wrapRPCError`. Do not edit generated code. Apache
headers on new Go files. Stay inside this worktree.

**Scale/Scope**: 4 cost methods, 9 service clients, 6 iterators, tests, and `docs/go-client.md`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Result |
| --- | --- |
| I Proto first | Pass. No proto or schema edit. The RPCs already exist |
| II Multi-provider | Pass. No billing mode and no provider example |
| III Consumes, does not calculate | Pass. The client forwards RPC results and does not price them |
| IV Separation of concerns | Pass. Client DX stays in `pluginsdk` and `docs/` |
| V Test first | Pass for this change. The principle's proto sequence does not apply because the contract is unchanged. Client tests cover the new calls |
| VI Compatibility | Pass. Additive methods. Existing nil-request text stays `request cannot be nil`. `ActualCostIterator` is untouched |
| VII, XIV Documentation | Pass. `docs/go-client.md`, the SDK README, and the docs index ship with the code |
| VIII Performance | Pass. Two iterator benchmarks. The safety map is allowed to allocate |
| IX Observability | Pass. No new log or metric. Errors keep the existing wrap |
| X Patterns | Pass. Mirrors `ActualCostIterator` and the TypeScript service clients |
| XI Headers | Pass. New Go files carry the Apache header. `client.go` already had none and keeps its package comment |
| XII Capability discovery | Pass. The client does not infer or advertise capabilities |
| XIII SDK sync | Pass. Go catches up to the existing TypeScript clients. No new RPC, so TypeScript needs no edit |

Re-checked after design. No violations, so no complexity tracking.

## Project Structure

### Documentation (this feature)

```text
specs/618-client-parity/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/go-client.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
sdk/go/pluginsdk/client.go                         shared connect client, four cost methods, finishCall
sdk/go/pluginsdk/client_services.go                nine typed clients
sdk/go/pluginsdk/page_iterator.go                  RecordIterator and six constructors
sdk/go/pluginsdk/client_services_test.go           integration tests
sdk/go/pluginsdk/page_iterator_test.go             iterator unit tests
sdk/go/pluginsdk/page_iterator_benchmark_test.go   iterator benchmarks
sdk/go/pluginsdk/README.md                         method table and short section
docs/go-client.md                                  host guide
docs/README.md                                     index row
```

## Post-design constitution check

The design adds no proto field, no generated edit, and no second transport. Error wrapping stays
on `wrapRPCError`. The page-size split and the token rule are testable without a server validator.
The constitution check still passes.
