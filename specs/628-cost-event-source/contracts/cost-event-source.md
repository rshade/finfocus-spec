# Contract: Cost Event Source Surface

## gRPC / Connect

`finfocus.v1.CostEventSourceService/ListCostEvents(ListCostEventsRequest) -> ListCostEventsResponse`

## Go, `pluginsdk`

- `CostEventSourceProvider` with `ListCostEvents(ctx, *pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error)`
- `ValidateCostEvent(e)`, `ValidateListCostEventsRequest(req)`, `CostEventMatchesFilter(e, req)`,
  `PaginateCostEvents(events, req)`, `ValidateListCostEventsResponse(req, resp)`
- `ErrInvalidCostEvent`, `ErrInvalidListCostEventsRequest`, `ErrInvalidListCostEventsResponse`
- `MaxCostEventIDBytes`, `MaxCostEventFilterBytes`
- `Client.CostEventSource()` -> `*CostEventSourceClient` with `ListCostEvents` and `IterateCostEvents`

## Go, `sdk/go/testing`

- The same validators, constants, and sentinels
- `MockCostEventSource` / `NewMockCostEventSource`
- `CostEventSourceServer`, `CostEventSourceHarness`, `NewCostEventSourceHarness`, `RunCostEventSourceConformance`

## TypeScript

- `CostEventSourceClient` (`listCostEvents(request)`, `costEvents(request)`)
- `RESTGatewayConfig.costEventSourceClient` (`POST /finfocus.v1.CostEventSourceService/ListCostEvents`)
