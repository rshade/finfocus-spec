# Concept: Close conformance suite gaps

- **Slug**: conformance-suite-gaps
- **Created**: 2026-12-14
- **Recommended option**: A

## Options

### Option A — Extend the suite and add two runners

- **Sketch**: Standard certification gains one check per missing CostSource operation. The check
  follows the capability the plugin already advertises. Usage sources gain one runner, over the
  in-memory gRPC harness and over Connect. Cost sources gain a separate pass that compares
  status codes across the two transports. Dismissal and history use an id the suite invented,
  so a live recommendation is left alone.
- **Appetite**: small
- **Trade-offs**: Authors see the gaps on the next Standard run. Two operations that the SDK
  answers without a capability stay successful when they succeed, so a correct SDK plugin does
  not start failing. The Connect pass does not repeat every Standard check.
- **Rabbit holes**: Treating every optional RPC as "undeclared means Unimplemented" fails the
  SDK fallback for batch cost and type resolution. Requiring a real dismissal mutates state.
  Copying the full carbon month rule into the harness drifts from the SDK validator.

### Option B — Runners only, leave Standard certification unchanged

- **Sketch**: Add the usage runner and a Connect pass. Authors opt in. Standard certification
  stays as it is, so a normal run still never calls the six operations.
- **Appetite**: small
- **Trade-offs**: Nothing that already passes can fail. The stated gap in Standard
  certification remains for every author who does not call the new entry points.
- **Rabbit holes**: A second opt-in list that authors do not know to run.

### Option C — Do nothing

- **Sketch**: Leave the suite as it is until #738 and a later Connect redesign.
- **Appetite**: small
- **Trade-offs**: No risk of a new failure. The certification gap stays open, which is the
  problem.
- **Rabbit holes**: None.

## Recommendation

Option A. The success metrics are a Standard result for each missing operation, a usage runner
on both transports, and a status comparison. Option B misses the Standard metric. Option C
leaves the cost of inaction in place. The appetite stays small because the harness, the
capability snapshot, and the Connect server pattern already exist.

## Out of Scope (for the recommended option)

- A history capability, proto edits, and pluginsdk behavior changes.
- Judging vendor prices, carbon totals, or recommendation quality.
- A latency budget inside the suite.
- TypeScript, changelog edits, and shared agent docs.

## Assumptions to Validate

- Batch cost and type resolution may succeed when the capability is absent, because the SDK
  fallback does that.
- History may return Unimplemented even when recommendations are advertised, until #738.
- A disposable id plus NotFound is enough to show that dismiss and history are safe to call.
- Connect over an `httptest` server speaks the same status codes once the handler converts a
  gRPC status.
