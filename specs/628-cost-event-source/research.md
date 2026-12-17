# Research: Cost Event Source Service

## R1. Unary Cursor Polling vs Server Streaming

- **Decision**: Unary `ListCostEvents(ListCostEventsRequest) returns (ListCostEventsResponse)` with opaque `cursor` and
  `next_cursor` (Option A from spike #733).
- **Rationale**: Works uniformly over gRPC, Connect, HTTP/1.1 proxies, short-lived CLI/MCP/GitHub Action invocations, and
  plugin idle-reaping.
- **Alternative**: Server-streaming `WatchCostEvents` (Option B), explicitly rejected in #733.

## R2. Read-Only Stateless Cursor Semantics

- **Decision**: No `AckCostEvent` or `DismissCostEvent` RPC; callers track their own `cursor` and deduplicate by
  `(source/plugin, CostEvent.id)`.
- **Rationale**: Preserves stateless plugin behavior (Constitution III & IV). Cursors are scoped to the normalized
  request filters (`page_size`, `since`, `until`, `types`, `min_severity`, `provider`, `account_id`) so replaying a
  cursor against different filters fails with `InvalidArgument`.

## R3. Open Provider Vocabulary and Dual Monetary/Usage Fields

- **Decision**: `CostEvent.provider` and `ListCostEventsRequest.provider` accept any string (up to 256 bytes on
  request filters). `amount` and `threshold_amount` require ISO 4217 `currency`; `usage_amount` requires non-blank
  `usage_unit` without requiring `currency`.
- **Rationale**: Supports both cloud budget/anomaly sources (`aws-budgets`, `vantage`, `cloudzero`, `opencost`) and AI
  token/GPU guardrail sources (`litellm`, `openai`, `anthropic`) where spike events may report token or GPU usage
  without monetary amounts.

## R4. Chronological Ordering and Tie-Breaking

- **Decision**: Events are ordered strictly ascending by `(occurred_at ASC, id ASC)`.
- **Rationale**: Deterministic ordering ensures `PageSize: 1` and `PageSize: 50` produce identical event streams even
  when multiple events share the same timestamp.

## R5. Clock Skew Tolerance on `observed_at`

- **Decision**: `observed_at` is validated only for protobuf `Timestamp` well-formedness, without requiring
  `observed_at >= occurred_at`.
- **Rationale**: Upstream providers can emit timestamps from clocks slightly skewed relative to the collector.
