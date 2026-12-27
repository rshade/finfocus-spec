# Research: Billed Coverage

## R1 Where the message goes

**Decision**: `GetActualCostResponse.billed_coverage = 6` and `ActualCostData.billed_coverage = 5`. **Rationale**:
`ActualCostData` repeats every non-dry-run field of `GetActualCostResponse`. The core host fetches actual costs with
`BatchCost`, so coverage on only the first message would never reach it. **Alternatives**: Only the field in the issue
(batched hosts lose it); a per-result `final` flag (cannot describe days with no result, or retention).

## R2 When one response may be checked for missing days

**Decision**: Check completeness unless `next_page_token` is set or `total_count` exceeds the number of results.
**Rationale**: The last page has no next token, so the token alone makes it look complete. `PaginateActualCosts`
always sets `total_count`, so plugins on the SDK helper are handled. A plugin that pages without a total count must
use the page check; the documentation says so. **Alternatives**: Never check completeness on one response (the issue
asks for it); a new "partial" flag (more contract for a validator problem).

## R3 Required settled boundary

**Decision**: `settled_before` is required when coverage is set, from `start` to `end` inclusive. **Rationale**: An
unset boundary could mean "nothing settled" or "forgot". A plugin with nothing settled sets it to `start`.

## R4 Dating of billed results

**Decision**: While coverage is set, a billed result with a cost needs a timestamp at UTC midnight. **Rationale**: The
issue allows coverage only when billed results are one UTC day each, and `timestamp` is the bucket start. A missing
timestamp would otherwise read as 1970-01-01, which is a midnight. A window total dated on its first day is caught by
the missing later days.

## R5 Impact-only results

**Decision**: Rows with `cost_not_reported` are ignored by the billed and estimate rules. **Rationale**: They carry no
money; `provenance` describes the cost.

## R6 Replacement order

**Decision**: Rank billed over unspecified over estimated; replace when the new rank is equal or higher. Unknown
values read as unspecified, through the existing `ActualCostProvenance` reading. **Rationale**: Matches the 608 host
ranking and both rules in the issue. Equal rank takes the newer amount.

## R7 Cost of the check

**Decision**: Convert timestamps to day numbers (`seconds / 86400`) and collect the distinct settled days that have a
bill. If the count equals the number of settled days, pass. Otherwise walk from the start to the first gap.
**Rationale**: The walk stops within `len(results) + 1` steps, so a declared range of thousands of years costs nothing
extra. Without coverage the validators pay one nil check.

## R8 Conformance window and errors

**Decision**: Ask for the 14 UTC days that end today at midnight, page size 10, up to 100 pages. Report a skip when no
page has coverage or the first call fails. After coverage is seen, a failed later call fails the check, except
`NotFound`, `Unavailable`, and `Aborted`, which skip unless the pages already read break a rule. The page limit works
the same way. A repeated page token fails.
**Rationale**: The other actual-cost checks ask for the last 24 hours, which holds no settled day. Fourteen days fits
short provider retention. A plugin that refuses this window passes today and must keep passing; error codes are the
job of the other checks. Only the whole walk shows that a plugin sets no coverage: one page without it may be followed
by a page with it, which breaks FR-009.

## R9 Iterators

**Decision**: Leave the Go and TypeScript iterators unchanged. **Rationale**: They yield results, not responses. A Go
host collects responses inside its fetch function; a TypeScript host loops over `getActualCost`. Both are documented.
A joined-coverage accessor would hide pages that disagree.

## R10 Billing corrections during a walk

**Decision**: The contract requires one snapshot for all pages, and `ABORTED` when a plugin cannot keep it. The host
then starts again. **Rationale**: A correction can change amounts and nothing else, so page checks cannot see it.
**Alternative**: A revision field on `BilledCoverage` would make mixtures detectable. It can be added later without a
breaking change.
