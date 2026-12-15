# Concept: REST gateway coverage and call headers

- **Slug**: rest-gateway
- **Created**: 2026-12-14
- **Recommended option**: optional clients plus opt-in header forwarding

## Options

### Option A — Optional clients and opt-in headers

- **Sketch**: The JSON gateway gains one optional client per remaining service,
  on the same terms as cost parse. TypeScript gains helpers that build and read
  the published credential and trace headers. The Node transport sends the active
  set. The gateway copies incoming headers only when the host asks it to.
- **Appetite**: small
- **Trade-offs**: Hosts get the missing routes and the Go header contract without
  a protocol change. Callers must opt in before secrets move, and a browser
  caller still cannot send them.
- **Rabbit holes**: Treating every new RPC as a special case, forwarding secrets
  by default, or echoing a rejected trace id into an error.

### Option B — Require every client at gateway construction

- **Sketch**: The gateway refuses to start until all twelve clients are supplied,
  and every route is always live.
- **Appetite**: small
- **Trade-offs**: The route list is obvious. Existing gateways that pass only a
  cost source client stop compiling, including test doubles that never needed
  the other services.
- **Rabbit holes**: Forcing unused upstreams into every host.

### Option C — Do nothing

- **Sketch**: Leave the four-service gateway and the Go-only header helpers as
  they are. JSON hosts keep using Connect for the other services.
- **Appetite**: small
- **Trade-offs**: No new code. The ROADMAP gap and the TypeScript header gap stay
  open, which is the cost of inaction in problem.md.
- **Rabbit holes**: None. The cost is the unresolved host gap.

## Recommendation

Option A. It matches the goals without breaking hosts that configure only the
cost source, and it keeps secrets off the wire unless the host opts in. Option B
fails existing constructors. Option C leaves the stated problem in place.
Issue #739 is sized as a medium roadmap item; the recommended slice fits a small
appetite because the clients and the Go rules already exist.

## Out of Scope (for the recommended option)

- Protobuf changes and Go behavior changes
- A default of forwarding credential headers
- CORS allow-list changes
- Browser call context
- Computing or logging secrets

## Assumptions to Validate

- Optional fields on the gateway config keep existing constructors valid
- The Node transport can attach headers for the current call without a per-method
  client change
- The published Go limits and error texts are the TypeScript contract
