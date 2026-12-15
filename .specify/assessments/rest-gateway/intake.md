# Idea Intake: REST gateway coverage and call headers

- **Slug**: rest-gateway
- **Created**: 2026-12-14
- **Source**: GitHub issue #739, already claimed on branch `616-rest-gateway`
- **Type**: improvement

## Idea (as captured)

> feat(ts-sdk): wire remaining 8 services into RESTGateway and add credential/trace
> header helpers
>
> Wire all 12 protobuf services into RESTGateway. Originally only CostSource, CostParse,
> Observability, and PluginRegistry were registered. The other 8 clients already exist
> in `@rshade/finfocus-client`.
>
> Add TypeScript helpers for per-request credentials (`x-finfocus-credential-*`) and
> trace propagation (`x-finfocus-trace-id`), matching existing Go contracts.
>
> Vitest coverage and documentation. Boundary check is OK under Constitution Principle
> XIII. No proto change.

## Restated

Hosts that speak JSON to a FinFocus plugin cannot reach eight services that the
TypeScript client already wraps, and they cannot attach the per-call credential and
trace headers the Go SDK already sends.

## Origin & Context

- **Raised by**: ROADMAP item tracked as issue #739
- **Trigger**: The TypeScript REST gateway and the Go call-header contracts diverged
  as services and header rules landed on the Go side first

## First-Glance Unknowns

- [NEEDS CLARIFICATION: whether the gateway should forward credential headers by default]
- [NEEDS CLARIFICATION: where the TypeScript helpers live, given that high-level clients
  do not accept per-call options]
