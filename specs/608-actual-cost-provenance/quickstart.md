# Quickstart: Billed or Estimated Actual Cost

Run from the repository root unless noted.

## Prerequisites

- `npm ci` at the root, `make generate` (installs or uses buf)
- `npm ci` in `sdk/typescript` for the TypeScript tests

## Validate

1. Proto and bindings are current and compatible:

   ```bash
   make generate && git diff --exit-code -- sdk/
   buf breaking --against 'https://github.com/rshade/finfocus-spec.git#branch=main'
   ```

   Expected: no diff after generation; no breaking changes.

2. Rule and harness validator (US3, SC-003):

   ```bash
   go test ./sdk/go/testing/ -run 'CostProvenance'
   ```

   Expected: defined values pass; undefined values fail with the result index and value.

3. Option, reader, and pluginsdk validator (US1, US3, US5):

   ```bash
   go test ./sdk/go/pluginsdk/ -run 'CostProvenance|ActualCostProvenance|RequestedCapability'
   ```

   Expected: the option sets the value; the reader maps unknown values to UNSPECIFIED and warns
   once per value; 606's capability warning is unchanged.

4. Mock and conformance (US1, US2, US4, SC-002):

   ```bash
   go test ./sdk/go/testing/ -run 'MockPlugin.*Provenance|GetActualCostProvenance'
   go test -v -run TestConformance ./sdk/go/testing/
   ```

   Expected: the mock marks paged and batch results; the check fails an undefined value on a later
   page and passes no marker, billed, estimated, and no actual cost; existing checks unchanged.

5. Allocations and A/B (SC-005):

   ```bash
   go test -run '^$' -bench 'ValidateActualCostResponse|CostProvenance' -benchmem \
     ./sdk/go/testing/ ./sdk/go/pluginsdk/
   ```

   Expected: 0 allocs/op everywhere. Against the stack base `861c38e` (prebuilt binaries, one
   pinned CPU, quiet machine), a three-result response shows no change and the added cost is at
   most 0.2 ns per result (SC-005, research R6).

6. TypeScript parity (US5, SC-004):

   ```bash
   cd sdk/typescript && npm run build && cd packages/client && npx vitest run test/cost-provenance.test.ts
   ```

   Expected: same answers as the Go reader.
