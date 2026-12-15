# Data Model: Go client parity

**Feature**: [spec.md](./spec.md) | **Date**: 2026-12-14

No protobuf messages are added. The model is the client state a host holds.

## Configured client

| Field | Meaning |
| --- | --- |
| Cost-source stub | Generated `CostSourceService` client, built from the shared connect client |
| Shared connect client | One `*connect.Client` over the configured HTTP transport |
| HTTP client | The transport's client. The SDK closes it only when `NewClient` created it |
| Owns client | True when `Close` should drop idle connections |

`NewClient`, `NewConnectClient`, `NewGRPCClient`, and `NewGRPCWebClient` all fill this state.
Protocol options (`WithGRPC`, `WithGRPCWeb`), the unlimited read override, caller connect
options, and the base URL are applied once, on the shared connect client.

## Service client

Nine types: `UsageSourceClient`, `AllocatorClient`, `SupplementalDatasetClient`,
`RecommendationScorerClient`, `CostParseClient`, `SupportLifecycleSourceClient`,
`LicenseEntitlementSourceClient`, `VulnerabilitySourceClient`, `PolicySourceClient`.

Each holds only the generated stub for its service, constructed from the parent client's shared
connect client at the moment the accessor is called. The accessor does not dial.

## Page walk

`RecordIterator[T]` fields:

| Field | Meaning |
| --- | --- |
| Context | The host context. Nil fails the iterator before a fetch |
| Fetch | Loads one page for a token. Nil fails when a fetch would run |
| Token | The next opaque token to send. Starts as the clone's token |
| Started | True after one fetch has been attempted |
| Current | Items from the page now being read |
| Index | Position in `Current`. Starts at -1. Past the end, it equals `len(Current)` |
| Seen | Next tokens already followed. Empty until the first non-empty next token |
| Done | The walk will yield nothing further |
| Error | The first failure. Nil after a clean end |

A typed constructor clones the request with `proto.CloneOf`. Supplemental and license
constructors set the clone's page size through `applyDefaultPageSize` (0 becomes 50). The fetch
closure writes `PageToken` on that clone and calls the unary method.

`ErrRepeatedPageToken` is the sentinel for a next token already in `Seen`. The empty-page error
text matches `ActualCostIterator`: `pagination safety: exceeded 10 consecutive empty pages with
continuation tokens`.

## Validation rules owned elsewhere

Request shape, batch size, and descriptor limits stay on the plugin. The client checks nil
requests, nil iterators, nil contexts, a missing fetch, context cancellation, repeated next
tokens, and the ten-empty-page cap.
