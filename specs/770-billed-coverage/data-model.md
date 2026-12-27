# Data Model: Billed Coverage

## BilledCoverage

| Field | Number | Type | Rule |
| --- | --- | --- | --- |
| `start` | 1 | Timestamp | Required, UTC midnight, before `end` |
| `end` | 2 | Timestamp | Required, UTC midnight, exclusive |
| `settled_before` | 3 | Timestamp | Required, UTC midnight, `start` to `end` inclusive |
| `source_retention` | 4 | Duration | Optional; greater than zero when set |

Carried by `GetActualCostResponse.billed_coverage` (6) and `ActualCostData.billed_coverage` (5). Unset means no
promise.

## Derived terms

- **Settled day**: a UTC day `d` with `start <= d < settled_before`.
- **Counted result**: a result whose `cost_not_reported` is false.
- **BilledDay** (SDK type): a settled day and its counted `BILLED` results, in the order the plugin sent them.

## Rules and errors

| Requirement | Rule | Go sentinel |
| --- | --- | --- |
| FR-005 | Field rules in the table above | `ErrInvalidBilledCoverage` |
| FR-006 | Counted `BILLED` results have a UTC-midnight timestamp | `ErrInvalidBilledCoverage` |
| FR-007 | Every settled day has a counted `BILLED` result | `ErrMissingBilledDay` |
| FR-008 | No counted `ESTIMATED` result on a settled day | `ErrEstimatedSettledDay` |
| FR-009, FR-011 | Pages agree and form exactly one answer: only the last lacks a token, no token repeats, any total equals the joined count | `ErrBilledCoveragePages` |

## Replacement

| Stored | New billed | New unspecified | New estimated |
| --- | --- | --- | --- |
| Billed | replace | keep | keep |
| Unspecified | replace | replace | keep |
| Estimated | replace | replace | replace |
