# Feature Specification: FOCUS 1.5 Cost and Usage Columns and Gap Decisions

**Feature Branch**: `612-focus-15-cost-usage-columns`

**Created**: 2026-12-13

**Status**: Implemented

**Input**: Issue #704, "docs(proto): track FOCUS 1.5 and the open FOCUS 1.3 and 1.4 gaps in focus.proto",
as amended by the owner's scope-change comment of 2026-12-13 and the owner's answers of 2026-12-14.
FOCUS 1.5 was tagged on 2026-12-03. Closes #704.

## Clarifications

### Session 2026-12-14

- Q: Item 1 scope. → A: Owner comment: add all four FOCUS 1.5 Cost and Usage columns now, in the held
  field numbers, without waiting for a plugin to emit them. For FOCUS columns, the spec leads and
  plugins follow.
- Q: Item 3, a consumption currency in `PricingCurrency`. → A: Accept a valid ISO 4217 code, or a
  non-empty value that is not an ISO 4217 code. A value that differs from an ISO 4217 code only in
  letter case (for example `usd`) is still rejected. `BillingCurrency` stays ISO 4217 only.
- Q: Item 5, the 1.5 `ContractCommitmentDurationType` rule. → A: Enforce it only on the strict
  contract commitment path (the FOCUS 1.4 build and the full validator, which the reference producer
  and conformance use). The base path keeps today's rules.
- Q: Item 1, how hosts and the SDK treat `RequesterDetails`. → A: "1 & 3": it is personal data that
  hosts must not print or log by default, and the SDK never logs it. Linked-data export writes a hash
  of the value by default, and the caller can opt in to export the raw value.

A separate `/speckit-clarify` pass was not required: the owner answered every open decision above.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Emit the FOCUS 1.5 requester and allocation columns (Priority: P1)

A plugin author whose billing source records who made each request, or which service received an
allocated cost, fills in the four FOCUS 1.5 Cost and Usage columns: Allocated Service Name,
Principal ID, Credential ID, and Requester Details. A host reads them from the cost record.

**Why this priority**: The issue's owner decided that the contract adds FOCUS columns first so that
plugins can follow. Without the fields, no plugin can emit 1.5 requester attribution.

**Independent Test**: Build a cost record with all four columns set to valid values, validate it, send
it through a test plugin, and read the same values on the host side.

**Acceptance Scenarios**:

1. **Given** a cost record with an allocation method, an allocated service name, a principal ID, a
   credential ID, and requester details with `Principal` and `Credential` entries, **When** it is
   validated, **Then** it passes.
2. **Given** a cost record with none of the four columns, **When** it is validated, **Then** it passes
   exactly as it does today.
3. **Given** a cost record that sets an allocated service name and no allocation method, **When** it
   is validated, **Then** it fails with an error that names `allocated_service_name`.
4. **Given** a FOCUS 1.3 allocation record with an allocation method and no allocated service name,
   **When** it is validated, **Then** it still passes.
5. **Given** a plugin's dry-run answer, **When** a host lists the FOCUS field names, **Then** the list
   includes the four new names.

---

### User Story 2 - Reject malformed requester details (Priority: P1)

A host trusts that `RequesterDetails`, when present, matches the FOCUS 1.5 Requester Details object
and agrees with the principal and credential IDs on the same record.

**Why this priority**: Requester Details is structured JSON in a text column. Malformed values would
otherwise reach every host that parses them.

**Independent Test**: Validate records that each break one Requester Details rule, and check that each
fails with an error that names `requester_details`.

**Acceptance Scenarios**:

1. **Given** a principal ID and no requester details, **When** the record is validated, **Then** it
   fails.
2. **Given** a `Principal` entry and no principal ID, or a `Credential` entry and no credential ID,
   **When** the record is validated, **Then** it fails.
3. **Given** requester details that are not a JSON array, an empty array, an entry without `key` or
   `value`, an entry with another member, a repeated key, a key outside `Principal`, `Credential`, and
   the `x_` PascalCase pattern, an empty value object, a non-string `Type`, `Name`, or `Email`, or a
   value property outside those three and the `x_` PascalCase pattern, **When** the record is
   validated, **Then** it fails.
4. **Given** requester details with only custom `x_` entries and no principal or credential ID,
   **When** the record is validated, **Then** it passes.

---

### User Story 3 - Keep requester details out of logs and plain exports (Priority: P1)

An operator exports cost records as linked data. Requester details can hold a person's name and email
address, so the export carries a hash by default, and the raw value only when the operator asks.

**Why this priority**: The owner required a redaction decision before any host prints or logs
records. The SDK's own export path is where that decision takes effect.

**Independent Test**: Export a record with requester details under the default options and check that
the output holds a hash and not the name or email. Export again with the opt-in and check that the raw
value appears.

**Acceptance Scenarios**:

1. **Given** a record with requester details, **When** it is exported with default options, **Then**
   the output holds a hash of the value and no part of the raw value.
2. **Given** the same record twice, **When** both are exported with default options, **Then** the two
   hashes are equal, so byte-identical values match across exports.
3. **Given** the opt-in to raw requester details, **When** the record is exported, **Then** the raw
   value appears.
4. **Given** a record with a principal ID and a credential ID, **When** it is exported with default
   options, **Then** both IDs appear unchanged.
5. **Given** a record that fails validation because of its requester details, **When** the SDK reports
   the error, **Then** the error text does not quote the requester details value.

---

### User Story 4 - Price in a consumption currency (Priority: P1)

A plugin for a service that prices in platform credits sets `pricing_currency` to the credit's name, as
FOCUS 1.5 allows, and the record passes validation.

**Why this priority**: Today such a record fails conformance, which blocks plugins for credit-priced
services from passing the SDK's checks.

**Independent Test**: Validate cost records and contract commitments whose pricing currency is a credit
name, an ISO 4217 code, and a lowercase ISO code.

**Acceptance Scenarios**:

1. **Given** a pricing currency of `Credits`, **When** a cost record or a contract commitment is
   validated, **Then** it passes.
2. **Given** a pricing currency of `usd`, **When** it is validated, **Then** it fails.
3. **Given** a billing currency of `Credits`, **When** it is validated, **Then** it fails.

---

### User Story 5 - Apply the FOCUS 1.5 commitment duration rule on the strict path (Priority: P2)

A plugin that builds contract commitments through the strict path gets the FOCUS 1.5 duration rule:
the largest whole time unit, and no Quarter. A plugin on the base path sees no change.

**Why this priority**: The owner chose to tighten the rule where producers have opted into the newest
FOCUS checks, without breaking producers that use the base path.

**Independent Test**: Validate durations such as `1 Year`, `12 Months`, `3 Months`, `1 Quarter`, and
`7 Days` on both paths.

**Acceptance Scenarios**:

1. **Given** `12 Months`, `1 Quarter`, `7 Days`, `24 Hours`, or `60 Minutes`, **When** the commitment
   is validated on the strict path, **Then** it fails.
2. **Given** `1 Year`, `3 Months`, `18 Months`, `2 Weeks`, or `10 Days`, **When** it is validated on
   the strict path, **Then** it passes.
3. **Given** any duration that passes today, **When** it is validated on the base path, **Then** it
   still passes.

---

### User Story 6 - Know the FOCUS 1.5 status of every open gap (Priority: P2)

A maintainer or plugin author reading the contract can see, for each FOCUS 1.5 change and each open
FOCUS 1.3 and 1.4 gap from the issue, whether it was added, documented, or deferred, and why.

**Why this priority**: The issue exists to make each gap an explicit decision rather than an
oversight.

**Independent Test**: Walk the issue's checklist and find a decision and a reason for each item in
this spec, and the matching wording in the contract comments or the docs.

**Acceptance Scenarios**:

1. **Given** issue items 1 to 9 and the 1.3 and 1.4 gaps, **When** a reader looks each one up,
   **Then** the spec records add, document, or defer with a reason.
2. **Given** a contract comment that quotes a FOCUS 1.4 presence trigger or rule that 1.5 changed,
   **When** a reader opens it, **Then** it states the 1.5 wording.

---

### Edge Cases

- An allocated service name set together with an allocation method passes; the reverse rule (a
  service name is required whenever an allocation method is set) is documented but not enforced.
- Requester details with whitespace around JSON tokens are valid JSON and pass.
- Requester details with a `Principal` entry whose value holds only `Type` pass, because 1.5 says the
  value can hold `Type` alone.
- A principal ID with no credential ID needs requester details, but no `Credential` entry.
- Custom value properties may hold a string, number, boolean, object, or array, but not null.
- A pricing currency that is three uppercase letters but not an ISO 4217 code is accepted as a
  consumption currency.
- An empty pricing currency stays valid on cost records, as today.
- On the strict path, `2 Years` passes, `24 Months` fails, and `13 Months` passes.
- On the strict path, `1 Week` passes and `14 Days` fails, because 1.5 adds Week to the units and the
  largest whole unit applies.
- Hashing the same requester details twice gives the same hash, and different values give different
  hashes.

## Requirements *(mandatory)*

### Functional Requirements

#### FOCUS 1.5 columns (issue item 1)

- **FR-001**: The cost record MUST carry four new optional text columns: Allocated Service Name,
  Principal ID, Credential ID, and Requester Details, in field numbers 69 to 72. The held range comment
  MUST move to 73 to 80 and stay a comment, not a reserved statement.
- **FR-002**: Each new column's contract comment MUST give its FOCUS 1.5 definition, its feature
  level (conditional), and the operating-model condition under which it is present.
- **FR-003**: Validation MUST reject a record whose allocated service name is set while its allocation
  method ID is empty. Validation MUST NOT reject a record whose allocation method ID is set while its
  allocated service name is empty, so existing FOCUS 1.3 allocation records stay valid. The contract
  comment MUST state that FOCUS 1.5 requires the name whenever the method is set.
- **FR-004**: The contract comments for Principal ID and Credential ID MUST state that the value is an
  identifier, never a secret that authenticates a request. The SDK does not attempt to detect secrets.
- **FR-005**: When requester details are set, validation MUST enforce the FOCUS 1.5 Requester Details
  object schema: a JSON array with at least one entry; each entry an object with exactly the members
  `key` and `value`; `key` one of `Principal`, `Credential`, or a custom key matching
  `x_` followed by an uppercase letter and letters or digits; `value` an object with at least one
  property; `Type`, `Name`, and `Email` strings when present; any other value property a custom
  `x_` PascalCase name with a non-null value.
- **FR-006**: Validation MUST reject requester details whose keys repeat, a `Principal` entry when
  the principal ID is empty, and a `Credential` entry when the credential ID is empty.
- **FR-007**: Validation MUST reject a record whose principal ID or credential ID is set while its
  requester details are empty.
- **FR-008**: Validation errors MUST name the failing column (`allocated_service_name` or
  `requester_details`) and MUST NOT quote the requester details value.
- **FR-009**: The record builder MUST offer a setter for each new column. Setters do not validate;
  the build step does.
- **FR-010**: The FOCUS field name list used for dry-run answers, and the reference plugin's default
  dry-run mappings, MUST include the four new names, and the existing parity check between that list
  and the record's fields MUST pass.
- **FR-011**: The TypeScript record builder MUST offer the same four setters.

#### Requester details privacy (issue item 1, owner decision)

- **FR-012**: The Requester Details contract comment MUST state that the value can identify a person
  and that hosts MUST NOT print or log it by default.
- **FR-013**: The SDK MUST NOT write requester details to any log.
- **FR-014**: Linked-data export MUST write a hash of the requester details by default, never the raw
  value. The hash MUST be deterministic, so equal values give equal hashes.
- **FR-015**: Linked-data export MUST offer an explicit opt-in that writes the raw requester details
  value instead of the hash. Principal ID, Credential ID, and Allocated Service Name MUST be exported as
  plain values in both modes.
- **FR-016**: The documentation MUST state that the default hash is a pseudonym, not anonymization: a
  reader who can guess the value (for example a known email address) can confirm it.

#### Consumption currency (issue item 3, owner decision)

- **FR-017**: Every validator that checks a pricing currency, on cost records and on contract
  commitments, MUST accept a valid ISO 4217 code or a non-empty value that is not an ISO 4217 code, and
  MUST reject a value that equals an ISO 4217 code when compared without regard to letter case but is
  not that code exactly.
- **FR-018**: Billing currency validation MUST stay ISO 4217 only.
- **FR-019**: The pricing currency contract comments MUST state the FOCUS 1.5 national-or-consumption
  rule, and that a plugin MUST document how to tell whether its values are national currencies.

#### Commitment duration (issue item 5, owner decision)

- **FR-020**: The strict contract commitment path MUST reject a duration whose unit is Quarter or
  Quarters, and a duration that a larger allowed unit expresses as a whole number. The allowed units
  are Minute, Hour, Day, Week, Month, and Year (singular or plural). Conversions used: 60 Minutes to
  an Hour, 24 Hours to a Day, 7 Days to a Week, 12 Months to a Year. Days are not converted to Months,
  and Weeks are not converted to Months.
- **FR-021**: The base contract commitment path MUST keep accepting every duration it accepts today.
- **FR-022**: The duration contract comment MUST state the FOCUS 1.5 rule and which SDK path enforces
  it.

#### Documented and deferred items

- **FR-023**: The contract comments MUST document, without new fields: item 4 (Service Subcategory
  gains Bare Metal under Compute; the column is free text), item 6 (list and contracted cost and unit
  prices are defined around negotiated pricing terms), item 8 (Tags and Allocated Tags user-defined keys
  match the keys at the tag source, with or without a scheme prefix), and item 9 (Consumed Quantity
  excludes cached tokens counted on another row).
- **FR-024**: Contract comments that quote a FOCUS 1.4 inline presence trigger MUST name the FOCUS 1.5
  operating-model condition instead (item 7). The column reference documentation MUST note that the
  FOCUS requirements model renamed `ApplicabilityCriteria` to `Conditions`, and that nothing in this
  repository reads it.
- **FR-025**: The spec MUST record these deferrals with reasons, and the column reference documentation
  MUST list them: item 2 (the SKU Price dataset is a preview dataset; the AI model and token properties
  are keys inside the existing SKU price details text and need no field); FOCUS 1.3 Recency and Dataset
  Instance metadata (dataset-level, not record-level; out of scope in spec 026); FOCUS 1.4 Correction,
  Completeness, Configuration, Delivery, Custom Column, and FOCUS Column Handling attributes (they
  describe data generator behavior, not columns; out of scope in #540).
- **FR-026**: The repository's advertised FOCUS version MUST NOT move to 1.5, because the SKU Price
  dataset is deferred.

#### Documentation and compatibility

- **FR-027**: The plugin SDK documentation and the FOCUS column reference MUST describe the four
  columns, the requester details rules and privacy behavior, the consumption currency rule, and the
  strict-path duration rule.
- **FR-028**: The change MUST be backward compatible on the wire: existing fields, numbers, and names
  are unchanged.

### Key Entities

- **Allocated Service Name**: display name of the service that receives cost in a data
  generator-calculated split cost allocation. Set only with an allocation method.
- **Principal ID**: opaque identifier of the principal granted access, such as a user or service
  account.
- **Credential ID**: opaque identifier of the credential presented on the request, such as an API key
  ID. Never the key itself.
- **Requester Details**: JSON array of `{key, value}` entries describing the principal, the credential,
  and custom requester levels. Personal data.
- **Consumption currency**: a non-national currency, such as platform credits, that FOCUS 1.5 allows
  in Pricing Currency.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A record with all four new columns set validly passes validation, and a record without
  them passes exactly as before, with no change in its validation cost: zero allocations per
  validation on the existing benchmarks.
- **SC-002**: Each Requester Details rule in FR-005 to FR-007 has at least one rejected example, and
  each error names the failing column without quoting the value.
- **SC-003**: In default export mode, no requester details name or email from the test fixtures
  appears in exported output.
- **SC-004**: Every FOCUS 1.3 and 1.4 example and test fixture in the repository that passes today
  still passes, except the cases the owner's decisions change on purpose: a non-ISO pricing currency
  that was rejected is now accepted, and strict-path commitments with durations that FR-020 rejects
  now fail. The plan lists each such case.
- **SC-005**: Each of issue items 1 to 9 and the two dataset-attribute gaps has exactly one recorded
  decision (add, document, or defer) with a reason.
- **SC-006**: The wire-compatibility check against the main branch passes.

## Assumptions

- FOCUS 1.5 (tagged 2026-12-03) is the reference. Column pages, the Requester Details object schema,
  CurrencyFormat, and UnitFormat were read from the FOCUS specification repository at tag v1.5.
- Hosts and plugins in the ecosystem have not yet adopted these columns, so the new validation rules
  break no producer.
- The default hash is an unkeyed digest. A keyed digest (with a caller secret) is a possible later
  change and is out of scope here.
- Requester details are validated with the same allocation-free JSON scanning approach used for other
  FOCUS JSON columns, so records that leave the field empty pay nothing.
- The strict duration rule changes results for reference-plugin and conformance fixtures only where
  they use Quarter or a non-largest unit; the plan lists any it finds.
- The TypeScript SDK adds setters only; validation rules live in the Go SDK, as for the FOCUS 1.4
  columns.
