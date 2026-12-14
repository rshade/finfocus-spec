# Research: FOCUS 1.5 Cost and Usage Columns and Gap Decisions

Sources: FOCUS specification repository at tag `v1.5` (column pages under
`specification/datasets/cost_and_usage/columns/`, `requesterdetailsobjectschema.json`,
`attributes/currency_format.md`, `attributes/unit_format.md`, contract commitment
`contractcommitmentdurationtype.md` at `v1.4` and `v1.5`), and this repository at `origin/main`
(99e2a9a).

## R1. Field numbers

- **Decision**: `allocated_service_name = 69`, `principal_id = 70`, `credential_id = 71`,
  `requester_details = 72`, all `string`. The held-range comment becomes 73 to 80.
- **Rationale**: 69 to 80 were held by comment for 1.4.x or 1.5 columns (`focus.proto`). Order follows
  the issue's list. `requester_details` is JSON text, like `allocated_method_details` (62) and
  `commitment_program_eligibility_details` (68).
- **Alternatives**: a structured message for requester details. Rejected: every other FOCUS JSON
  column is text, and a message would fix the schema's custom `x_` properties into proto.

## R2. Where the record rules live

- **Decision**: new `pluginsdk/focus15_rules.go` with `validateFocus15Rules`, called from
  `validateBusinessRulesWithOptions` next to `validateFocus14Rules`, behind one guard: any of the four
  fields non-empty.
- **Rationale**: cost-record rules already live in `pluginsdk` (055). The guard keeps records without
  the columns on the existing path (four length checks, no call).
- **Alternatives**: `sdk/go/testing`. Rejected: no FOCUS cost-record rule lives there today.

## R3. Requester details parsing

- **Decision**: decode with `encoding/json` into `[]map[string]json.RawMessage`, then check each entry
  against the FOCUS schema and the column rules. Only records that set the field pay the allocation.
- **Rationale**: the rules need decoded key strings (JSON escapes such as `Principal` decode to
  `Principal`) and per-entry uniqueness. An allocation-free scanner that also decodes escapes and
  compares keys would roughly double the existing JSON scanner for a column few records carry.
- **Alternatives**: the allocation-free scanner in `sdk/go/testing/commitment_focus14.go`. Rejected
  for the reason above; records without the column stay at 0 allocs/op either way (SC-001).
- **Notes**: `null` decodes to an empty slice and fails `minItems`. Duplicate member names inside one
  entry follow `encoding/json` (last wins), as JSON Schema validators commonly do.

## R4. Requester details error text

- **Decision**: errors use `NewValidationErrorWithCause` with field `requester_details`, an empty
  value, and fixed reasons (for example "entry 2: key must be Principal, Credential, or x_ PascalCase").
  Reasons name the entry index and the rule, never a key or value from the input.
- **Rationale**: FR-008. Even a custom key could carry personal data.

## R5. Pricing currency rule

- **Decision**: `plugintesting.IsValidPricingCurrency(code string) bool`: true when `code` is a valid
  ISO 4217 code; false when `code` is empty or is a three-byte string whose ASCII upper-case form is
  a valid ISO 4217 code; true otherwise. `pluginsdk.IsValidPricingCurrency` delegates. The cost record
  check and `validatePricingCurrency` (strict commitment path) both use it. `billing_currency` keeps
  `currency.IsValid`.
- **Rationale**: owner decision for item 3. ISO 4217 codes are exactly three letters, so only
  three-byte strings can be case variants. The upper-casing uses a stack array, so the check stays
  allocation-free.
- **Alternatives**: any non-empty string (owner rejected: typos pass); ISO only (owner rejected).
- **Deferred**: values with surrounding whitespace (for example `" USD"`) are accepted as consumption
  currencies under this rule. Rejecting them is a possible later tightening; it is not part of the
  owner's decision.

## R6. Strict duration rule

- **Decision**: change `validDurationType` (only the strict path calls it) to drop Quarter(s) and to
  reject a value whose number is a multiple of the next larger unit's size: Minutes by 60, Hours by
  24, Days by 7, Months by 12. Weeks and Years have no larger unit in this rule. The divisibility
  check streams the digits, so numbers of any length work without overflow.
- **Rationale**: owner decision for item 5. FOCUS 1.5 says "largest time-based unit defined by
  UnitFormat that expresses the duration as a whole number" and lists Year, Month, Week, Day, Hour,
  Minute, Second; the duration column allows Minute through Year. Days are not converted to Months
  or Weeks to Months, because those are not whole-number conversions.
- **Verified**: FOCUS 1.4's duration page listed Quarter(s) in its allowed values; 1.5 refers to
  UnitFormat, which has no Quarter. The base path (`ValidateContractCommitmentBase`) never checked the
  duration, so it is unchanged by construction.
- **Fixtures**: every duration value in `sdk/go`, `sdk/typescript`, and `examples` is `1 Year` or
  `3 Years`, both valid under the new rule.

## R7. JSON-LD requester details

- **Decision**: by default the serializer writes `requesterDetailsHash` = `"sha256:" + hex(SHA-256 of
  the raw text)` and omits `requesterDetails`. `SerializerOptions.IncludeRawRequesterDetails` (set
  with `WithRawRequesterDetails(true)`) writes `requesterDetails` with the raw text and no hash.
  `allocatedServiceName`, `principalId`, and `credentialId` are written as plain strings.
- **Rationale**: owner answer "1 & 3": hash by default, raw on explicit opt-in. A separate key keeps a
  hash from being mistaken for requester JSON. The digest is unkeyed so exports from different runs
  can be joined; the docs state that it is a pseudonym, not anonymization (FR-016).
- **Alternatives**: a keyed digest with a caller secret (deferred, spec Assumptions); omitting the
  column by default (owner chose the hash).
- **Notes**: the JSON-LD context defines prefixes only, so document keys are plain terms, as for every
  existing column. `requesterDetailsHash` is an SDK term, not a FOCUS term, so it gets no `focus:`
  vocabulary constant.

## R8. Dry-run and parity

- **Decision**: add the four names to `focusFieldNames` (`pluginsdk/dry_run.go`) and to the mock's
  default mappings (`testing/mock_plugin.go`). `TestFocus14_FieldNamesMatchProto` and
  `TestFocus14_MockDryRunFieldParity` in `focus14_conformance_test.go` fail until both lists match the
  descriptor, which is the test-first gate for the proto change.

## R9. TypeScript

- **Decision**: `withAllocatedServiceName`, `withPrincipalId`, `withCredentialId` reject an empty
  string, like `withInvoiceDetailId`. `withRequesterDetails` rejects text that does not parse to a JSON
  array, like `withCommitmentProgramEligibilityDetails` does for objects. The full rule set stays in Go.

## R10. Item decisions

| Item | Decision | Reason |
| --- | --- | --- |
| 1. Four 1.5 columns | Add | Owner comment, 2026-12-13 |
| 2. SKU Price dataset, SkuPriceDetails AI properties | Defer | Preview dataset; the properties are keys inside `sku_price_details` text and need no field |
| 3. Consumption currency | Add (validator change) | Owner decision, R5 |
| 4. Bare Metal subcategory | Document | `service_subcategory` is free text; no closed list exists in either SDK (checked with grep) |
| 5. Duration type | Add (strict path only) | Owner decision, R6 |
| 6. List and contracted redefinition | Document | Changes each plugin's mapping, not the contract |
| 7. Operating-model conditions | Document | Update the two inline 1.4 triggers (fields 67, 68) and name conditions on the new columns; nothing reads the requirements model |
| 8. Tag keys match the source | Document | Rule for plugin mappings that rewrite keys |
| 9. Cached tokens in ConsumedQuantity | Document | Relevant only to token-metering plugins |
| 1.3 Recency, Dataset Instance | Defer | Dataset-level metadata; out of scope in spec 026 |
| 1.4 dataset attributes | Defer | Generator behavior, not columns; out of scope in #540 |
| README FOCUS badge | Keep at 1.4 | SKU Price dataset deferred |
