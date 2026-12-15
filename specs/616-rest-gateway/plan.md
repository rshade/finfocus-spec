# Implementation Plan: REST gateway coverage and call headers

**Branch**: `616-rest-gateway` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/616-rest-gateway/spec.md`

## Summary

Register the eight remaining finfocus.v1 clients on `RESTGateway` the same way cost parse is registered, and add Node
helpers that match the Go credential and trace header rules. Forwarding on the gateway stays off unless
`forwardCallHeaders` is set. The Node transport installs the call-header interceptor so an active `withCallHeaders`
frame is written onto the outgoing request.

## Technical Context

**Language/Version**: TypeScript 7 on the SDK workspace (`sdk/typescript`), target ES2018, NodeNext

**Primary Dependencies**: `@rshade/finfocus-client`, `@connectrpc/connect` 2.x, `@bufbuild/protobuf` 2.x, Node
`async_hooks`

**Storage**: N/A

**Testing**: Vitest in `sdk/typescript/packages/middleware`, plus `tsc --noEmit`

**Target Platform**: Node.js hosts that use `finfocus-middleware`

**Project Type**: TypeScript SDK library

**Performance Goals**: Header work runs only when a call context or forwarding is active. No Go hot path changes.

**Constraints**: No proto change, no Go behavior change, secrets and rejected trace ids never appear in errors or logs,
existing gateway constructors stay valid

**Scale/Scope**: Eight optional clients, one header module, gateway and transport wiring, README, and tests

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Result | Note |
| --- | --- | --- |
| I. Proto first | PASS | No proto change. Generated bindings are untouched. |
| II. Multi-provider consistency | PASS | No billing mode or provider example change. |
| III. Spec consumes, it does not calculate | PASS | Headers are copied. No cost or secret is derived. |
| IV. Separation of concerns | PASS | Rules stay in the middleware package. The client package is unchanged. |
| V. Test-first | PASS | Vitest covers routes, limits, redaction, and forwarding. |
| VI. Protobuf compatibility | PASS | No field number or message change. |
| VII. Documentation | PASS | `sdk/typescript/README.md` documents the routes and helpers. |
| VIII. Performance | PASS | No Go validator frame changes. Forwarding is opt-in. |
| IX. Observability | PASS | Refusal text and logs omit secrets and trace ids. |
| X. Established patterns | PASS | Optional clients follow cost parse. Header limits follow spec 056. |
| XI. Copyright headers | PASS | New TypeScript sources carry the Apache 2.0 header. |
| XII. Capability declaration | PASS | No plugin capability change. |
| XIII. SDK synchronization | PASS | TypeScript matches the existing Go header contract. Principle XIII's generate step does not apply because the proto is unchanged. |
| XIV. Documentation integrity | PASS | The TypeScript README is the documented home for these exports. The middleware package already had more than three exports and no package README before this feature; that pre-existing gap is not closed here. |

Post-design re-check: the same gates still pass. Research resolved every technical choice. No complexity exception is
required.

## Project Structure

### Documentation (this feature)

```text
specs/616-rest-gateway/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── rest-gateway.md
│   └── call-headers.md
├── tasks.md
├── analysis.md
└── checklists/
```

### Source Code (repository root)

```text
sdk/typescript/packages/middleware/src/gateway.ts
sdk/typescript/packages/middleware/src/transport.ts
sdk/typescript/packages/middleware/src/call-headers.ts
sdk/typescript/packages/middleware/src/index.ts
sdk/typescript/packages/middleware/test/gateway-services.test.ts
sdk/typescript/packages/middleware/test/call-headers.test.ts
sdk/typescript/README.md
```

**Structure Decision**: All runtime changes stay in the middleware package. The client package already exports the eight
clients. `.specify/feature.json` records `specs/616-rest-gateway` for this checkout. `setup-plan.sh` and
`update-agent-context.sh` are not run.

## Complexity Tracking

No constitution violations require a justification.
