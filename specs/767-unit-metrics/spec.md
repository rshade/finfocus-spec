# Unit metric source service

Closes #767. Clarification was unnecessary because the existing `UsageSourceService` window,
scope, selector, and warning patterns cover the contract.

## US1 Raw functional-unit counts (P1)

FR1 A host queries an optional stateless `UnitMetricSourceService.GetUnitMetrics` with a
half-open window `[start, end)`, optional `scope`, optional exact-match `selector`, and
optional `metrics` list. Requests and responses carry no pricing, cost, carbon, or ratio fields.

FR2 Both `start` and `end` are required and valid timestamps with `end` strictly after `start`.
Empty `selector` keys and blank `metrics` entries return `InvalidArgument`.

FR3 Responses return `UnitMetricRow` entries with a nonblank `metric`, a finite non-negative
`amount`, a nonblank `unit`, and an optional `subject` map whose keys are non-empty. Unknown
requested metric names are ignored and reported in `warnings`.

## US2 Capability and SDK parity (P2)

FR4 Advertise `PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE` (29). Never perform division, pricing, or
unit-cost math in the spec or SDKs.

## Success criteria

SC1 Go, TypeScript, and Python SDKs can serve/call and validate `GetUnitMetrics`.
SC2 Conformance accepts valid windows and unknown-metric warnings, and rejects missing,
inverted, or zero-width windows and invalid selectors/metrics.
SC3 Validating a valid request or row allocates nothing.
