# Research: REST gateway coverage and call headers

Decisions for `specs/616-rest-gateway`. Every clarification from the plan is resolved.

## Decision: Register eight optional clients beside cost parse

- **Decision**: `RESTGatewayConfig` gains optional clients for usage, allocation, supplemental datasets, recommendation
  scoring, support lifecycle, vulnerabilities, license entitlements, and policy evaluation. `costSourceClient` stays
  required. A missing client answers 404.
- **Rationale**: Cost parse, observability, and the registry already use this shape. Existing constructors, including
  framework-plugin test doubles, keep compiling.
- **Alternatives considered**: Requiring all twelve clients. Rejected because it breaks hosts that never call those
  services.

## Decision: Put header helpers in the middleware package

- **Decision**: `call-headers.ts` owns the credential set, the trace id check, header read and write, and the Connect
  interceptor. The package index re-exports it.
- **Rationale**: The client package also runs in browsers. These headers are a Node, server-to-server concern, and the
  gateway that forwards them lives in middleware.
- **Alternatives considered**: Adding the helpers to `@rshade/finfocus-client`. Rejected because that package cannot
  assume `AsyncLocalStorage`.

## Decision: Carry per-call state in AsyncLocalStorage

- **Decision**: `withCallHeaders` stores the active set. `createNodeTransport` always appends `callHeaderInterceptor()`
  after user interceptors, so it runs closest to the wire and does not replace a header already set.
- **Rationale**: High-level clients do not accept per-call options. Connect applies interceptors in reverse, so the last
  interceptor is innermost.
- **Alternatives considered**: A new option on every client method. Rejected because it would break callers that store
  those methods as typed functions, and it would not cover a gateway that calls the client from inside a request.

## Decision: Gateway forwarding defaults to off

- **Decision**: `forwardCallHeaders` is true only when the host sets it to true. When on, `handleRequest` reads Node
  `req.headers` before dispatch.
- **Rationale**: Spec 056 does not allow the credential prefix through default CORS, and a gateway must not attach
  secrets unless the host asks. Node's header map keeps repeated values as arrays. A Fetch `Headers` object joins them,
  so it cannot detect a duplicate.
- **Alternatives considered**: Always forwarding. Rejected because it would send secrets that the host did not opt in to
  forward.

## Decision: Read path reports malformed; create path throws

- **Decision**: `readCallHeaders` returns `{ credentials?, traceId?, malformedCredentials }` and does not throw.
  `createCredentials` throws when the set is empty or invalid. `traceHeader("")` returns no header. Any other unusable
  id throws, and the message does not include the id.
- **Rationale**: The Go read path maps every validation failure to malformed and does not log. The Go create path
  distinguishes empty from invalid. TypeScript trace errors deliberately do not echo the id, which is stricter than a
  format string that includes it.
- **Alternatives considered**: Throwing from the read path. Rejected because the gateway must turn that into HTTP 400
  without a stack that might include header values.

## Decision: Keep credential values out of string forms

- **Decision**: The set stores entries in a `WeakMap`. `toString` and `toJSON` report "per-request credentials (none)"
  or "per-request credentials (N redacted)". Construction goes through `Credentials.create` and `Credentials.tryCreate`,
  and the constructor is private.
- **Rationale**: `JSON.stringify` on the context must not emit secrets. A private constructor stops an unvalidated map
  from being attached. A unique-symbol factory leaked into declaration emit, so the public static methods are the
  factory instead.
- **Alternatives considered**: A public constructor that trusts its map. Rejected because a caller could skip
  validation.

## Decision: Do not change proto or Go

- **Decision**: No `make generate`, no `sdk/go/proto` edit, no Go header change.
- **Rationale**: Principle XIII's generate step applies when the proto changes. The Go contract is already the source of
  truth.
- **Alternatives considered**: Echoing the rejected trace id to match an older Go error format. Rejected because specs
  008 and 055 treat that as log injection.

## Decision: Document in the TypeScript README

- **Decision**: Extend the Node transport section and the REST gateway paragraph in `sdk/typescript/README.md`. Do not
  add a middleware package README in this feature.
- **Rationale**: That README is already where hosts learn the transport and the gateway. A new package README would
  document exports that predate this feature and is out of scope.
- **Alternatives considered**: A new `docs/rest-gateway.md`. Rejected because the host-facing page already exists.
