# Feature Specification: Billed or Estimated Actual Cost

**Feature Branch**: `608-actual-cost-provenance`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "feat(actual): mark actual-cost results as billed or estimated. Give
actual-cost results a provenance signal, so a host can prefer a billed result over an estimate
without knowing plugin names. A host asks plugins for actual cost in order and keeps the first
answer; a list-price fallback plugin answers with a runtime times list price estimate, which hides
a billing plugin's real cost once the bill exists. Closes #686"

## Clarifications

`/speckit-clarify` was not required. The issue lists three designs and asks for one to be settled
here; the choice and the rules the issue left open were settled from the repository and from the
host issue this unblocks (finfocus issue 2341, which asks the host to prefer a billed result and to
keep the estimate as a gap filler):

- **A per-result marker, not a response flag.** Each actual-cost result carries one of three
  values: unspecified, billed, or estimated. One response can mix them, for example billed days
  followed by an estimate for today. Extending the response-level fallback hint was rejected: it
  covers the whole response, and its "recommended" value means "I have no data", not "this is an
  estimate". Requiring a FOCUS record on every result was rejected: plugins may leave that record
  unset (spec 585), and FOCUS has no column that marks a list-price estimate.
- **The values say who produced the number, not whether it is final.** Billed means the number
  was read from the provider's billing data, even while the billing period is still open. Estimated
  means the plugin computed it, for example list price times usage or runtime. Whether a period is
  closed is already carried by the FOCUS 1.4 billing period status.
- **No amortized value.** Amortization is a choice of cost basis (effective versus billed cost),
  not a source: an amortized number can still be billed. It stays out of this field.
- **Unspecified ranks between billed and estimated.** Plugins built before this change send
  unspecified. If hosts ranked only billed above estimated, a list-price fallback plugin that marks
  its results as estimated would still hide an older billing plugin's cost until that plugin also
  upgrades. Ranking billed, then unspecified, then estimated fixes the reported case as soon as the
  fallback plugin marks itself.
- **An estimate keeps the host looking.** A result marked estimated lets the host ask later plugins
  for the same resource, whatever the response's fallback hint says. The fallback hint keeps its
  meaning.
- **The free-text source stays free text.** Hosts must not parse it for provenance.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A host prefers a billed result over an estimate (Priority: P1)

A host asks the plugins that match a resource for actual cost, in priority order. A list-price
fallback plugin answers with an estimate and marks its results as estimated. A plugin that reads
billing data answers later in the order and marks its results as billed. The host can tell the two
apart from the response alone, without knowing either plugin's name, and keeps the billed result.
When no plugin has a bill yet, the estimate is still used.

**Why this priority**: This is the defect the issue reports. Today the first answer wins, so a
billing plugin's cost is hidden whenever an estimating plugin is asked first.

**Independent Test**: Configure the reference plugin to mark its results as estimated, call actual
cost, and read the marker on each result through the SDK reader. Repeat with billed. The reader
reports the configured value on every result, including on the batch path.

**Acceptance Scenarios**:

1. **Given** a plugin that marks its results as estimated, **When** a host reads a result, **Then**
   the host learns the result is an estimate without inspecting the plugin's name or source text.
2. **Given** an estimated result from one plugin and a billed result from another for the same
   resource, **When** the host ranks them, **Then** the billed result ranks above the estimate.
3. **Given** only an estimated result exists for a resource, **When** the host ranks it, **Then**
   the estimate is used.
4. **Given** two billed results for one resource, **When** the host ranks them, **Then** plugin
   priority decides, as it does today.

---

### User Story 2 - Plugins and hosts that ignore the marker keep working (Priority: P1)

A plugin built before this change sends no marker. A host built before this change does not read
the new field. Both behave exactly as they do today.

**Why this priority**: The field is added to a response every cost plugin returns. Breaking either
side would break every installation.

**Independent Test**: Run the existing actual-cost tests and conformance suite with the reference
plugin unconfigured. Every result reports unspecified, and every existing test passes unchanged.

**Acceptance Scenarios**:

1. **Given** a plugin that sets no marker, **When** a host reads a result, **Then** the result
   reports unspecified, and unspecified ranks above estimated and below billed.
2. **Given** a host built before this change, **When** it reads a response that carries markers,
   **Then** it ignores the field and behaves as before.
3. **Given** the reference plugin with no marker configured, **When** the existing test and
   conformance suites run, **Then** their results do not change.

---

### User Story 3 - A plugin author sets the marker and gets a bad value rejected (Priority: P2)

A plugin author marks each result while building it, with one SDK option per result. A value
outside the defined set is a plugin defect: the SDK's response validator rejects it, naming the
result index.

**Why this priority**: Plugin authors need a supported way to set the marker, and a defect should
surface in the plugin's own tests rather than in a host.

**Independent Test**: Build results with the SDK option for billed and estimated, and validate the
response. Then set an undefined value on one result and validate again.

**Acceptance Scenarios**:

1. **Given** a result built with the billed option, **When** the response is validated, **Then**
   validation passes and the result reports billed.
2. **Given** a response whose results mix billed, estimated, and unspecified, **When** it is
   validated, **Then** validation passes.
3. **Given** a result whose marker is outside the defined set, **When** the response is validated,
   **Then** validation fails with an error that names the result index and the value.

---

### User Story 4 - Conformance catches an undefined marker (Priority: P2)

A plugin author runs the conformance suite. A plugin that returns a marker outside the defined set
on any page of actual cost fails a named check. Plugins that set no marker, or set a defined one,
pass.

**Why this priority**: Conformance is how plugin authors learn the contract. The rule that billing
plugins mark their results as billed cannot be tested mechanically, so it is documented instead.

**Independent Test**: Run the conformance suite against a plugin that returns an undefined marker,
and against plugins that return no marker, billed, and estimated.

**Acceptance Scenarios**:

1. **Given** a plugin that returns an undefined marker on its second page, **When** the check runs,
   **Then** it fails and names the value.
2. **Given** a plugin that sets no marker, billed, or estimated, **When** the check runs, **Then**
   it passes.
3. **Given** a plugin that does not implement actual cost, **When** the check runs, **Then** it
   passes.

---

### User Story 5 - Hosts read the marker the same way in Go and TypeScript (Priority: P3)

A host written in either language reads the marker through an SDK reader. A value the host does not
know, for example one a newer plugin sends, is read as unspecified, so it ranks in the middle rather
than above a bill or below an estimate.

**Why this priority**: SDK parity is a project rule, and both hosts must rank the same response the
same way.

**Independent Test**: Read results carrying each defined value and an unknown value through both
readers.

**Acceptance Scenarios**:

1. **Given** a result marked billed or estimated, **When** either reader reads it, **Then** it
   returns that value.
2. **Given** a result carrying a value neither reader knows, **When** either reader reads it,
   **Then** it returns unspecified.
3. **Given** a missing result, **When** either reader reads it, **Then** it returns unspecified.

---

### Edge Cases

- **Mixed results in one response.** A response may carry billed, estimated, and unspecified
  results together; each result is ranked on its own.
- **A zero-cost estimate.** A result of zero marked estimated is still an estimate; the host keeps
  asking later plugins.
- **Estimated with the fallback hint set to "none".** The estimate still lets the host ask later
  plugins. The fallback hint is not changed by this feature.
- **Estimated with a FOCUS record attached.** Allowed. The marker does not change any FOCUS rule.
- **Paged and batch responses.** Each page and each batch item carries its own markers; the batch
  path passes the plugin's results through without dropping the field.
- **Dry-run responses.** They carry no results, so there is nothing to mark.
- **An unknown value read by a host.** The SDK reader returns unspecified and warns once per value
  per process, not once per call.
- **An undefined value produced by a plugin.** The SDK response validator and the conformance check
  reject it.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Each actual-cost result MUST be able to carry a provenance marker with exactly three
  defined values: unspecified (the default), billed, and estimated.
- **FR-002**: Billed MUST mean the cost was read from the provider's billing data, including data
  for a billing period that is still open. Estimated MUST mean the plugin computed the cost, for
  example from a list price and usage or runtime. Neither value states whether the period is final.
- **FR-003**: The marker MUST be per result. One response, page, or batch item MAY mix values.
- **FR-004**: An unset marker MUST mean unspecified, so results from plugins built before this change
  keep their meaning.
- **FR-005**: The contract MUST tell hosts to rank results for one resource as billed, then
  unspecified, then estimated, with plugin priority breaking ties within a rank.
- **FR-006**: The contract MUST tell hosts that an estimated result lets them ask later plugins for
  the same resource regardless of the response's fallback hint, and that the free-text source field
  is not a provenance signal.
- **FR-007**: The SDK MUST offer plugin authors a per-result option that sets the marker.
- **FR-008**: The SDK MUST offer hosts a reader that returns the marker of a result and returns
  unspecified for a missing result or an unknown value. The reader MUST warn at most once per
  distinct unknown value per process, and MUST bound how many distinct values it remembers.
- **FR-009**: The SDK's actual-cost response validator, and the conformance harness's validator,
  MUST reject a marker outside the defined set and name the result index and value. A response
  whose markers are all defined or unset MUST validate as before.
- **FR-010**: A named conformance check at the Standard level MUST fail a plugin that returns an
  undefined marker on any page of actual cost, and MUST pass plugins that set no marker, set
  defined markers, or do not implement actual cost.
- **FR-011**: The reference plugin MUST be able to mark its actual-cost results with a configured
  value on both the paged and the batch paths. With no value configured, its results MUST be
  unchanged.
- **FR-012**: The TypeScript SDK MUST offer the same reader with the same answers as the Go reader.
- **FR-013**: Documentation MUST describe the values, the ranking guidance, and a migration note:
  list-price fallback plugins set estimated; plugins that read billing data set billed. The rule
  that billing plugins set billed is documentation only.
- **FR-014**: Reading or validating a result MUST NOT add allocations on any valid path. The
  actual-cost response validators MUST add no more than one field read and one comparison per
  result on the valid path: no function call, no extra stack traffic. A validator cannot check a
  field without reading it, so a response of many results gets slightly slower; a response of a
  few results MUST NOT.

### Key Entities

- **Cost provenance**: The marker on one actual-cost result. Three values: unspecified, billed,
  estimated. Describes who produced the number, not whether the billing period is closed.
- **Actual-cost result**: An existing record of cost for one time bucket. Gains the marker; every
  other field keeps its meaning.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can rank two results for one resource, one billed and one estimated, using
  only the responses, in 100% of cases, without matching on plugin names or source text.
- **SC-002**: Every existing actual-cost test and conformance check passes unchanged with no marker
  configured, and the conformance suite gains exactly one Standard check.
- **SC-003**: Every undefined marker in the test set is rejected by both validators and by the
  conformance check, with the result index and value in the message.
- **SC-004**: The Go and TypeScript readers give identical answers for every defined value, an
  unknown value, and a missing result.
- **SC-005**: Validating a response stays at zero allocations. Against the base branch, a
  three-result response shows no change beyond noise, and the added cost is at most 0.2 ns per
  result on a quiet machine.

## Assumptions

- Hosts already rank plugins by priority; this feature adds a rank above priority, it does not
  replace priority. Implementing the ranking is the host's work (finfocus issue 2341).
- The fallback hint keeps its existing meaning and is not deprecated.
- Plugins decide their own marker; the SDK cannot verify that a number labelled billed came from a
  bill.
- Cost basis (billed versus effective versus amortized) remains the job of the FOCUS record.
- Examples, tests, and docs use the `custom` provider and describe kinds of plugin (list-price
  fallback, billing data) rather than named products.
- This branch is stacked on 607 (supported resources on plugin info); both add proto fields, so
  they are sequenced to keep generated code conflict-free.
