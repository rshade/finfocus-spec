# Research: Split Charges

## R1 Where the marking goes

**Decision**: A message, `ActualCostResult.split_charge = 12`. **Rationale**: Presence of the message is the marking, so
its fields need no "is this a share" flag. Both answers that hold results, `GetActualCostResponse` and `ActualCostData`,
repeat the whole `ActualCostResult`, so paging and batching carry it with no new code. **Alternatives**: A cost type
enum (says what a charge is for, which FOCUS already does); a third provenance value (breaks the billed, unspecified,
estimated ranking); the FOCUS allocation columns (they need a receiving resource, and `focus_record` is optional).

## R2 Currency

**Decision**: `SplitCharge` has no currency. `charge_cost` is in the result's own currency. Shares are compared only
where their FOCUS records state a billing currency. **Rationale**: `ActualCostResult` has no currency field either; a
result's currency comes from `focus_record.billing_currency`. A second place for it could disagree with the first.

## R3 New rules stay out of answer validation

**Decision**: `ValidateActualCostResponse`, `ValidateBilledCoverage`, and `ValidateBilledCoveragePages` do not change.
The rules run in the two new checks, the conformance suite, and `KeepableBilledDays`. **Rationale**: The guide tells
plugins to validate before returning and to turn a failure into an error, which would lose every cost in the answer
(FR-019). **Trap**: in Go the pages check and `KeepableBilledDays` share `settledBills`, and in TypeScript
`validateBilledCoveragePages` is a call to `keepableBilledDays`. The TypeScript function must be separated first, and
the Go rules must go in `KeepableBilledDays` after `settledBills` returns. They must also run before its early return
for no settled days, or an unsettled multi-day bill would go unnoticed.

## R4 Two checks

**Decision**: `ValidateSplitCharges(results)` fails when shares total more than the charge.
`ValidateCompleteSplitCharges(results)` also fails when they total less. Both take results, not answers. **Rationale**:
A window can hold some of a charge's days, and one answer holds one resource, so too little is normal. Only the author
knows that a set is complete. Taking results lets a caller join pages or resources. **Alternatives**: A flag for
"complete" on one function (unclear at the call); a "last share" field in the contract (the plugin may not know).

## R5 Rounding

**Decision**: Reuse `allocationTolerance` with `DefaultConservationEpsilon` (1e-6 relative, with the existing absolute
floor), against `charge_cost`. **Rationale**: It is the project's rule for costs that must add up. It absorbs floating
point error, not cents: three shares of $33.33 do not make $100. The plugin puts the remainder on one share. Shares
compared between two windows get the same tolerance, because a plugin may divide again on each request, but relative to
those shares: one part in a million of a large charge can be a whole share. `charge_cost`
is copied, not computed, so shares must match on it exactly. **Alternatives**: One cent of tolerance (wrong for
currencies with no minor unit, and hides real loss on small charges).

## R6 What identifies a charge

**Decision**: Group by `charge_id` alone. **Rationale**: One plugin builds one answer, so it controls the ids. A
recurring fee needs one id for each period; if a plugin reuses the id, the shares disagree on the period and the check
says so. **Alternatives**: Group by `source` too (a plugin may label the shares of one charge differently).

## R7 The daily rule

**Decision**: For each billed result that reports a cost, the stated FOCUS charge period must be inside the UTC day of
its timestamp. A start alone must be on that day; an end alone must be after the day starts and no later than the next
midnight; a start after the end fails. A result with no stated period passes. **Rationale**: This matches how the core
host decides that a result is a daily amount. Most plugins send no FOCUS record, and `timestamp` is then all they say.

## R8 Conformance

**Decision**: A new Standard check, `RPCCorrectness_GetActualCostSplitCharges`. It reads the last 14 whole UTC days,
applies the split rules and, when coverage is set, the daily rule. If there are shares dated in the last 7 days, it asks
for those 7 days alone and compares each charge's shares by timestamp. It skips when the plugin returns neither shares nor
coverage, or refuses the window. **Rationale**: `fetchCoveredPages` gives up on plugins without coverage, and shares do
not need coverage, so the page loop is moved to a shared helper and each check decides when to skip. A plugin that
refuses only the second window keeps its first result. **Alternatives**: Adding the rules to the coverage check (one
failure would hide the other).

## R9 Mock plugin

**Decision**: `MockPlugin.ActualCostSplitCharge bool` adds one share for each whole UTC day in the window. The charge is
a monthly fee of 1.00 per day of that month, identified by the month. **Rationale**: Day shares then don't depend on the
window, and the charge total is known without state.

## R10 Shared cases

**Decision**: `sdk/go/testing/testdata/split_charge_cases.json`, holding protobuf JSON results, which check to run, and
the expected error kind. All three test suites read it. **Rationale**: TypeScript tests already read files from that
directory. `sdk/python/tests/cases.json` holds one message per case, and its test requires every `validate_*` function
in `validation.py` to take one message, so the Python checks go in their own module.

## R11 Python days to keep

**Decision**: Python gets the two checks and no days-to-keep helper. **Rationale**: Feature 770 gave Python the
validation only, because hosts are not written in it. FR-025 asks for the rule only where a helper exists.

## R12 Dating a share of a charge that starts mid-day

**Decision**: The UTC day of a share's timestamp must overlap the charge's period. **Rationale**: With billed coverage
a billed result is dated at UTC midnight, while a provider's period can start at another hour, such as 08:00 UTC.
Comparing the two directly would reject a correct first-day share. **Alternatives**: Require charges to start at
midnight (the plugin would have to misstate the provider's period).
