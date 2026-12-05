# SDK Contract

Names follow the existing patterns. Go lives in `sdk/go/pluginsdk` and `sdk/go/testing`; TypeScript lives in
`sdk/typescript/packages/client`.

## Go: provider interfaces (`pluginsdk/sdk.go`)

```go
type SupportLifecycleSourceProvider interface {
    GetSupportLifecycles(ctx context.Context, req *pbc.GetSupportLifecyclesRequest)
    (*pbc.GetSupportLifecyclesResponse, error)
}
type VulnerabilitySourceProvider interface {
    GetVulnerabilities(ctx context.Context, req *pbc.GetVulnerabilitiesRequest) (*pbc.GetVulnerabilitiesResponse, error)
}
type LicenseEntitlementProvider interface {
    GetLicenseEntitlements(ctx context.Context, req *pbc.GetLicenseEntitlementsRequest)
    (*pbc.GetLicenseEntitlementsResponse, error)
}
```

- `optionalServices` gains `lifecycle`, `vulnerabilities`, and `licenses` fields. The supplemental adapter is
  unchanged. Plugin info gains `WithSupportedLifecycle` and `WithSupportedVulnerabilities`, validated by
  `ValidateSupportedResources` with a variant that skips the providers-subset rule, and a host helper
  `AdvertisesLifecycle` / `AdvertisesVulnerabilities` built on `MatchResourceTypePattern`.
- `registerConnect` and `healthServiceNames` mount and list the two new services. Every Connect handler uses
  `toConnectError`.
- Capability inference adds `LIFECYCLE_SOURCE`, `LICENSE_ENTITLEMENTS`, and `VULNERABILITY_SOURCE`.
  `optionalCapabilities` goes from 12 to 15, `maxValidCapability` to 23, `legacyCapabilityNames` gains three
  entries, and `warnInferredOnlyCapabilities` warns for service-only plugins.

## Go: validators and rules (`sdk/go/testing`, aliased in `pluginsdk`)

```go
func ValidateSupportLifecycle(l *pbc.SupportLifecycle) error
func ValidateSourceSupportLifecycle(l *pbc.SupportLifecycle) error      // also rejects any monthly_cost or a set current_phase
func ValidateLicenseFields(model pbc.LicenseModel, included, byol *float64, product, edition string) error
func ValidateRecommendationLicense(action pbc.RecommendationActionType, model pbc.LicenseModel) error // MODIFY or MIGRATE
func ValidateVulnerabilitySummary(v *pbc.VulnerabilitySummary) error
func ValidateProductLookup(item *pbc.ProductLookup) error
func ValidateGetSupportLifecyclesRequest(req *pbc.GetSupportLifecyclesRequest) error
// each result: record XOR ResourceError (non-OK code, not resource_type_unsupported), or neither (unknown)
func ValidateGetSupportLifecyclesResponse(req *pbc.GetSupportLifecyclesRequest, resp *pbc.GetSupportLifecyclesResponse) error
func ValidateGetVulnerabilitiesRequest(req *pbc.GetVulnerabilitiesRequest) error
func ValidateGetVulnerabilitiesResponse(req *pbc.GetVulnerabilitiesRequest, resp *pbc.GetVulnerabilitiesResponse) error
func ValidateGetLicenseEntitlementsRequest(req *pbc.GetLicenseEntitlementsRequest) error
func ValidateGetLicenseEntitlementsResponse(req *pbc.GetLicenseEntitlementsRequest, resp *pbc.GetLicenseEntitlementsResponse) error
func PaginateLicenseEntitlements(list []*pbc.LicenseEntitlement, req *pbc.GetLicenseEntitlementsRequest) (page []*pbc.LicenseEntitlement, next string, total int32, err error)
const MaxSourceBatchSize = 100
```

- The projected and estimate validators call the lifecycle and license rules through one inlined guard and a
  wrapper helper (`research.md` R7). `ValidateRecommendation` calls the license rule behind a guard.
- `ValidateScoreRecommendationsRequest` and `ValidateRecommendation` do NOT apply the lifecycle or
  vulnerability rules (the 604 precedent and "one failing entry never fails the batch"); a scorer returns a
  per-item error for an unusable entry. Hosts call `ValidateSupportLifecycle` and `ValidateVulnerabilitySummary`
  where they build the fields. The score cache key ignores `support_lifecycle.as_of` and `vulnerabilities.as_of`, and
  `docs/recommendation-scoring.md` is updated in the same change. `IsBatchTooLarge` is generalized to also
  recognize the two new services' `ErrorInfo` domains. Update the stale
  `EstimateCostResponse` comment that says new fields "MUST use field 9 or later".
- Every error wraps its sentinel through `invalidArgumentError`, names the field and index
  (`support_lifecycle.phases[1].end`), and carries `InvalidArgument`.

## Go: helpers and options (`pluginsdk`)

```go
type SupportTransition struct {
    Phase       pbc.SupportPhase
    Start       time.Time
    MonthlyCost *float64
}
func SupportPhaseAt(l *pbc.SupportLifecycle, t time.Time) (pbc.SupportPhase, bool)
func NextSupportTransition(l *pbc.SupportLifecycle, t time.Time) (SupportTransition, bool)
func TimeToEndOfLife(l *pbc.SupportLifecycle, t time.Time) (time.Duration, bool)
func SupportPhaseMismatch(l *pbc.SupportLifecycle, t time.Time) (reported, implied pbc.SupportPhase, mismatch bool)
func CheckSupportLifecycleConsistency(l *pbc.SupportLifecycle, t time.Time) []string
func CheckLicenseEntitlementArithmetic(e *pbc.LicenseEntitlement) []string
func NewLicenseRecommendation(id string, target pbc.LicenseModel, opts ...RecommendationOption) *pbc.Recommendation

func WithProjectedCostSupportLifecycle(l *pbc.SupportLifecycle) ProjectedCostOption
func WithEstimateSupportLifecycle(l *pbc.SupportLifecycle) EstimateCostOption
func WithProjectedCostLicense(model pbc.LicenseModel, included, byol *float64, product, edition string) ProjectedCostOption
func WithEstimateLicense(model pbc.LicenseModel, included, byol *float64, product, edition string) EstimateCostOption
```

- Options deep-copy with `proto.CloneOf` and do not validate (as 557). Helpers never mutate their input and
  never read the clock. Unknown phase values read as unspecified with a one-time warning through
  `unknownValueWarner`.

## Go: mocks and conformance (`sdk/go/testing`)

- `MockPlugin` fields: `SupportLifecycle`, `LicenseModel`, `LicenseIncludedMonthlyCost`,
  `BringYourOwnMonthlyCost`, `LicenseProduct`, `LicenseEdition`. They return deep copies as configured and
  never on dry-run. `MockPlugin` capabilities do not change.
- Reference sources, separate types: `MockSupportLifecycleSource`, `MockVulnerabilitySource`,
  `MockLicenseEntitlementSource`. Source mocks declare their coverage maps.
- Runners: `RunSupportLifecycleSourceConformance`, `RunVulnerabilitySourceConformance`,
  `RunLicenseEntitlementConformance`, each over bufconn using the shared `bufconnHarness`. Scenarios cover
  alignment, unknown-is-normal, the batch cap, coverage skipping, paging and filters, and Unimplemented.
- `RPCCorrectness_GetProjectedCostSupportLifecycle` (Standard) checks a configured lifecycle validates and
  that plugins ignoring the field pass. `scoring` conformance sends a recommendation whose resource info
  carries both new fields.

## TypeScript

- Clients: `SupportLifecycleSourceClient`, `VulnerabilitySourceClient`, and `LicenseEntitlementSourceClient` with
  `getLicenseEntitlements` and a
  `licenseEntitlements` iterator (default page size only when missing or zero,
  stop on a repeated token).
- Helpers in `utils/support-lifecycle.ts`: `supportPhaseAt`, `nextSupportTransition`, `timeToEndOfLife`,
  `supportPhaseMismatch`,
  returning `undefined` for unknown. They take a `Date` and share a case table with Go
  (`sdk/go/testing/testdata/support_lifecycle_cases.json`), as 607 does.
- Builder: `SupportLifecycleBuilder` with `withPhase`, `withWindow`, and `build`, cloning its input.
- `index-exports.test.ts` lists the new exports. `tsconfig.base.json` targets ES2018: no `Object.hasOwn`.

## Docs and schemas

- New: `docs/support-lifecycle.md`, `docs/license-model.md` (including the plugin-developer guidance for
  license recommendations), `docs/vulnerability-source.md`.
- Updated: `docs/recommendation-scoring.md`, `PLUGIN_DEVELOPER_GUIDE.md`,
  `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`, `README.md`, the client README, and `CLAUDE.md`
  Recent Changes (by hand).
- Schemas: the three capability names are added to `plugin_manifest.schema.json` and
  `plugin_registry.schema.json`; `TestSchemaDrift` fails until they are.
