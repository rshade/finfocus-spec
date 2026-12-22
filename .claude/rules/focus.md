---
paths:
  - "proto/finfocus/v1/focus.proto"
  - "sdk/go/pluginsdk/focus*.go"
  - "sdk/go/pluginsdk/contract_*.go"
  - "sdk/go/pluginsdk/*invoice*.go"
  - "sdk/go/pluginsdk/billing_period_builder.go"
  - "sdk/go/pluginsdk/dry_run*.go"
  - "sdk/go/pluginsdk/pricing_currency.go"
  - "sdk/go/testing/*focus1*.go"
  - "sdk/go/testing/commitment_*.go"
  - "sdk/go/testing/pricing_currency*.go"
  - "sdk/go/jsonld/**"
  - "sdk/go/focus15_columns_test.go"
  - "docs/focus-columns.md"
---

# FOCUS Columns and Datasets

## FOCUS 1.3

- Deprecated fields: `provider_name` becomes `service_provider_name` (`WithServiceProvider`), `publisher` becomes
  `host_provider_name` (`WithHostProvider`). Setting both old and new logs a zerolog warning.
- `AllocatedMethodId` requires `AllocatedResourceId`; `Build()` fails fast.
- `ContractApplied` is an opaque reference and is not checked against the commitment dataset.
- Builder methods return the builder. Setters stay at 0 allocs/op; tag setters copy the map (about 130 ns).

## FOCUS 1.4 Cost and Usage Pattern (055-focus-14-cost-usage-columns)

- `FocusCostRecord` fields 67 (`invoice_detail_id`) and 68 (`commitment_program_eligibility_details`)
  are FOCUS 1.4; 69-72 are FOCUS 1.5 (see the 612 pattern) and 73-80 stay reserved by comment. Fields 1 and 55 stay
  (deprecated) until a v2 package; `invoice_issuer` (40) carries FOCUS 1.4 `InvoiceIssuerName`.
- The mandatory provider rule accepts `service_provider_name` or `provider_name`; when both are empty
  the error keeps `FieldName "provider_name"` so hosts matching on it keep working.
- `validateFocus14Rules` runs after the 1.3 rules. The eligibility JSON check is `json.Valid([]byte(s))`,
  which costs 1 alloc/op only when that field is set; records without it stay 0 allocs/op. A zero-copy
  `unsafe` view was rejected in review to keep `unsafe` out of the SDK.
- `testing/focus14_conformance_test.go` asserts `FocusFieldNames()` equals the `FocusCostRecord`
  descriptor's fields and the mock's default dry-run mappings; a new proto field fails it until both
  `dry_run.go` and `mock_plugin.go` list it.

## FOCUS 1.4 Contract Commitment Pattern (545-focus-14-contract-commitment)

- `ContractCommitment` fields 13-29 are the FOCUS 1.4 columns. Field 30 is the 1.3
  `contract_commitment_description` gap. Applicability stays a JSON string.
- `optional double` is used for discount percentage, upfront percentage, and pricing-currency cost.
  Generated Go has no `Has*` method: presence is a non-nil pointer. Zero is present, nil is null.
  The JSON-LD serializer writes that key when the pointer is set, including zero, and omits a nil pointer.
- `billing_currency` is required for SPEND and may be empty for USAGE. `WithBaselineTerms` fills the
  1.4 columns that do not allow nulls so existing builders can opt into a valid record.
- `ContractCommitmentBuilder.Build` enforces only `ValidateContractCommitmentBase` (the pre-1.4 rules), so
  chains written against v0.6.2 still build. `BuildFocus14`, the mock source, and conformance use
  `ValidateContractCommitment`, which adds the 1.4 rules. Do not make `Build` stricter: that broke callers.
- `ValidateContractCommitment` enforces the per-record 1.4 rules and stays 0 allocs/op on valid input.
  The JSON object scan does not call `encoding/json`. Cross-row lifecycle rules are out of scope.
- `WithContractApplied` is deprecated and still stores a bare ID. `FormatContractApplied` emits the
  FOCUS 1.4 object. Keys are `ContractId` and `ContractCommitmentId`. An element needs a cost, or a
  quantity with a unit; zero is present, and both metrics may be set. Seven
  `IsValidContractCommitment*` helpers are 0 allocs/op.
- Spec number 545 follows the highest `specs/` prefix (`544-supplemental-contract-commitments`), not 057.

## FOCUS 1.4 Billing Period and Invoice Detail Pattern (546-focus-14-billing-invoice)

- `BillingPeriod` (fields 1-6) and `InvoiceDetail` (fields 1-23) live in `focus.proto`. Two enums:
  `FocusBillingPeriodStatus` (OPEN, CLOSED) and `FocusInvoiceIssueStatus` (OPEN, ISSUED, VOIDED).
  Charge category reuses `FocusChargeCategory`. REFUND and UNSPECIFIED fail invoice validation.
- Issue 546 added the messages, builders, and per-record validators only. The RPCs are spec 547.
- `payment_currency_billed_cost` is the only `optional double`. Presence is a non-nil pointer.
  Zero is present (`proto.Float64`); nil is absent. The currency and that cost are all-or-nothing.
  The lineage id is separate: when it is set and the cost is non-zero, it must equal
  `invoice_detail_id`. A zero cost does not require that match.
- Grain is `map<string,string>` (the 026 Tags decision). FOCUS keys are the nine property names
  (`ContractId`, `RegionId`, `ResourceId`, `ResourceType`, `ServiceName`, `SkuId`, `SkuMeter`,
  `SkuPriceId`, `SubAccountId`). Custom keys start with `x_` and are longer than `x_`.
  `extended_columns` uses the same prefix. Values are decimal strings, scanned without `strconv`
  so a valid record stays 0 allocs/op. Empty maps mean null.
- `ValidateBillingPeriod` and `ValidateInvoiceDetail` live in `sdk/go/testing/invoice_focus14.go`.
  Builders delegate. Errors wrap `ErrInvalidBillingPeriod` or `ErrInvalidInvoiceDetail` through
  `invalidArgumentError` and name the column. The message is not prefixed with the sentinel text.
  Mandatory timestamps are compared by seconds and nanos, not `AsTime`.
- Simple setters (`WithInvoiceIssuerName`, `WithBilledCost`, `WithChargeCategory`) and
  `IsValidBillingPeriodStatus` / `IsValidInvoiceIssueStatus` are 0 allocs/op. Timestamp setters
  and map copies allocate. The TypeScript builders clone and do not repeat the Go rules.
- JSON-LD writes `billedCost` even when it is 0. `paymentCurrencyBilledCost` is written when the
  pointer is set, including 0, and omitted when nil. Document ids are private hashes.
  `IDGenerator` is unchanged.

## FOCUS 1.5 Cost and Usage Pattern (612-focus-15-cost-usage-columns, issue 704)

- `FocusCostRecord` fields 69 to 72 are FOCUS 1.5 (`allocated_service_name`, `principal_id`,
  `credential_id`, `requester_details`); 73 to 80 stay held by comment. The README badge covers FOCUS 1.5
  Cost and Usage. See `docs/sku-prices.md` for the SKU Price subset.
- `allocated_service_name` requires `allocated_method_id`, but not the reverse, so FOCUS 1.3 allocation
  records stay valid. `principal_id` or `credential_id` requires `requester_details`.
- `requester_details` is checked against the FOCUS RequesterDetailsObject schema in `pluginsdk/focus15_rules.go`
  with `encoding/json` (about 35 allocs/op, only when set). It yields one error per column; reasons name the
  entry index and rule, `ActualValue` stays empty, and the text never quotes the value (personal data). Property
  checks finish before a reason is chosen, so map order cannot change it. `hasFocus15Columns` is the one guard;
  records without the columns stay 0 allocs/op (`TestValidateFocusRecord_Focus15Allocs`).
- `validateCostAndUsageColumnRules` runs the 1.4 then 1.5 rules from `validateBusinessRulesWithOptions`. A
  separate 1.5 block there pushed that function past gocognit 20.
- JSON-LD writes `requesterDetailsHash` (`sha256:` plus hex) unless `WithRawRequesterDetails(true)`; the hash has
  no `focus:` vocabulary term. The `CredentialID` vocabulary constant needs a gosec G101 nolint.
- `IsValidPricingCurrency` (`sdk/go/testing/pricing_currency.go`, `pluginsdk` delegates): an active ISO 4217 code,
  or any non-empty value that is not a case variant of one (`Credits`, `ZZZ` pass; `usd` fails). Retired codes
  such as `DEM` count as consumption currencies. `billing_currency` stays ISO only.
- The FOCUS 1.5 duration rule (no Quarter, largest whole unit: 60 Minutes, 24 Hours, 7 Days, 12 Months are
  rejected; Days never convert to Months) lives in `validDurationType`, which only the strict path
  (`ValidateContractCommitment`, `BuildFocus14`) calls. `hoursPerDay` is shared with `contract.go`.
- FOCUS 1.5 sources: `gh api repos/FinOps-Open-Cost-and-Usage-Spec/FOCUS_Spec/contents/<path>?ref=v1.5`
  (columns under `specification/datasets/cost_and_usage/columns/`, conditions under
  `specification/operating_model_conditions/`).
