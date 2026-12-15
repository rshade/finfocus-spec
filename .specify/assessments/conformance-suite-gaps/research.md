# Idea Research: Close conformance suite gaps

- **Slug**: conformance-suite-gaps
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

Evidence is from this worktree. No remote calls were made.

## Users & Demand

- Plugin authors who run `RunStandardConformance` get no result for DryRun, BatchCost,
  ResolveResourceTypes, GetCarbonEmissions, DismissRecommendation, or GetRecommendationHistory.
  [source: `sdk/go/testing/rpc_correctness.go` `RPCCorrectnessTests`] (confidence: high)
- Usage-source authors have request and response validators and a bufconn harness, and no
  runner comparable to the other auxiliary services. [source: `sdk/go/testing/usage_source.go`,
  `docs/usage-source.md` self-checks] (confidence: high)
- Issue #736 states the gap and the boundary. [source: pasted issue text] (confidence: high)

## Prior Art

- Eight auxiliary runners already serve one implementation over bufconn and judge structure,
  not vendor values. Policy, vulnerability, scorer, allocator, invoice, contract commitment,
  cost parse, license entitlement, and support lifecycle follow that shape.
  [source: `sdk/go/testing/*_conformance.go`] (confidence: high)
- Optional cost RPCs already use `withCapability`: a declared capability runs the check, and
  an undeclared one must return Unimplemented. The probe switch covers actual cost, projected
  cost, pricing spec, and budgets only. [source: `sdk/go/testing/capabilities.go`]
  (confidence: high)
- `pluginsdk.Server` returns Unimplemented for DryRun, DismissRecommendation, and
  GetCarbonEmissions when the plugin does not implement the provider. BatchCost falls back to
  a per-resource answer. ResolveResourceTypes returns an empty success when no provider is
  present. [source: `sdk/go/pluginsdk/sdk.go`, `carbon.go`] (confidence: high)
- Historical carbon is not inferred. A plugin must advertise it. [source:
  `sdk/go/pluginsdk/plugin_info.go`, `carbon.go`] (confidence: high)
- GetRecommendationHistory returns InvalidArgument for an empty id, then Unimplemented when
  no history provider exists. [source: `sdk/go/pluginsdk/recommendation_history.go`]
  (confidence: high)
- Connect handlers lose a gRPC status unless it is converted to a Connect error. The usage
  and history tests already mount `connect.NewServer` through `httptest`.
  [source: `sdk/go/pluginsdk/connect_errors.go`, `usage_source_test.go`,
  `recommendation_history_test.go`] (confidence: high)
- `sdk/go/testing` must not import `pluginsdk`. [source: root `CLAUDE.md` package structure]
  (confidence: high)

## Market & Context

- Authors who certify only over bufconn can ship a plugin whose Connect handler drops status
  codes. The cost of doing nothing is a suite that still reports a pass for that plugin.
  [source: issue #736 and `connect_errors.go`] (confidence: high)

## Data & Constraints

- `TestConformanceDeclaredCapabilities` requires exactly two skipped checks at Standard, the
  Advanced checks. New checks must be Standard. [source:
  `capability_conformance_test.go`] (confidence: high)
- A non-empty capability list on `capabilityPlugin` makes the suite probe every strict
  capability. Mock DryRun succeeds, so that plugin must decline DryRun when it is not
  declared. [source: `capability_conformance_test.go`, `mock_plugin.go`] (confidence: high)
- No proto change, no pluginsdk edit, and no shared agent-doc edit are in scope for this
  session. [source: issue boundary and the session instruction] (confidence: high)
- Issue #738 is the future history capability. It is not in this tree.
  [source: `ROADMAP.md`] (confidence: high)

## Evidence Against the Idea

- A strict Unimplemented probe for BatchCost and ResolveResourceTypes would fail every
  `pluginsdk.Server` that uses the documented fallback. Treating those two like budgets would
  make a correct SDK plugin fail certification. [source: `sdk.go` `BatchCost` and
  `ResolveResourceTypes`] (confidence: high)
- Folding the existing DryRun latency check into the suite would add a timing flake. The
  existing DryRun test also hardcodes one provider. [source: `dry_run_conformance_test.go`]
  (confidence: high)
- Requiring a successful dismissal of a live recommendation would mutate plugin state during
  certification. [source: issue boundary] (confidence: high)

## Gaps & Open Questions

- The three intake unknowns are settled by the code cited above: strict probes for dry run,
  dismiss, and historical carbon; lenient success for batch cost and type resolution; history
  stays ungated until #738; Connect is a parity pass, not a second full suite.

## Sources

- This worktree only. No URL was fetched.
