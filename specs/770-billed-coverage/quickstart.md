# Quickstart: Verify Billed Coverage

Prerequisites: `npm ci`, `npm --prefix sdk/typescript ci`, and the tools in `mise.toml`.

```bash
make generate && git diff --stat
go test ./sdk/go/testing/ -run 'BilledCoverage|KeepableBilledDays|ActualCostChecksSendResource'
go test ./sdk/go/pluginsdk/ -run 'BilledCoverage|ShouldReplaceActualCost|ValidateActualCostResponse|Batch'
go test ./sdk/python/
npm --prefix sdk/typescript/packages/client test
go test -run '^$' -bench 'ValidateActualCostResponse|BilledCoverage' -benchmem ./sdk/go/pluginsdk/
```

Expected:

- A 14-day answer with every settled day billed validates whole and in pages.
- The same answer without one settled day fails with that day in the error.
- The conformance check fails that plugin and skips the default mock.
- The benchmark without coverage reports the same allocs/op as `main`.
