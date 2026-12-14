# Anomaly Details

A plugin can report a cost anomaly its vendor detected as a `Recommendation` with category
`RECOMMENDATION_CATEGORY_ANOMALY` and action type `RECOMMENDATION_ACTION_TYPE_INVESTIGATE`. The
`action_detail` oneof has an `anomaly` arm (field 23) that carries what makes it an anomaly as typed fields:
the window, the expected and observed cost, the deviation, and the scope. Anomalies stay on
`GetRecommendations`. There is no anomaly RPC and no capability value.

## Fields

| Field | Type | Meaning |
| --- | --- | --- |
| `window_start` | Timestamp | Start of the anomalous period, inclusive. Required |
| `window_end` | Timestamp | End of the period, exclusive. Unset while the anomaly is ongoing |
| `detected_at` | Timestamp | When the vendor detected it. No ordering rule against the window |
| `expected_cost` | optional double | Cost the vendor expected over the window. Not negative when set |
| `observed_cost` | optional double | Cost observed over the window. Not negative when set |
| `deviation` | optional double | The vendor's deviation value. May be negative |
| `deviation_unit` | string | Unit of `deviation`, for example `stddev`, `percent`, or `score` |
| `detection_method` | string | The vendor's detection method, for example `ai_model` |
| `anomaly_type` | string | The vendor's anomaly type, for example `cost spike` |
| `metric` | string | The cost metric the vendor evaluated, for example `BilledCost` |
| `dimensions` | map | Billing dimensions that scope the anomaly, for example account, region, service |

The four text fields hold at most 128 bytes. `dimensions` follows the `metadata` map rules: at most 32
entries, a non-empty key of at most 64 printable ASCII bytes, and a value of at most 1024 bytes of UTF-8
with no control characters.

Amounts use `RecommendationImpact.currency`, which stays required. For an ANOMALY recommendation,
`impact.estimated_savings` may be negative to represent the cost overspend above baseline. Savings on
other recommendation categories must be non-negative. Savings must always be finite: NaN and infinity are
rejected. `ValidateRecommendationImpact` checks an impact
without category context, so it still rejects negative savings; `ValidateRecommendation` applies the
anomaly exception. The three optional doubles use pointer presence: unset means unknown, and zero is a
real zero.

## Summaries

`CalculateRecommendationSummary` counts ANOMALY recommendations but leaves them out of
`total_estimated_savings` and the savings maps. Their negative `estimated_savings` add up, as positive
magnitudes, in `total_anomaly_overspend`, so a host can report the two side by side: "You could save $500.
Separately, anomalies show $400 of overspend." An underspend anomaly (a positive value) is in neither
figure. When the page mixes currencies, both totals are 0 and `currency` is empty.

## What the SDK does not check

The SDK computes nothing from the anomaly arm. It never derives a deviation, a percent drift, or a difference from the two
costs, and it never checks that they agree with `deviation` or with `RecommendationImpact`.

## Scope

An anomaly is scoped by its `resource`, by at least one `dimensions` entry, or by both. Vendors usually key
anomalies by billing dimensions, so a dimension-scoped anomaly has no resource. `ValidateRecommendation`
therefore accepts a missing `resource` when the `anomaly` arm is set. A resource that is present is
validated as before, and a recommendation without the arm still needs one.

Hosts must read `resource` through nil-safe accessors. In Go the getters are safe. In TypeScript the field
is optional.

## Rules

`ValidateRecommendation` rejects:

- the arm on a category other than ANOMALY (`ErrAnomalyCategory`). ANOMALY without the arm stays valid.
- a missing or malformed `window_start` (`ErrAnomalyWindowStartRequired`).
- a `window_end` that is malformed or not after `window_start` (`ErrAnomalyWindowOrder`).
- a malformed `detected_at`, a negative or non-finite cost, or a non-finite deviation
  (`ErrAnomalyInvalidValue`).
- no scope: no resource and no dimensions entry (`ErrAnomalyScopeRequired`).
- a text field over 128 bytes (`ErrAnomalyFieldTooLong`), or a `dimensions` map that breaks the metadata
  rules.

The arm is valid with any action type except unspecified. INVESTIGATE is the normal choice. The rule reads
no clock. The scorer request validator ignores the arm.

## Building one

```go
rec := pluginsdk.NewAnomalyRecommendation("anomaly-1", timestamppb.New(start), "USD")
rec.Resource = nil // dimension-scoped: no resource
anomaly := rec.GetAnomaly()
anomaly.WindowEnd = timestamppb.New(end) // omit while ongoing
anomaly.ExpectedCost = proto.Float64(100)
anomaly.ObservedCost = proto.Float64(340)
anomaly.Dimensions = map[string]string{"account": "111122223333", "service": "compute"}
```

`NewAnomalyRecommendation` sets a placeholder resource (`resource-1`). Replace it with the real resource, or
clear it for a dimension-scoped anomaly.

```typescript
const action = new AnomalyActionBuilder()
  .withWindow(start, end)
  .withExpectedCost(100)
  .withObservedCost(340)
  .withDeviation(3.2, "stddev")
  .withDimensions({ account: "111122223333" })
  .build();
```

The TypeScript builder copies its inputs and does not validate.

## Examples

`examples/anomaly/` holds one recommendation per provider (AWS, Azure, GCP, Kubernetes), including a
dimension-scoped anomaly with no resource and an ongoing anomaly with no `window_end`. A test loads every
file and validates it.
