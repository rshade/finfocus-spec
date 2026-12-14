# Quickstart: Validate Recommendation Impact Metrics

Run from the repository root.

1. Regenerate and confirm the contract is additive:

   ```bash
   make generate
   BASE="$(mktemp -d)" && git archive origin/main proto buf.yaml | tar -x -C "$BASE"
   "$(mise which buf 2>/dev/null || echo bin/buf)" breaking --against "$BASE"
   ```

2. Rule, helpers, call site, and scorer behavior:

   ```bash
   go test ./sdk/go/testing/ -run 'ImpactMetric|ScoreRequestIgnoresImpactMetrics'
   go test ./sdk/go/pluginsdk/ -run 'ImpactMetric|ValidateRecommendationImpact'
   go test ./sdk/go/ -run TestRecommendationImpactMetricFieldNumbers
   ```

   Expected: every rejection in [data-model.md](./data-model.md) returns its sentinel and names the
   list and index; an impact with no metrics validates.

3. Conformance accepts recommendations with and without metrics and fails an invalid one:

   ```bash
   go test ./sdk/go/testing/ -run 'GetRecommendationsSpot'   # includes TestGetRecommendationsSpotImpactMetrics*
   ```

4. Performance on the unset path (compare against a `main` worktree with prebuilt test binaries):

   ```bash
   go test ./sdk/go/pluginsdk/ -run '^$' -bench 'BenchmarkValidateRecommendation' -benchmem -count 10
   ```

   Expected: 0 allocs/op on both benchmarks and no measurable change on the unset path.

5. TypeScript bindings:

   ```bash
   cd sdk/typescript/packages/client && npx vitest run test/recommendation-impact-metrics.test.ts
   ```
