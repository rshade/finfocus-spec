# Implementation Plan: Policy Source Service

**Branch**: `613-policy-source-service` | **Date**: 2026-12-13 | **Spec**: [spec.md](./spec.md)

## Summary

Add `PolicySourceService.EvaluatePolicies`, a price-free batch source: up to 100 `ResourceDescriptor`s in, one
`PolicyResult` per resource out, in order. It follows the vulnerability source (#697) end to end: capability,
provider interface, `Serve` registration on gRPC and Connect, shared validators, mock, conformance, TypeScript
client, and guide. Decisions are in [research.md](./research.md), shapes in [data-model.md](./data-model.md),
and the public surface in [contracts/policy-source.md](./contracts/policy-source.md).

## Technical Context

**Language/Version**: Go 1.27.1, Protocol Buffers v3 (buf 1.32.1), TypeScript 6
**Primary Dependencies**: google.golang.org/grpc, connectrpc.com/connect/v2, protobuf-es v2 (no new dependency)
**Storage**: N/A (stateless)
**Testing**: go test with bufconn, vitest
**Target Platform**: plugin processes and hosts
**Project Type**: protocol specification and SDK library
**Performance Goals**: response validation at 0 allocs/op for a batch with up to 64 outcomes per resource
**Constraints**: additive only; `buf breaking` clean
**Scale/Scope**: batches of 1 to 100 resources

## Constitution Check

| Principle | Result |
| --- | --- |
| I Proto first | Pass. New `policy_source.proto` and one enum value, then `make generate` |
| II Multi-provider | Pass. No provider vocabulary; no billing mode, so no PricingSpec examples |
| III Consumes, does not calculate | Pass. No prices, no totals |
| V Test first | Pass. Validator, conformance, and serve tests are written before the code |
| VI Compatibility | Pass. Additive |
| VII, XIV Documentation | Pass. Guide, READMEs, and proto comments in the same change |
| VIII Performance | Pass. Benchmark and allocation test for the response validator |
| X Patterns | Pass. Mirrors the vulnerability source |
| XI Headers | Pass. Every new source file |
| XII Capability discovery | Pass. Inferred from `PolicySourceProvider` |
| XIII SDK sync | Pass. TypeScript client in the same change |

No violations, so no complexity tracking.

## Project Structure

```text
proto/finfocus/v1/policy_source.proto        new service and messages
proto/finfocus/v1/enums.proto                capability 24
sdk/go/testing/policy_source.go              rules and sentinels
sdk/go/testing/policy_source_mock.go         MockPolicySource
sdk/go/testing/policy_source_conformance.go  harness and RunPolicySourceConformance
sdk/go/testing/source_batch.go               batch-size helper takes the field name; new error domain
sdk/go/internal/descriptorlimits             production field limits, shared with pluginsdk
sdk/go/pluginsdk/policy_source.go            aliases, delegates, transport adapters
sdk/go/pluginsdk/{sdk,plugin_info,capability_compat,usage_source}.go
schemas/{plugin_manifest,plugin_registry}.schema.json
sdk/typescript/packages/client/src/clients/policy-source.ts
docs/policy-source.md
```
