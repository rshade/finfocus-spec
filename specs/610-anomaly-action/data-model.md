# Data Model: Anomaly Details on ANOMALY Recommendations

## AnomalyAction (new message, `costsource.proto`)

| Field | Tag | Type | Presence | Rule |
| --- | --- | --- | --- | --- |
| `window_start` | 1 | Timestamp | required | Set and well formed. Inclusive |
| `window_end` | 2 | Timestamp | optional | Unset means ongoing. When set, well formed and after `window_start`. Exclusive |
| `detected_at` | 3 | Timestamp | optional | Well formed when set. No ordering rule |
| `expected_cost` | 4 | optional double | optional | When set: finite, not negative. In `RecommendationImpact.currency` |
| `observed_cost` | 5 | optional double | optional | When set: finite, not negative |
| `deviation` | 6 | optional double | optional | When set: finite. May be negative |
| `deviation_unit` | 7 | string | optional | At most 128 bytes |
| `detection_method` | 8 | string | optional | At most 128 bytes |
| `anomaly_type` | 9 | string | optional | At most 128 bytes |
| `metric` | 10 | string | optional | At most 128 bytes |
| `dimensions` | 11 | map string to string | optional | Metadata map rules: at most 32 entries, key 1 to 64 printable ASCII bytes, value at most 1024 bytes of UTF-8, no control characters |

## Recommendation (changed)

`oneof action_detail { ... AnomalyAction anomaly = 23; }`. No other field changes.

## Cross-field rules

- The arm is valid only when `category` is ANOMALY.
- Scope: `resource` is present, or `dimensions` has at least one entry.
- `resource` may be absent only when the arm is set with a non-empty `dimensions` (Owner question 1).
- `action_type` stays required and unconstrained beyond that.
- Nothing compares `expected_cost`, `observed_cost`, and `deviation` with each other or with
  `RecommendationImpact`.

## State

None. All messages are stateless.
