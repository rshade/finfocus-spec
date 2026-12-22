# Unit metric source service

`UnitMetricSourceService.GetUnitMetrics` is an optional, stateless, price-free RPC for reporting
raw functional-unit counts (such as `requests`, `active_users`, or `inference_turns`) over a
half-open time window `[start, end)`.

Advertise `PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE` (`unit_metric_source` in manifests and the
registry). This service is separate from `UsageSourceService` so infrastructure usage and
`priceable` nodes stay uncluttered.

## Request and response rules

- Both `start` and `end` are required, valid timestamps with `end > start`.
- `scope` is optional (empty selects the source's default scope).
- `selector` is an optional exact-match subject filter; keys must be non-empty.
- `metrics` is an optional list of nonblank metric names (empty selects the source's defaults).
  Unknown names are ignored and reported in `warnings`.
- Each `UnitMetricRow` carries an optional `subject` map (non-empty keys), nonblank `metric`,
  finite non-negative `amount`, and nonblank `unit`.
- Neither the spec nor the SDK divides cost or carbon by these counts.

## SDK entry points

- **Go**: `pluginsdk.UnitMetricSourceProvider`, `client.UnitMetricSource().GetUnitMetrics`,
  `ValidateGetUnitMetricsRequest`, `ValidateUnitMetricRow`, `ValidateGetUnitMetricsResponse`,
  `plugintesting.MockUnitMetricSource`, and `plugintesting.RunUnitMetricSourceConformance*`.
- **TypeScript**: `UnitMetricSourceClient.getUnitMetrics` and `RESTGatewayConfig.unitMetricSourceClient`.
- **Python**: `Client.get_unit_metrics` / `AsyncClient.get_unit_metrics`, `services.METHODS`,
  and `finfocus.plugin.validation.validate`.
