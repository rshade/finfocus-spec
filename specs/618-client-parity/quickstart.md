# Quickstart: Go client parity

**Feature**: [spec.md](./spec.md) | **Date**: 2026-12-14

## Call plugin info and usage on one client

```go
client := pluginsdk.NewConnectClient(baseURL)
defer client.Close()

info, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
if err != nil {
    return err
}
stats, err := client.UsageSource().GetStats(ctx, &pbc.GetStatsRequest{})
if err != nil {
    return err
}
fmt.Println(info.GetName())
_ = stats
```

Replace `NewConnectClient` with `NewGRPCClient` or `NewGRPCWebClient` for the other protocols.
Pass `WithCredentials` on the context when the plugin expects credential headers. The same context
works for every accessor.

## Walk recommendations

```go
req := &pbc.GetRecommendationsRequest{PageSize: 25}
it := client.IterateRecommendations(ctx, req)
for it.Next() {
    fmt.Println(it.Record().GetId())
}
if err := it.Err(); err != nil {
    return err
}
```

`req.PageSize` is still 25 after the loop. A supplemental walk with page size 0 sends 50. See
[docs/go-client.md](../../docs/go-client.md).

## Run the focused tests

```bash
go test -count=1 -timeout 180s ./sdk/go/pluginsdk/ \
  -run 'TestRecordIterator|TestClientServices|TestClientGetPluginInfoKeepsStatus|TestClientServiceCredentials|TestIterate'
go test -bench 'BenchmarkRecordIterator' -benchmem -count=1 -timeout 180s ./sdk/go/pluginsdk/
```
