# Research: Go client parity

**Feature**: [spec.md](./spec.md) | **Date**: 2026-12-14

## Decision: Share one connect client

**Decision**: `NewClient` keeps the `*connect.Client` it already builds. Cost source stays a field
on `Client`. Each accessor calls `New*ServiceClient` with that same value.

**Rationale**: The generated constructors are documented to share a connect client. A second dial
would split protocol options, the read limit, and `Close`. A flat method list fails the next
service. Assessment option B.

**Alternatives considered**: One method per RPC on `Client` (option A). `NewXClient` per service
(option C). Both lose either room to grow or the shared transport.

## Decision: One finish path for new unary calls

**Decision**: New methods reject a nil request with the shared `errNilClientRequest`, call through
`clientCallContext`, and return `finishCall`. `finishCall` calls `wrapRPCError` on failure.

**Rationale**: `wrapRPCError` already preserves `GRPCStatus`. Taking a function value would
allocate on the success path. Existing cost methods keep their own `errors.New("request cannot be nil")`
so their error identity stays stable. The text matches.

**Alternatives considered**: `status.Error` for the nil check. That prefixes `rpc error:` and
changes the code hosts already match on older methods.

## Decision: Page size follows the TypeScript split

**Decision**: Recommendations and carbon forward the caller's page size, including 0. Supplemental
and license walks send 50 when the size is 0 and forward any other size, including negatives.

**Rationale**: `recommendationsIterator` does not rewrite page size. `followPages` rewrites only
null and 0. Carbon has no TypeScript iterator, and it lives on the cost client next to
recommendations, so it follows that walk. `DefaultPageSize` is already 50.

**Alternatives considered**: Rewrite 0 to 50 for every walk. That would change recommendations
relative to TypeScript and could surprise a host that relies on the plugin's zero-means-default
behavior.

## Decision: Remember next tokens, do not pre-seed the request token

**Decision**: `noteToken` records a non-empty next token after checking the set. A duplicate
returns `ErrRepeatedPageToken` before the page's items are stored. The token on the request is
sent first and is not inserted into the set up front.

**Rationale**: `followPages` throws on a repeated next token before `yield`, and its set starts
empty. A plugin may echo the token it just received once. The second time that string appears as
a next token, the walk stops. The issue requires a stuck-token guard, so recommendations and
carbon use this rule even though `recommendationsIterator` does not.

**Alternatives considered**: Pre-seed the caller's token. A resume token echoed once would then
fail the first page. Leave recommendations unchecked. That ignores the stuck-token boundary for
two of the six walks.

## Decision: Leave ActualCostIterator alone

**Decision**: No edit to `actual_cost_iterator.go`.

**Rationale**: It has its own contract, including return-all when page size is 0 and the token is
empty. The issue does not list it. Changing it would be a behavior change for every current host.

## Decision: Tests talk to raw connect handlers

**Decision**: Integration tests mount `connect.NewServer` on `httptest`. They do not call
`pluginsdk.Serve`.

**Rationale**: `Serve` runs request validators. These tests are about client behavior, including
negative page sizes and opaque tokens a validator would reject. One service handler per server,
because a connect server registers one handler per service.

## Decision: Benchmarks report allocations and do not assert zero

**Decision**: Two benchmarks use `b.Loop` and `ReportAllocs`.

**Rationale**: Constitution VIII asks for benchmarks on new SDK logic. The one-page path can show
zero allocations. The opaque multi-page path allocates the seen-token map and strings. This is not
a hot validation path, so a zero-alloc gate would ban the safety check the issue requires.
