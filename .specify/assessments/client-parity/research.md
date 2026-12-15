# Idea Research: Go client parity with the TypeScript plugin client

- **Slug**: client-parity
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

## Users & Demand

- Go hosts that already hold a `pluginsdk.Client` cannot call `GetPluginInfo`, `DryRun`,
  `ResolveResourceTypes`, or `GetCarbonEmissions` on it. Those four RPCs exist on
  `CostSourceService` and on the TypeScript `CostSourceClient`. — [source:
  `sdk/go/pluginsdk/client.go` before this change; `sdk/typescript/packages/client/src/clients/cost-source.ts`]
  (confidence: high)
- The same hosts reach usage, allocation, supplemental datasets, scoring, parsing, lifecycle,
  entitlements, vulnerabilities, and policy only by building another generated client. Issue #735
  asks for those nine on the configured client. — [source: issue #735, pasted in the session]
  (confidence: high)
- `CONTEXT.md` accepts the change as client developer experience inside `pluginsdk` and feature
  docs. — [source: issue boundary quoted from `CONTEXT.md`] (confidence: high)

## Prior Art

- `ActualCostIterator` already walks `GetActualCost` with `Next` / `Record` / `Err`, clones nothing
  the caller passed for later pages inside the iterator itself, and stops after 10 consecutive empty
  tokened pages. It does not remember tokens. — [source: `sdk/go/pluginsdk/actual_cost_iterator.go`]
  (confidence: high)
- TypeScript `followPages` clones through the caller, rewrites page size 0 to 50, remembers next
  tokens, and throws before yielding a page whose next token was already seen. Supplemental and
  license iterators use it. — [source: `sdk/typescript/packages/client/src/clients/pagination.ts`,
  `supplemental-dataset.ts`, `license-entitlement-source.ts`] (confidence: high)
- TypeScript `recommendationsIterator` clones the request, keeps the caller's page size and resume
  token, and stops after 10 empty tokened pages. It does not remember tokens. There is no TypeScript
  carbon iterator. — [source: `sdk/typescript/packages/client/src/utils/pagination.ts`]
  (confidence: high)
- `wrapRPCError` plus `withGRPCStatus` is the existing way a child status survives a wrapped client
  error. — [source: `sdk/go/pluginsdk/client.go`, `client_status.go`] (confidence: high)
- Generated `New*ServiceClient` constructors accept one `*connect.Client`, and the connect package
  documents that several service clients may share it. — [source: generated
  `sdk/go/proto/finfocus/v1/pbcconnect`] (confidence: high)

## Market & Context

- A host that wants the missing RPCs today uses `Client.Inner()` for cost source and constructs
  separate connect clients for the other services. That splits timeout, protocol, and credential
  header setup. — [source: `sdk/go/pluginsdk/client.go` `Inner`; issue #735] (confidence: high)
- Doing nothing leaves Go behind the TypeScript client for every plugin service added since the
  original cost methods. — [source: `sdk/typescript/packages/client/src/clients/`] (confidence: high)

## Data & Constraints

- No protobuf change is required. The RPCs already exist. Constitution I and VI therefore have
  nothing new to version. — [source: `proto/finfocus/v1/`, `.specify/memory/constitution.md`]
  (confidence: high)
- `DefaultPageSize` is 50, the same constant `followPages` documents. — [source:
  `sdk/go/pluginsdk/helpers.go`, `pagination.ts`] (confidence: high)
- `PluginRegistryService` and `ObservabilityService` are the TypeScript auxiliary clients, not in
  the issue's list of nine. — [source: `sdk/typescript/packages/client/src/clients/auxiliary.ts`,
  issue #735] (confidence: high)
- Client methods today reject a nil request with `request cannot be nil`. TypeScript defaults
  `getPluginInfo` and `dryRun` to an empty message. — [source: `client.go`, `cost-source.ts`]
  (confidence: high)

## Evidence Against the Idea

- A second pagination engine can drift from `ActualCostIterator` and from
  `recommendationsIterator`, which do not remember tokens. The issue still requires a stuck-token
  guard, so the new walks follow `followPages` on that point and leave `ActualCostIterator` alone.
  — [source: issue boundary; `actual_cost_iterator.go`; `utils/pagination.ts`] (confidence: high)
- Wrapping every generated service, including registry and observability, would cross the issue
  list and the host-side split already used in TypeScript. — [source: `auxiliary.ts`]
  (confidence: high)

## Gaps & Open Questions

- The intake unknowns are settled by the sources above. Page size 0 becomes 50 only where
  `followPages` is used. A repeated token is a next token seen twice, matching `followPages`, which
  does not pre-seed the caller's token. Registry and observability stay out.

## Sources

- Issue #735 body, pasted in the session (no fetch; policy: not requested)
- `sdk/go/pluginsdk/client.go`, `client_status.go`, `actual_cost_iterator.go`, `helpers.go`
- `sdk/typescript/packages/client/src/clients/pagination.ts`
- `sdk/typescript/packages/client/src/clients/cost-source.ts`
- `sdk/typescript/packages/client/src/clients/auxiliary.ts`
- `sdk/typescript/packages/client/src/utils/pagination.ts`
- `.specify/memory/constitution.md`
