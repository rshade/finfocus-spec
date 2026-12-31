# Agent Guidelines for FinFocus Spec

The authoritative, versioned rules are in the project constitution,
[`.specify/memory/constitution.md`](.specify/memory/constitution.md), which also requires proto-first
changes, test-first conformance tests, Go and TypeScript SDK parity, and documentation in the same PR.

## Project Vision

The `finfocus-spec` repository aims to define the **universal, open-source standard for cloud
cost observability**. It provides the foundational contracts (schemas, Protobufs) and developer
tools to create a robust ecosystem of cost-estimation plugins.

## Core Principles

- **Performance is Paramount:** Code, especially within the Go SDK, must be highly performant and
  memory-efficient. A "zero-allocation" goal for common operations is the standard.
  All new code must be benchmarked.
- **Contracts are Sacred:** The Protobuf definitions and JSON schemas are the source of truth.
  They must be stable, well-documented, and evolved carefully through the established design
  spec process.
- **Developer Experience (DX) for Plugin Creators:** The primary audience for the SDK is the
  plugin developer. The SDK should provide simple, consistent, and powerful building blocks
  that make creating high-quality plugins as easy as possible.
- **Strict Separation of Concerns:** This repository defines the _specification_ and foundational
  tooling. It is not a monolithic application.
  - `finfocus-spec`: Defines the interfaces and data schemas. Provides SDKs for implementation.
  - `finfocus-core`: (Separate repo) Contains higher-level application logic, such as the
    public-facing Plugin Registry service.
  - `finfocus-plugins-*`: (Separate repos) Individual plugins that implement the spec.

## Architectural & Development Guidelines

- **The Spec Consumes, It Does Not Calculate:** The `finfocus-spec` and the plugins that directly
  implement it are not responsible for complex pricing logic (e.g., tiered pricing, committed-use
  discounts). This logic belongs to upstream data providers (like Kubecost, Vantage, Flexera, etc.).
  The spec's role is to consume the final, _adjusted_ cost from these services and provide a
  standardized model for it.
- **Observability is for Maintainers:** Features like metrics (Prometheus) are intended for plugin
  maintainers to diagnose performance and efficiency. They are not primarily for end-users of the
  cost data. Therefore, such features should be implemented as optional, distinct components (e.g.,
  a separate gRPC interceptor) rather than being deeply integrated into core logic like logging.
- **Logging and Metrics are Separate:** `zerolog` is for structured, event-based logging. Prometheus
  is for aggregated, time-series metrics. These serve different purposes and should remain separate
  concerns in the SDK. The existing logging pattern is the standard.
- **Follow Established Patterns:** New contributions must adhere to existing, documented patterns,
  such as the "Standard Domain Enum Pattern" used in the Go SDK for high-performance,
  zero-allocation validation.
- **Changes Require Design Docs:** Significant changes or new features must be proposed and
  documented in a design specification under the `specs/` directory before implementation.

## Build/Test Commands

- **All tests**: `make test` or `go test ./...`
- **Single test**: `go test -run TestName ./path/to/package`
- **Validate all**: `make validate` (tests + linting + schemas)
- **Generate protobuf**: `make generate`
- **Lint Go**: `make lint` or `golangci-lint run`
- **Validate schemas**: `npm run validate:schema && npm run validate:examples`

## Layout

- `proto/finfocus/v1/` - 16 services with 42 RPCs, including 15 on `CostSourceService` in `costsource.proto`
- `sdk/go/proto/finfocus/v1/` - generated Go code, package `pbc` (never edit)
- `sdk/go/pluginsdk` (Serve, builders, validators, client), `sdk/go/testing` (conformance, harnesses,
  mocks, shared rules; cannot import `pluginsdk`), `pricing`, `ratecard`, `registry`, `currency`, `jsonld`, `internal`
- `sdk/typescript/` - TypeScript SDK workspaces; `schemas/` and `examples/` - JSON schemas and examples
- Detailed per-feature patterns are in `.claude/rules/*.md` (each lists the paths it covers) and in the CLAUDE.md
  file of each SDK directory. Read the matching one before changing a feature; CLAUDE.md has the index

## Code Style

- **Go version**: 1.27.3 (per go.mod)
- **Formatting**: `goimports` + `golines` (120 char lines)
- **Linting**: 120+ linters via golangci-lint (see `.golangci.yml`)
- **Imports**: Standard library first, then third-party, then local
- **Naming**: CamelCase (protobuf snake_case → Go CamelCase)
- **Functions**: Small, composable; add `String()` for new enums
- **Error handling**: Check all errors; use table-driven tests
- **Tests**: Separate `_test` packages; cover error paths
- **Markdown/YAML**: Follow `.markdownlint.json` and `.yamllint`

## Key Rules

- Never edit generated code (`sdk/go/proto/`, `bin/buf`)
- Never commit or push directly to `main`; always work on a feature branch (and include `git checkout -b <branch>`
  in any commit snippet when currently on `main`)
- Run `make validate` before commits
- Use conventional commits: `feat:`, `fix:`, `chore:`
- Never repeat a conventional-commit header (or start any line with `<type>:` / `<type>(<scope>):`) in a PR
  body, and never pass full `PR_MESSAGE.md` to `gh pr create --body-file` (strip lines 1–2 with
  `tail -n +3 PR_MESSAGE.md`); GitHub squash-merges concatenate title + body and `release-please` will
  emit duplicate `CHANGELOG.md` entries
- Sanitize secrets in examples

## Active Technologies

- Go 1.27.3 minimum (go.mod; toolchain pinned to 1.27.5 with buf 1.32.1 and node in `mise.toml`),
  Protocol Buffers v3 via buf, google.golang.org/protobuf, google.golang.org/grpc,
  connectrpc.com/connect/v2, zerolog, ax-go (plugin CLI)
- TypeScript SDK (`sdk/typescript/`, npm workspaces): protobuf-es v2, connect-es, tsup, vitest
- Stateless contracts and SDK helpers; the only file I/O is the optional log file and plugin manifests

## Recent Changes

- 771-split-charge adds SplitCharge to ActualCostResult (12), the checks ValidateSplitCharges and
  ValidateCompleteSplitCharges, a daily rule in KeepableBilledDays, and the Standard check
  RPCCorrectness_GetActualCostSplitCharges. Answer validation does not run the new rules.

- 770-billed-coverage adds BilledCoverage to GetActualCostResponse (6) and ActualCostData (5), the page rule
  ValidateBilledCoveragePages, the host helpers KeepableBilledDays and ShouldReplaceActualCost, and the Standard
  check RPCCorrectness_GetActualCostBilledCoverage (issue 834).

- 769-unit-economics adds reported UnitCost and SciMetric values to ScopedCostRow (issue 766).

- 768-scoped-cost adds ScopedCostSourceService.GetScopedCost (capability 30) for scoped actuals and forecasts (issue 724).

- 767-unit-metrics adds UnitMetricSourceService.GetUnitMetrics (capability 29) for raw counts (issue 767).

- 766-sku-prices adds optional GetSkuPrices (capability 28) with partition-scoped tokens (issue 768).

- 765-ownership-source adds OwnershipSourceService (capability 27) and AllocationRow.lineage (10).
  See docs/ownership-source.md for catalog lookups and partial chains.

- 801-batch-actual-descriptor: the BatchCost fallback passes each item's descriptor, including
  attributes, to GetActualCost. Go copies it in `descriptorClone` (attributes only when set, as with
  lineage). Python sets `resource` on the same request. `resource_id`, `tags`, and `arn` stay set.
  No proto change (issue 801).

- 630-rate-card-format adds `sdk/go/ratecard` and Python's `finfocus.ratecard` (strict rate card parsers and
  exact lookup, no price calculation), `testdata/cases.json` as the contract for parsers in every language,
  `schemas/rate_card.schema.json` for editors, `examples/rate-cards/` and `docs/rate-card.md`. No proto change.

- 629-blackbox-conformance adds the black-box TCP and compiled-binary conformance runner in
  `sdk/go/testing`: `NewTestHarnessWithConn`, `ConformanceSuite.RunConn`/`RunCategoryConn`,
  `RunConformanceWithConn`, `RunConformanceOnAddress*`, `DialTCP`, `ParsePortAnnouncement`,
  `BinaryConfig`/`BinaryHarness` (`PORT=<n>` startup, bounded stderr, stdout drain, `SIGTERM` shutdown),
  `RunBinaryConformance*`, 11 optional-service `Run*ConformanceWithConn` runners, and
  `pluginsdk` re-exports (issue 762).

- 628-cost-event-source adds optional stateless `CostEventSourceService.ListCostEvents` (capability 26,
  `CostEvent`, `CostEventType`, `CostEventSeverity`), Go zero-alloc validators, `PaginateCostEvents`,
  `MockCostEventSource`, `RunCostEventSourceConformance`, `pluginsdk.CostEventSourceProvider` /
  `CostEventSourceClient` (`IterateCostEvents`), TypeScript `CostEventSourceClient` (`costEvents`), and
  `RESTGateway` support (issue 761).

- 627-gpu-genai-usage adds GPU and token measurements, inference attribute readers and
  AllocationRow.cost_components (11). A populated map reconciles with the total on every row.
  Empty maps keep the legacy cluster exception. Usage metrics and units must be nonblank (issue 760).

- 626-deprecate-observability marks ObservabilityService and its three RPCs deprecated.
  See OBSERVABILITY_GUIDE.md for health and Prometheus endpoints and docs/PLUGIN_MIGRATION_GUIDE.md
  for the v2.0 removal checklist (issue 758).

- 625-sdk-parity forwards trace IDs over Connect and gRPC-Web. Go MergeSupportLifecycle and
  TypeScript mergeSupportLifecycle fill missing dates while retaining plugin prices (issue 759).

- 624-scoring-context attaches a host PolicyEvaluation to scoring context as
  an Any, adds a sustainability recommendation category, and lets a scorer
  set valid_for (unset, zero, or a positive duration). Recommendation history
  is capability 25, inferred when RecommendationHistorySupport returns true
  from SupportsRecommendationHistory. WithCapabilities replaces inference
  (issue 738).

- 623-region-billing-filters lets a host skip a plugin before Supports when
  supported_resources names regions or billing modes that exclude the request.
  An omitted dimension still asks Supports. Lifecycle and vulnerability lists
  stay type-only, and Supports stays the authority (issue 740).

- 622-estimate-breakdown adds EstimateCostResponse.cost_breakdown (field 16),
  an optional component split of cost_monthly. The projected breakdown rule now
  lives in sdk/go/testing and both estimate validators use it. Projected dry-run
  rejection is unchanged (issue 734).

- 621-plan-formats maps terraform_plan, opentofu_plan, and cloudformation_changeset
  onto the existing ParseAction values. Both replacement orders and plan identities
  are shared by the Go and TypeScript helpers. Declared template results keep today's
  rules. The shared parser conformance suite is unchanged (issue 741).

- 620-conformance added Standard checks for DryRun, BatchCost, ResolveResourceTypes,
  GetCarbonEmissions, DismissRecommendation, and GetRecommendationHistory. Dry run,
  dismiss, and historical carbon follow the advertised capability. Batch cost and type
  resolution still accept the SDK fallback. History stays ungated and uses a disposable id.
  Each dismiss probe uses a fresh high-entropy id and belongs on an isolated test plugin.
  An unknown usage metric must be run-rate, carry a non-empty warning, and must not be
  returned. RunUsageSourceConformance covers the usage rules over gRPC and Connect.
  RunConnectTransportConformance compares Name and those six status codes (issue 736).

- 619-plugin-commands added pluginsdk.Run subcommands manifest, info, and validate-config.
  manifest writes a schema-valid document from the binary's reported info and keeps author,
  description, and installation method explicit. License, homepage, and repository follow
  flag, then template, then metadata. info prints capabilities and settings without
  secret values. validate-config checks advertised settings against the process environment and
  does not print values. Handshake stdout stays `PORT=<n>` (issue 737).

- 618-client-parity added GetPluginInfo, DryRun, ResolveResourceTypes, and
  GetCarbonEmissions on pluginsdk.Client, nine typed service clients, and opaque
  page iterators, all sharing that client's transport. Supplemental and license
  walks send page size 50 when the caller sent 0; recommendations and carbon
  forward 0. A repeated next token and ten empty tokened pages each stop the walk
  (issue 735).

- 616-rest-gateway added the eight remaining finfocus.v1 services on RESTGateway and
  TypeScript helpers for x-finfocus-credential-* and x-finfocus-trace-id. Forwarding
  stays off unless forwardCallHeaders is set. The Node transport installs the
  call-header interceptor (issue 739). Credentials reject an unsealed constructor.
  The first trace pair wins even when it is unusable. Fetch Headers that already
  combined duplicates need raw tuples, and a credential Fetch would trim is refused.

- 617-jsonld-records added JSON-LD serializers for CarbonEmissionRecord, Recommendation,
  and AllocationRow, plus NDJSON lines, hashed personal text by default
  (WithRawPersonalFields restores it), including allocation method details and
  termination reasons, and impact-metric deltas (projected minus current
  when both sides share a unit and are finite). Subject hash components escape
  backslash, newline, and "=" so an ordinary subject keeps its id. A typed nil
  action wrapper returns an error. Zero allocation costs are written (issue 742).

- 615-manifest-version added opt-in Basic check RPCCorrectness_SpecVersionMatchesManifest,
  comparing a supplied manifest spec version with the GetPluginInfo snapshot, and
  pluginsdk.CheckManifestSpecVersion against the SDK version. One leading v is ignored.
  Clearing the version with SetConfig after registration skips the comparison (issue 726).

- 614-impact-only added ActualCostResult.cost_not_reported (11) and ImpactMetric.provenance (4),
  ValidateActualCostImpact, MockPlugin.ImpactOnly and SDK readers (issue 725).

- 612-focus-15-cost-usage-columns: Added the FOCUS 1.5 Cost and Usage columns allocated_service_name (69),
  principal_id (70), credential_id (71), and requester_details (72) to FocusCostRecord (73 to 80 stay held), with
  builder setters, ErrAllocatedServiceNameWithoutMethod, ErrRequesterDetailsMissing, ErrInvalidRequesterDetails,
  a hashed JSON-LD requesterDetailsHash by default (WithRawRequesterDetails opts in), and TypeScript setters.
  pricing_currency accepts a consumption currency (IsValidPricingCurrency); BuildFocus14 applies the FOCUS 1.5
  duration rule. Gap decisions are in `docs/focus-columns.md` (issue 704)

- 613-policy-source-service: Added PolicySourceService.EvaluatePolicies (price-free rule outcomes per
  resource), capability 24, pluginsdk.PolicySourceProvider, MockPolicySource, the TypeScript
  PolicySourceClient, and `docs/policy-source.md` (issue 707)

- 611-recommendation-impact-metrics: Added RecommendationImpact.current_impact_metrics (9) and
  projected_impact_metrics (10), repeated ImpactMetric over projection_period (empty means unknown; a kind on
  one side only has no comparison), the rule plugintesting.ValidateRecommendationImpactMetrics with five
  ErrRecommendationImpactMetric* sentinels run from ValidateRecommendationImpact and the recommendation
  conformance check, CanonicalImpactMetricUnit, NewImpactMetric, and NewImpactMetricsRecommendation (issue 708)

- 610-anomaly-action: Added AnomalyAction and the `anomaly` arm (field 23) of Recommendation.action_detail
  (window, expected and observed cost, deviation and unit, scope by resource or dimensions), the rule
  plugintesting.ValidateRecommendationAnomaly with six ErrAnomaly* sentinels run from ValidateRecommendation,
  NewAnomalyRecommendation, typed anomalies in the mock plugin, the TypeScript AnomalyActionBuilder, and
  `docs/anomaly-action.md`. A recommendation with the arm and dimensions may omit `resource` (issue 690)

- 609-itam-support-lifecycle: Added the support lifecycle on projected and estimate responses (fields 19 and 9),
  license model and prices (projected 20 to 25, estimate 10 to 15), and license recommendations
  (`target_license_model`). Added the lifecycle, vulnerability, and license entitlement source services with
  capabilities 21, 22, and 23, the coverage maps `supported_lifecycle` (9) and `supported_vulnerabilities` (10),
  and scorer input fields (`support_lifecycle`, `vulnerabilities`). Docs are in `docs/support-lifecycle.md`,
  `docs/license-model.md`, and `docs/vulnerability-source.md` (issues 692, 693, 694)

- 608-actual-cost-provenance: Added the CostProvenance enum (UNSPECIFIED, BILLED, ESTIMATED) and
  ActualCostResult.provenance (field 10) so hosts can prefer a billed result over an estimate;
  ValidateCostProvenance in both actual-cost validators, pluginsdk.WithActualCostResultProvenance and
  ActualCostProvenance, MockPlugin.ActualCostProvenance, the Standard conformance check
  RPCCorrectness_GetActualCostProvenance, and the TS actualCostProvenance reader. An invalid
  impact-only marker is not reported as undefined provenance (issue 686)

- 607-plugin-info-supported-resources: Added GetPluginInfoResponse.supported_resources (field 8,
  map<string, ProviderResources> from registry.proto), a pre-filter hint whose resource_types entries
  are matched against ResourceDescriptor.resource_type with "*" and "?" globs; Supports stays final.
  Added ValidateSupportedResources, MatchResourceTypePattern, pluginsdk.AdvertisesResourceType,
  WithSupportedResources, WithSupportedResourceTypes, MockPlugin.AdvertisedResourceTypes, the TS
  helpers, and the Standard check RPCCorrectness_SupportedResourcesMatchSupports (issue 685)

- 606-supports-request-capability: Added SupportsRequest.capability (field 2, PluginCapability;
  UNSPECIFIED means any capability), pluginsdk.RequestedCapability, Client.SupportsFor, the capability
  in the Supports handler-error log, MockPlugin.UnsupportedCapabilities, and the Standard conformance
  check RPCCorrectness_SupportsCapability (issue 675)

- Older entries: see CHANGELOG.md (release-please), `git log`, and each `specs/<NNN>-*/spec.md`

## Common Issues & Solutions

- Issue: `make lint` and `make validate` may time out on this project.
  Solution: Run `golangci-lint run` directly for faster Go linting results, or `make test` for unit tests.
- Issue: `.specify/scripts/bash/update-agent-context.sh` strips the leading dash and space from
  wrapped Recent Changes bullets and can truncate Active Technologies lines.
  Solution: Edit CLAUDE.md, AGENTS.md, and GEMINI.md by hand. Leave that script unrun.
- Issue: proto tooling in worktrees and generator drift.
  Solution:
  - Keep `buf.build/connectrpc/go:v2.0.2` in `buf.gen.yaml`, matching `connectrpc.com/connect/v2` in go.mod;
    an unpinned plugin may drift a major and rewrite every `*.connect.go` file. Bump both together.
  - `buf breaking --against '.git#branch=main'` can fail in a worktree: run
    `git archive origin/main proto buf.yaml | tar -x -C <dir>`, then `buf breaking --against <dir>`.
  - `make generate` uses `mise which buf`, falling back to `bin/buf` only when mise has none, so `bin/buf`
    is usually absent. Run buf the same way. Hold future field numbers with a comment, not `reserved`.

## Workflow Optimizations

- For CodeRabbit fixes: Always verify `git log` and file content first; reviews may reference older
  commits that have already been fixed by subsequent pushes.

## Project-Specific Patterns

- `pluginsdk.Serve`: Tests dealing with `Serve` should prefer injecting a `net.Listener` (via
  `ServeConfig.Listener`) rather than relying on `Port` and `listenOnLoopback` to avoid race
  conditions and ensure predictable port binding.
- `pluginsdk.Run`: Plugin binary entry point. Handshake (`--port` / `serve` / no args) calls
  `Serve()` outside `ax.Execute` so stdout stays `PORT=<n>`. `ServeConfig.Logger` remains
  `*zerolog.Logger`. `ParsePortFlag()` is legacy-only.

## CI Variance

GitHub Actions CI runners exhibit high-performance variability (up to 2x for sub-microsecond
benchmarks). Benchmark alerts are informational and should not fail builds (`fail-on-alert: false`).
The alert threshold is set to 150% to reduce noise.
