# Feature Specification: Impact Metrics on Recommendation Impact

**Feature Branch**: `611-recommendation-impact-metrics`

**Created**: 2026-12-13

**Status**: Implemented

**Input**: Issue #708, "feat(proto): carry impact metrics on RecommendationImpact" (epic
rshade/finfocus#2384, ITAM and lifecycle cost). Closes #708.

## Clarifications

`/speckit-clarify` was not required. The issue fixes the field numbers, the reading rules, and the
validation rules; the one open choice (exact canonical units) is recorded under Assumptions.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Report the emissions change of a recommendation (Priority: P1)

A plugin recommends a generation upgrade (for example, one instance type to a newer one). It already
estimates the carbon footprint of both the current and the recommended type. It reports those two
estimates on the recommendation's impact, next to the current and projected cost, over the same
projection period. A host reads both lists and shows the change per metric kind (projected minus
current) without parsing free-form metadata keys or holding any provider data.

**Why this priority**: Today the impact carries money only, so plugins that already know the
emissions effect have no typed place to report it. Everything downstream (host display, scorer
weighting, plugin emission) depends on this contract.

**Independent Test**: Build a recommendation whose impact carries a current and a projected carbon
footprint, validate it, send it through the in-memory test harness, and read both lists back
unchanged.

**Acceptance Scenarios**:

1. **Given** an impact with a current carbon footprint of 1200 gCO2e and a projected one of 950 gCO2e,
   **When** it is validated, **Then** validation succeeds and a host reads both values and units back
   unchanged.
2. **Given** an impact with carbon, energy, and water on both sides, **When** it is validated, **Then**
   validation succeeds and every entry round-trips unchanged.
3. **Given** an impact whose money fields are set, **When** the metric lists are added, **Then** the
   money fields are unchanged and the metrics are never summed into or compared with them.

---

### User Story 2 - Keep unknown distinct from zero (Priority: P1)

A host must never invent a comparison the plugin did not make. An empty list means the plugin does not
know the metrics. A kind present on only one side means there is no comparison for that kind. A host
must not treat a missing side as zero, while a reported value of zero is a real zero.

**Why this priority**: A host that read "missing" as zero would show a full reduction or a full
increase that never happens. The contract has to make the difference explicit.

**Independent Test**: Validate impacts with no metrics, with metrics on one side only, and with a kind
present on one side only; all pass, and the documented reading rule says which comparisons exist.

**Acceptance Scenarios**:

1. **Given** an impact with neither list set, **When** it is validated, **Then** validation succeeds,
   so every recommendation built before this change stays valid.
2. **Given** an impact with a current carbon value and no projected list, **When** it is validated,
   **Then** validation succeeds and the documented rule says there is no carbon comparison.
3. **Given** an impact whose projected carbon value is 0, **When** it is validated, **Then** validation
   succeeds and the value means zero emissions, not unknown.

---

### User Story 3 - Reject malformed metrics with a clear error (Priority: P1)

A plugin author who reports a metric with no kind, an unknown kind, a value that is negative or not a
finite number, a unit that does not belong to the kind, a missing entry, or the same kind twice in one
list gets a validation error that names the list, the entry, and the problem.

**Why this priority**: Hosts can only trust the lists if malformed data fails at the plugin, not as a
wrong number in a host.

**Independent Test**: Validate impacts that each break one rule and check that each returns its own
matchable error and that the message names the offending list and position.

**Acceptance Scenarios**:

1. **Given** an entry with kind UNSPECIFIED or a value outside the defined kinds, **When** validated,
   **Then** validation fails with the invalid-kind error.
2. **Given** an entry whose value is negative, NaN, or infinite, **When** validated, **Then**
   validation fails with the invalid-value error.
3. **Given** a carbon entry with unit "kWh", or any entry with an empty unit, **When** validated,
   **Then** validation fails with the invalid-unit error.
4. **Given** two carbon entries in the projected list, **When** validated, **Then** validation fails
   with the duplicate-kind error; one carbon entry in each list is valid.
5. **Given** a missing (null) entry in either list, **When** validated, **Then** validation fails with
   the missing-entry error.

---

### User Story 4 - Verify plugins through conformance and test helpers (Priority: P2)

A plugin author runs the conformance suite and the existing recommendation check also applies the new
rules to the recommendations the plugin returns. Plugins that never set the lists pass. Test helpers
and the mock plugin can produce recommendations with metrics without hand-building messages.

**Why this priority**: Conformance is how the ecosystem finds plugins that emit bad data, but the
contract is usable before the check exists.

**Independent Test**: Run the conformance suite against a mock plugin that returns valid metrics
(passes), one that returns none (passes), and one that returns an invalid entry (fails naming the rule).

**Acceptance Scenarios**:

1. **Given** a plugin whose recommendations carry valid metrics, **When** conformance runs, **Then**
   the recommendation check passes.
2. **Given** a plugin whose recommendations carry no metrics, **When** conformance runs, **Then** the
   check passes and its result is unchanged from today.
3. **Given** a plugin returning a carbon entry with a negative value, **When** conformance runs,
   **Then** the check fails and names the recommendation and the rule.

---

### User Story 5 - Adopt the change from the documentation (Priority: P2)

Host and plugin authors find the two lists in the plugin developer guide and SDK documentation: what
each list means, that they share the money fields' projection period, the canonical unit per kind, the
"empty means unknown" and "one side only means no comparison" rules, and that a host derives the change
as projected minus current.

**Why this priority**: The aws-public plugin and finfocus core adopt the fields after release, from the
documentation alone.

**Independent Test**: Follow the guide to set the lists in a sample plugin and read them in a sample
host with no other source.

**Acceptance Scenarios**:

1. **Given** the updated guide, **When** a plugin author looks up recommendation impact, **Then** they
   find both lists, the period, the unit per kind, and both reading rules.
2. **Given** an older host that predates the fields, **When** it decodes a recommendation that carries
   them, **Then** it ignores them with no error.

---

### Edge Cases

- Both lists empty: valid; the plugin knows no metrics.
- One list empty, the other set: valid; no comparison exists for any kind.
- Same kind on both sides: valid; that is the comparison case. Different kinds on each side: valid; no
  comparison for either kind.
- A value of exactly 0: valid and means zero, not unknown.
- Very large finite values: valid; no upper bound is imposed.
- A unit in a different case or scale (for example "kgco2e", "kgCO2e", "Wh"): invalid; one canonical
  unit per kind, no conversion.
- Kind values outside the defined set (sent by a newer or broken peer): invalid on this side.
- A nil impact or nil recommendation: keeps the existing errors and never reaches the new rules.
- Recommendations embedded in a scoring request: pass through without the new rules, as with the
  spot, license, and anomaly fields.
- An action whose purpose is emissions rather than cost: out of scope; categories and reasons are
  unchanged.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A recommendation's impact MUST be able to carry a list of the resource's current
  sustainability metrics and a list of its projected metrics after the recommendation is applied,
  using the existing impact-metric kinds, values, and units that cost results use.
- **FR-002**: Both lists MUST cover the same projection period as the impact's money fields.
- **FR-003**: An empty list MUST mean the metrics are unknown. A kind present in only one list MUST
  mean no comparison for that kind, and hosts MUST NOT read the missing side as zero.
- **FR-004**: The change for a kind MUST be derivable as projected minus current. The contract MUST
  NOT add a separate savings or delta metric.
- **FR-005**: Validation MUST reject an entry whose kind is UNSPECIFIED or outside the defined kinds. A
  kind added to the enum later stays invalid here until it is given a canonical unit (FR-007).
- **FR-006**: Validation MUST reject an entry whose value is negative, NaN, or infinite, and MUST accept
  zero.
- **FR-007**: Validation MUST reject an entry whose unit is not the canonical unit of its kind: carbon
  footprint "gCO2e", energy consumption "kWh", water usage "L". Matching is exact.
- **FR-008**: Validation MUST reject a list that holds the same kind more than once, and a list that
  holds a missing (null) entry.
- **FR-009**: Each failure mode in FR-005 to FR-008 MUST return its own named, matchable error, and the
  message MUST name the list and the entry position. Validation stops at the first failure: the current
  list is checked before the projected list, entries in order, and each entry in the order missing,
  kind, value, unit, duplicate.
- **FR-010**: Validation MUST accept an impact with neither list set, so existing plugins stay valid.
- **FR-011**: Validation MUST NOT sum or compare the metrics with each other or with the money fields,
  and MUST NOT require both lists to cover the same kinds.
- **FR-012**: The conformance suite's recommendation check MUST apply the rules to returned
  recommendations and pass for plugins that never set the lists.
- **FR-013**: The mock plugin and test helpers MUST let tests produce recommendations with valid
  metrics without hand-building messages; existing helpers and fixtures MUST keep their behavior.
- **FR-014**: The scorer request validator MUST NOT apply the new rules.
- **FR-015**: The TypeScript client MUST expose both lists through its regenerated bindings.
- **FR-016**: The plugin developer guide and the SDK documentation MUST document both lists, the
  period, the canonical units, and both reading rules.
- **FR-017**: The change MUST be wire-compatible: fields 9 and 10 are the only additions, existing
  fields keep their numbers and meanings, and the breaking-change check passes. It ships in a minor
  release through the release automation.
- **FR-018**: Validating a recommendation whose impact has neither list set MUST NOT allocate or slow
  down measurably versus today. Validating valid metric lists MUST NOT allocate either; only a failure
  builds an error message.

### Key Entities

- **Recommendation impact**: The existing money effect of a recommendation (estimated savings, current
  and projected cost, projection period). Gains current and projected impact-metric lists.
- **Impact metric**: An existing kind, value, and unit triple (carbon footprint, energy consumption,
  water usage), already used on projected and actual cost results.
- **Metric kind**: The existing set of sustainability metric kinds, each with one canonical unit.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can show the emissions change of a recommendation from typed fields alone; a round
  trip returns every entry unchanged in 100% of tested cases.
- **SC-002**: Every rule in FR-005 to FR-008 has at least one passing test, including zero, NaN, both
  infinities, a negative value, each wrong unit, a duplicate kind, and a missing entry, in each list.
- **SC-003**: All existing recommendation tests and conformance runs pass unchanged, and plugins that
  never set the lists pass the conformance check.
- **SC-004**: The breaking-change check, proto lint, and the repository's full lint and test runs pass.
- **SC-005**: A host or plugin author can adopt the lists from the guide alone.
- **SC-006**: The recommendation validation benchmark with the lists unset shows no measurable
  regression and no new allocations.

## Assumptions

- Fields 9 and 10 are free on the impact message (the highest is 8), as the issue states.
- The canonical units are the ones the metric-kind definitions already name and the mock plugin
  already emits on cost results. Exact matching was chosen over accepting scaled units so a host never
  converts; plugins convert to the canonical unit.
- Zero is a reported value. Unknown is expressed by leaving the entry out, matching the issue's
  "empty means unknown".
- The scorer request validator stays envelope-only, matching the spot, license, and anomaly features.
- No provider data, carbon model, or delta helper is added; filling the fields (aws-public) and showing
  them (core) are follow-ups in other repositories.
- The existing cost-result impact metrics keep their current, looser validation; this feature does not
  tighten them.
