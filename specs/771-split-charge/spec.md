# Feature Specification: Split Charges on Actual Cost Results

**Feature Branch**: `771-split-charge`

**Created**: 2026-12-29

**Status**: Implemented

**Input**: User description: "Modify the spec for a support/shared cost type, so plugin developers can return the cost
split however they like." Refined in discussion: mark a result as a share of a larger charge instead of adding a cost
type, and cover splits across days and across resources. A cost is never rejected in a way that changes a total.

## Background

Some charges cover more than one day or more than one resource: support fees, licenses, taxes, shared networking. A
plugin can return such a charge only as one result for the whole period, and a host that stores daily bills cannot
place it.

Example: a database has $12 of usage on each day from December 1 to 10, and one $100 support fee for the same ten days.
The bill is $220. A host that keeps only daily results stores $120 and marks it as billed.

Two things are missing from the contract:

- **A way to say "this is a share".** A plugin can already return $10 a day, but nothing tells the reader that the $10
  was worked out from a $100 charge.
- **A check of "one UTC day".** Billed coverage promises that every billed result is one UTC day, but validation
  checks only when a result starts. If the plugin above declares coverage and returns the fee whole, validation passes
  and the host is told to keep $112 for December 1.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A plugin splits a charge its own way (Priority: P1)

A plugin author whose source reports a ten-day fee divides it across the days by any method, and marks each part as a
share of the original charge. Totals are right in every host, including hosts that do not know about shares.

**Why this priority**: This is the request. The plugin knows the provider's terms; a host can only guess.

**Independent Test**: Return the example with the fee as ten marked $10 shares. Validate it, total it, and ask which
days can be kept.

**Acceptance Scenarios**:

1. **Given** the example with ten marked $10 shares, **When** it is validated, **Then** it passes, and its results total
   $220.
2. **Given** the same answer with every day declared settled, **When** a host asks for the days to keep, **Then** each of
   the ten days holds a $12 usage result and a $10 share, and the share still carries its marking.
3. **Given** the fee split unevenly, such as $55 on the first day and $5 on each other day, **When** it is validated,
   **Then** it passes: the method is the plugin's choice.
4. **Given** a plugin that marks no shares, **When** its answer is validated, **Then** the outcome is the same as before
   this feature.

---

### User Story 2 - An unsplit charge keeps its place in the total (Priority: P1)

A plugin that returns a multi-day charge whole keeps working. The charge stays in the answer and in the total. The only
thing the SDK refuses is to present it as one day's bill.

**Why this priority**: A correct total matters more than daily detail. A new rule that turned a $220 answer into an error
would be worse than the problem it solves.

**Independent Test**: Validate and total the example with the fee returned whole, with and without billed coverage, then
ask for the days to keep.

**Acceptance Scenarios**:

1. **Given** the example with the $100 fee returned whole, **When** it is validated, **Then** it passes and totals $220,
   with or without billed coverage.
2. **Given** that answer with billed coverage, **When** a host asks for the days to keep, **Then** it gets an error that
   names the result and its period, and no days. The answer and its total are unchanged.
3. **Given** billed coverage and billed results whose stated periods are each their own UTC day, **When** a host asks for
   the days to keep, **Then** it gets them as it does today.

---

### User Story 3 - A reader can tell a share from a direct charge (Priority: P2)

A host shows which part of a day's cost was billed directly and which part was divided from a larger charge, with the
original amount, its period, and the method.

**Why this priority**: The day's amount is a choice the plugin made, although the money was billed. Readers need to see
that, but totals are right without it.

**Independent Test**: From one answer, group the shares by charge and recover the original amount, period, and method
without reading free text.

**Acceptance Scenarios**:

1. **Given** a day with $12 of usage and a $10 share, **When** a host reads it, **Then** it can report $12 direct and $10
   split from a $100 charge for December 1 to 10.
2. **Given** shares of two different charges on one day, **When** a host groups them, **Then** each group holds only its
   own charge's shares.

---

### User Story 4 - A plugin author catches a bad split (Priority: P2)

A plugin author learns before release that a split loses money, invents money, or changes with the requested dates.

**Why this priority**: Shares are stored as bills. A split that does not add up is as harmful as a dropped fee, but it
affects only plugins that split.

**Independent Test**: Check sets of shares that total exactly, too little, and too much, and run the conformance suite
against a plugin whose shares depend on the requested window.

**Acceptance Scenarios**:

1. **Given** shares of a $100 charge that total $110, **When** the author checks the answer's splits, **Then** the check
   fails and names the charge and both amounts. Validating the answer still passes, and its total is unchanged.
2. **Given** shares that total $50 because the request covers only half of the charge's period, **When** the author
   checks the answer's splits, **Then** the check passes.
3. **Given** a set that the author says holds every share of a $100 charge but totals $90, **When** the author checks it,
   **Then** the check fails and names the difference.
4. **Given** one $100 charge divided between two resources, $60 and $40, **When** the author checks both answers' results
   as the complete set, **Then** the check passes.
5. **Given** a plugin that gives December 3 a $20 share when asked for five days and a $10 share when asked for ten,
   **When** the conformance suite runs on a source that has shares, **Then** it fails and names the charge and the day.

### Edge Cases

- **The request covers part of the charge's period**: the plugin returns only the shares inside the window. Each share is
  the same amount it would be for any other window.
- **The amount doesn't divide evenly**: $100 across three days is not three times $33.33. The plugin places the remainder
  on a share, so that the complete set equals the charge.
- **The fee is still changing**, such as a support fee that is a percentage of the month's spend: days that hold its
  shares are not settled until the fee is final. The settled boundary covers the whole answer, so that resource's other
  charges on those days wait too.
- **The charge is corrected later**: the plugin returns new shares, and the existing rule that a later bill replaces an
  earlier one applies.
- **A fee that is only predicted**: its shares are estimated, and the existing ban on estimates on settled days applies.
- **The whole charge and its shares in one answer**: forbidden, because it counts the money twice. If the whole charge is
  marked with the same charge identity, the split check reports that the total exceeds the charge. An unmarked whole
  charge cannot be detected, and the documentation says so.
- **One share that equals the whole charge**: allowed. A one-day charge need not be split, but marking it is not wrong.
- **A charge that starts or ends in the middle of a UTC day**, such as a fee billed from 08:00 UTC: a daily share is dated
  at UTC midnight, so the first one is dated before the charge starts. That is allowed, because its day overlaps the
  charge.
- **A share dated on a day outside the charge's period**: reported by the split check.
- **A share of $0**: allowed.
- **Shares of one charge on different pages**: the amount rule applies to all pages together. One page can prove that a
  total is too high, never that it is complete.
- **A billed result with no stated period** while coverage is set: treated as the day it is dated, as today. A plugin
  that hides a multi-day charge this way cannot be detected.
- **An impact-only result** (no cost reported): cannot be a share.
- **Credits and refunds**: results cannot hold negative costs today, so negative charges cannot be split.

## Requirements *(mandatory)*

### Functional Requirements

#### Marking a share

- **FR-001**: An actual-cost result MUST be able to carry an optional marking that says it is one share of a larger
  charge. The marking holds the charge's identity, its full amount, its start and exclusive end, and the split method.
- **FR-002**: A result without the marking MUST mean the plugin makes no statement about splitting.
- **FR-003**: A share's own cost MUST be the amount to add to totals. The full amount is information only, and the
  contract MUST tell hosts never to add it.
- **FR-004**: The method MUST be the plugin's own label. The contract MUST NOT limit how a plugin divides a charge, and
  hosts MUST NOT interpret the label.
- **FR-005**: The marking MUST work for shares across days, across resources, and across both.
- **FR-006**: The change MUST be additive and pass the breaking-change check. A host that ignores the marking MUST still
  get correct totals.
- **FR-007**: The marking MUST be carried unchanged through paged answers, batch answers, and the list of days to keep.

#### Rules for a valid split

- **FR-008**: The charge identity and method MUST be present, the full amount MUST be finite and greater than zero, and
  the charge's start MUST be before its end.
- **FR-009**: A share MUST report a cost that is finite and not negative, MUST be dated on a UTC day that overlaps the
  charge's period, and MUST NOT state a period that reaches outside the charge's period.
- **FR-010**: All shares of one charge in an answer MUST have exactly the same full amount, period, and method, and MUST
  NOT state different currencies.
- **FR-011**: The shares of one charge in an answer MUST NOT total more than the full amount, within the rounding
  tolerance the project already uses for allocated costs.
- **FR-012**: The contract MUST require that all shares of a charge, across every day and resource, total the full
  amount. It MUST say that validating one answer cannot prove this.
- **FR-013**: The contract MUST require that a share stays the same whatever window, page size, or batch is requested,
  unless the provider corrects the charge.
- **FR-014**: The contract MUST forbid returning both a charge and its shares.
- **FR-015**: The charge identity MUST be the same for every share of a charge on every request, and MUST differ between
  all charges a plugin returns, including successive months of a recurring fee.
- **FR-016**: The contract MUST say that shares of a charge that was really billed are billed, that shares of a predicted
  charge are estimated, and that a day is not settled while a charge with a share on it can still change.

#### Daily bills

- **FR-017**: The contract MUST state that, while billed coverage is set, every billed result that reports a cost and
  states a period has that period inside the UTC day it is dated.
- **FR-018**: While billed coverage is set, asking for the days to keep MUST return an error and no days when FR-008 to
  FR-011 or FR-017 is broken, even if no day is settled. For FR-017 the error MUST name the result and the stated period,
  and point the author to splitting. Without coverage there are no days to keep, as today.
- **FR-019**: No rule in this feature may make answer validation fail, or remove or change a cost in an answer. An answer
  that validates today MUST still validate, with the same total.

#### Checking

- **FR-020**: The SDK MUST offer a split check, separate from answer validation, that applies FR-008 to FR-011 to the
  results of one answer or of all its pages together.
- **FR-021**: The documentation MUST tell authors to use the split check in tests, and not to discard an answer because
  it fails.
- **FR-022**: The SDK MUST offer a check that a set of results, which the author states is complete, holds shares that
  total the full amount of each charge. It MUST accept results from several resources.
- **FR-023**: Each kind of failure MUST be distinguishable by callers, and split errors MUST name the charge.
- **FR-024**: The conformance suite MUST check FR-008 to FR-011 and FR-017, and MUST compare the shares at each time
  between two overlapping windows (FR-013), within a rounding tolerance relative to those shares. It MUST report a
  skip when the plugin returns neither shares nor billed coverage, or does not answer the requested window.

#### Parity and documentation

- **FR-025**: The Go, TypeScript, and Python SDKs MUST offer the split check with the same rules. The days to keep
  MUST follow FR-018 wherever an SDK offers them. Generated code MUST be current.
- **FR-026**: Mock plugins MUST be able to return a valid split charge.
- **FR-027**: The plugin developer guide MUST show the ten-day fee example, explain when to split and when to return the
  charge whole, and state the settlement delay for fees that are still changing.

### Key Entities

- **Charge**: an amount the provider bills for a period and one or more resources. Has an identity, a full amount, and a
  period.
- **Share**: one actual-cost result that holds part of a charge, for one resource and one period.
- **Complete set**: every share of a charge, across all of its days and resources. Its total equals the charge.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In the background example, the ten daily bills offered to a host total $220, and each day is $22.
- **SC-002**: The example with the fee returned whole always validates and totals $220. It never yields a $112 day.
- **SC-003**: Every rule in FR-008 to FR-011 and FR-017 has at least one passing and one failing test case.
- **SC-004**: The same shared test cases give the same pass or fail decision in all three SDKs.
- **SC-005**: Every existing test and conformance result is unchanged for plugins that return neither shares nor billed
  coverage.
- **SC-006**: Validating an answer that has neither uses no additional memory and is not measurably slower.
- **SC-007**: From one answer, a reader can recover the original amount, period, and method of every split charge.
- **SC-008**: A plugin author can add a split fee by following the guide's example alone.

## Assumptions

- **A marking, not a cost type.** "Support" says what a charge is for, and the FOCUS category, service, and description
  already say that. Tax, licenses, and shared networking are split too, so a list of types would keep growing.
- **The existing FOCUS allocation columns stay as they are.** They describe a split between resources and require a
  receiving resource, so they cannot describe a split across days. A plugin may set both.
- **Splitting is the plugin's work.** The project's constitution says the spec does not calculate, so the SDK checks
  splits but offers no function that makes them.
- **No known plugin is affected.** No current plugin returns multi-day charges beside daily ones, and
  rshade/finfocus#2757 records that no plugin release checked on 2026-12-29 sets billed coverage.
- **Actual costs only.** Projected costs, estimates, and scoped costs are out of scope.
- **Host behavior is out of scope.** `cost history collect-daily` in rshade/finfocus stays as it is, and will be
  re-evaluated once a plugin returns split charges. Until then it stores daily results without an unsplit charge.
- **One settled boundary per answer is kept.** A boundary per charge would remove the delay for changing fees, but it
  complicates every host. It can be added later.
