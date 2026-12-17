# Quickstart: Scoring context and history discovery

## Policy attachment (Go)

```go
packed, err := pluginsdk.PackPolicyEvaluation(evaluation)
if err != nil {
    return err
}
rec.Resource.PolicyEvaluation = packed
if err := pluginsdk.ValidateScoreRecommendationsRequest(req, 0); err != nil {
    return err
}
```

`UnpackPolicyEvaluation` returns the evaluation or an error when the type URL is not `finfocus.v1.PolicyEvaluation`.

## Cache hint (Go)

Read `resp.GetScorer().GetValidFor()`. Nil means the scorer gave no hint. A zero duration means do not reuse the scores.
Keep the hint out of the cache key.

## History

Implement `GetRecommendationHistory` and return true from `SupportsRecommendationHistory`. The SDK then infers
`PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY`. Returning false, or implementing only `RecommendationHistoryProvider`,
leaves the capability unset and still serves the RPC. Embedding `UnimplementedCostSourceServiceServer` does not
advertise it. `WithCapabilities` replaces the inferred list.

```go
func (p *plugin) SupportsRecommendationHistory() bool { return true }
```

## TypeScript

`packPolicyEvaluation` and `unpackPolicyEvaluation` in `@rshade/finfocus-client` match the Go helpers.
`scorerCacheHintSeconds` returns `undefined` when the hint is unset, `0` when the scorer says not to reuse, and a
positive number of seconds otherwise. `PluginCapability.RECOMMENDATION_HISTORY` is the discovery flag. The Go SDK
infers it from `RecommendationHistorySupport` when `SupportsRecommendationHistory` returns true.

## Checks

```bash
go test ./sdk/go/testing/ ./sdk/go/pluginsdk/ ./sdk/go/registry/ -count=1
```

Client tests, from `sdk/typescript` after `npm ci`:

```bash
npm test -w @rshade/finfocus-client -- policy-context
```
