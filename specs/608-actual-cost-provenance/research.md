# Research: Billed or Estimated Actual Cost

## R1. Where the signal lives

- **Decision**: A per-result enum, `ActualCostResult.provenance` (field 10, the next free number),
  with values `COST_PROVENANCE_UNSPECIFIED = 0`, `COST_PROVENANCE_BILLED = 1`,
  `COST_PROVENANCE_ESTIMATED = 2`. The enum sits in `costsource.proto` next to `FallbackHint`, the
  other actual-cost signal.
- **Rationale**: The issue's option 1. A host can rank results using the response alone. Per
  result, so a response can mix billed days with an estimate for today.
- **Alternatives considered**:
  - Extend `FallbackHint` (option 2). It is one value per response, and `RECOMMENDED` means "I have
    no data", so it cannot label a mixed response or say "this is an estimate".
  - Require a FOCUS record and define a marker in it (option 3). Spec 585 lets a plugin leave
    `focus_record` unset when no billing account was sent, and FOCUS 1.2 to 1.4 has no column for
    "list-price estimate"; billed, effective, and list cost can all be equal in a real bill.

## R2. What the values mean

- **Decision**: The values say who produced the number. BILLED: read from the provider's billing
  data, including an open billing period. ESTIMATED: computed by the plugin, for example list price
  times usage or runtime. No AMORTIZED value.
- **Rationale**: Finality is already in the FOCUS 1.4 `BillingPeriod` status. Amortization is a
  cost-basis choice (FOCUS EffectiveCost versus BilledCost); an amortized number can come from a
  bill. Mixing either axis into this enum would make one value carry two meanings.
- **Alternatives considered**: `AMORTIZED` as the issue floated; `FINAL` / `PRELIMINARY`. Both
  rejected for the reason above.

## R3. Ranking guidance and the unspecified default

- **Decision**: The proto comment tells hosts to rank BILLED, then UNSPECIFIED, then ESTIMATED,
  with plugin priority breaking ties within a rank. An ESTIMATED result lets the host keep asking
  later plugins for the resource regardless of `fallback_hint`. `source` is not a signal.
- **Rationale**: finfocus issue 2341 asks the host to prefer a billed result and keep the estimate
  as a gap filler. Billing plugins will not all upgrade at once. If only BILLED outranked ESTIMATED,
  an upgraded list-price fallback plugin would still hide an older billing plugin (UNSPECIFIED).
  Putting UNSPECIFIED in the middle fixes the reported case once the fallback plugin marks itself.
  `FALLBACK_HINT_UNSPECIFIED` is treated as NONE ("do not fall back"), so without the explicit
  rule a host that honours the hint would stop at the estimate.
- **Alternatives considered**: UNSPECIFIED equal to BILLED (an old estimating plugin would then
  tie with a bill and win on priority); UNSPECIFIED below ESTIMATED (an old billing plugin would
  lose to an estimate, the reported bug).

## R4. Validation

- **Decision**: `plugintesting.ValidateCostProvenance(p)` returns nil for the three defined values
  and an error wrapping `ErrInvalidCostProvenance` naming the number otherwise. The harness's
  `ValidateActualCostResult` and `pluginsdk.ValidateActualCostResponse` both call it, so every
  conformance check that validates actual cost enforces it. `pluginsdk` aliases the sentinel and
  delegates `IsValidCostProvenance`.
- **Rationale**: One rule, two callers, as in 586 and 604. A plugin producing a value outside the
  enum is a defect in that plugin; a host reading one is a version gap (R5).
- **Alternatives considered**: Accept any value (loses the defect signal); validate in the option
  (053 keeps options non-validating, and the validator is the documented gate).

## R5. Host reader and unknown values

- **Decision**: `pluginsdk.ActualCostProvenance(result)` returns the value for a defined value,
  UNSPECIFIED for nil and for any undefined value, and logs a warning the first time each distinct
  undefined value is seen, capped at 64 values per process. 606's `RequestedCapability` already
  does this with two package globals; both now use one unexported type, `unknownValueWarner`
  (a `sync.Map`, an `atomic.Int32` count, and the log messages), one instance per enum.
- **Rationale**: A host calls the reader for every result of every resource, so a per-call warning
  would flood logs (the 606 lesson). Reading an unknown value as UNSPECIFIED ranks it in the middle,
  which is the safe place for a value whose meaning the host does not know.
- **Alternatives considered**: A second copy of 606's globals (duplicate code); warn on every call
  (`NormalizeUsageProfile`'s behavior, rejected in 606 for hot paths).

## R6. Performance

- **Decision**: Both validators test `!IsValidCostProvenance(p)` inline (it inlines to one
  unsigned compare) and call a helper only for an undefined value; that helper builds the wrapped
  error and its path returns. In `pluginsdk` the check sits before the `expires_at` block. A/B
  against the stack base `861c38e` with prebuilt test binaries, pinned to one CPU, `-count=20`,
  alternating, on a quiet machine.
- **Rationale**: 557 measured a 33% slowdown on a 6 ns validator from an inline `fmt.Errorf` behind
  a never-taken guard. Two first drafts confirmed it here. An inline wrap in the harness
  `ValidateActualCostResult` grew its frame from 80 to 96 bytes. A `!= 0` guard that called a
  helper and then continued the loop made `pluginsdk.ValidateActualCostResponse` spill the loop
  index on every result; placed after `expires_at`, it also reloaded four registers per result.
  With the call-free valid path, the loop adds one 4-byte load, a compare, and a branch.
- **Measured** (`sdk/go/testing` `BenchmarkValidateActualCostResponse`, which calls the `pluginsdk`
  validator; base, check compiled out, head): 1 result 1.54 / 1.34 / 1.44 ns; 10 results 5.35 /
  4.56 / 5.70 ns; 100 results 43.2 / 39.3 / 56.9 ns; 1000 results 777 / 945 / 884 ns; 0 allocs
  throughout. The `pluginsdk` three-result benchmark shows no change (2.51 versus 2.51 ns). The
  column with the check compiled out moves by -15% to +22% from layout alone, so the check costs
  about 0.1-0.15 ns per result. FR-014 and SC-005 state that bound.
- **Benchmark coverage**: the `sdk/go/testing` benchmark measures the `pluginsdk` validator; the
  harness validator `plugintesting.ValidateActualCostResponse` is guarded by an allocation test.
- **Rationale for the base**: the comparison base is the 607 branch this one is stacked on, so 607's
  own changes do not show up as noise.

## R7. Conformance check

- **Decision**: `RPCCorrectness_GetActualCostProvenance`, Standard, wrapped in
  `withCapability(ACTUAL_COSTS, ...)` like the other actual-cost checks. It asks for actual cost for
  the sample resource with a small page size, follows `next_page_token` (at most 100 pages, stops
  on a repeated token, as in 604), and fails on the first undefined value with
  `ErrInvalidCostProvenance`, naming the page, result index, and value. `NotFound` and
  `Unavailable` pass (no data), as in `RPCCorrectness_GetActualCostRPC`. A first-page
  `Unimplemented` passes only when the plugin declares no capabilities, and fails when it declares
  ACTUAL_COSTS (the 604 recommendations rule); `withCapability` already passes an undeclared
  capability that answers `Unimplemented`. The existing actual-cost RPC check still fails a legacy
  plugin without actual cost, so the new check keeps a single failure reason: an undefined value.
- **Rationale**: The harness validator already rejects an undefined value on the first page; the
  named check makes the rule visible in results and covers later pages. "Billing plugins set
  BILLED" cannot be tested and is documented.
- **Alternatives considered**: Harness validator only (no named result, first page only).

## R8. Batch and paging

- **Decision**: No batch change. `pluginsdk`'s batch fallback and the mock's `batchActualCost`
  both copy `resp.GetResults()` into `ActualCostData`, so the field passes through. A mock test
  covers the batch path. The mock sets `Provenance` on each generated result before pagination.
- **Rationale**: The 588 note warns that code rebuilding a message field by field drops new
  fields; both paths were checked and pass the result messages through.

## R9. TypeScript

- **Decision**: `actualCostProvenance(result)` in `src/utils/cost-provenance.ts` with the same
  answers as Go: defined values unchanged, `undefined` and unknown values become UNSPECIFIED, one
  `console.warn` per distinct unknown value with a 64-value cap. `isValidCostProvenance` mirrors
  the Go predicate.
- **Rationale**: Constitution XIII; hosts in both languages must rank the same response the same
  way.
