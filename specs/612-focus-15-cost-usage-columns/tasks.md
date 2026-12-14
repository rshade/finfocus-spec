# Tasks: FOCUS 1.5 Cost and Usage Columns and Gap Decisions

**Input**: Design documents from `specs/612-focus-15-cost-usage-columns/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/focus15-contract.md, quickstart.md

**Tests**: Required. The constitution (Principle V) makes tests-first non-negotiable: each test task
runs and fails before its implementation task.

**Environment**: Run every command from the worktree root. Export
`TMPDIR=$HOME/.cache/agent-tmp/704 GOTMPDIR=$HOME/.cache/agent-tmp/704` before builds.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: the user story the task serves (US1 to US6)

## Phase 1: Setup

- [X] T001 Record the baseline on the untouched branch: `make test`, `golangci-lint run ./...`, and
  build benchmark binaries for `./sdk/go/pluginsdk/` and `./sdk/go/testing/` from a detached
  `origin/main` worktree in the session scratchpad; note results in the Baseline section of
  specs/612-focus-15-cost-usage-columns/plan.md

---

## Phase 2: Foundational (proto first)

**Purpose**: the four fields exist on the wire before any SDK code uses them.

- [X] T002 Write failing test `TestFocus15FieldNumbers` in sdk/go/focus15_columns_test.go (package
  `finfocus_test`, Apache header): `FocusCostRecord` has `allocated_service_name` = 69,
  `principal_id` = 70, `credential_id` = 71, `requester_details` = 72, each a singular `string`
  field; and `TestFocus15ColumnsRoundTrip`: a record with all four set survives
  `proto.Marshal` and `proto.Unmarshal` unchanged; run both and see them fail to compile or fail
- [X] T003 Add the four fields to `FocusCostRecord` in proto/finfocus/v1/focus.proto after field 68,
  under a "FOCUS 1.5 Additions (Field Numbers 69-72, 73-80 held)" header; change the existing held
  range comment from "Fields 69-80" to "Fields 73-80: held for future Cost and Usage columns", still
  a comment and not `reserved`; each field comment gives the FOCUS 1.5 definition, "Conditional",
  and its operating-model condition ("Includes Split Cost Allocation" for 69, "Includes Requester
  Attribution" for 70 to 72); field 69 states that FOCUS 1.5 requires it when
  `allocated_method_id` is set and that the SDK enforces only the reverse; fields 70 and 71 state the
  value is an identifier and MUST NOT be a secret that authenticates a request; field 72 states it is
  a JSON array (FOCUS RequesterDetailsObject), that it can identify a person, and that hosts MUST NOT
  print or log it by default
- [X] T004 Run `make generate`; confirm only sdk/go/proto/finfocus/v1/focus.pb.go and
  sdk/typescript/packages/client/src/generated/finfocus/v1/focus_pb.ts changed; run T002 and see it
  pass
- [X] T005 Run `buf lint` and `buf breaking` against `git archive origin/main proto buf.yaml | tar -x`
  into a scratchpad directory; both pass

**Checkpoint**: wire fields exist; `TestFocus14_FieldNamesMatchProto` now fails until US1 adds the
names (expected).

---

## Phase 3: User Story 1 - Emit the FOCUS 1.5 requester and allocation columns (Priority: P1)

**Goal**: plugins set the four columns; records without them validate as before.

**Independent Test**: build a record with all four columns, validate it, round-trip it over a test
plugin; a 1.3 allocation record without a service name still validates.

### Tests for User Story 1

- [X] T006 [P] [US1] Write failing builder tests in sdk/go/pluginsdk/focus_builder_test.go:
  `WithAllocatedServiceName`, `WithPrincipalID`, `WithCredentialID`, `WithRequesterDetails` set
  fields 69 to 72 and return the builder for chaining
- [X] T007 [P] [US1] Write failing tests in sdk/go/pluginsdk/focus15_rules_test.go (new, Apache
  header) for V1: `allocated_service_name` set with empty `allocated_method_id` fails with
  `*ValidationError` `FieldName` "allocated_service_name" and `errors.Is`
  `ErrAllocatedServiceNameWithoutMethod`; set with a method passes; a method without a service name
  passes (FOCUS 1.3 record unchanged); a record with none of the four fields passes
- [X] T008 [P] [US1] Column coverage: `focus12Columns` in sdk/go/pluginsdk/focus_conformance_test.go is
  the FOCUS 1.2 audit, pinned at exactly 57 entries, so the FOCUS 1.5 columns are not added there;
  `TestFocus15FieldNumbers` (T002) and the dry-run parity tests (T011) cover them instead

### Implementation for User Story 1

- [X] T009 [US1] Add the four setters with godoc to sdk/go/pluginsdk/focus_builder.go after
  `WithCommitmentProgramEligibilityDetails`, and list them in the file's FOCUS version comment;
  setters do not validate
- [X] T010 [US1] Create sdk/go/pluginsdk/focus15_rules.go (Apache header) with sentinels
  `ErrAllocatedServiceNameWithoutMethod`, `ErrRequesterDetailsMissing`, `ErrInvalidRequesterDetails`
  and `validateFocus15Rules(r, opts) []error` implementing V1 ("allocated_service_name set requires
  allocated_method_id set"); call it from `validateBusinessRulesWithOptions` in
  sdk/go/pluginsdk/focus_conformance.go right after `validateFocus14Rules`, behind one guard
  `if r.GetAllocatedServiceName() != "" || r.GetPrincipalId() != "" || r.GetCredentialId() != "" ||
  r.GetRequesterDetails() != ""`, honoring `ValidationModeFailFast` like the 1.4 rules
- [X] T011 [US1] Add `"allocated_service_name"`, `"principal_id"`, `"credential_id"`,
  `"requester_details"` (comments "field 69" to "field 72") to `focusFieldNames` in
  sdk/go/pluginsdk/dry_run.go and update the count in its godoc; add the same four names to the
  default dry-run mappings in sdk/go/testing/mock_plugin.go; run `TestFocus14_FieldNamesMatchProto`
  and `TestFocus14_MockDryRunFieldParity` and see them pass
- [X] T012 [US1] Run T006 to T008 and the `pluginsdk` and `testing` packages; all pass

**Checkpoint**: US1 works on its own.

---

## Phase 4: User Story 2 - Reject malformed requester details (Priority: P1)

**Goal**: requester details match the FOCUS 1.5 object schema and agree with the IDs.

**Independent Test**: one rejected record per rule V2 to V10, each naming `requester_details`.

### Tests for User Story 2

- [X] T013 [US2] Write failing table tests in sdk/go/pluginsdk/focus15_rules_test.go: valid cases
  (Principal and Credential entries with both IDs; Principal with only `{"Type":"User"}`; only custom
  `x_Agent` entries and no IDs; whitespace around tokens; custom value properties of string, number,
  boolean, object, array); rejected cases, each with `FieldName` "requester_details": V2 "principal_id
  or credential_id set requires requester_details set" (`ErrRequesterDetailsMissing`); V3 not JSON,
  a JSON object, `null`, `[]`; V4 entry not an object, missing `key`, missing `value`, an extra member,
  `key` not a string; V5 key `principal`, `x_lower`, `y_Agent`; V6 repeated `Principal`; V7 `Principal`
  without `principal_id`, `Credential` without `credential_id`; V8 value not an object, `{}`; V9
  `Name` a number; V10 value property `Phone`, `x_Custom` set to `null` (all `ErrInvalidRequesterDetails`)
- [X] T014 [US2] Write a failing test in sdk/go/pluginsdk/focus15_rules_test.go that every rejected
  case's `Error()` text contains none of the input's keys, names, or emails (FR-008)

### Implementation for User Story 2

- [X] T015 [US2] Implement V2 to V10 in sdk/go/pluginsdk/focus15_rules.go: decode with
  `encoding/json` into `[]map[string]json.RawMessage`; check each entry has exactly `key` and `value`;
  decode `key` as a string and match "`Principal`, `Credential`, or `^x_[A-Z][a-zA-Z0-9]*$`" without
  `regexp`; track seen keys for uniqueness; reject `Principal` when `principal_id` is empty and
  `Credential` when `credential_id` is empty; decode `value` into `map[string]json.RawMessage` with at
  least one property; `Type`, `Name`, `Email` must be JSON strings; any other property must match
  the `x_` pattern and not be `null`. Errors use `NewValidationErrorWithCause` with field
  "requester_details", an empty value, and fixed reasons that name the 0-based entry index and the
  rule only; report only the first failing rule, one error for the column, like the FOCUS 1.4
  eligibility check
- [X] T016 [US2] Run T013 and T014; all pass

**Checkpoint**: US1 and US2 work together.

---

## Phase 5: User Story 3 - Keep requester details out of logs and plain exports (Priority: P1)

**Goal**: JSON-LD writes a hash of requester details by default and the raw value only on opt-in.

**Independent Test**: default export has `requesterDetailsHash` and no raw text; opt-in export has
`requesterDetails`.

### Tests for User Story 3

- [X] T017 [US3] Write failing tests in sdk/go/jsonld/serializer_test.go: a record with all four
  columns serialized with defaults has `allocatedServiceName`, `principalId`, `credentialId` as plain
  strings, `requesterDetailsHash` equal to `"sha256:" +` 64 lowercase hex of SHA-256 of the raw text,
  no `requesterDetails` key, and no fixture name or email anywhere in the output; two serializations
  give equal hashes and two different values give different hashes; `WithRawRequesterDetails(true)` writes
  `requesterDetails` with the raw text and
  no hash key; a record without requester details writes neither key under default options

### Implementation for User Story 3

- [X] T018 [US3] Add `IncludeRawRequesterDetails bool` to `SerializerOptions` (default false) and
  `WithRawRequesterDetails(include bool) SerializerOption` in sdk/go/jsonld/serializer.go; in the
  FocusCostRecord field writer, after the FOCUS 1.4 fields, write `allocatedServiceName`,
  `principalId`, `credentialId` with `addString`, then either `requesterDetails` (opt-in) or
  `requesterDetailsHash` (`"sha256:"` + `hex.EncodeToString` of `sha256.Sum256`, only when the field
  is non-empty)
- [X] T019 [P] [US3] Add `AllocatedServiceName`, `PrincipalID`, `CredentialID`, `RequesterDetails`
  (`focus:` terms) to sdk/go/jsonld/vocabulary.go; `requesterDetailsHash` gets no vocabulary constant
  (SDK term, not FOCUS)
- [X] T020 [US3] Confirm no SDK log statement can include requester details: `grep -rn` for
  `RequesterDetails` in sdk/go outside generated code, tests, the validator, the builder, and the
  serializer finds nothing; run T017 and see it pass

**Checkpoint**: P1 stories (US1 to US3) complete.

---

## Phase 6: User Story 4 - Price in a consumption currency (Priority: P1)

**Goal**: `pricing_currency` accepts a consumption currency; case variants of ISO codes fail;
`billing_currency` stays ISO only.

**Independent Test**: `Credits` and `ZZZ` pass, `usd` fails, on cost records and strict commitments.

### Tests for User Story 4

- [X] T021 [P] [US4] Write failing tests in sdk/go/testing/pricing_currency_test.go (new, Apache
  header) for `IsValidPricingCurrency`: `USD`, `EUR` true; `Credits`, `ZZZ`, `Platform Units` true;
  `usd`, `Usd`, `uSD` false; `""` false; and a test that it makes 0 allocs (`testing.AllocsPerRun`)
- [X] T022 [P] [US4] Update `TestValidateFocusRecord_ISO4217Currency` in
  sdk/go/pluginsdk/focus_conformance_test.go: change "invalid pricing currency" (`ZZZ`) to an accepted
  consumption currency, add `Credits` accepted, add `usd` as pricing currency rejected, add billing
  currency `Credits` rejected
- [X] T023 [P] [US4] Add failing strict-path cases in sdk/go/testing/supplemental_test.go: a valid
  FOCUS 1.4 commitment with `pricing_currency` `Credits` passes `ValidateContractCommitment`; `usd`
  fails with the pricing_currency message

### Implementation for User Story 4

- [X] T024 [US4] Create sdk/go/testing/pricing_currency.go (Apache header) with exported
  `IsValidPricingCurrency(code string) bool`: true for a valid ISO 4217 code; false for empty; false
  when `len(code) == 3` and the ASCII upper case of its bytes (built in a `[3]byte` array) is a valid
  ISO 4217 code; true otherwise; godoc cites FOCUS 1.5 CurrencyFormat
- [X] T025 [US4] Use `IsValidPricingCurrency` in `validatePricingCurrency` in
  sdk/go/testing/commitment_focus14.go; update its message to "pricing_currency must be an ISO 4217
  code or a consumption currency, got %q"
- [X] T026 [US4] Create sdk/go/pluginsdk/pricing_currency.go (Apache header) with
  `IsValidPricingCurrency` delegating to `plugintesting.IsValidPricingCurrency`; in
  `validateCurrencyFields` in sdk/go/pluginsdk/focus_conformance.go use it for non-empty
  `pricing_currency` (message "must be ISO 4217 code or a consumption currency"); keep
  `billing_currency` on `validateCurrency`
- [X] T027 [US4] Update the `pricing_currency` comments (cost record field 51, contract commitment
  field 27) in proto/finfocus/v1/focus.proto with the FOCUS 1.5 national-or-consumption rule, the
  case-variant rejection, and that a plugin MUST document how to tell national values; run
  `make generate`; run T021 to T023 and see them pass

**Checkpoint**: US4 independent of US1 to US3.

---

## Phase 7: User Story 5 - FOCUS 1.5 duration rule on the strict path (Priority: P2)

**Goal**: strict path rejects Quarter and non-largest whole units; base path unchanged.

**Independent Test**: the data-model divisor table on both paths.

### Tests for User Story 5

- [X] T028 [US5] Write failing tests in sdk/go/testing/supplemental_test.go: on
  `ValidateContractCommitment`, reject `1 Quarter`, `4 Quarters`, `60 Minutes`, `120 Minutes`,
  `24 Hours`, `48 Hours`, `7 Days`, `14 Days`, `12 Months`, `24 Months`, and a 30-digit multiple of
  12 Months; accept `90 Minutes`, `36 Hours`, `10 Days`, `30 Days`, `1 Week`, `2 Weeks`, `52 Weeks`,
  `3 Months`, `13 Months`, `18 Months`, `1 Year`, `3 Years`, and a 30-digit non-multiple; on
  `ValidateContractCommitmentBase`, every one of these values (a commitment otherwise valid for the
  base rules) passes

### Implementation for User Story 5

- [X] T029 [US5] Change `validDurationType` in sdk/go/testing/commitment_focus14.go: drop Quarter and
  Quarters; after the digit check, return false when the number is a multiple of 60 for Minute(s),
  24 for Hour(s), 7 for Day(s), 12 for Month(s), computing the remainder digit by digit so any length
  works; update its godoc and the error message to "contract_commitment_duration_type must be a
  positive integer and a FOCUS unit, in the largest whole unit"
- [X] T030 [US5] Update the `contract_commitment_duration_type` comment in
  proto/finfocus/v1/focus.proto with the FOCUS 1.5 rule and that `ValidateContractCommitment`
  (strict path) enforces it while `ValidateContractCommitmentBase` does not; update the
  `BuildFocus14` godoc in sdk/go/pluginsdk/contract_commitment_builder.go; run `make generate`; run
  T028 and see it pass

---

## Phase 8: User Story 6 - Know the FOCUS 1.5 status of every gap (Priority: P2)

**Goal**: every issue item has a recorded decision; proto comments state 1.5 wording.

**Independent Test**: walk issue #704's list against research.md R10 and the docs.

- [X] T031 [US6] Update proto/finfocus/v1/focus.proto comments: `service_subcategory` (Bare Metal
  under Compute, free text); `list_cost`, `list_unit_price`, `contracted_cost`,
  `contracted_unit_price` (defined around negotiated pricing terms in 1.5); `tags` and
  `allocated_tags` (user-defined keys match the source keys, with or without a scheme prefix);
  `consumed_quantity` (excludes cached tokens counted on another row); fields 67 and 68 (replace the
  inline 1.4 presence triggers with the FOCUS 1.5 operating-model condition names, read from the FOCUS
  v1.5 column pages); run `make generate` and confirm only comment text changed in generated files
- [X] T032 [US6] Add a "FOCUS 1.5" section to docs/focus-columns.md: the four columns (table rows like
  fields 67 and 68, with setters), the V1 to V10 rules and sentinels, requester details privacy and
  JSON-LD behavior (hash is a pseudonym, not anonymization), consumption currency, the strict duration
  rule, the `ApplicabilityCriteria` to `Conditions` rename note, and the decision table from
  research.md R10 (deferred items with reasons); keep the advertised FOCUS version at 1.4

---

## Phase 9: Polish and Cross-Cutting

- [X] T033 [P] Add TypeScript setters to sdk/typescript/packages/client/src/builders/focus-record.ts:
  `withAllocatedServiceName`, `withPrincipalId`, `withCredentialId` (reject empty, like
  `withInvoiceDetailId`), `withRequesterDetails` (reject text that does not parse to a JSON array);
  write tests first in sdk/typescript/packages/client/test/focus-record-15.test.ts (setters, and a
  proto3 JSON round trip of a record with all four fields with `toJson`/`fromJson`) and see them fail
- [X] T034 [P] Update sdk/go/pluginsdk/README.md (FOCUS 1.5 setters, rules, consumption currency,
  strict duration), sdk/go/jsonld/README.md (requester details hash and `WithRawRequesterDetails`),
  and sdk/go/testing/README.md (`IsValidPricingCurrency`; the strict duration rule on
  `ValidateContractCommitment`; correct the line that says `ContractCommitmentBuilder.Build` applies
  those rules, since `BuildFocus14` does)
- [X] T035 Add `BenchmarkValidateFocusRecord_Focus15` (all four columns set) to
  sdk/go/pluginsdk/focus_benchmark_test.go; A/B `BenchmarkValidateFocusRecord*` and the contract
  commitment validator benchmarks against the `origin/main` binaries from T001 (alternating runs,
  medians, 0 allocs/op on records without the columns); record results in the Benchmarks section of
  plan.md
- [X] T036 Run the gates: `make generate` followed by `git status --short sdk/` showing no new
  changes, `buf lint`, `buf breaking` (T005 method), `make test`,
  `go test -tags=integration ./sdk/go/testing/`, `go test -run TestConformance ./sdk/go/testing/`,
  `golangci-lint run ./...` (0 issues), `make lint-markdown`, `make lint-yaml`, `make validate-npm`,
  and in sdk/typescript `npm run build --workspaces` and `npm test --workspaces`
- [X] T037 Edit CLAUDE.md, AGENTS.md, GEMINI.md by hand (never update-agent-context.sh): a
  "FOCUS 1.5 Cost and Usage Pattern (612)" section in CLAUDE.md and a Recent Changes entry in all
  three; change "~68 FOCUS 1.2-1.4 field names" to the new count and "1.2-1.5"; run markdownlint
- [X] T038 Mark spec.md Status "Implemented" and confirm every task above is checked

---

## Dependencies and Execution Order

- Phase 1, then Phase 2 (proto first), then the user stories.
- US1 before US2 and US3 (they use the rule file and fields US1 adds).
- US4 and US5 depend only on Phase 2 being done (they do not use the new fields) and can run in
  either order after it.
- US6 after US4 and US5, because it edits the same proto comments last.
- Polish after all stories; T037 is the last edit.

## Parallel Opportunities

- T006, T007, T008 (different files).
- T019 alongside T018.
- T021, T022, T023 (different files).
- T033 and T034 alongside T035.

## Implementation Strategy

MVP is US1 (fields, setters, dry-run parity, V1). US2 and US3 complete the P1 privacy and schema
rules and should ship in the same PR, because the owner required the redaction decision before any
host prints records. US4 to US6 complete the issue's decisions.

## Phase 10: Convergence

- [X] T039 Update the stale FOCUS 1.2-1.4 and ~68 field-list text to 1.2-1.5 and ~72 in
  sdk/go/pluginsdk/dry_run_test.go, sdk/go/pluginsdk/README.md, sdk/go/pluginsdk/focus_conformance.go
  (ValidateFocusRecord and ValidateFocusRecordWithOptions doc comments), and sdk/go/testing/mock_plugin.go, and add
  the four FOCUS 1.5 names to TestFocusFieldNames per FR-010 (partial)
- [X] T040 Add a SerializeStream test in sdk/go/jsonld/streaming_test.go proving default streaming export writes
  requesterDetailsHash and never the raw requester details per SC-003 (partial)

## Phase 11: Local Review Fixes

- [X] T041 Reject a requester details entry or value that names a member twice, in
  sdk/go/pluginsdk/focus15_rules.go, with V4 and V8 cases in focus15_rules_test.go per FR-006
- [X] T042 Check requester details for invalid UTF-8 before hashing in sdk/go/jsonld/serializer.go, so
  both export modes reject it, per FR-014
- [X] T043 Write an empty requesterDetails string when WithOmitEmpty(false) is set, per the data model's
  JSON-LD table
- [X] T044 Assert each invalid case's reason text, and add a FOCUS 1.4 and 1.5 aggregate-mode test, in
  sdk/go/pluginsdk/focus15_rules_test.go per FR-008
- [X] T045 State in sdk/go/pluginsdk/pricing_currency.go and its README that an empty code is not valid
  and callers treat it as null, per FR-017

## Phase 12: PR Review Fixes

- [X] T046 Reject requester details that are not valid UTF-8 before decoding, in
  sdk/go/pluginsdk/focus15_rules.go, with a V3 case in focus15_rules_test.go per FR-005
- [X] T047 Check key uniqueness with a map so validation stays linear in the number of entries, in
  sdk/go/pluginsdk/focus15_rules.go per FR-006
- [X] T048 Limit the repeated-member wording in focus.proto to entry and value objects, matching the
  validator and docs/focus-columns.md
- [X] T049 Say in docs/focus-columns.md, sdk/go/jsonld/README.md and spec.md that only byte-identical
  values share a hash, and drop the incomplete allocation setter from the sdk/typescript/README.md example
