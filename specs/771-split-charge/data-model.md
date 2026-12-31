# Data Model: Split Charges

## SplitCharge

| Field | Number | Type | Rule |
| --- | --- | --- | --- |
| `charge_id` | 1 | string | Required, not blank. Same on every share and every request; different for each charge |
| `charge_cost` | 2 | double | Required, finite, greater than zero. The whole charge. Never added to a total |
| `charge_start` | 3 | Timestamp | Required, before `charge_end` |
| `charge_end` | 4 | Timestamp | Required, exclusive |
| `method` | 5 | string | Required, not blank. The plugin's own label; hosts do not interpret it |

Carried by `ActualCostResult.split_charge` (12). Unset means the plugin makes no statement about splitting.

## Terms

- **Share**: a result with `split_charge` set. Its `cost` is the amount to add to totals.
- **Stated period**: the start and end of `focus_record.charge_period_*`, where set.
- **Complete set**: every share of a charge, across all days and resources.

## Rules and errors

| Requirement | Rule | Go sentinel |
| --- | --- | --- |
| FR-008 | Field rules in the table above | `ErrInvalidSplitCharge` |
| FR-009 | A share reports a cost that is finite and not negative, is dated on a UTC day that overlaps `charge_start` to `charge_end`, and its stated period stays inside | `ErrInvalidSplitCharge` |
| FR-010 | Shares with one `charge_id` have exactly the same `charge_cost`, period, and method, and no two stated currencies differ | `ErrSplitChargeMismatch` |
| FR-011 | Shares of a charge total no more than `charge_cost` | `ErrSplitChargeExceeded` |
| FR-012, FR-022 | A complete set totals no less than `charge_cost` | `ErrSplitChargeIncomplete` |
| FR-017 | With coverage, a billed result's stated period is inside the UTC day it is dated | `ErrBilledResultNotDaily` |

Every split error names the charge, or the result's index when `charge_id` is blank. The daily error names the result
and the period, and says that the charge can be split.

Totals use the allocation tolerance (1e-6 of `charge_cost`). Shares compared between windows use 1e-6 of those shares.
FR-013 to FR-016 are contract text; conformance also tests FR-013.

## Which function applies which rule

| Function | FR-008 to FR-011 | FR-022 | FR-017 |
| --- | --- | --- | --- |
| `ValidateSplitCharges` | yes | no | no |
| `ValidateCompleteSplitCharges` | yes | yes | no |
| `KeepableBilledDays`, when coverage is set, even with no settled day | yes | no | yes |
| Conformance check | yes | no | yes, when coverage is set |
| `ValidateActualCostResponse`, `ValidateBilledCoverage`, `ValidateBilledCoveragePages` | no | no | no |
