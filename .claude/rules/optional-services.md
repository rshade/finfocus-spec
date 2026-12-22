---
paths:
  - "proto/finfocus/v1/{usage,allocation,supplemental,policy_source,cost_event,ownership}.proto"
  - "sdk/go/pluginsdk/{usage_source,allocator,supplemental,sku_price,ownership_source,policy,policy_source,cost_event,subjects,options}*.go"
  - "sdk/go/pluginsdk/invoice_dataset*.go"
  - "sdk/go/testing/{usage_source,allocation,allocator,supplemental,sku_price,ownership_source,source_conformance,policy_source,cost_event,invoice_dataset,contract_commitment}*.go"
  - "sdk/go/internal/refalloc/**"
---

# Optional Services

## Usage Source SDK Pattern (051-usage-source-getstats)

- `UsageSourceProvider` (one method, `GetStats`) is optional. `Serve` registers `UsageSourceService`
  through unexported adapters (`usage_source.go`) only when the plugin implements it, in gRPC and
  Connect mode, and adds it to the Connect health checker. Plugins embed `*BasePlugin` for the
  required cost methods.
- Inference always adds the 4 base pricing capabilities, so usage-only plugins must use
  `WithCapabilities(PLUGIN_CAPABILITY_USAGE_STATS)`; `Serve` warns otherwise (skipped for
  `PluginInfoProvider` plugins).
- Adding a capability enum value: bump `maxValidCapability`, `optionalCapabilities`,
  `legacyCapabilityNames`, and the `IsValidCapability` bounds test (`TestLegacyCapabilityMapCompleteness`
  fails until the legacy name exists).
- `sdk/go/testing` cannot import `pluginsdk` (import cycle), so `testing/usage_source.go` keeps a
  private copy of the subject keys; `pluginsdk/subjects_test.go` guards drift via `KnownSubjectKeys()`.
- `toConnectError` (`connect_errors.go`): connect-go reports any non-`*connect.Error` as `Unknown`,
  so every Connect handler must convert gRPC `status` errors with it. Both the usage adapter and
  `ConnectHandler` (all cost RPCs) do; new Connect handler methods must too.
- `ConnectHandler` implements every `CostSourceService` RPC, including `DryRun` and
  `ResolveResourceTypes`; a new RPC needs its own method there or Connect returns `Unimplemented`.

## Allocator SDK Pattern (052-allocator-allocate)

- `AllocatorProvider` (one method, `Allocate`) joins `Serve` like `UsageSourceProvider`: `Serve` builds an
  unexported `optionalServices{usage, allocator}` once and passes it to `serveGRPC`/`serveConnect`; add the
  next optional service as a field there, not as another parameter.
- Allocation rules (`ResolveCurrency`, `ValidateAllocateRequest`, `ValidateAllocateResponse`,
  `CheckConservation`) live in `sdk/go/testing/allocation.go`; `pluginsdk/allocator.go` only delegates, so
  hosts get one rule from production code. `DecodePolicy` is native to `pluginsdk/policy.go`.
- Invalid-input errors are plain errors whose type implements `GRPCStatus()` (`InvalidArgument`), so
  `Error()` has no `rpc error:` prefix and both transports report the same code. Do not use
  `status.Error` for them, and do not add `GRPCStatus` to the existing `ContractError`.
- `sdk/go/internal/refalloc` (reference allocator) imports `pluginsdk`, so only external test packages
  (`pluginsdk_test`, `testing_test`) may import it.
- `RunAllocatorConformance` is policy-agnostic: bad policies are derived from the allocator's own effective
  policy. Only the top level is probed for unknown keys: nested objects may be map fields, which accept
  any key, and the effective JSON cannot tell a map from a struct. `testing/export_test.go` exposes
  `runAllocatorScenarios` so broken-allocator tests assert specific scenario failures.

## Allocation Period and Selector Pattern (588-allocate-period-selector)

- `AllocateRequest` gains `start`/`end` (5, 6; same rule as `GetStatsRequest`, Q7) and `selector` (7);
  `AllocateResponse` echoes `start`/`end` (5, 6). `ValidateAllocateResponse` accepts a missing echo, so
  allocators built before the fields stay valid, but rejects a differing one (P8). Conformance
  (`period_echoed`) is where the echo is mandatory.
- A non-empty selector never relaxes an invariant. `refalloc` adds `PartialSelectionWarning`; hosts omit
  or label idle and cluster rows.
- Test allocators that rebuild `AllocateRequest` field by field drop new fields. Clone with
  `proto.CloneOf(req)` and override only what changes (see `mapFieldAllocator`).

## Supplemental Dataset Pattern (544-supplemental-contract-commitments)

- `SupplementalDatasetService` (`supplemental.proto`) serves FOCUS supplemental datasets.
  `ContractCommitmentProvider` maps to `PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS = 16`
  (`supports_contract_commitments`). Invoice RPCs share that service (see 547). The combined
  adapter returns `Unimplemented` for a provider the plugin lacks, and the service registers when
  either provider exists.
- `optionalServices` now has `registerConnect` and `healthServiceNames` (added to keep
  `serveConnect` under funlen); add the next optional service there, not inline.
- Rules live in `sdk/go/testing/supplemental.go`; `pluginsdk/supplemental.go` delegates, and
  `ContractCommitmentBuilder.Build` calls `ValidateContractCommitmentBase` (the pre-1.4 rules, unprefixed messages,
  NaN/Inf rejection). `BuildFocus14`, the mock source, and conformance call `ValidateContractCommitment`.
  Request/response errors use the 052 `invalidArgumentError` with a sentinel prefix.
- No "return all" mode: `page_size` 0 means 50, above 1000 clamps, negative is InvalidArgument;
  `total_count` is exact. Window matching is overlap on `[start, end)` using the commitment period,
  falling back to the contract period; unset bounds are open.
- `ValidateGetContractCommitmentsResponse` is 0 allocs up to 64 records (pairwise duplicate check)
  and uses a map above; `TestContractCommitmentValidatorsAllocationFree` guards it.
- The reference producer is `MockContractCommitmentSource`, not a `MockPlugin` method, so
  `MockPlugin`'s inferred capabilities do not change. No startup warning for commitment providers
  (they are normally also cost sources).

## Invoice Dataset RPC Pattern (547-invoice-dataset-rpcs)

- `GetBillingPeriods` and `GetInvoiceDetails` are on the existing `SupplementalDatasetService`.
  One provider, `InvoiceDatasetProvider`, implements both. `PLUGIN_CAPABILITY_INVOICE_DATA = 17`,
  legacy `supports_invoice_data`. `Serve` registers the service when `ContractCommitmentProvider`
  or `InvoiceDatasetProvider` is present and lists it once in the Connect health checker. The RPC
  whose provider is nil returns `codes.Unimplemented` on gRPC and Connect (`toConnectError`), with
  no `rpc error:` prefix. The other RPC still serves.
- Request, page, and token rules are shared with commitments through `validateDatasetRequest` and
  `paginateRecords` in `sdk/go/testing/supplemental.go`. Billing-period overlap uses
  `timestampBefore` / `timestampAfter` (seconds, then nanos). A period that ends exactly at the
  window start does not match. A token past the match count is an empty page; a token that does
  not decode to a non-negative offset is `InvalidArgument`. Uniqueness is
  `(invoice_issuer_name, billing_period_start)` for periods (seconds and nanos; a different end is
  still a duplicate) and `invoice_detail_id` for lines. Response validators stay 0 allocs up to 64
  records. The missing-provider message is `method <RpcName> not implemented`.
  `WithCapabilities` replaces discovery only.
- `MockInvoiceDatasetSource` is a separate type, so `MockPlugin` capabilities do not change.
  `RunInvoiceDatasetConformance` covers both RPCs over bufconn. The TypeScript client methods are
  `getBillingPeriods` / `billingPeriods` and `getInvoiceDetails` / `invoiceDetails`. Iterators
  default only a missing or zero page size, and stop on a repeated page token before yielding
  that page.
- Do not add Correction Handling or Delivery Handling fields. Do not change `GetContractCommitments`
  request or response fields. Do not add a second service.

## Policy Source Pattern (613-policy-source-service, issue 707)

- Policy and ownership lookups share `descriptorSourceScenarios` for descriptor batches.
  Product lookups use `runSourceConformance`.
- A rejection scenario must judge the RPC error alone. A response validator also returns `InvalidArgument`, so
  mixing the two passes a plugin that accepts a bad request (`TestDescriptorConformanceRequiresRPCRejection`).
- A request needs a non-empty `provider` and `resource_type`, but the provider value is free (no provider
  vocabulary).
- A production validator in `testing` must use `internal/descriptorlimits` (the limits of
  `pluginsdk.ValidateResourceDescriptor`, 256 tags), not the contract `ValidateResourceDescriptor` (50 tags,
  fixed provider list), or one valid resource fails a whole batch.
- `findDuplicate` returns `(repeat, first)`, in that order.
- Adding capability N: also move the "just above max" cases in `conformance_test.go` and
  `parse_info_test.go`, and the `AllPluginCapabilities` count in `registry/domain_test.go`.

## SKU Price Pattern (766-sku-prices, issue 768)

- `SupplementalDatasetService.GetSkuPrices` (capability 28) serves a subset of the FOCUS 1.5 Preview SKU Price
  dataset. Later FOCUS renames are follow-up work. Guide: `docs/sku-prices.md`.
- A row is unique by partition, provider, SKU price ID, contract ID, effective start, pricing currency, and unit
  price type. `skuPriceKeyOf` is the one key: the page validator and the conformance walk both use it. An unset
  effective start differs from the Unix epoch.
- Page tokens are bound to partition, window, and page size through `paginateScopedRecords`.

## Ownership Source Pattern (765-ownership-source)

- `OwnershipSourceService` (capability 27) resolves tags and ownership chains for 1 to 100 descriptors without
  prices. `AllocationRow.lineage` (10) carries reported ancestry; parents are never inferred. Guide:
  `docs/ownership-source.md`.
