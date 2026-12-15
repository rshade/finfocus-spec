# Idea Research: REST gateway coverage and call headers

- **Slug**: rest-gateway
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

## Users & Demand

- Issue #739 and the unchecked ROADMAP entry ask for the eight missing JSON routes
  and TypeScript parity with the Go credential and trace headers.
  [source: issue #739; ROADMAP.md] (confidence: high)
- Plugin hosts that already use `RESTGateway` are the users. They can call four
  services over JSON and must drop to Connect for the rest.
  [source: `sdk/typescript/packages/middleware/src/gateway.ts` at commit `9c3d030`]
  (confidence: high)

## Prior Art

- `CostParse`, observability, and the plugin registry were added as optional
  gateway clients. A missing client returns 404. That is the pattern for the
  remaining services. [source: gateway.ts at `9c3d030`] (confidence: high)
- `@rshade/finfocus-client` already exports clients for usage, allocation,
  supplemental datasets, recommendation scoring, support lifecycle,
  vulnerabilities, license entitlements, and policy evaluation.
  [source: `sdk/typescript/packages/client/src/index.ts`] (confidence: high)
- Go already validates `x-finfocus-credential-*` and `x-finfocus-trace-id`.
  [source: `sdk/go/pluginsdk/credentials.go`;
  `specs/056-per-request-credentials/contracts/wire-headers.md`;
  `sdk/go/pricing/observability_validate.go`] (confidence: high)
- Spec 056 left the credential prefix off `DefaultAllowedHeaders`. Browser
  callers do not send these headers under the default CORS policy.
  [source: `specs/056-per-request-credentials/contracts/wire-headers.md`]
  (confidence: high)

## Market & Context

- Doing nothing leaves JSON hosts unable to reach eight services and unable to
  attach per-call secrets or a trace id from TypeScript. Connect clients can
  already call the services, so this is a gateway and header gap, not a missing
  protocol. [source: issue #739] (confidence: high)

## Data & Constraints

- Credential limits are 16 entries, a 64-character name, a 4096-character value,
  and 16384 value bytes. Names are case-insensitive. Values are bytes 0x20-0x7E.
  A repeated header value is malformed. Messages must not include the name or
  the value. [source: wire-headers.md; credentials.go] (confidence: high)
- A trace id is optional. When present it is 32 lowercase hex characters and not
  all zeros. The server uses the first value. Specs 008 and 055 warn against
  echoing the id. [source: `ValidateTraceID`] (confidence: high)
- Principle XIII requires SDK parity when the proto changes. This idea does not
  change the proto. The gap is the TypeScript surface only.
  [source: `.specify/memory/constitution.md`] (confidence: high)
- High-level TypeScript clients do not take per-call options, so a credential
  set cannot ride a call argument. [source: `CostSourceClient` methods]
  (confidence: high)

## Evidence Against the Idea

- Hosts that already speak Connect do not need new JSON routes. The work helps
  only the JSON gateway and TypeScript callers. That is a smaller audience than
  a proto change, and it is still the audience issue #739 names.
  [source: issue #739] (confidence: high)
- Forwarding secrets by default would widen the gateway beyond spec 056. That
  risk is avoided by keeping forwarding off unless the host opts in.
  [source: wire-headers.md] (confidence: high)

## Gaps & Open Questions

- Resolved: forwarding stays off unless the host sets it. Spec 056 does not put
  credential headers on the default allow-list, and a gateway must not attach
  secrets unless asked.
- Resolved: the helpers belong next to the Node transport. The client package
  is also used from browsers, and these headers are a server-to-server concern.
- No further clarification is required. Specs 055 and 056 already fix the rules.

## Sources

- Issue #739 (host: github.com, policy: allowlisted; body captured in intake, not re-fetched)
- `ROADMAP.md`
- `sdk/typescript/packages/middleware/src/gateway.ts` (parent commit `9c3d030`)
- `sdk/typescript/packages/client/src/index.ts`
- `sdk/go/pluginsdk/credentials.go`
- `sdk/go/pricing/observability_validate.go`
- `specs/056-per-request-credentials/contracts/wire-headers.md`
- `.specify/memory/constitution.md` Principle XIII
