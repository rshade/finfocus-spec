# Scoped costs and forecasts

A host can query an account, service, region, organization or workspace without inventing
a resource. Discover `PLUGIN_CAPABILITY_SCOPED_COST_SOURCE` (30) before calling
`ScopedCostSourceService.GetScopedCost`. Plugins that only serve this RPC should advertise
the capability explicitly to avoid inferring pricing capabilities.

## Workspace example

```json
{
  "scope": { "provider": "custom", "workspaceId": "demo" },
  "start": "2026-12-01T00:00:00Z",
  "end": "2027-01-01T00:00:00Z"
}
```

Use the intersection of every supplied dimension. Include at least one dimension and a provider.
Use non-secret identifiers. Start is inclusive and end is exclusive. Return the exact scope,
start and end even when no actuals or forecasts are available. Each actual row repeats the scope
and includes billed cost, ISO 4217 billing currency and billed or estimated provenance.

An optional forecast covers the period from its own start through the exclusive request end.
It includes a currency, method label, point and optional lower and upper bounds. A zero bound
is meaningful. Only the upstream source computes forecasts. A forecast requires no budget.
Keep currencies separate.

## Avoiding double counting

Prefer charges reliably linked to a managed resource. Stack attribution requires an explicit
mapping. Display isolated remaining spend as a synthetic child outside resource totals.
Never add scoped costs to resource totals or assume scopes are disjoint. Leave unresolved
overlap unattributed. This follows [Core decision 2381](https://github.com/rshade/finfocus/issues/2381).

## SDK access

Go providers implement `ScopedCostSourceProvider` and call `ValidateGetScopedCostRequest`.
Hosts call `client.ScopedCostSource().GetScopedCost(ctx, req)` and
`ValidateGetScopedCostResponse(req, resp)`. Use `MockScopedCostSource` with
`RunScopedCostSourceConformance` to test a source. TypeScript exposes
`ScopedCostSourceClient.getScopedCost` and the gateway accepts `scopedCostSourceClient`.
Python exposes `get_scoped_cost`.
