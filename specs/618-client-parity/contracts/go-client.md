# Contract: Go plugin client surface

**Feature**: [spec.md](../spec.md) | **Date**: 2026-12-14

Package `github.com/rshade/finfocus-spec/sdk/go/pluginsdk`. Types below are the host API. The
guide with examples is `docs/go-client.md`.

## Cost-source methods on Client

```text
GetPluginInfo(ctx, *GetPluginInfoRequest) (*GetPluginInfoResponse, error)
DryRun(ctx, *DryRunRequest) (*DryRunResponse, error)
ResolveResourceTypes(ctx, *ResolveResourceTypesRequest) (*ResolveResourceTypesResponse, error)
GetCarbonEmissions(ctx, *GetCarbonEmissionsRequest) (*GetCarbonEmissionsResponse, error)
IterateRecommendations(ctx, *GetRecommendationsRequest) *RecordIterator[*Recommendation]
IterateCarbonEmissions(ctx, *GetCarbonEmissionsRequest) *RecordIterator[*CarbonEmissionRecord]
```

Operation strings passed to the error wrapper: `GetPluginInfo`, `DryRun`,
`ResolveResourceTypes`, `GetCarbonEmissions`, and the existing `GetRecommendations`.

## Accessors

```text
UsageSource() *UsageSourceClient
    GetStats(ctx, *GetStatsRequest) (*GetStatsResponse, error)

Allocator() *AllocatorClient
    Allocate(ctx, *AllocateRequest) (*AllocateResponse, error)

SupplementalDataset() *SupplementalDatasetClient
    GetContractCommitments(ctx, *GetContractCommitmentsRequest) (*GetContractCommitmentsResponse, error)
    GetBillingPeriods(ctx, *GetBillingPeriodsRequest) (*GetBillingPeriodsResponse, error)
    GetInvoiceDetails(ctx, *GetInvoiceDetailsRequest) (*GetInvoiceDetailsResponse, error)
    IterateContractCommitments(ctx, *GetContractCommitmentsRequest) *RecordIterator[*ContractCommitment]
    IterateBillingPeriods(ctx, *GetBillingPeriodsRequest) *RecordIterator[*BillingPeriod]
    IterateInvoiceDetails(ctx, *GetInvoiceDetailsRequest) *RecordIterator[*InvoiceDetail]

RecommendationScorer() *RecommendationScorerClient
    ScoreRecommendations(ctx, *ScoreRecommendationsRequest) (*ScoreRecommendationsResponse, error)

CostParse() *CostParseClient
    Parse(ctx, *ParseRequest) (*ParseResponse, error)

SupportLifecycleSource() *SupportLifecycleSourceClient
    GetSupportLifecycles(ctx, *GetSupportLifecyclesRequest) (*GetSupportLifecyclesResponse, error)

LicenseEntitlementSource() *LicenseEntitlementSourceClient
    GetLicenseEntitlements(ctx, *GetLicenseEntitlementsRequest) (*GetLicenseEntitlementsResponse, error)
    IterateEntitlements(ctx, *GetLicenseEntitlementsRequest) *RecordIterator[*LicenseEntitlement]

VulnerabilitySource() *VulnerabilitySourceClient
    GetVulnerabilities(ctx, *GetVulnerabilitiesRequest) (*GetVulnerabilitiesResponse, error)

PolicySource() *PolicySourceClient
    EvaluatePolicies(ctx, *EvaluatePoliciesRequest) (*EvaluatePoliciesResponse, error)
```

Operation strings: `GetStats`, `Allocate`, `GetContractCommitments`, `GetBillingPeriods`,
`GetInvoiceDetails`, `ScoreRecommendations`, `Parse`, `GetSupportLifecycles`,
`GetLicenseEntitlements`, `GetVulnerabilities`, `EvaluatePolicies`.

## Iterator

```text
type PageFetchFunc[T any] func(ctx context.Context, pageToken string) (items []T, nextToken string, err error)
func NewRecordIterator[T any](ctx context.Context, initialToken string, fetch PageFetchFunc[T]) *RecordIterator[T]
func (it *RecordIterator[T]) Next() bool
func (it *RecordIterator[T]) Record() T
func (it *RecordIterator[T]) Err() error
var ErrRepeatedPageToken error
```

Nil-request iterators come back already failed. They do not dial. `Record` after a finished walk
is the zero value. The iterator is not safe for concurrent use.

## Errors a host can match

| Condition | Error text contains |
| --- | --- |
| Nil request | `request cannot be nil` |
| RPC failure | `<Operation> RPC failed` |
| Canceled RPC | `<Operation> RPC cancelled or timed out` |
| Repeated next token | `pagination safety: repeated page token` (`ErrRepeatedPageToken`) |
| Ten empty tokened pages | `pagination safety: exceeded 10 consecutive empty pages with continuation tokens` |
| Nil context | `iterator context is nil` |
| Nil iterator | `iterator is nil` |
| Nil fetch | `iterator has no fetch function` |

Plugin status remains available through `GRPCStatus` on wrapped RPC errors.
