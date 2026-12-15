# Quickstart: REST gateway coverage and call headers

Validation guide for `specs/616-rest-gateway`. Details live in [data-model.md](./data-model.md),
[contracts/rest-gateway.md](./contracts/rest-gateway.md), and [contracts/call-headers.md](./contracts/call-headers.md).

## Prerequisites

- The repository root is the current checkout.
- Dependencies for `sdk/typescript` are already installed (`npm ci` in that directory on a fresh tree).

## Checks

From `sdk/typescript/packages/middleware`:

```bash
../../node_modules/.bin/tsc --noEmit -p tsconfig.json
../../node_modules/.bin/vitest run
```

Expected:

- `tsc` exits 0.
- `test/gateway-services.test.ts` passes the ten configured routes, the ten omitted-client 404s, the unknown-method 404,
  and the four forwarding cases.
- `test/call-headers.test.ts` passes the limit, redaction, trace, read, and Node transport cases.
- `test/gateway.test.ts`, `test/cost-parse.test.ts`, and `test/transport.test.ts` still pass.

On 2026-12-14 that suite was 5 files and 91 tests, all passed.

Declaration emit for the header module must not introduce a unique-symbol factory. `Credentials.create` and
`Credentials.tryCreate` are the public constructors, and `seal` stays private.

## What a passing run demonstrates

- Each newly routed service answers when its client is configured and answers 404 when it is omitted.
- A valid credential set and trace id leave the Node transport as `x-finfocus-credential-token` and
  `x-finfocus-trace-id`.
- A repeated credential header with forwarding on returns HTTP 400, does not call upstream, and does not include the
  secret in the body or the error log.
- Forwarding left unset does not install a call-header context.

## Out of scope for this check

Full `make validate`, protobuf generation, and the Go test suite. This feature does not change those surfaces.
