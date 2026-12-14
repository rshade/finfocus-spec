# Contract: Recommendation Impact Metrics

## Proto

```proto
message RecommendationImpact {
  // fields 1-8 unchanged

  // current_impact_metrics are the resource's sustainability metrics as it is now, over
  // projection_period, in the canonical unit of each kind (gCO2e, kWh, L). Empty means unknown.
  repeated ImpactMetric current_impact_metrics = 9;

  // projected_impact_metrics are the same metrics after the recommendation is applied, over
  // projection_period. A kind present in only one of the two lists has no comparison; hosts must
  // not read the missing side as zero. The change per kind is projected minus current.
  repeated ImpactMetric projected_impact_metrics = 10;
}
```

## Go (`sdk/go/testing`, package `plugintesting` by convention)

```go
var (
    ErrRecommendationImpactMetricNil           error
    ErrRecommendationImpactMetricInvalidKind   error
    ErrRecommendationImpactMetricInvalidValue  error
    ErrRecommendationImpactMetricInvalidUnit   error
    ErrRecommendationImpactMetricDuplicateKind error
)

func ValidateRecommendationImpactMetrics(current, projected []*pbc.ImpactMetric) error
func CanonicalImpactMetricUnit(kind pbc.MetricKind) string // "" for UNSPECIFIED or undefined kinds
func NewImpactMetric(kind pbc.MetricKind, value float64) *pbc.ImpactMetric
func NewImpactMetricsRecommendation(id string, current, projected []*pbc.ImpactMetric) *pbc.Recommendation
```

## Go (`sdk/go/pluginsdk`)

- The five sentinels, aliased (`errors.Is` matches either name).
- `CanonicalImpactMetricUnit` and `NewImpactMetric`, delegating to `plugintesting`.
- `ValidateRecommendationImpact` (and so `ValidateRecommendation`) applies the rule when either list is
  non-empty; errors are wrapped as `recommendation.impact: <list>[<i>]: ...`.

## Conformance

`RPCCorrectness_GetRecommendationsSpot` (Standard) applies the rule to every returned recommendation.
A plugin whose recommendations carry no metrics passes as before.

## Unchanged

- `ValidateScoreRecommendationsRequest` does not apply the rule.
- Cost-result `impact_metrics` validation is not tightened.
