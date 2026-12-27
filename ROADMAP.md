# Strategic Roadmap: finfocus-spec

## Vision

To provide the definitive, high-performance gRPC specification and Go SDK for cloud cost observability,
centered around the FinOps Foundation's FOCUS standard.

---

## Immediate Focus

- [ ] **Decide Which Services v1.0 Promises to Keep Stable**
  ([#832](https://github.com/rshade/finfocus-spec/issues/832)) (spike) -
  Set the rule for stable, experimental, and removed services before v1.0 fixes the contract.
  *Spike promoted 2026-12-22 - timebox 1d; decide by 2026-12-23*

---

## Near-Term Vision

- [ ] **Downstream Canary for Unreleased Spec Changes**
  ([#833](https://github.com/rshade/finfocus-spec/issues/833)) [M] -
  Nightly CI that builds and tests core and the public plugins against spec `main`, and reports only new failures.

---

## Future Vision (Long-Term)

*No proposed features.*

### Completed Research

- [x] **Authorization Middleware (OIDC/IAM)**
  ([#195](https://github.com/rshade/finfocus-spec/issues/195)) (spike) -
  Verdict: KILL — per-request credentials (spec 056) already carry short-lived tokens, and caller
  authorization belongs in the host. Revisit with standard `Authorization: Bearer` if remote
  multi-tenant plugins become a requirement. Dec 2026.
- [x] **Signed Page Tokens for v2.0**
  ([#370](https://github.com/rshade/finfocus-spec/issues/370)) (spike) -
  Verdict: KILL — page tokens are already opaque strings, so a server can sign them today, and key
  management does not belong in a stateless SDK. Dec 2026.
- [x] **FOCUS 1.5 SKU Price Dataset Readiness**
  ([#723](https://github.com/rshade/finfocus-spec/issues/723)) (spike) -
  Verdict: GO (Low Priority, Option 2 stable core + opaque preview JSON on
  `SupplementalDatasetService`). Successor: [#768](https://github.com/rshade/finfocus-spec/issues/768)
  (`v0.8.7`). Dec 2026.
- [x] **Contract and Transport Hygiene Audit**
  ([#728](https://github.com/rshade/finfocus-spec/issues/728)) (spike) -
  Verdict: GO in 2 PRs — deprecate `ObservabilityService` pointing to `/healthz` + `/metrics`,
  fix doc drift + v2.0 checklist ([#758](https://github.com/rshade/finfocus-spec/issues/758)),
  and add `serveConnect` trace propagation + `MergeSupportLifecycle` Go/TS export
  ([#759](https://github.com/rshade/finfocus-spec/issues/759)) (`v0.8.3`). Dec 2026.
- [x] **OwnershipSourceService vs AllocatorService Enrichment**
  ([#729](https://github.com/rshade/finfocus-spec/issues/729)) (spike) -
  Verdict: GO (Option A) — dedicated price-free `OwnershipSourceService.ResolveOwnership` +
  `AllocationRow` field 10 (`LineageNode`). Successor:
  [#765](https://github.com/rshade/finfocus-spec/issues/765) (`v0.8.6`). Dec 2026.
- [x] **AI/GPU/Token Usage and Allocation Generalization**
  ([#730](https://github.com/rshade/finfocus-spec/issues/730)) (spike) -
  Verdict: GO (Option 1 + 2) — `AllocationRow.cost_components`, extensible `UsageRow` GPU/token
  metrics, and OTel GenAI/GPU mapping helpers. Successor:
  [#760](https://github.com/rshade/finfocus-spec/issues/760) (`v0.8.3`). Dec 2026.
- [x] **Unit Economics and Software Carbon Intensity (SCI) Contract Shape**
  ([#731](https://github.com/rshade/finfocus-spec/issues/731)) (spike) -
  Verdict: GO (Option C, phased) — pass-through `UnitCost`/`SciMetric`
  ([#766](https://github.com/rshade/finfocus-spec/issues/766)) and price-free
  `UnitMetricSourceService` ([#767](https://github.com/rshade/finfocus-spec/issues/767)) (`v0.8.7`).
  Dec 2026.
- [x] **Multi-Language Plugin Authoring (Python SDK & TypeScript Server)**
  ([#732](https://github.com/rshade/finfocus-spec/issues/732)) (spike) -
  Verdict: GO (staged) — Go TCP conformance runner
  ([#762](https://github.com/rshade/finfocus-spec/issues/762)) and Python SDK
  ([#764](https://github.com/rshade/finfocus-spec/issues/764)) (`v0.8.4`), then TS `servePlugin`
  ([#763](https://github.com/rshade/finfocus-spec/issues/763)) (`v0.8.6`). Dec 2026.
- [x] **Stateless CostEvent Contract for Budget and Runaway-Spend Guardrails**
  ([#733](https://github.com/rshade/finfocus-spec/issues/733)) (spike) -
  Verdict: GO (Option A) — read-only cursor-polled `CostEventSourceService.ListCostEvents`.
  Successor: [#761](https://github.com/rshade/finfocus-spec/issues/761) (`v0.8.3`). Dec 2026.
- [x] **Where Support-Lifecycle Data Lives**
  ([#691](https://github.com/rshade/finfocus-spec/issues/691)) (spike) -
  Verdict: one design spec for [#692](https://github.com/rshade/finfocus-spec/issues/692),
  [#693](https://github.com/rshade/finfocus-spec/issues/693), and
  [#694](https://github.com/rshade/finfocus-spec/issues/694). A typed support-lifecycle record
  (phase, optional dates, optional per-phase cost, product, version) and a license-model enum go on
  `GetProjectedCostResponse` and `EstimateCostResponse`. Price-free lifecycle-source and
  vulnerability-source services, a license entitlements RPC, and a typed license target on
  `Recommendation` ship in the same minor version, with optional prices for the other license model and
  lifecycle and vulnerability context for scorers. Record:
  `.specify/assessments/support-lifecycle-placement/`. Dec 2026.
- [x] **Standardized Cost Allocation Lineage Metadata**
  ([#191](https://github.com/rshade/finfocus-spec/issues/191)) -
  Added `LineageNode` chain to `ActualCostResult` and `ResourceDescriptor` with
  pass-through semantics, plus a `LineageBuilder` SDK helper. Sep 2026.
- [x] **Streaming Actual Cost (Streaming RPCs)**
  ([#197](https://github.com/rshade/finfocus-spec/issues/197)) -
  Superseded by pagination approach ([#353](https://github.com/rshade/finfocus-spec/issues/353)). Jan 2026.
- [x] **Standardized Recommendation Reasoning Metadata**
  ([#192](https://github.com/rshade/finfocus-spec/issues/192)) - Closed Jan 2026.
- [x] **Cross-Language SDKs (Python/TS)**
  ([#196](https://github.com/rshade/finfocus-spec/issues/196)) -
  TypeScript SDK delivered, then the Python SDK in [#764](https://github.com/rshade/finfocus-spec/issues/764).
- [x] **Standardized Recommendation Reasoning** ([#188](https://github.com/rshade/finfocus-spec/issues/188)) -
  Closed Jan 2026.
- [x] **Validation Bypass Protocol** ([#216](https://github.com/rshade/finfocus-spec/issues/216)) -
  Added `BypassReason` and `OverrideMetadata` to `ValidationResult` for governance auditing.
- [x] **Currency Library Evaluation**
  ([#358](https://github.com/rshade/finfocus-spec/issues/358)) -
  Evaluated external currency libraries (x/text/currency, bojanz/currency). Feb 2026.
- [x] **Batch RPC for Multi-Resource Queries**
  ([#221](https://github.com/rshade/finfocus-spec/issues/221)) -
  Implemented dedicated BatchCost RPC for multi-resource cost queries. Feb 2026.

---

## Completed Milestones

### Q4 2026

- [x] #831 `pricing`: Validate PricingSpec against the published JSON schema. Closed 2026-12-27. [S]
- [x] #834 `proto`: Declare which days a billing answer covers (`v0.8.9`). Closed 2026-12-27. [M]
- [x] #766 `proto`: Pass-through UnitCost and SciMetric fields for unit economics (`v0.8.8`). Closed 2026-12-22. [M]
- [x] #724 `proto`: Cost and forecast for an account, service, or workspace scope (`v0.8.8`). Closed 2026-12-22. [L]
- [x] #767 `proto`: Price-free UnitMetricSourceService for functional-unit counts (`v0.8.8`). Closed 2026-12-22. [M]
- [x] #768 `proto`: GetSkuPrices RPC on SupplementalDatasetService (`v0.8.8`). Closed 2026-12-22. [L]
- [x] #765 `proto`: Price-free OwnershipSourceService and AllocationRow lineage (`v0.8.8`). Closed 2026-12-22. [M]
- [x] #763 `ts-sdk`: servePlugin helper for TypeScript plugin authoring (`v0.8.7`). Closed 2026-12-21. [M]
- [x] #801 `pluginsdk`: BatchCost fallback passes descriptor to GetActualCost (`v0.8.6`). Closed 2026-12-20. [S]
- [x] #795 `sdk`: Shared rate card format with Go and Python parsers (`v0.8.5`). Merged 2026-12-19. [L]
- [x] #764 `python-sdk`: Plugin serving, clients, builders, validators, and mocks. Closed 2026-12-18. [M]
- [x] #762 `testing`: Black-box TCP conformance runner for compiled plugins. Closed 2026-12-18. [M]
- [x] #761 `proto`: Stateless CostEventSourceService.ListCostEvents for budget guardrails. Closed 2026-12-17. [M]
- [x] #760 `proto`: Generalize UsageRow and AllocationRow for GPU and token workloads. Closed 2026-12-17. [M]
- [x] #758 `proto`: Deprecate ObservabilityService, fix doc drift, record v2.0 checklist. Closed 2026-12-17. [S]
- [x] #759 `pluginsdk`: Connect trace-id propagation and exported MergeSupportLifecycle. Closed 2026-12-17. [S]
- [x] #738 `proto`: Policy and sustainability scoring context plus history capability. Closed 2026-12-17. [M]
- [x] #740 `proto`: Regions and billing_modes pre-filtering in supported_resources. Closed 2026-12-17. [M]
- [x] #741 `pluginsdk`: Terraform, OpenTofu, and CloudFormation plan parsing via ParseAction. Closed 2026-12-15. [M]
- [x] #734 `proto`: Optional cost_breakdown map on EstimateCostResponse. Closed 2026-12-15. [S]
- [x] #736 `testing`: Close conformance gaps across UsageSource, CostSource, and Connect. Closed 2026-12-15. [M]
- [x] #742 `jsonld`: Schema.org JSON-LD serializers for Carbon, Recommendation, and AllocationRow. Closed 2026-12-15. [M]
- [x] #739 `ts-sdk`: Wire remaining 8 services into RESTGateway and add credential/trace helpers. Closed 2026-12-15. [M]
- [x] #737 `pluginsdk`: Add manifest, info, and validate-config subcommands to pluginsdk.Run. Closed 2026-12-15. [S]
- [x] #735 `pluginsdk`: Unify Go client wrappers across all plugin services and iterators. Closed 2026-12-15. [M]
- [x] #726 `testing`: Opt-in conformance check that manifest spec_version matches GetPluginInfo. Closed 2026-12-15. [S]
- [x] #725 `proto`: Impact-only actual-cost results and provenance on ImpactMetric. Closed 2026-12-15. [M]
- [x] #564 `ci`: Release and publish workflows mutable action tags follow-up. Closed 2026-12-15. [S]
- [x] #714 `proto`: Anomaly overspend reported apart from summary savings. Closed 2026-12-14. [M]
- [x] #708 `proto`: Current and projected impact metrics on RecommendationImpact. Closed 2026-12-14. [S]
- [x] #707 `proto`: PolicySourceService for plugin-supplied policy rule outcomes. Closed 2026-12-14. [M]
- [x] #704 `proto`: FOCUS 1.5 Cost and Usage columns and gap decisions. Closed 2026-12-14. [M]
- [x] #702 `testing`: Mock anomaly recommendations pass validation with overspend. Closed 2026-12-14. [S]
- [x] #694 `proto`: Lifecycle and vulnerability context for recommendation scoring. Closed 2026-12-06. [M]
- [x] #693 `proto`: License model on cost responses and entitlements dataset. Closed 2026-12-06. [L]
- [x] #692 `proto`: Support lifecycle on projected and estimate responses. Closed 2026-12-06. [L]
- [x] #690 `proto`: Anomaly details on ANOMALY recommendations. Closed 2026-12-06. [M]
- [x] #686 `proto`: Actual-cost results marked as billed or estimated. Closed 2026-12-03. [M]
- [x] #685 `proto`: Plugins report supported resource types in GetPluginInfo. Closed 2026-12-03. [L]
- [x] #675 `proto`: Supports request names the capability being asked about. Closed 2026-11-09. [M]
- [x] #668 `testing`: Spot check fails declared-but-Unimplemented recommendations. Closed 2026-11-09. [S]
- [x] #664 `pluginsdk`: Handled InvalidArgument and Unimplemented declines log at debug. Closed 2026-11-04. [S]
- [x] #663 `proto`: Spot pricing category and interruption risk on Recommendation. Closed 2026-11-04. [M]
- [x] #646 `proto`: Optional on-demand equivalent monthly cost for spot results. Closed 2026-10-19. [M]
- [x] #640 `proto`: GetRecommendationHistory RPC on CostSourceService. Closed 2026-10-19. [M]
- [x] #635 `pluginsdk`: Plugins advertise their settings in GetPluginInfo. Closed 2026-10-16. [M]
- [x] #626 `pluginsdk`: Handler gRPC status codes kept instead of rewrapped as Internal. Closed 2026-10-04. [S]
- [x] #625 `testing`: Conformance runs with the plugin's own sample resource. Closed 2026-10-04. [S]
- [x] #620 `proto`: ResourceDescriptor on GetActualCostRequest. Closed 2026-10-04. [S]
- [x] #617 `proto`: Structured ResourceDescriptor attributes and larger tag values. Closed 2026-10-04. [M]
- [x] #611 `registry`: Manifest schema and SDK writer accept valid manifests. Closed 2026-10-03. [M]
- [x] #609 `docs`: Document how Pulumi inputs reach plugin tags. Closed 2026-10-03. [S]
- [x] #612 `proto`: Nine missing FOCUS 1.3 ServiceCategory values (not planned). Closed 2026-10-03. [S]
- [x] #574 `proto`: Scorer sessions let duplicate groups span batches. Closed 2026-10-02. [L]
- [x] #580 `proto`: ScorerInfo request id and model lists for multi-call scorers. Closed 2026-10-02. [S]
- [x] #579 `proto`: AllocateRequest period and selector with echoed window. Closed 2026-10-02. [M]
- [x] #578 `proto`: AllocationRow method and resource provenance fields. Closed 2026-10-02. [M]
- [x] #576 `proto`: Scorer omitted_fields names host-cleared paths. Closed 2026-10-02. [S]
- [x] #573 `pluginsdk`: Advertise scorer batch limit and signals in plugin info. Closed 2026-10-02. [M]
- [x] #589 `proto`: RegionPrice list for per-region retail prices. Closed 2026-10-02. [M]
- [x] #588 `proto`: PriceOption list for alternative retail prices. Closed 2026-10-02. [M]
- [x] #590 `proto`: Add billing_account_id to GetActualCostRequest. Closed 2026-10-02. [M]
- [x] #575 `docs`: Per-request credentials for GetStats, Allocate, and scoring. Closed 2026-10-02. [S]
- [x] #581 `docs`: Score cache validity and versioning guidance. Closed 2026-10-02. [S]
- [x] #577 `docs`: Clarify identifier_mode scope in the scoring contract. Closed 2026-10-02. [S]
- [x] #582 `deps`: Require grpc v1.83.2 for GO-2026-6443. Closed 2026-10-02. [S]
- [x] #565 `ts-sdk`: REST gateway hides upstream errors and stops draining bodies. Closed 2026-10-02. [M]
- [x] #561 `testing`: Share bufconn harness and duplicate-key scan. Closed 2026-10-02. [M]
- [x] #566 `docs`: Fail-closed ExtractCredentials and credential header filtering. Closed 2026-10-02. [S]
- [x] #562 `pluginsdk`: isJSONObject rejects invalid applicability JSON. Closed 2026-10-02. [S]
- [x] #563 `pluginsdk`: stampValidationTrace no longer mutates handler errors. Closed 2026-10-02. [S]

### Q3 2026

- [x] #584 `testing`: Deterministic ScoreRecommendations response validation. Closed 2026-09-30. [S]
- [x] #556 `proto`: RecommendationScorerService.ScoreRecommendations for scorer plugins. Closed 2026-09-29. [L]
- [x] #540 `proto`: Support FOCUS 1.4 billing, invoice, and commitment datasets. Closed 2026-09-29. [L]
- [x] #543 `proto`: FOCUS 1.4 Billing Period and Invoice Detail datasets. Closed 2026-09-29. [L]
- [x] #542 `proto`: FOCUS 1.4 Contract Commitment columns. Closed 2026-09-29. [M]
- [x] #544 `proto`: Decide delivery path for supplemental datasets. Closed 2026-09-28. [S]
- [x] #541 `pluginsdk`: FOCUS 1.4 Cost and Usage columns. Closed 2026-09-28. [S]
- [x] #433 `proto`: Add cost_breakdown map to GetProjectedCostResponse. Closed 2026-09-28. [M]
- [x] #220 `pluginsdk`: Opt-in per-request credential passing. Closed 2026-09-28. [L]
- [x] #193 `pluginsdk`: Log host trace id on validation failures. Closed 2026-09-28. [L]
- [x] #190 `pluginsdk`: Multi-currency segregation pattern. Closed 2026-09-28. [L]
- [x] #514 `ts-sdk`: Remove ignoreDeprecations before TypeScript 7. Closed 2026-09-28. [S]
- [x] #513 `ts-sdk`: Make middleware and framework-plugins packages compile. Closed 2026-09-28. [M]
- [x] #506 `proto`: AllocatorService.Allocate for cost allocation plugins. Closed 2026-09-28. [M]
- [x] #403 `pluginsdk`: Resolve concurrency TODO in BatchCost worker-pool test. Closed 2026-09-28. [M]
- [x] #402 `pluginsdk`: Benchmark descriptorClone overhead in batch results. Closed 2026-09-28. [M]
- [x] #504 `pluginsdk`: Backfill inferred capabilities for PluginInfoProvider. Closed 2026-09-26. [S]
- [x] #507 `pluginsdk`: Fix Supports always failing with default registry. Closed 2026-09-26. [S]
- [x] #505 `proto`: UsageSourceService.GetStats for workload usage plugins. Closed 2026-09-25. [M]
- [x] #494 `pluginsdk`: Adopt ax-go v0.6.0 CLI in Serve for plugin binaries. Closed 2026-09-08. [L]

### Q2 2026

- [x] #434 `proto`: Add expires_at to EstimateCostResponse. Closed 2026-04-03. [M]

### Q1 2026

- [x] #204 Extract ResourceDescriptor test helper
- [x] #210 Integrate ValidationError with validation

#### Protocol & Modeling

- [x] #381 Metadata map for confidence signals
- [x] #363 Enforce token opacity in proto comments
- [x] #365 Warn on TotalCount change mid-iteration
- [x] #377 Plugin contract for GetProjectedCost
- [x] #353 Pagination for GetActualCost RPC
- [x] #241, #250 Forecasting primitives
- [x] #199 FOCUS 1.3 migration
- [x] #315 Cost anomaly detection support
- [x] #314 Prediction interval fields
- [x] #217 Pricing tier intelligence
- [x] #218 Usage profiles
- [x] #380 Caching hint (expires_at)
- [x] #221 Batch cost RPC
- [x] #407 BatchCost pagination continuation docs

#### SDK & Tooling

- [x] #344 StreamResult.ValidateOutputJSON helper
- [x] #396 Document DryRunHandler.HandleDryRun breaking change
- [x] #397 Remove proto.Clone on BatchCostRequest
- [x] #398 Bound goroutines in batchCostFallback
- [x] #401 ResourceDescriptor field validation limits
- [x] #400 Improve ValidateBatchCostRequest return type
- [x] #399 Deduplicate grpcCodeToInt32
- [x] #394 Avoid full proto.Clone in BatchCost normalization
- [x] #395 PluginInfoProvider and BatchCostHandler test coverage
- [x] #404 Replace magic constant defaultInternalErrCode
- [x] #405 Extract helper from MockPlugin.BatchCost
- [x] #406 Improve ResourceError.code proto comment
- [x] #242 Plugin capability discovery
- [x] #248 Plugin capability dry run mode
- [x] #201 Contextual FinOps validation
- [x] #213 Advanced SDK patterns
- [x] #243 SDK documentation overhaul
- [x] #225 DismissRecommendation consistency
- [x] #113, #142 Standardized benchmark suite
- [x] #187 JSON-LD / Schema.org serialization
- [x] #257, #227, #234, #230, #232, #203, #246, #224, #212, #205 v0.4.14 SDK polish release
- [x] #244 GetPluginInfo performance test
- [x] #245 User-friendly error messages
- [x] #293 TypeScript SDK
- [x] #304 TypeScript SDK Connect-ES v2 migration
- [x] #311 TypeScript SDK publishing infrastructure
- [x] #313 TypeScript SDK publishing enhancements
- [x] #287 Plugin capability enum
- [x] #297, #296 Capability discovery robustness
- [x] #294, #295, #299, #300, #301 Capability discovery bug fixes
- [x] #283 Legacy environment variable compatibility
- [x] #282 Migration documentation
- [x] #272 PulumiCost to FinFocus rename
- [x] #284 Log file security warning
- [x] #298 Unclear exhaustive nolint directive
- [x] #336 Float validation harmonization
- [x] #334 TypeScript SDK documentation
- [x] #340 Bypass metadata security
- [x] #346, #347, #348 Documentation drift audit
- [x] #364, #367, #368, #369 Pagination hardening
- [x] #366 Iterator concurrency safety documentation
- [x] #371 Expand pagination SDK documentation
- [x] #345 CapabilitiesToLegacyMetadataWithWarnings default
- [x] #350 Upgrade golangci-lint

### Pre-2026

#### Protocol & Modeling

- [x] #176 GreenOps standardization
- [x] #173, #171, #166 Recommendation enhancements
- [x] #100, #99 FOCUS 1.2 integration
- [x] #125, #123, #90 RPC expansion: EstimateCost, GetBudgets, GetRecommendations
- [x] #63, #33 Zero-allocation enums

#### SDK & Tooling

- [x] #109 Plugin conformance suite
- [x] #151, #148, #145, #139 SDK foundation
- [x] #181, #143, #126 Orchestration support
- [x] #189, #223 Multi-protocol support (gRPC-Web/Connect)

---

## Boundary Safeguards (The "Hard No's")

- **No Orchestration Logic**: Multi-plugin aggregation and "Muxing" logic will stay in `finfocus-core`.
- **No Persistence**: The SDK will not provide built-in database support; it remains stateless.
- **No Native Math Engines**: The SDK will not perform financial amortization;
  it will only define the fields to store the results of such calculations.
