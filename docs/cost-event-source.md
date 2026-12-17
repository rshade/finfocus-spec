# Write Your Own Cost Event Source

`CostEventSourceService.ListCostEvents` lets a plugin expose a stateless, read-only, cursor-polled feed of
normalized discrete cost events (budget thresholds crossed, runaway AI token or GPU spikes, cost anomalies
detected or resolved, and commitment expiries) for guardrail and watch loops.

This contract is strictly stateless event normalization: there is no server-streaming RPC, no acknowledgement or
dismissal RPC, no rolling-window aggregation, no threshold evaluation math, and no alert routing or webhook
delivery in the specification or SDK. Callers track their own cursor and deduplicate by event `id`.

## Contract

`ListCostEvents` takes a `ListCostEventsRequest` and returns one `ListCostEventsResponse`:

- **Chronological ordering**: Events are ordered strictly by `(occurred_at ASC, id ASC)`, with unique `id` values
  within each page. Plugins sort filtered results with `pluginsdk.SortCostEvents` (or `CompareCostEvents`).
- **Keyset cursor pagination within a poll**: Pass `next_cursor` from the previous response back as `cursor` with
  the same filters and effective `page_size`. `PaginateCostEvents` encodes the last returned event's
  `(occurred_at, id)` key and normalized filter scope so resuming never skips or repeats events relative to
  that key even when upstream events expire or arrive late between pages. Empty `next_cursor` means all
  matching pages for the current poll have been drained.
- **Cross-poll resumption**: Because `next_cursor` is empty once caught up (so iterators terminate cleanly) and
  cursors are bound to `since`/`until`, hosts resume across subsequent polling intervals by querying with
  `since = last_seen_occurred_at - lookback` (choosing a lookback window wide enough to cover upstream
  reporting lag so late-arriving anomalies are not missed) and deduplicating received events by `CostEvent.id`.
- **Pagination bounds**: `page_size == 0` defaults to `50` (`DefaultPageSize`), values above `1000` clamp to
  `1000` (`MaxPageSize`), and negative values fail with `INVALID_ARGUMENT`.

### Request Filters

| Field | Rule |
| ----- | ---- |
| `cursor` | Opaque keyset continuation cursor bound to normalized filters and effective `page_size` |
| `since` | Optional inclusive lower bound on `occurred_at` (`occurred_at >= since`) |
| `until` | Optional exclusive upper bound on `occurred_at` (`occurred_at < until`); strictly after `since` |
| `page_size` | `0` defaults to `50`, `> 1000` clamps to `1000`, `< 0` returns `INVALID_ARGUMENT` |
| `types` | Optional OR filter; each entry must be a known, non-`UNSPECIFIED` `CostEventType` |
| `min_severity` | Optional minimum `CostEventSeverity` (`UNSPECIFIED` means no filter; any other value, including `INFO`, excludes `UNSPECIFIED` events) |
| `provider` | Optional case-insensitive exact match, at most 256 bytes; open vocabulary |
| `account_id` | Optional exact match, at most 256 bytes |

### Event Fields

| Field | Rule |
| ----- | ---- |
| `id` | Required, non-blank, at most 256 bytes; stable plugin-scoped deduplication ID |
| `type` | Required: `BUDGET_THRESHOLD`, `SPEND_SPIKE`, `ANOMALY_DETECTED`, `ANOMALY_RESOLVED`, `COMMITMENT_EXPIRY`, or `OTHER` |
| `severity` | Known `CostEventSeverity` (`UNSPECIFIED`, `INFO`, `WARNING`, `CRITICAL`; `UNSPECIFIED` events are excluded under any non-`UNSPECIFIED` `min_severity` filter) |
| `occurred_at` | Required, valid timestamp |
| `observed_at` | Optional, valid timestamp when set (clock skew relative to `occurred_at` is allowed) |
| `title`, `source` | Required, non-blank |
| `amount`, `threshold_amount` | Optional finite non-negative values; when either is set, valid ISO 4217 `currency` is required |
| `currency` | Valid ISO 4217 code whenever non-empty |
| `usage_amount`, `usage_unit` | Optional finite non-negative `usage_amount`; requires non-blank `usage_unit` when set |
| `provider`, `account_id`, `resource_id`, `service`, `region`, `description`, `url`, `metadata` | Optional context (never put raw secrets or API keys in `metadata`) |

## Minimal Plugin

```go
package main

import (
    "context"
    "os"
    "time"

    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
    "google.golang.org/protobuf/types/known/timestamppb"
)

type budgetEventsPlugin struct {
    *pluginsdk.BasePlugin
    events []*pbc.CostEvent
}

func (p *budgetEventsPlugin) ListCostEvents(
    _ context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
    if err := pluginsdk.ValidateListCostEventsRequest(req); err != nil {
        return nil, err
    }
    matched := make([]*pbc.CostEvent, 0, len(p.events))
    for _, ev := range p.events {
        if pluginsdk.CostEventMatchesFilter(ev, req) {
            matched = append(matched, ev)
        }
    }
    pluginsdk.SortCostEvents(matched)
    page, nextCursor, err := pluginsdk.PaginateCostEvents(matched, req)
    if err != nil {
        return nil, err
    }
    return &pbc.ListCostEventsResponse{Events: page, NextCursor: nextCursor}, nil
}

func main() {
    amount := 920.0
    info := pluginsdk.NewPluginInfo("budget-events", "v0.1.0",
        pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE))
    os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
        Plugin: &budgetEventsPlugin{
            BasePlugin: pluginsdk.NewBasePlugin("budget-events"),
            events: []*pbc.CostEvent{{
                Id:         "evt-1",
                Type:       pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
                Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL,
                OccurredAt: timestamppb.New(time.Now().UTC()),
                Title:      "Production budget exceeded",
                Source:     "aws-budgets",
                Provider:   "aws",
                Amount:     &amount,
                Currency:   "USD",
            }},
        },
        PluginInfo: info,
    }))
}
```

`Serve` registers `CostEventSourceService` in gRPC and Connect modes when the plugin implements
`pluginsdk.CostEventSourceProvider`. Call `ValidateListCostEventsRequest` first because `Serve` does not
validate requests automatically, and call `SortCostEvents` before `PaginateCostEvents`. Event-only plugins
should set `PluginInfo.Capabilities` explicitly with `WithCapabilities`.

## SDK

| Piece | Name |
| ----- | ---- |
| Provider interface | `pluginsdk.CostEventSourceProvider`, one method, `ListCostEvents` |
| Capability | `PLUGIN_CAPABILITY_COST_EVENT_SOURCE` (26), legacy `supports_cost_event_source` |
| Sorting & pagination | `CompareCostEvents`, `SortCostEvents`, `PaginateCostEvents` (keyset cursor) |
| Validators & matching | `ValidateCostEvent`, `ValidateListCostEventsRequest`, `CostEventMatchesFilter`, `ValidateListCostEventsResponse` |
| Go client | `client.CostEventSource().ListCostEvents(ctx, req)` and `IterateCostEvents(ctx, req)` |
| Reference source | `plugintesting.NewMockCostEventSource(events)` |
| Conformance | `plugintesting.RunCostEventSourceConformance(t, impl)` |
| TypeScript client | `CostEventSourceClient` (`listCostEvents`, `costEvents`) and `compareCostEvents` |
| REST gateway | `RESTGatewayConfig.costEventSourceClient` (`POST /finfocus.v1.CostEventSourceService/ListCostEvents`) |

## Test Your Plugin

```go
func TestConformance(t *testing.T) {
    plugintesting.RunCostEventSourceConformance(t, &budgetEventsPlugin{
        BasePlugin: pluginsdk.NewBasePlugin("budget-events"),
    })
}
```
