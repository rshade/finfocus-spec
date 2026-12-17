# Feature Specification: Cost Event Source Service

**Feature Branch**: `628-cost-event-source`

**Created**: 2026-12-16

**Status**: Complete

**Input**: User description: "feat(proto): add stateless CostEventSourceService.ListCostEvents for budget and
runaway-spend guardrails" (issue #761, spike #733)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Poll a chronological stream of normalized cost events (Priority: P1)

A host or guardrail loop wants to react to discrete cost events (budget thresholds crossed, runaway AI token spikes,
cost anomalies detected or resolved, commitment expiries) across multiple providers (AWS Budgets, LiteLLM, OpenAI/Anthropic
alerts, Vantage, CloudZero, OpenCost). It polls a plugin over a stateless unary RPC using an opaque cursor (or an
initial timestamp bound) and receives chronologically ordered `CostEvent` records plus an opaque `next_cursor` to resume
on the next poll.

**Why this priority**: This is the core contract. Without a stateless, cursor-polled event feed, hosts cannot run budget
or runaway-spend guardrails uniformly over gRPC, Connect, HTTP/1.1 proxies, or short-lived CLI/MCP runs.

**Independent Test**: Run a plugin that implements the cost event source, poll pages over both gRPC and Connect, and
confirm chronologically ordered events and an opaque `next_cursor` come back across pages.

**Acceptance Scenarios**:

1. **Given** a plugin with a cost event source, **When** a host requests a page without a cursor, **Then** it receives
   events ordered chronologically by `(occurred_at ASC, id ASC)` and an opaque `next_cursor` when more events remain.
2. **Given** a `next_cursor` from a previous response within a poll, **When** the host sends it back as `cursor`
   with the same filters and page size, **Then** keyset pagination resumes strictly after the last returned
   `(occurred_at, id)` key without repeating earlier items or skipping events even if upstream data expires or
   arrives late before that key.
3. **Given** an empty `next_cursor` indicating all pages for the current poll are drained, **When** the host polls
   again on a later interval, **Then** it re-polls with `since = last_seen_occurred_at - lookback` (sized for
   upstream reporting lag) and deduplicates by `CostEvent.id`.
4. **Given** a plugin with a cost event source, **When** a host queries `GetPluginInfo`, **Then**
   `PLUGIN_CAPABILITY_COST_EVENT_SOURCE` is advertised. A plugin without one does not list it and answers `Unimplemented`.
5. **Given** a `CostEvent` with monetary `amount` or `threshold_amount`, **When** it is validated, **Then** a valid
   ISO 4217 `currency` is required; usage-only events (`usage_amount` + `usage_unit`) need not set `currency`.

---

### User Story 2 - Filter events and reject malformed requests or responses (Priority: P2)

A host narrows a poll by time window (`since` / `until`), event types, minimum severity, provider, or account identifier,
and both host and plugin rely on shared zero-allocation validators so invalid queries or misordered/duplicate responses
fail fast with actionable `InvalidArgument` errors.

**Why this priority**: Incorrect cursor handling, reversed time windows, or misordered events could cause a guardrail
consumer to drop alerts or enter infinite polling loops.

**Independent Test**: Feed each invalid event, request, and response to the shared validators and confirm rejection with
messages naming the offending field or index, and confirm valid inputs allocate zero heap memory.

**Acceptance Scenarios**:

1. **Given** a request with negative `page_size`, `until <= since`, an unspecified `types` entry, unknown
   `min_severity`, or a cursor issued for different filters/page size, **When** validated or served, **Then** it is
   rejected with `InvalidArgument`.
2. **Given** a response whose events exceed the effective page size, repeat `req.cursor` as `next_cursor`, violate
   `(occurred_at ASC, id ASC)` ordering, duplicate an `id`, or violate request filters, **When** validated, **Then** it
   is rejected with `InvalidArgument`.
3. **Given** a valid event, request, or page of up to 64 events, **When** validated, **Then** validation succeeds with
   zero heap allocations.

---

### User Story 3 - Build and certify a cost event source plugin in Go and TypeScript (Priority: P3)

A plugin developer implements `pluginsdk.CostEventSourceProvider`, validates requests and responses using shared helpers,
certifies the plugin against `plugintesting.RunCostEventSourceConformance`, and a TypeScript or Go host consumes the
feed via typed clients, iterators, and `RESTGateway`.

**Why this priority**: Multi-language SDK parity and a reference conformance suite ensure ecosystem interoperability.

**Independent Test**: Run `RunCostEventSourceConformance` against `MockCostEventSource`, verify `IterateCostEvents` in
Go and `CostEventSourceClient.costEvents` in TypeScript, and verify `RESTGateway` routing.

**Acceptance Scenarios**:

1. **Given** the reference `MockCostEventSource` (populated and empty), **When** `RunCostEventSourceConformance` runs,
   **Then** all scenarios pass.
2. **Given** a Go or TypeScript host using `IterateCostEvents` or `costEvents()`, **When** a server returns multiple
   pages, a repeated cursor, or 10 consecutive empty cursor-bearing pages, **Then** multi-page iteration yields every
   event in order and stops safely on stuck cursors or empty-page loops.

### Edge Cases

- `since` is inclusive (`occurred_at >= since`) and `until` is exclusive (`occurred_at < until`); either bound may be
  set independently, and when both are set, `until` must be strictly after `since`.
- `page_size == 0` defaults to 50 (`DefaultPageSize`); values above 1000 clamp to 1000 (`MaxPageSize`); negative values
  are rejected with `InvalidArgument`.
- `observed_at` is optional and validated for timestamp well-formedness when set, without enforcing
  `observed_at >= occurred_at` because upstream clocks can skew.
- `provider` on `CostEvent` and `ListCostEventsRequest` is NOT restricted to a fixed vocabulary (supports `"aws"`,
  `"openai"`, `"anthropic"`, `"kubernetes"`, etc.).
- `threshold_amount` and `amount` are independently validated as finite and non-negative; the spec and SDK never compare
  them or evaluate threshold math.
- Explicit `0.0` `amount`, `threshold_amount`, or `usage_amount` is valid (`optional double` distinguishes unset vs zero).
- A plugin that does not implement `CostEventSourceProvider` returns `Unimplemented` on `ListCostEvents` and omits the
  service from health checks.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The protocol MUST provide an optional, unary, strictly read-only `CostEventSourceService.ListCostEvents`
  RPC returning chronological `CostEvent` pages and an opaque `next_cursor`. No server-streaming or ack/dismiss RPC is
  permitted.
- **FR-002**: `PluginCapability` MUST add `PLUGIN_CAPABILITY_COST_EVENT_SOURCE = 26`, auto-inferred when a plugin
  implements `pluginsdk.CostEventSourceProvider`, with legacy metadata key `supports_cost_event_source` and schema enum
  value `cost_event_source`.
- **FR-003**: `CostEvent` MUST validate required fields (`id` non-blank and <= 256 bytes, known non-unspecified `type`,
  valid `occurred_at`, non-blank `title`, non-blank `source`), known `severity`, valid optional `observed_at`, finite
  non-negative optional `amount`/`threshold_amount` (with required ISO 4217 `currency`), finite non-negative optional
  `usage_amount` (with required non-blank `usage_unit`), and valid ISO 4217 `currency` whenever non-empty.
- **FR-004**: `ListCostEventsRequest` MUST validate non-negative `page_size` (0 defaults to 50, >1000 clamps to 1000),
  valid `since`/`until` with `until > since` when both are set, known non-unspecified `types`, known `min_severity`, and
  `provider`/`account_id` lengths <= 256 bytes.
- **FR-005**: `ListCostEventsResponse` MUST contain at most effective `page_size` events, ordered strictly by
  `(occurred_at ASC, id ASC)`, with unique `id` values per page, every event matching request filters, and
  `next_cursor != req.cursor` when `req.cursor != ""`.
- **FR-006**: The spec and SDK MUST remain strictly stateless: zero rolling-window state, zero threshold evaluation math,
  and zero alert routing/webhooks.
- **FR-007**: Shared validators and pagination helpers MUST reside in `sdk/go/testing` and be re-exported by
  `sdk/go/pluginsdk`, achieving 0 heap allocations on valid single-event, request, and <=64-event page validation paths.
- **FR-008**: `sdk/go/testing` MUST provide `MockCostEventSource` and `RunCostEventSourceConformance`.
- **FR-009**: `sdk/go/pluginsdk` MUST wire `CostEventSourceProvider` into `Serve` (gRPC, Connect, health, capability
  inference, inferred-only warning) and provide `Client.CostEventSource()` with `ListCostEvents` and
  `IterateCostEvents`.
- **FR-010**: TypeScript SDK (`@rshade/finfocus-client` and `@rshade/finfocus-middleware`) MUST provide
  `CostEventSourceClient` (`listCostEvents`, `costEvents`), generated types, and `RESTGateway` registration.
- **FR-011**: Documentation (`docs/cost-event-source.md`, guide updates, SDK READMEs, and agent context files) and
  schemas (`plugin_manifest.schema.json`, `plugin_registry.schema.json`) MUST be updated in the same change.
- **FR-012**: Proto changes MUST be strictly additive and pass `buf lint` and `buf breaking` against `main`.

### Key Entities

- **CostEvent**: Normalized discrete cost or usage alert event with stable `id`, `type`, `severity`, `occurred_at`,
  `title`, `source`, and optional monetary/usage/scope fields.
- **ListCostEventsRequest**: Stateless cursor-polling query with `cursor`, `since`, `until`, `page_size`, `types`,
  `min_severity`, `provider`, and `account_id`.
- **ListCostEventsResponse**: Chronological page of `CostEvent` records and opaque `next_cursor`.

## Out of Scope

- Server-streaming RPCs (`WatchCostEvents`).
- Stateful event acknowledgement or dismissal RPCs (`AckCostEvent`, `DismissCostEvent`).
- Rolling-window aggregation, threshold math (`amount >= threshold_amount`), or alert routing/webhooks.
- Fixed provider vocabularies restricting `CostEvent.provider` or `ListCostEventsRequest.provider`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: `buf lint` and `buf breaking` pass cleanly against `origin/main`.
- **SC-002**: `MockCostEventSource` (both populated and empty) passes `RunCostEventSourceConformance`.
- **SC-003**: `BenchmarkValidateCostEvent`, `BenchmarkValidateListCostEventsRequest`, and
  `BenchmarkValidateListCostEventsResponse` report `0 allocs/op` on valid inputs.
- **SC-004**: `go test ./...`, `golangci-lint run`, `npm run test` (root), and TypeScript workspace `build` and `test` all
  pass with zero failures.
