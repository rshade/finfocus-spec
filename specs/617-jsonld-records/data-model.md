# Data Model: JSON-LD records

The bytes are JSON-LD 1.1 documents. `@context` is the existing FOCUS and Schema.org context.
Enums use the protobuf `String()` name unless `WithIRIEnums` is set. This model does not add
stored state.

## CarbonEmissionRecord document

- **Identity**: `@id` is `urn:focus:carbon:` plus the record id when set. Otherwise SHA-256 of
  provider, source, account, region, service, start, end, method, and scope. Timestamps use the
  serializer's UTC timestamp string. Model version, value, unit, and retrieved time are excluded.
- **Emissions**: `schema:QuantitativeValue` with `value` and `unitText` when the value pointer is
  set. Omitted when the pointer is nil.
- **Not present**: billed cost, resource id, billing account id, and any link to a cost row.
- **Validation owned here**: UTF-8, finite value, nil record. The unit is not checked against
  gCO2e.

## Recommendation document

- **Identity**: `@id` is `urn:focus:recommendation:` plus the id when set. Otherwise a hash of
  category, action type, resource id, and source. Personal text is not part of the id.
- **Personal text**: description, reasoning entries, metadata values, resource tag values, anomaly
  dimension values, modify-action config values, and termination reasons. Default form is `sha256:`
  plus hex. Keys stay clear.
- **Action**: one object, type chosen from the oneof (rightsize, terminate, commitment, kubernetes,
  modify, anomaly). Absent when the oneof is unset. A typed nil wrapper is an error and does not
  panic. An unknown arm is a validation error.
- **Impact**: `focus:RecommendationImpact`. Money fields are `schema:MonetaryAmount` when currency
  is set. Zero money is omitted when omit-empty is on, except that a negative estimated savings is
  kept. Optional implementation cost and migration hours follow pointer presence.
- **Impact metrics**: two lists of `schema:QuantitativeValue` (`kind`, `unitText`, `value`,
  `provenance` when not unspecified). A nil entry is a validation error.
- **Deltas**: `impactMetricDeltas`, ordered as the current list. Each item has `value` (projected
  minus current), `currentValue`, `projectedValue`, `unitText`, `kind`, and provenances when set.
  No item when the kind is one-sided, the units differ, or a number is non-finite.
- **Resource extras**: utilization percentages, support lifecycle phases (monthly cost follows
  pointer presence), and vulnerability counts (unset pointer omitted, set zero written).

## AllocationRow document

- **Identity**: `@id` is `urn:focus:allocation:` plus SHA-256 of the canonical subject
  (`key=value` lines, keys sorted), currency, allocated method id, and allocated resource id.
  A key or value containing a backslash, a newline, or `=` is escaped. A component with none of
  those bytes is unchanged, so an ordinary subject keeps its id. Costs, the note, and the method
  details are excluded.
- **Subject**: JSON object, values in the clear, including `kind`.
- **Costs**: `cpuCost`, `memCost`, and `totalCost` always present. `schema:MonetaryAmount` when
  currency is set, including zero.
- **Note and allocated method details**: personal text. Hashed by default.
- **Other strings**: currency, allocated method id, and allocated resource id. Readable.

## NDJSON stream

One document per line, compact JSON, trailing newline. Not a JSON array. `StreamResult` counts
lines written and collects per-record errors. `CorruptedOnCancel` is set only when a write fails.

## Relationships

Documents do not reference each other. A carbon row is not joined to a cost row. A delta is not a
field of `estimatedSavings`. The allocation subject is not checked against a resource record.
