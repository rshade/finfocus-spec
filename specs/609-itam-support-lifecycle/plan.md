# Implementation Plan: Support Lifecycle, License Model, and Source Services

**Branch**: `609-itam-support-lifecycle` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/609-itam-support-lifecycle/spec.md`

## Summary

One minor version adds: a typed, advisory support lifecycle and a license model to both cost responses; a
typed license target on `Recommendation`; lifecycle and vulnerability context on the scorer's resource info;
two price-free source services (support lifecycle, vulnerability); and a license entitlements source
service (`LicenseEntitlementSourceService`), plus two plugin info coverage fields. Everything is additive and
optional. Shared rules live in `sdk/go/testing` with `pluginsdk` delegating, each service follows the usage-source and
supplemental patterns, and the Go and
TypeScript SDKs move together. The decision behind it is recorded in
`.specify/assessments/support-lifecycle-placement/` (issue 691).

## Technical Context

**Language/Version**: Go 1.27.1 (per go.mod), Protocol Buffers v3, TypeScript (SDK)

**Primary Dependencies**: google.golang.org/protobuf, google.golang.org/grpc, connectrpc.com/connect, zerolog,
buf v1.32.1 (`buf.build/connectrpc/go:v1.21.0` stays pinned); no new dependencies

**Storage**: N/A (stateless messages, RPCs, validators, and helpers)

**Testing**: `go test` with testify, bufconn harnesses, conformance runners, `buf lint` and `buf breaking`,
vitest for the TypeScript client, JSON examples loaded through protojson

**Target Platform**: Go and TypeScript SDKs for plugin and host authors; no runtime of its own

**Project Type**: Protocol specification repository with generated bindings and two SDKs

**Performance Goals**: valid-path validators stay at 0 allocs/op; `ValidateGetProjectedCostResponse_Valid`
(about 6 ns) and the estimate and recommendation benchmarks stay within the CI alert tolerance of `main`

**Constraints**: backward compatible (no renumbering, no `reserved`); advisory fields never summed; no clock
reads in validators; Go and TypeScript in the same pull request; `sdk/go/testing` cannot import `pluginsdk`

**Scale/Scope**: 3 new enums, about 10 new messages, 2 new services, 1 new RPC, 3 new capability values, 14
new response fields, 1 recommendation field, 2 scorer fields

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design: no change.*

| Principle | Check | Result |
| --- | --- | --- |
| I. Proto first | Proto and generated code change first. The JSON schemas gain the three capability values (manifest and registry enums). No PricingSpec change | Pass |
| II. Multi-provider | AWS, Azure, GCP, Kubernetes examples for lifecycle and license data; fields are provider-neutral (`product` is a slug, `version` verbatim) | Pass |
| III. Spec consumes | Every value is plugin-supplied. No saving, phase, or sum is computed in the SDK. Helpers take `now` and read dates only | Pass |
| IV. Separation | No host or plugin logic here; core's join and savings are a documented handoff | Pass |
| V. Test first | Tasks write tests and conformance scenarios before each proto-dependent change (FR-034) | Pass |
| VI. Backward compat | New fields and RPCs only; old plugins and responses validate unchanged; `buf breaking` gates | Pass |
| VII. Documentation | New guides plus updates to existing ones (see Project Structure) | Pass |
| VIII. Performance | Call-site guards keep the valid path at 0 allocs; benchmark A/B against `main` | Pass, gated by R7 |
| IX. Validation | Structure-only validators with named errors | Pass |
| X. Established patterns | Usage-source, supplemental, scorer, and `supported_resources` patterns reused | Pass |
| XI. Headers | Every new source file carries the Apache 2.0 header | Pass |
| XII. Capability declaration | Three new capabilities are inferred from provider interfaces | Pass |
| XIII. SDK sync | Go, TypeScript, mock, conformance, and READMEs in one PR | Pass |
| XIV. Doc integrity | Docs touched by name in this plan; drift checks run in validate | Pass |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/609-itam-support-lifecycle/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── wire-contract.md      # proto additions, tags, rules
│   └── sdk-contract.md       # Go and TypeScript names and rules
├── checklists/requirements.md
└── tasks.md                  # created by /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/
├── enums.proto               # SupportPhase, LicenseModel, LicenseMetric, three PluginCapability values
├── costsource.proto          # SupportPhaseWindow, SupportLifecycle (with as_of), VulnerabilitySummary,
│                             # ProductLookup, cost response fields (incl. license_publisher),
│                             # plugin info supported_lifecycle (9) and supported_vulnerabilities (10),
Recommendation.target_license_model,
│                             # ResourceRecommendationInfo fields 9 and 10
├── support_lifecycle.proto   # SupportLifecycleSourceService, per-item results (new)
├── vulnerability.proto       # VulnerabilitySourceService, per-item results (new)
└── license_entitlement.proto # LicenseEntitlement, LicenseEntitlementSourceService

sdk/go/proto/                 # regenerated, never edited
sdk/go/testing/               # shared rules, mocks, conformance (cannot import pluginsdk)
├── support_lifecycle.go, support_lifecycle_conformance.go, support_lifecycle_mock.go
├── license.go, license_entitlement.go, license_entitlement_mock.go, license_conformance.go
├── vulnerability.go, vulnerability_conformance.go, vulnerability_mock.go
├── recommendation_license.go
└── mock_plugin.go            # new mock options, dry-run rule, capability declarations
sdk/go/pluginsdk/             # delegating validators, options, helpers, adapters, Serve wiring
├── support_lifecycle.go      # SupportPhaseAt, NextSupportTransition, TimeToEndOfLife, SupportPhaseMismatch,
│                             # warning check, AdvertisesLifecycle, AdvertisesVulnerabilities
├── support_lifecycle_source.go, vulnerability_source.go, license_entitlement.go (adapters)
├── license.go                # options, NewLicenseRecommendation
├── sdk.go, plugin_info.go, capability_compat.go, validation.go   # wiring, counts, legacy names, guards
└── connect.go                # no change expected: services mount through optionalServices
sdk/typescript/packages/client/
├── src/clients/              # support-lifecycle-source.ts, vulnerability-source.ts, license-entitlement-source.ts
├── src/utils/support-lifecycle.ts
├── src/builders/support-lifecycle.ts
└── test/                     # one test file per client and helper
schemas/                      # plugin_manifest and plugin_registry capability enums
docs/                         # support-lifecycle.md, license-model.md, vulnerability-source.md,
                              # recommendation docs, PLUGIN_DEVELOPER_GUIDE.md
examples/support-lifecycle/   # AWS, Azure, GCP, Kubernetes responses plus license cases
```

**Structure Decision**: Follow the existing layout. New services get their own `.proto` file, as
`usage.proto` and `scoring.proto` do. The entitlements service gets its own `license_entitlement.proto`. Shared rules
sit in
`sdk/go/testing` (the import-cycle rule) and `pluginsdk` aliases the sentinels.

## Complexity Tracking

None.
