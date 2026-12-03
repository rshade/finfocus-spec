# Implementation Plan: Supported Resource Types on Plugin Info

**Branch**: `607-plugin-info-supported-resources` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/607-plugin-info-supported-resources/spec.md`

## Summary

Add `GetPluginInfoResponse.supported_resources` (field 8), a `map<string, ProviderResources>`
that reuses the registry message, so a running plugin can list per cloud the resource types it
prices. The list is a pre-filter hint: a host may skip a plugin only when the list has a key for
the resource's cloud and no entry matches, and Supports stays final. One validator and one
pattern matcher live in `sdk/go/testing`; `pluginsdk` delegates to them, checks the list at start
and on both plugin-info paths, and gives hosts `AdvertisesResourceType`. The mock can advertise a
list, a Standard conformance check catches a list that hides the sample type, and the TypeScript
client gains the same two helpers, checked against one shared case table. Design decisions are in
[research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27.1 (per go.mod), Protocol Buffers v3, TypeScript (SDK)

**Primary Dependencies**: google.golang.org/protobuf, google.golang.org/grpc,
connectrpc.com/connect, buf v1.32.1; no new dependencies

**Storage**: N/A (one map field on GetPluginInfoResponse)

**Testing**: `go test` (table tests, serve tests over bufconn and a listener, conformance harness,
benchmarks), vitest for the TypeScript helpers

**Target Platform**: Library SDKs and wire protocol

**Project Type**: Protocol specification with Go and TypeScript SDKs

**Performance Goals**: `PluginInfo.Validate` with no list unchanged (0 allocs/op).
`MatchResourceTypePattern` and `AdvertisesResourceType` 0 allocs/op. `ValidateSupportedResources`
0 allocs/op for a valid list of up to 64 entries per cloud

**Constraints**: Additive only (`buf breaking` clean). Generated code is never hand-edited. The
list is never copied into legacy metadata. Registry and manifest `supported_resources` rules are
not changed

**Scale/Scope**: One import and one field in `costsource.proto`, one validator and matcher file,
two plugin-info call sites, one mock field, one conformance check, one TS util, one shared case
table, four docs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
| --- | --- | --- |
| I. Proto first | PASS | Field 8 and the registry import land, then `make generate`, before SDK code |
| II. Multi-provider consistency | PASS | Keys are the five provider names; tests use `custom` only |
| III. Spec consumes, does not calculate | PASS | A routing hint; no pricing math |
| IV. Separation of concerns | PASS | Host routing that reads the hint stays in finfocus core (follow-up) |
| V. Test-first | PASS | Validator, matcher, serve, mock, conformance, and TS tests precede the code they cover |
| VI. Backward compatibility | PASS | New field number; empty map means no hint; `buf breaking` clean |
| VII. Documentation | PASS | Proto comments, developer guide, pluginsdk and testing READMEs (the testing README lists the checks), TS README |
| VIII. Performance | PASS | Empty-list guard and allocation-free matcher, with benchmarks (R6) |
| IX. Observability and validation | PASS | Start-up and both response paths use one validator; the log names the rule |
| X. Follow established patterns | PASS | Rules in `testing`, `pluginsdk` delegates and aliases the sentinel, as in 601 |
| XI. Copyright headers | PASS | Every new Go and TypeScript source file carries the Apache 2.0 header |
| XII. Automatic capability declaration | PASS | No capability is added or inferred; the hint is plain data |
| XIII. SDK synchronization | PASS | Go and TS bindings regenerated; TS gets matching helpers over a shared case table |
| XIV. Documentation integrity | PASS | README examples use exported names; exported symbols have godoc |

Post-design re-check: unchanged, all PASS. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/607-plugin-info-supported-resources/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── proto.md
│   ├── go-sdk.md
│   └── typescript-sdk.md
├── checklists/
│   └── requirements.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto                       # registry import, field 8
sdk/go/proto/finfocus/v1/                                # regenerated
sdk/typescript/packages/client/src/generated/            # regenerated
sdk/go/testing/supported_resources.go                    # ValidateSupportedResources, MatchResourceTypePattern
sdk/go/testing/supported_resources_test.go               # rules, matcher, shared table, benchmarks
sdk/go/testing/testdata/resource_type_patterns.json      # shared Go/TS case table
sdk/go/testing/supported_resources_conformance.go        # Standard check
sdk/go/testing/supported_resources_conformance_test.go
sdk/go/testing/capabilities.go                           # profile keeps providers and the list
sdk/go/testing/rpc_correctness.go                        # registers the check
sdk/go/testing/mock_plugin.go                            # AdvertisedResourceTypes
sdk/go/testing/mock_plugin_supported_resources_test.go
sdk/go/pluginsdk/supported_resources.go                  # aliases, AdvertisesResourceType, options
sdk/go/pluginsdk/supported_resources_test.go             # options, Validate, serve paths, benchmarks
sdk/go/pluginsdk/plugin_info.go                          # SupportedResources field, Validate call
sdk/go/pluginsdk/sdk.go                                  # both GetPluginInfo paths
sdk/typescript/packages/client/src/utils/supported-resources.ts
sdk/typescript/packages/client/src/index.ts              # exports
sdk/typescript/packages/client/test/supported-resources.test.ts
sdk/typescript/packages/client/test/index-exports.test.ts
PLUGIN_DEVELOPER_GUIDE.md
sdk/go/pluginsdk/README.md
sdk/go/testing/README.md                                 # conformance check list
sdk/typescript/README.md
CLAUDE.md / AGENTS.md                                    # edited by hand
```

**Structure Decision**: Existing layout. The harness registers the plugin directly, so
conformance validates the list the plugin returned before matching it. `pluginsdk.Serve` is the
path that refuses to hand a bad list to a host.

## Complexity Tracking

None.
