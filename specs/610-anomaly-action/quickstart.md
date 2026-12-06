# Quickstart: Anomaly Details

Run from the repository root.

## Generate and lint the proto

```bash
make generate && make generate && git diff --stat   # second run changes nothing
buf lint
git archive origin/main proto buf.yaml --prefix=base/ | tar -x -C "$TMPDIR" && buf breaking --against "$TMPDIR/base"
```

`git diff --stat` shows only `costsource.pb.go` and `costsource_pb.ts` as generated changes, and nothing
under `pbcconnect`.

## Rule and builder

```bash
go test -run 'Anomaly' -v ./sdk/go/testing/ ./sdk/go/pluginsdk/
```

Expect the table test to cover the five issue rules, the finite-number rule, each cap, and the
dimension-scoped case with no resource.

## Mock, conformance, and examples

```bash
go test -v -run 'TestAnomaly|TestConformance' ./sdk/go/testing/
```

Expect the resource-scoped, dimension-scoped, and ongoing anomalies, and every file under
`examples/anomaly/` (AWS, Azure, GCP, Kubernetes), to decode and validate.

## Hot path

Follow research R6: build `main` and branch test binaries and run `BenchmarkValidateRecommendation`
interleaved. Expect 0 allocs/op and a median within 10 percent.

## TypeScript

```bash
cd sdk/typescript && npm ci && npm run build
cd packages/client && npx vitest run anomaly-action
```

## Full gates

```bash
make test && golangci-lint run ./... && make lint-markdown && make validate-npm
```
