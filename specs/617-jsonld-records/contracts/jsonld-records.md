# Contract: JSON-LD records

This contract is the JSON document shape. It is not a protobuf change. Field names below are the
JSON keys. Enum values are protobuf `String()` names unless IRI enums are enabled.

## Shared

| Key | Rule |
| --- | --- |
| `@context` | Existing FOCUS, Schema.org, and XSD context |
| `@type` | `focus:CarbonEmissionRecord`, `focus:Recommendation`, or `focus:AllocationRow` |
| Personal values | `sha256:` plus lowercase hex of the UTF-8 value, unless raw personal fields are on |
| Non-finite number | Validation error naming the field. No document. |
| Invalid UTF-8 | Validation error before hashing |

`WithRawPersonalFields` MUST NOT add `requesterDetails` to a FOCUS cost record.

## CarbonEmissionRecord

| Key | Rule |
| --- | --- |
| `@id` | `urn:focus:carbon:` plus id, or a hash that ignores model version, value, unit, and retrieved time |
| `emissions` | Quantitative value when the proto value is set, including 0. Absent when unset |
| `emissions.@type` | `schema:QuantitativeValue` |
| `emissions.value` | The measured number |
| `emissions.unitText` | The supplied unit, not checked against gCO2e |
| Forbidden | `billedCost`, `resourceId`, `billingAccountId` |

## Recommendation

| Key | Rule |
| --- | --- |
| `@id` | `urn:focus:recommendation:` plus id, or a hash of category, action type, resource id, and source |
| `description` | Personal |
| `reasoning` | List of personal strings |
| `metadata` | Keys clear, values personal |
| `resource.tags` | Keys clear, values personal |
| `action` | One object. `@type` is one of `focus:RightsizeAction`, `focus:TerminateAction`, `focus:CommitmentAction`, `focus:KubernetesAction`, `focus:ModifyAction`, `focus:AnomalyAction` |
| `action.terminationReason` | Personal. A typed nil action wrapper is an error and does not panic |
| `action.dimensions` | Anomaly only. Keys clear, values personal |
| `action.anomalyType` | Clear categorical string |
| `impact.estimatedSavings` | Monetary amount. Negative values kept |
| `impact.currentImpactMetrics` | Quantitative values. Nil entry is an error |
| `impact.projectedImpactMetrics` | Quantitative values. Nil entry is an error |
| `impact.impactMetricDeltas` | Present only for kinds on both lists with one unit. `value` is projected minus current. Not summed into savings |

A quantitative impact value has `kind`, `unitText`, `value`, and `provenance` when the provenance
is not unspecified.

## AllocationRow

| Key | Rule |
| --- | --- |
| `@id` | `urn:focus:allocation:` plus a hash of sorted subject, currency, method id, and resource id. A subject key or value containing `\`, newline, or `=` is escaped. A component with none of those bytes is unchanged, so an ordinary subject keeps its id |
| `subject` | Clear object, including `kind` |
| `cpuCost`, `memCost`, `totalCost` | Always present. Monetary amount when currency is set, including 0 |
| `note`, `allocatedMethodDetails` | Personal |
| `currency`, `allocatedMethodId`, `allocatedResourceId` | Clear |

## NDJSON

| Rule | Behavior |
| --- | --- |
| Framing | One compact JSON object, then `\n`. Not a JSON array |
| Pretty-print | Compacted per line. Serializer option unchanged |
| Nil input | Empty result, nil error |
| Bad record or over max size | `StreamResult` error, not counted, stream continues |
| Over max count | `ErrMaxRecordsExceeded` after lines already written |
| Writer error | `CorruptedOnCancel`, error returned, stream stops |
| Cancel between records | Context error, `CorruptedOnCancel` stays false |
| `ValidateOutputNDJSON` | When corrupted, every non-empty line must be JSON |
