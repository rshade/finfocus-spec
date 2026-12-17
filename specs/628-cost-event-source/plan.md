# Implementation Plan: Cost Event Source Service

**Branch**: `628-cost-event-source` | **Date**: 2026-12-16 | **Spec**: [spec.md](./spec.md)

## Summary

Add `CostEventSourceService.ListCostEvents`, an optional, strictly read-only, unary cursor-polled RPC returning
chronologically ordered `CostEvent` records and an opaque `next_cursor` (Option A from spike #733, issue #761).
Includes `PLUGIN_CAPABILITY_COST_EVENT_SOURCE` (26), Go validators, `MockCostEventSource`,
`RunCostEventSourceConformance`, `pluginsdk.CostEventSourceProvider` & `CostEventSourceClient` with
`IterateCostEvents`, TypeScript `CostEventSourceClient` & `RESTGateway` wiring, schema updates, and documentation.

## Technical Context

**Language/Version**: Go 1.27.1, Protocol Buffers v3 (buf 1.32.1), TypeScript 7 (`sdk/typescript`)
**Primary Dependencies**: `google.golang.org/grpc`, `connectrpc.com/connect/v2`, `protobuf-es` v2, `currency` package
**Storage**: N/A (stateless)
**Testing**: `go test` with `bufconn`, `golangci-lint`, `vitest`, `ajv` schema validation
**Target Platform**: Plugin processes and host clients (Go and TypeScript)
**Project Type**: Protocol specification and multi-language SDK
**Performance Goals**: `0 allocs/op` for `ValidateCostEvent`, `ValidateListCostEventsRequest`, and
`ValidateListCostEventsResponse` (pages <= 64 events)
**Constraints**: Strictly additive (`buf breaking` clean), stateless normalization only (Constitution III & IV)
**Scale/Scope**: Default page size 50, max clamped page size 1000

## Constitution Check

| Principle | Result |
| --- | --- |
| I Proto first | Pass. New `cost_event.proto` + `PLUGIN_CAPABILITY_COST_EVENT_SOURCE = 26`, then `make generate` |
| II Multi-provider | Pass. Open `provider` string; no fixed cloud-only vocabulary |
| III Consumes, does not calculate | Pass. No threshold evaluation math or rolling-window aggregation |
| IV Strict separation | Pass. No ack/dismiss state, no alert routing/webhooks |
| V Test first | Pass. Validator, mock, and conformance tests written before implementation |
| VI Compatibility | Pass. Additive only; `buf breaking` clean |
| VII, XIV Documentation | Pass. Guide, READMEs, proto comments, and spec updated together |
| VIII Performance | Pass. Zero-alloc assertions and benchmarks required |
| X Patterns | Pass. Mirrors `PolicySourceService` / `LicenseEntitlementSourceService` |
| XI Headers | Pass. Apache 2.0 header in every new file |
| XII Capability discovery | Pass. Auto-inferred from `CostEventSourceProvider` |
| XIII SDK sync | Pass. Go and TypeScript SDKs + `RESTGateway` updated together |

## Project Structure

```text
proto/finfocus/v1/cost_event.proto
proto/finfocus/v1/enums.proto
sdk/go/testing/cost_event.go
sdk/go/testing/cost_event_mock.go
sdk/go/testing/cost_event_conformance.go
sdk/go/testing/cost_event_test.go
sdk/go/testing/cost_event_mock_test.go
sdk/go/pluginsdk/cost_event.go
sdk/go/pluginsdk/cost_event_test.go
sdk/go/pluginsdk/cost_event_iterator_test.go
sdk/go/pluginsdk/{sdk,plugin_info,capability_compat,usage_source,client_services,page_iterator}.go
sdk/go/registry/domain_test.go
schemas/{plugin_manifest,plugin_registry}.schema.json
sdk/typescript/packages/client/src/clients/{pagination,cost-event-source}.ts
sdk/typescript/packages/client/src/index.ts
sdk/typescript/packages/client/test/{cost-event-source,index-exports}.test.ts
sdk/typescript/packages/middleware/src/gateway.ts
sdk/typescript/packages/middleware/test/gateway-services.test.ts
docs/cost-event-source.md
```
