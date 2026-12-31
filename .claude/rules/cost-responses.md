---
paths:
  - "proto/finfocus/v1/costsource.proto"
  - "sdk/go/pluginsdk/{helpers,validation,batch,attributes,cost_provenance,billed_coverage,split_charge,usage_profile,unknown_value_warner,actual_cost,on_demand_equivalent,region_price}*.go"
  - "sdk/go/testing/{harness,contract,cost_breakdown,region_price,price_options,on_demand_equivalent,cost_provenance,billed_coverage,split_charge,attributes,usage_profile,mock_plugin,mock_actual_cost,mock_billing}*.go"
  - "sdk/go/internal/descriptorlimits/**"
  - "sdk/typescript/packages/client/src/utils/{usage-profile,cost-provenance,billed-coverage,split-charge,pagination}.ts"
  - "sdk/go/testing/testdata/split_charge_cases.json"
  - "sdk/python/src/finfocus/plugin/split_charge.py"
---

# Cost Requests and Responses

## Usage Profile SDK Pattern (042-usage-profile-context)

The `pluginsdk` package provides helpers for the `UsageProfile` enum (DEV, PROD, BURST):

- **Zero-allocation validation**: `IsValidUsageProfile()` using package-level slice (follows registry pattern)
- **Forward compatibility**: `NormalizeUsageProfile()` treats unknown values as UNSPECIFIED + logs warning
- **Default hours**: `DefaultMonthlyHours(profile)` returns 730/160/200 by profile
- **Builder integration**: `WithProfileDefaults(profile)` on `FocusRecordBuilder`
- **TypeScript parity**: `sdk/typescript/packages/client/src/utils/usage-profile.ts` mirrors Go helpers

Key files:

- `sdk/go/pluginsdk/usage_profile.go` - Go SDK helpers
- `sdk/go/testing/usage_profile_conformance_test.go` - Conformance tests
- `sdk/typescript/packages/client/src/utils/usage-profile.ts` - TypeScript helpers

Pattern for subtests sharing a gRPC harness: Do NOT use `t.Parallel()` on subtests that
share a `TestHarness` — the deferred `harness.Stop()` can close the connection before
parallel subtests complete.

## Cost Breakdown Pattern (053-projected-cost-breakdown)

- `GetProjectedCostResponse.cost_breakdown` (field 15) sum rule: `|sum - cost_per_month| <=
  max(costBreakdownAbsTolerance 0.01, costBreakdownRelTolerance 0.001 * cost_per_month)`, a hard error.
  At a zero total the 0.01 floor still applies. Entries (key, then value) are checked before the sum, so
  NaN reports `ErrCostBreakdownInvalidValue`, not a mismatch.
- `WithProjectedCostBreakdown` copies the map and does NOT validate (the sum depends on another
  option's `cost_per_month`); call `ValidateGetProjectedCostResponse`.
- `ValidateGetProjectedCostResponse` guards the breakdown call with `len() > 0` at the call site: on the
  ~6 ns `_Valid` benchmark a non-inlined call alone costs >10%. Compare benchmarks A/B against a `main`
  worktree with prebuilt test binaries; sequential runs on a loaded box drift 20%+.
- `MockPlugin.ProjectedCostBreakdown` values are weights scaled to the mock's `cost_per_month`, so mock
  responses always validate. Negative, NaN/Inf, or zero-sum weights return `codes.FailedPrecondition`
  rather than an invalid breakdown.
- The shared rule is `plugintesting.ValidateCostBreakdown`. Both `pluginsdk` cost validators and the harness's
  `ValidateEstimateCostResponse` call it. The harness's `ValidateProjectedCostResponse` does not.
- The TS client `tsconfig.json` excludes `test/`, so `tsc --noEmit` cannot show a failing TS test;
  use `npx vitest run`.
- "server did not shut down in time" in a Connect-mode test: `http.Server.Shutdown` closes a connection
  still in `StateNew` only once it is 5s old, and the Serve test helpers' cleanup deadline is also 5s, so
  one such connection makes shutdown overrun the deadline. Go's client transport can leave one behind:
  when a second RPC dials while the first connection is still returning to the pool, the unused dial is
  pooled. Serve cleanups call `http.DefaultClient.CloseIdleConnections()` before `cancel()`; a new
  Connect-mode helper needs the same, or it flakes at about 5s.

## Price Options Pattern (557-price-options)

- `PriceOption` (fields 1-7) is listed by `GetProjectedCostResponse.price_options` (16) and
  `EstimateCostResponse.price_options` (6). The list is advisory: never summed into or compared
  to `cost_per_month`/`cost_monthly` or `cost_breakdown`. Fields 17 and 7 are held for a per-region
  price list by comment only; a `reserved` statement would need a `buf breaking` exception to undo.
- Validators reject a nil entry (`ErrPriceOptionNil`), NaN/Inf/negative `unit_price`,
  `monthly_cost`, `upfront_cost`, and NaN/Inf `savings_fraction` (`ErrPriceOptionInvalidValue`),
  plus options on a dry-run projected response (`ErrPriceOptionsWithDryRun`). Errors name
  `price_options[i].<field>`. `savings_fraction` is never recomputed (Principle III).
- Keep `fmt.Errorf` wraps out of the public validators: an inline wrap behind a never-taken
  `len() > 0` guard grew `ValidateGetProjectedCostResponse`'s frame from 136 to 152 bytes and
  slowed `_Valid` by 33%. The wrap lives in `validateProjectedPriceOptions` /
  `validateEstimatePriceOptions`; check frame sizes with `go build -gcflags=-S` (`TEXT ... $N-8`).
- `WithProjectedCostPriceOptions` / `WithEstimatePriceOptions` deep-copy with `proto.CloneOf` and
  keep nil entries. `MockPlugin.ProjectedCostPriceOptions` / `EstimateCostPriceOptions` return
  deep copies as configured (not validated), never on dry-run. `plugintesting.Validate*` is
  unchanged (import cycle, as in 053).
- A test-first gate that writes every story's tests before the proto change makes stories share
  compiled test packages: no story's tests run until all stories' symbols exist.
- `sdk/typescript/packages/client` tests need `npm ci` in `sdk/typescript` after a dependency bump
  (for example msw 3.0.1); a stale `node_modules` fails with `Cannot find package 'msw/node'`.

## Region Prices Pattern (586-region-prices)

- `RegionPrice` rows on `GetProjectedCostResponse.region_prices` (17) and
  `EstimateCostResponse.region_prices` (7) are advisory: never summed into or compared with the
  primary cost. Fields 16 and 6 hold `price_options` (557, PR 599).
- Row rules live in `sdk/go/testing/region_price.go` (`ValidateRegionPrices`); `pluginsdk` aliases
  the sentinels and calls it, and so do the harness validators, so conformance checks the rows too
  (unlike 053's projected `cost_breakdown`, which only `pluginsdk` checks).
- The projected validator keeps only `len(rows) > 0` inline; the rest is in
  `validateProjectedRegionPrices`. A/B on the about-6 ns `_Valid` benchmark: the guard costs about
  0.2 ns, and the change to the binary layout (proto field plus new code) shifts it about 0.45 ns even
  with the check compiled out. Build an `if false` variant to separate layout from code cost.

## On-Demand Equivalent Pattern (603-on-demand-equivalent, issue 646)

- `GetProjectedCostResponse.on_demand_equivalent_monthly_cost` (18) and
  `EstimateCostResponse.on_demand_equivalent_monthly_cost` (8) are optional doubles. Pointer
  presence distinguishes unknown from a real zero price. Only DYNAMIC results may set them.
- `sdk/go/testing/on_demand_equivalent.go` owns the shared rule and sentinels. Both `pluginsdk`
  validators and both conformance harness validators call it. DYNAMIC with nil remains valid;
  `CheckOnDemandEquivalentConsistency` warns that savings cannot be shown.
- The field is advisory and is not summed, compared to the spot cost, or cross-checked against
  `price_options`. Core computes any savings percentage from the two plugin-supplied monthly costs.

## Actual Cost Billing Account Pattern (585-actual-cost-billing-account-id)

- `GetActualCostRequest.billing_account_id` (field 9) is caller-supplied. Empty means not supplied:
  plugins must not invent one and may leave `focus_record` unset. When set, any attached FOCUS record
  must carry it exactly. Field 10 is held by comment (not `reserved`) for a later billing account name.
- `MockPlugin.GetActualCost` attaches a FOCUS record per result only when the id is set (built as a
  struct literal, since `sdk/go/testing` cannot import `pluginsdk`). The batch path never sets it.
- `plugintesting.ValidateActualCostBillingAccount` and `RPCCorrectness_GetActualCostBillingAccount`
  (Standard level) check only the echo rule; "do not invent" cannot be tested mechanically.

## Actual Cost Resource Pattern (597-actual-cost-resource-descriptor)

- `GetActualCostRequest.resource` (11) is the projected-path descriptor on the actual path; field 10 stays
  held by comment for a billing account name. Unset means the host sent none (fall back to `tags`,
  `resource_id`, `arn`); when set, pricing dimensions come from it, never from `tags`.
- Both validators check it last, behind a call-site nil guard: `pluginsdk` with the length-only
  descriptor rules (0 allocs/op with or without a descriptor lacking `attributes`), `plugintesting` with
  the contract rules (provider and type required). `resource.id` is never compared with `resource_id`.
- The mock copies `resource_type`, `region`, `sku` into the FOCUS record it attaches (only when
  `billing_account_id` is set); cost never depends on the descriptor.
- `RPCCorrectness_GetActualCostWithResource` (Standard) passes plugins that ignore the field; only a
  plugin that rejects a valid descriptor fails.
- The TS `actualCostIterator` clones the whole request, so new request fields reach every page with no
  iterator change. The client index exports `actualCostIterator` and re-exports `create` from
  `@bufbuild/protobuf` (`test/index-exports.test.ts`); README examples take timestamps from
  `@bufbuild/protobuf/wkt` (`timestampFromDate`).

## Actual Cost Provenance Pattern (608-actual-cost-provenance)

- `CostProvenance` (UNSPECIFIED 0, BILLED 1, ESTIMATED 2) sits next to `FallbackHint`; `ActualCostResult.provenance`
  is field 10. The values say who produced the number (billing data or the plugin's own math), not finality
  (FOCUS billing period status) or cost basis (FOCUS record). No AMORTIZED value.
- Host guidance lives in the proto comment: rank BILLED, then UNSPECIFIED, then ESTIMATED, priority breaks ties
  within a rank, and an ESTIMATED result keeps the host asking whatever `fallback_hint` says. UNSPECIFIED sits in
  the middle so a marked list-price fallback stops hiding an older, unmarked billing plugin.
- The rule is `plugintesting.ValidateCostProvenance` (`sdk/go/testing/cost_provenance.go`). The harness's
  `ValidateActualCostResult` applies it, so every actual-cost conformance check enforces it; `pluginsdk`
  aliases the sentinel. Both validators keep a call-free valid path: `!IsValidCostProvenance(p)` inlines to
  one unsigned compare, and only an undefined value calls `invalidResultProvenance`, whose path returns. A
  `!= 0` guard that called a helper and continued spilled the loop index per result, and an inline wrap grew
  the harness frame 80 to 96 bytes. The `pluginsdk` check sits before `expires_at`, or it becomes a merge
  point after the `CheckValid` call that reloads registers. The remaining cost is about 0.1-0.15 ns per
  result (research R6). `sdk/go/testing`'s `BenchmarkValidateActualCostResponse` measures the `pluginsdk`
  validator, not the harness one.
- `pluginsdk.ActualCostProvenance` maps unknown values to UNSPECIFIED and warns once per value. 606's
  `RequestedCapability` and this reader share `unknownValueWarner` (`unknown_value_warner.go`, cap
  `maxUnknownValuesTracked` 64, one package-level instance per enum). Tests capture its log with
  `captureWarnerLog(t, &warner)`, which resets it so they pass under `-count=2`.
- `RPCCorrectness_GetActualCostProvenance` (Standard, `cost_provenance_conformance.go`) pages with size 10 up to
  100 pages. NotFound and Unavailable pass; a first-page Unimplemented passes only when no capabilities are
  declared (the 604 rule). `TestActualCostChecksSendResource` pins the number of actual-cost checks (now 5).
- Both batch paths copy `resp.GetResults()`, so the field passes through; `MockPlugin.ActualCostProvenance`
  is set in the `GetActualCost` loop and reaches batch through `batchActualCost`.

## Billed Coverage Pattern (770-billed-coverage, issue 834)

- `BilledCoverage` is on `GetActualCostResponse` (6) and `ActualCostData` (5). A new field on the first message
  usually belongs on the second: both batch paths copy fields one by one, and the core host reads batches.
- `sdk/go/testing/billed_coverage.go` owns the rules. `pluginsdk`, TypeScript (`billed-coverage.ts`), and Python
  (`validation.py`) mirror them; `sdk/python/tests/cases.json` holds Go and Python to the same verdicts.
- The last page of an answer has no `next_page_token`, so one response is treated as a page when it has a token
  or when `total_count` exceeds its results. Only then are missing days ignored. Never validate a last page
  without a `total_count` alone.
- The page rule (`requireWholeAnswer`) must reject a repeated page and a second answer, not only a lost page: a host
  sums a day's results, so merged pages store doubled money as final. Without a `total_count` it cannot see a lost
  middle page.
- The no-coverage guard in `pluginsdk.ValidateActualCostResponse` allocates nothing, but the 5.4 ns benchmark moves
  between 5.3 and 6.4 ns with code layout: checking before and after the results loop swapped places as the faster
  one when only other files changed. Rebuild both variants before blaming either order.
- The conformance check asks for 14 whole UTC days, because the 24-hour window of the other checks holds no
  settled day. It reads every page before it skips for no coverage, and it reports a broken rule in the
  pages it has before it skips for `NotFound`, `Unavailable`, or `Aborted`.
- A billing correction between pages is undetectable (only amounts change), so the contract requires one snapshot or
  `ABORTED`. A revision field is the additive alternative (research R10).
- The TS client's `lib` has no `BigInt`: convert protobuf seconds with `Number()`. Vitest does not type-check, so
  only `npm run build` shows this.

## Split Charge Pattern (771-split-charge)

- `ActualCostResult.split_charge` (12) marks a result as a share of a larger charge. The plugin divides the charge; the
  SDK only checks, and offers no function that splits (constitution III).
- **The rules never run in answer validation.** `ValidateActualCostResponse`, `ValidateBilledCoverage`, and
  `ValidateBilledCoveragePages` accept a bad split and an unsplit multi-day bill, because plugins turn a validation
  failure into an error and every cost in the answer would be lost. The rules run in the two split checks, in
  `KeepableBilledDays`, and in conformance. In TypeScript both page functions call the private `settledBills`; keep new
  rules out of it.
- `KeepableBilledDays` checks before its early return for no settled days, so an unsettled multi-day bill is found too.
- A share's UTC day must overlap the charge's period. Don't compare the timestamp with `charge_start`: bills are dated
  at UTC midnight, and a charge can start at another hour.
- `charge_cost` must match exactly across shares (it is copied); totals use the
  allocation tolerance (they are computed). Shares compared between windows match by exact timestamp, within a
  tolerance relative to those shares, not to the charge.
- `sdk/go/testing/testdata/split_charge_cases.json` holds the shared cases. Go, TypeScript, and Python run all of them;
  add a rule's cases there first. Python has no days-to-keep helper. "Blank" is Go's `strings.TrimSpace` set in all
  three: `String.trim` and `str.strip` each differ from it.
- The conformance check compares a 14-day and a 7-day window that end at the same midnight. For an
  answer that repeats a page token it checks each share but no totals, because the pages may hold a share twice, and
  then skips.

## Resource Attributes Pattern (596-resource-descriptor-attributes)

- `ResourceDescriptor.attributes` (12) carries declared inputs unflattened on every descriptor RPC; plugins
  prefer it and fall back to `tags`. Host redaction is a contract rule only: the SDK never logs descriptors
  and cannot detect what a host dropped.
- `MaxAttributesBytes` (65536, `proto.Size`) and `MaxTagValueLength` (2048 bytes) are defined in both
  `pluginsdk/batch.go` and `testing/contract.go`; change them together. `TestDescriptorLimitValues` and
  `TestContractDescriptorLimitValues` pin the literals.
- The size check is nil-guarded, so descriptors without attributes stay at 0 allocs/op; with attributes
  `proto.Size` costs one 16 B alloc (map iteration). Batch-vs-transport size is documented, not enforced:
  grpc-go and `payloadLimitMiddleware` reject an oversized request before any validator runs.
- Varint length prefixes make some exact `proto.Size` values unreachable by padding one string; the test
  helpers search a pad range for the exact size.
- `AttributeValue` walks with `strings.Cut` and a digit-only index parser (no `strconv`, so `+0` and
  overflow fail) and holds the current container as a Struct or ListValue pointer, because
  `structpb.NewStructValue` would allocate.
- protobuf-es maps `Struct` to `JsonObject`; the TS builder's `withAttributes` copies with
  `structuredClone` so later caller edits do not leak into built descriptors.

## Batch Actual Descriptor Pattern (801)

- The `BatchCost` fallback (`batchActualCostForResource`) passes `Resource: descriptorClone(resource)`
  to `GetActualCost`. `descriptorClone` deep-copies `attributes` only when that field is set, as it
  does for `lineage`. `resource_id`, `tags`, and `arn` stay set. Python's actual-cost fallback sets
  `resource` the same way. The estimate fallback still sends only the resource type.
- `TestDescriptorCloneCoversEveryField` walks every `ResourceDescriptor` field. It fails when a new
  field is left unset on the fixture or is missing from the clone. `BenchmarkDescriptorClone` leaves
  `attributes` unset; that path must not allocate for them.
