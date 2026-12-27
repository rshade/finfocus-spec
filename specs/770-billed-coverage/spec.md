# Feature Specification: Billed Coverage on Actual Cost Answers

**Feature Branch**: `770-billed-coverage`

**Created**: 2026-12-27

**Status**: Implemented

**Input**: GitHub issue [#834](https://github.com/rshade/finfocus-spec/issues/834), "declare which days a billing
answer covers, so hosts can keep them". Closes #834.

## Background

Some billing sources drop per-resource data within days. A host can keep bills longer, but the current contract does
not tell it which days an answer covers, which of those days have finished posting, how long the provider keeps them,
or whether each result is one day. A missing day can mean "no charge", "not posted yet", or "too old".

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A plugin declares the days its bill covers (Priority: P1)

A plugin author who reads daily billing data states the covered days, the point before which days have finished
posting, and how long the provider keeps a day. The SDK rejects a declaration the results do not support.

**Why this priority**: Every other story reads this declaration. Without enforcement, a host would keep wrong bills.

**Independent Test**: Validate answers that follow or break each plugin rule, and answers with no declaration.

**Acceptance Scenarios**:

1. **Given** an answer with no coverage, **When** it is validated, **Then** the outcome is the same as before this
   feature.
2. **Given** coverage whose every settled day has a billed result, **When** it is validated, **Then** it passes.
3. **Given** a settled day with no billed result, **When** the whole answer is validated, **Then** it is rejected and
   the error names the day.
4. **Given** a settled day that holds an estimated cost, **When** it is validated, **Then** it is rejected.
5. **Given** a window total reported as one billed result on the first of several settled days, **When** it is
   validated, **Then** it is rejected, because the later settled days have no billed result.

---

### User Story 2 - A host keeps billed days safely (Priority: P1)

A host that stores history asks the SDK which days of an answer are safe to keep, and whether a new amount may replace
a stored one. It never has to interpret the rules itself.

**Why this priority**: This is the outcome the issue asks for: a bill survives after the provider drops it.

**Independent Test**: Pass whole answers to the helper and compare the returned days; test every pair of provenances.

**Acceptance Scenarios**:

1. **Given** a valid whole answer, **When** the host asks for days to keep, **Then** it gets each settled day with
   that day's billed results, in date order, and no unsettled day.
2. **Given** an answer with no coverage, **When** the host asks, **Then** it gets no days and no error.
3. **Given** an answer that breaks a rule, or one with pages still to fetch, **When** the host asks, **Then** it gets
   an error and no days.
4. **Given** a stored billed amount, **When** an estimated or unmarked amount arrives, **Then** the helper says to
   keep the stored one; **When** another billed amount arrives, **Then** it says to replace it.

---

### User Story 3 - Coverage survives pagination and batching (Priority: P2)

A plugin that pages its answer, or answers through a batch request, makes the same declaration, and the rules apply to
the joined pages.

**Why this priority**: Hosts fetch actual costs in pages and in batches. Coverage that vanished there would be useless
to them, and checking one page alone would reject valid answers.

**Independent Test**: Split a valid answer into pages and validate it, then drop a day, change one page's coverage,
and leave the last page out. Send the same query through a batch and compare coverage.

**Acceptance Scenarios**:

1. **Given** a valid answer split into pages, **When** the pages are validated together, **Then** they pass.
2. **Given** a settled day missing from every page, **When** the pages are validated together, **Then** they are
   rejected.
3. **Given** pages whose coverage differs, or is set on only some, **When** validated together, **Then** they are
   rejected.
4. **Given** one page that is known to be partial, **When** it is validated alone, **Then** a day found on another
   page is not reported as missing, but malformed coverage and estimates on settled days still are.
5. **Given** a batch actual-cost query, **When** the plugin declares coverage for a resource, **Then** the batch
   result carries it.

---

### User Story 4 - Conformance catches a false declaration (Priority: P2)

A plugin author runs the conformance suite and learns whether the plugin's declaration holds.

**Why this priority**: Host trust in the field depends on plugins being tested against it.

**Independent Test**: Run the suite against plugins that omit a settled day, follow the rules, and never set the
field.

**Acceptance Scenarios**:

1. **Given** a plugin that omits a settled day, **When** the suite runs, **Then** the coverage check fails and names
   the day.
2. **Given** a plugin that never sets coverage, **When** the suite runs, **Then** the check is reported as skipped and
   does not lower the plugin's result.

### Edge Cases

- **Nothing has settled**: the settled boundary equals the start. No day needs a billed result, and none may be kept.
- **Everything has settled**: the settled boundary equals the end.
- **No charge on a settled day**: a billed result of $0 satisfies the rule.
- **Several billed results on one day**: allowed (for example, one per service). All are returned for that day.
- **Impact-only results** (no cost reported): they neither satisfy the billed rule nor break the estimate rule.
- **Estimates or bills outside the covered days**: allowed, and never offered for keeping.
- **A billed result not at UTC midnight** while coverage is set: rejected, because it is not one UTC day.
- **A last page validated alone**: it is treated as partial when the answer's total count shows more results. Plugins
  that give no total count must validate the pages together, and the documentation says so.
- **Very long declared ranges** with few results: rejected in time proportional to the results, not to the range.
- **Unknown provenance values from a newer plugin**: treated as unspecified when deciding a replacement.

## Requirements *(mandatory)*

### Functional Requirements

#### Declaration

- **FR-001**: An actual-cost answer MUST be able to carry optional billed coverage: a start day, an exclusive end, an
  exclusive settled boundary, and an optional length of time the provider keeps a day.
- **FR-002**: An answer without coverage MUST mean the plugin makes no promise, and MUST validate exactly as before.
- **FR-003**: The per-resource answer in a batch MUST be able to carry the same coverage, and the SDK's batch fallback
  MUST copy it unchanged.
- **FR-004**: The change MUST be additive and pass the breaking-change check.

#### Plugin rules

- **FR-005**: Start, end, and settled boundary MUST all be present and be UTC midnights, with start before end and the
  settled boundary from start to end inclusive. When given, the provider's retention MUST be greater than zero.
- **FR-006**: While coverage is set, every billed result that reports a cost MUST be dated at a UTC midnight, and its cost
  MUST be finite and not negative.
- **FR-007**: Each covered day before the settled boundary MUST have at least one billed result that reports a cost,
  including $0.
- **FR-008**: No estimated result that reports a cost may fall on a covered day before the settled boundary.
- **FR-009**: Every page of an answer MUST carry the same coverage. FR-007 applies to all pages together. All pages MUST
  come from one snapshot of the billing data, or the plugin MUST tell the host to start again.

#### Enforcement

- **FR-010**: Validating one answer MUST enforce FR-005, FR-006, and FR-008, and MUST enforce FR-007 unless the answer
  is known to be partial (more pages follow, or its total count exceeds its results).
- **FR-011**: A separate check MUST validate all pages of an answer together against FR-005 to FR-009, and MUST reject
  a set that shows it is not exactly one answer: a missing last page, a repeated page, results of a second answer, or a
  total count that differs from the joined results. A lost earlier page is detectable only when it leaves a settled day
  without a bill or the total count is set, so the documentation MUST tell hosts to pass every page they fetched.
- **FR-012**: Each kind of failure MUST be distinguishable by callers, and missing-day errors MUST name the day.
- **FR-013**: The conformance suite MUST check FR-005 to FR-009 across pages when a plugin sets coverage, and MUST
  report a skip when it does not. A plugin that conforms today MUST NOT fail because of this check.

#### Host rules and helpers

- **FR-014**: The contract MUST state that a host that keeps history keeps settled billed days as billed, including
  after the result's expiry hint; that a later bill replaces an earlier one; that an estimate never replaces a bill;
  and that a host SHOULD save a day before the provider drops it. Keeping history stays optional.
- **FR-015**: The SDK MUST return the settled days of a whole answer with their billed results, in date order, and
  MUST return an error instead of days when the answer breaks a rule.
- **FR-016**: The SDK MUST decide whether a new amount replaces a stored one by ranking billed above unspecified above
  estimated. A new amount replaces a stored one of the same or lower rank.

#### Parity and documentation

- **FR-017**: The Go and TypeScript SDKs MUST offer the validation and host helpers. The Python SDK MUST offer the
  validation. Generated code for all three MUST be current.
- **FR-018**: Mock plugins MUST be able to produce a valid covered answer, paged or not.
- **FR-019**: The plugin developer guide and SDK documentation MUST explain the field, both sets of rules, and
  pagination.

### Key Entities

- **Billed coverage**: the plugin's statement about one answer: covered days, settled boundary, provider retention.
- **Settled day**: a covered UTC day before the settled boundary. Its bill has finished posting.
- **Billed day**: a settled day with its billed results, ready for a host to keep.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every plugin rule (FR-005 to FR-009) has at least one passing and one failing test case.
- **SC-002**: All nine pairs of billed, unspecified, and estimated give the documented replacement decision.
- **SC-003**: Every existing test and conformance result is unchanged for plugins that do not set coverage.
- **SC-004**: Validating an answer without coverage uses no additional memory and is not measurably slower.
- **SC-005**: The same shared test cases give the same accept or reject decision in Go and Python, and TypeScript
  covers the same rules.
- **SC-006**: A host can go from fetched pages to storable days with one SDK call.

## Assumptions

- The issue leaves the unspecified provenance pairs open. The existing host ranking (spec 608) decides them.
- The issue names only the single-resource answer. The batch answer is included because it mirrors that answer, and a
  host that queries in batches would otherwise never receive coverage.
- The settled boundary is required whenever coverage is set. A plugin that has no settled day sets it to the start.
- The SDK does not sum a day's results. They may differ in currency or service, and the spec does not calculate.
- Storing history, saving days (rshade/finfocus#2688), and returning $0 days (rshade/finfocus-plugin-aws-ce#155) are
  done in those repositories and are out of scope here.
- There is no "cached" marker. Where the host read a number is not something a plugin can know.
- Clarification was not required: the issue settles the rules, and the defaults above cover what it leaves open.
