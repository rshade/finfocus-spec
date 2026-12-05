# Quickstart: Validating the Feature End to End

Run from the repository root of the feature worktree. Contracts: [wire](contracts/wire-contract.md),
[SDK](contracts/sdk-contract.md). Data: [data-model.md](data-model.md).

## Prerequisites

```bash
npm ci
make generate            # regenerates sdk/go/proto and the TypeScript bindings
(cd sdk/typescript && npm ci)
```

## 1. The proto is compatible and generated code is current

```bash
make buf-lint
git archive origin/main proto buf.yaml | tar -x -C "$(mktemp -d)"   # then run buf breaking against it
make generate && git diff --exit-code -- sdk/
```

Expected: lint clean, `buf breaking` reports nothing, generated code unchanged after a second generate.

## 2. A host reads a lifecycle (User Story 1)

```bash
go test -v -run 'SupportLifecycle|SupportPhaseAt|TimeToEndOfLife' ./sdk/go/pluginsdk/ ./sdk/go/testing/
```

Expected: the phase at a time inside each window, the next transition with its cost, `unknown` for open
windows, and a named error for overlapping, unordered, and negative-cost windows.

## 3. A source fills dates (User Story 2)

```bash
go test -v -run 'SupportLifecycleSource' ./sdk/go/testing/ ./sdk/go/pluginsdk/
```

Expected: the known item is filled, the unknown item is an empty answer with no error, a source outside its
advertised coverage is skipped, and a priced window in a source answer is rejected.

## 4. License model and recommendation (User Story 3)

```bash
go test -v -run 'License' ./sdk/go/pluginsdk/ ./sdk/go/testing/
```

Expected: both prices read back, neither price is valid, a license target on a non-modify action is
rejected, and `NewLicenseRecommendation` validates.

## 5. Entitlements (User Story 4)

```bash
go test -v -run 'LicenseEntitlement' ./sdk/go/testing/ ./sdk/go/pluginsdk/
```

Expected: a page size of 2 pages three records, a product filter narrows with an exact total, an
plugin without the service answers `Unimplemented`, and a record whose
arithmetic differs is valid.

## 6. Scorer input and vulnerabilities (User Story 5)

```bash
go test -v -run 'Vulnerab|ScorerResourceInfo' ./sdk/go/testing/ ./sdk/go/pluginsdk/
```

Expected: 0 and unset counts stay distinct, a negative count is rejected, and a scoring request with neither
field is still valid.

## 7. TypeScript parity

```bash
cd sdk/typescript/packages/client && npm run build && npx vitest run
```

Expected: build with DTS passes, the shared case table gives the same answers as Go, and
`index-exports.test.ts` lists the new exports.

## 8. Examples and docs

```bash
go test -v -run 'TestSupportLifecycleExamples' ./sdk/go/pluginsdk/
make lint-markdown
```

Expected: the AWS, Azure, GCP, and Kubernetes examples load through protojson and validate, and the docs lint
clean.

## 9. Performance and the full gate

```bash
go test -bench 'ValidateGetProjectedCostResponse|ValidateEstimateCostResponse|ValidateRecommendation' \
  -benchmem ./sdk/go/pluginsdk/
make test && make lint-go
```

Expected: 0 allocs/op on the valid paths, within tolerance of a prebuilt `main` binary run side by side.
