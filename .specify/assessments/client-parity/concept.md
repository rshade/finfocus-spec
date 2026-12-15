# Concept: Go client parity with the TypeScript plugin client

- **Slug**: client-parity
- **Created**: 2026-12-14
- **Recommended option**: B — typed clients on one shared transport

## Options

### Option A — one flat client

- **Sketch**: Every RPC becomes a method on `Client`. Hosts never learn a second type. Page walks
  are methods on that same type.
- **Appetite**: small
- **Trade-offs**: Matches the cost-source methods hosts already call. The type grows by nine
  services and will grow again for every future service. Method lists in docs and in the editor
  become the whole plugin surface.
- **Rabbit holes**: Name clashes across services, and a client file that no longer fits the
  package's length limits.

### Option B — typed clients on one shared transport

- **Sketch**: Cost-source methods, including the four missing ones, stay on `Client`. Each other
  service is a small typed client returned by an accessor. All of them use the transport, timeout,
  protocol, and credential path the host already configured. Page walks are iterators on the client
  that owns the RPC. A zero page size becomes 50 only for supplemental and license walks.
- **Appetite**: small
- **Trade-offs**: Hosts learn nine accessor names, which are the TypeScript class names. The
  transport stays one object, so credentials and protocol cannot drift per service. New services
  later add an accessor instead of another dial.
- **Rabbit holes**: A second iterator beside `ActualCostIterator` can diverge. The stuck-token
  rule has to be specified once and tested, or the walks will not match.

### Option C — a new dial per service

- **Sketch**: Each service gets `NewXClient` with its own HTTP client. Hosts pass the base URL
  again for every service.
- **Appetite**: small
- **Trade-offs**: Easy to generate. It drops the issue requirement that the configured transport
  is shared, so timeout, protocol, and credentials are copied by hand and can disagree.
- **Rabbit holes**: Close semantics for nine owned HTTP clients, and tests that think they share a
  connection when they do not.

## Recommendation

Option B. The goals are one configuration and safe page walks. A flat client meets the call
surface and fails the next service. Separate dials fail the shared-transport goal. Typed
accessors on the client the host already built meet both, at a small appetite, and they mirror
the TypeScript package's service types.

## Out of Scope (for the recommended option)

- Registry and observability clients.
- Changes to `ActualCostIterator` and to the TypeScript iterators.
- Protobuf, schema, and example billing-mode edits.
- Server-side validation inside the client.

## Assumptions to Validate

- Several generated service clients may share one connect client. Research cites the generated
  constructors.
- Hosts accept a Go nil request as an error where TypeScript substitutes an empty message for
  `getPluginInfo` and `dryRun`.
- A repeated-token guard on recommendations and carbon, which the TypeScript recommendations
  iterator lacks, is the stuck-token rule the issue asks for.
