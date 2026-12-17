# Go Plugin Client

`pluginsdk.Client` is the host-side Go client for a plugin process. One `NewClient` call builds
one HTTP transport and one connect client. Cost-source methods stay on `Client`. The other ten
plugin-served services are typed accessors on that same client, so they share the protocol,
timeout, read limit, and per-request credential headers.

`PluginRegistryService` and `ObservabilityService` stay host-side. The TypeScript package keeps
those two in `auxiliary.ts`. This client does not wrap them.

## Calling a plugin

```go
client := pluginsdk.NewConnectClient("http://localhost:8080")
defer client.Close()

info, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
if err != nil {
    return err
}

stats, err := client.UsageSource().GetStats(ctx, &pbc.GetStatsRequest{})
if err != nil {
    return err
}
_ = stats
_ = info
```

`NewGRPCClient` and `NewGRPCWebClient` select the other protocols. A `ClientConfig` with your
own `http.Client` keeps ownership of that client: `Close` is then a no-op.

A nil request returns the error `request cannot be nil` and does not dial. An RPC failure is
wrapped as `<Operation> RPC failed` and still carries the plugin status, so `status.FromError`
and `connect.CodeOf` see the code the plugin returned. A canceled context is wrapped as
`<Operation> RPC cancelled or timed out`.

## Cost-source methods

These four sit beside the methods that were already on `Client`:

| Method | RPC |
| --- | --- |
| `GetPluginInfo` | Plugin name, version, and capabilities |
| `DryRun` | Field mapping for a resource, with no cost fetch |
| `ResolveResourceTypes` | Caller source types to plugin resource types |
| `GetCarbonEmissions` | One page of historical emissions |

`GetCarbonEmissions` returns a single page. Use `IterateCarbonEmissions` to walk the rest.

## Service accessors

| Accessor | Methods |
| --- | --- |
| `UsageSource` | `GetStats` |
| `Allocator` | `Allocate` |
| `SupplementalDataset` | `GetContractCommitments`, `GetBillingPeriods`, `GetInvoiceDetails` |
| `RecommendationScorer` | `ScoreRecommendations` |
| `CostParse` | `Parse` |
| `SupportLifecycleSource` | `GetSupportLifecycles` |
| `LicenseEntitlementSource` | `GetLicenseEntitlements` |
| `VulnerabilitySource` | `GetVulnerabilities` |
| `PolicySource` | `EvaluatePolicies` |
| `CostEventSource` | `ListCostEvents` |

Each accessor builds its generated client from the stored connect client. The client does not
check batch size or other request rules. The plugin validates those.

## Page walks

`RecordIterator[T]` has `Next`, `Record`, and `Err`. `Next` returns false at the end of the
walk or after the first error. `Record` is the current item only after `Next` returns true.
After the walk ends, `Record` is the zero value. `Err` is the first error, and it is nil when
the walk finishes cleanly. One iterator is for one goroutine.

| Constructor | Page size sent |
| --- | --- |
| `Client.IterateRecommendations` | The caller's value, including 0 |
| `Client.IterateCarbonEmissions` | The caller's value, including 0 |
| `SupplementalDatasetClient.IterateContractCommitments` | 0 becomes `DefaultPageSize` (50) |
| `SupplementalDatasetClient.IterateBillingPeriods` | 0 becomes 50 |
| `SupplementalDatasetClient.IterateInvoiceDetails` | 0 becomes 50 |
| `LicenseEntitlementSourceClient.IterateEntitlements` | 0 becomes 50 |
| `CostEventSourceClient.IterateCostEvents` | 0 becomes 50 |

A negative page size is forwarded as the caller set it. The iterator clones the request and
writes the page token only on the clone. Supplemental and license walks also write the adjusted
page size on the clone. The message the caller passed in stays as the caller left it.

Tokens are opaque. The iterator forwards them with string equality and does not decode them.
The token you put on the request is the first token sent, and it is not treated as already
seen. A later page whose `next_page_token` repeats a next token the walk already followed
stops with `ErrRepeatedPageToken`. Items from that page are not returned.

Ten consecutive empty pages that still carry a new token stop with
`pagination safety: exceeded 10 consecutive empty pages with continuation tokens`.
An empty page with an empty token ends the walk successfully.

A nil context fails with `iterator context is nil` before the first fetch. A nil iterator's
`Next` returns false and `Err` returns `iterator is nil`. A fetch error stops the walk after
the items already returned. Pass `NewRecordIterator` only when you are paging a source the
typed constructors do not cover.

```go
req := &pbc.GetRecommendationsRequest{PageSize: 25}
it := client.IterateRecommendations(ctx, req)
for it.Next() {
    rec := it.Record()
    _ = rec.GetId()
}
if err := it.Err(); err != nil {
    return err
}
```

## Limits

`ActualCostIterator` is a separate walk. It still has its own empty-page cap, and it does not
stop on a repeated token. `GetActualCost` with page size 0 and an empty token remains the
return-all path on that iterator.

The TypeScript `recommendationsIterator` also leaves page size alone, and it does not track
repeated tokens. The Go recommendations and carbon walks do track them, because a stuck token
must stop the walk. Supplemental, license, and cost event walks match the TypeScript `followPages`
and `followCursorPages` helpers: page size 0 becomes 50, and a repeated next token or cursor stops
the walk before that page is yielded.

The TypeScript cost client substitutes an empty message when `getPluginInfo` or `dryRun` is
called with no request. The Go client returns `request cannot be nil` instead.
