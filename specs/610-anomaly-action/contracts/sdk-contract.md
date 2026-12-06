# SDK Contract: Anomaly Details

## Go: `sdk/go/testing`

| Name | Purpose |
| --- | --- |
| `ValidateRecommendationAnomaly(category, anomaly, hasResource)` | The rule in R4. Valid path 0 allocs/op |
| `ErrAnomalyWindowStartRequired`, `ErrAnomalyWindowOrder`, `ErrAnomalyInvalidValue`, `ErrAnomalyScopeRequired`, `ErrAnomalyCategory`, `ErrAnomalyFieldTooLong` | Sentinels. Errors name the field |
| `NewAnomalyRecommendation(id, windowStart, currency)` | Valid INVESTIGATE recommendation; resource is the placeholder `resource-1`, to be replaced |

## Go: `sdk/go/pluginsdk`

| Name | Purpose |
| --- | --- |
| `ValidateRecommendation` | Calls the rule behind `rec.ActionDetail != nil`; relaxes the resource rule for a dimension-scoped anomaly |
| the six `ErrAnomaly*` aliases | Same values as the testing sentinels |
| `NewAnomalyRecommendation` | Delegates to the testing builder |

## Mock plugin

`GetRecommendations` returns typed anomalies: resource scoped, dimension scoped (no resource), and ongoing
(no `window_end`), alongside the existing anomaly data. Each validates.

## TypeScript: `@rshade/finfocus-client`

`AnomalyActionBuilder` with `withWindow(start, end?)`, `withDetectedAt`, `withExpectedCost`,
`withObservedCost`, `withDeviation(value, unit?)`, `withDetectionMethod`, `withAnomalyType`, `withMetric`,
`withDimensions`, and `build()`. It clones inputs, returns a fresh message per call, and does not validate.

## Not added

No RPC, no capability, no legacy metadata key, no `SpecVersion` change (release-please bumps it).
