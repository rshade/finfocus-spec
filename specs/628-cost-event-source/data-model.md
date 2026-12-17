# Data Model: Cost Event Source Service

| Message | Field | Rule |
| --- | --- | --- |
| `CostEvent` | `id` (1) | Required, non-blank, <= 256 bytes, unique per page |
| `CostEvent` | `type` (2) | Required, known `CostEventType` (`1..6`, not `UNSPECIFIED`) |
| `CostEvent` | `severity` (3) | Known `CostEventSeverity` (`0..3`, `UNSPECIFIED` allowed) |
| `CostEvent` | `occurred_at` (4) | Required, valid timestamp |
| `CostEvent` | `observed_at` (5) | Optional, valid timestamp when set |
| `CostEvent` | `title` (6) | Required, non-blank |
| `CostEvent` | `description` (7) | Optional |
| `CostEvent` | `source` (8) | Required, non-blank |
| `CostEvent` | `provider` (9) | Optional, unrestricted vocabulary |
| `CostEvent` | `account_id` (10) | Optional |
| `CostEvent` | `resource_id` (11) | Optional |
| `CostEvent` | `service` (12) | Optional |
| `CostEvent` | `region` (13) | Optional |
| `CostEvent` | `amount` (14) | Optional (`optional double`), finite and >= 0 when set |
| `CostEvent` | `threshold_amount` (15) | Optional (`optional double`), finite and >= 0 when set |
| `CostEvent` | `currency` (16) | ISO 4217; required when `amount` or `threshold_amount` set |
| `CostEvent` | `usage_amount` (17) | Optional (`optional double`), finite and >= 0 when set |
| `CostEvent` | `usage_unit` (18) | Required non-blank when `usage_amount` set |
| `CostEvent` | `url` (19) | Optional |
| `CostEvent` | `metadata` (20) | Optional `map<string, string>` (no raw secrets) |
| `ListCostEventsRequest` | `cursor` (1) | Opaque continuation cursor |
| `ListCostEventsRequest` | `since` (2) | Optional inclusive lower bound on `occurred_at` |
| `ListCostEventsRequest` | `until` (3) | Optional exclusive upper bound on `occurred_at`; > `since` |
| `ListCostEventsRequest` | `page_size` (4) | 0 -> 50, > 1000 -> 1000, < 0 -> `InvalidArgument` |
| `ListCostEventsRequest` | `types` (5) | Optional OR filter; each must be known non-`UNSPECIFIED` |
| `ListCostEventsRequest` | `min_severity` (6) | Optional filter; `UNSPECIFIED` (0) means no filter; `1..3` valid |
| `ListCostEventsRequest` | `provider` (7) | Optional case-insensitive exact match, <= 256 bytes |
| `ListCostEventsRequest` | `account_id` (8) | Optional exact match, <= 256 bytes |
| `ListCostEventsResponse` | `events` (1) | <= effective `page_size`, ordered `(occurred_at ASC, id ASC)`, unique `id` |
| `ListCostEventsResponse` | `next_cursor` (2) | Opaque cursor; empty if no more pages; `!= req.cursor` if non-empty |

`CostEventType`: UNSPECIFIED 0, BUDGET_THRESHOLD 1, SPEND_SPIKE 2, ANOMALY_DETECTED 3, ANOMALY_RESOLVED 4,
COMMITMENT_EXPIRY 5, OTHER 6.
`CostEventSeverity`: UNSPECIFIED 0, INFO 1, WARNING 2, CRITICAL 3.
`PluginCapability`: `PLUGIN_CAPABILITY_COST_EVENT_SOURCE` 26, legacy name `supports_cost_event_source`, manifest name
`cost_event_source`.
