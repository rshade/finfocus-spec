# Quickstart: Validate Cost Event Source

From the repository root:

```bash
make generate
go test ./sdk/go/testing/ -run 'CostEvent'
go test -bench=BenchmarkValidate.*CostEvent -benchmem ./sdk/go/testing/
go test ./sdk/go/pluginsdk/ -run 'CostEvent|Capabilit|ClientServices'
go test ./sdk/go/registry/
npm run test
(cd sdk/typescript && npm run build && npm run test)
```

Expected: every test passes, validator benchmarks report `0 allocs/op` on valid inputs, and `MockCostEventSource`
passes `RunCostEventSourceConformance`. The guide is [docs/cost-event-source.md](../../docs/cost-event-source.md).
