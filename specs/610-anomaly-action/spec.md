# Feature Specification: Anomaly Details on ANOMALY Recommendations

**Feature Branch**: `610-anomaly-action`

**Created**: 2026-12-06

**Status**: Draft

**Input**: User description: "feat(proto): carry anomaly details on ANOMALY recommendations. A plugin can
already report a cost anomaly its vendor detected: a `Recommendation` with
`RECOMMENDATION_CATEGORY_ANOMALY` and `RECOMMENDATION_ACTION_TYPE_INVESTIGATE` (#315). The message has no
typed place for what makes it an anomaly: the window, the expected and observed cost, and the deviation. Add
an `AnomalyAction` arm to `Recommendation.action_detail` (window start, end, detection time, expected and
observed cost, deviation and its unit, detection method, vendor anomaly type, evaluated metric, and billing
dimensions that scope an anomaly with no resource). Anomalies stay on `GetRecommendations`: no new RPC and
no new capability (decision of #315). SDK validation enforces five rules (window start set; window end after
start when set; expected and observed cost not negative when set; a scope of a resource or at least one
dimension; the arm only on category ANOMALY). Extend the mock anomaly data and conformance tests with a
resource-scoped, a dimension-scoped, and an ongoing anomaly. Document the arm, add the spec folder, and keep
the Go and TypeScript SDKs together. Closes #690"

The issue proposed field 22 for the arm. Field 22 is now `target_license_model` (spec 609), so the arm takes
the next free tag, 23 (see Assumptions and `research.md`).

## Clarifications

### Session 2026-12-06

`/speckit-clarify` was not required. The issue specifies the message and the five rules, and the remaining
rules were settled from the repository (see Design choices). One real fork remains and is listed under Owner
questions with a provisional default.

### Design choices

Items marked *default* were chosen here from the repository's existing patterns.

- **Anomalies stay on `GetRecommendations`.** No RPC, no capability value, no legacy metadata key. A plugin
  that reports anomalies is already a recommendations provider (issue 315, spec 040).
- **One typed arm, additive only.** `AnomalyAction` joins the `action_detail` oneof as field 23. Existing
  arms, fields, and the `metadata` map do not change. A plugin built before this change sends no arm and
  every old test still passes.
- **Amounts use the recommendation's currency.** The anomaly has no currency of its own. `expected_cost`
  and `observed_cost` use `RecommendationImpact.currency`, which stays required. The arm never carries
  savings: `RecommendationImpact` keeps its meaning (savings, current and projected cost) and an anomaly
  recommendation fills it as before.
- **The SDK computes nothing (Constitution III).** It never derives a deviation, a percent drift, or a
  difference from the expected and observed costs, and never checks that they agree with `deviation` or with
  `RecommendationImpact`. All values are the vendor's.
- **Action type is not constrained (*default*).** The existing comment says anomaly recommendations SHOULD
  use INVESTIGATE and other action types are valid but discouraged. The validator keeps that: the arm is
  valid with any non-unspecified action type.
- **The category rule is one way (*default*).** The arm is valid only on category ANOMALY. The category
  ANOMALY without the arm stays valid, so a plugin built before this change and a plugin that has no typed
  data both validate.
- **Scope (*default*).** An anomaly is scoped by `resource` or by at least one `dimensions` entry. See Owner
  question 1: a dimension-scoped anomaly has no resource, and the validator today requires one.
- **Finite numbers (*default*).** `expected_cost`, `observed_cost`, and `deviation` reject NaN and infinity
  when set. Only the two costs reject negatives. Deviation may be negative (observed below expected). Unset
  means unknown and zero is a real zero, as pointer presence says.
- **Time rules are structural (*default*).** `window_end` must be after `window_start` when both are set.
  `detected_at` is unconstrained: a vendor can detect an anomaly while it is ongoing or after it ended. A
  timestamp must be well formed. No rule reads the clock.
- **Length caps (*default*).** `deviation_unit`, `detection_method`, `anomaly_type`, and `metric` hold at
  most 128 bytes, as in spec 609. `dimensions` follow the metadata map rules already in the SDK: at most 32
  entries, a non-empty key of at most 64 printable ASCII bytes, and a value of at most 1024 bytes of UTF-8
  with no control characters.
- **Envelope-only elsewhere.** The scorer request validator ignores the arm, as it ignores the spot pair
  (604): a malformed anomaly never fails a scoring batch. A test pins this.
- **Dry-run is not applicable.** Recommendations carry no dry-run flag.
- **Mock and builder.** The mock plugin gains typed anomalies. `NewAnomalyRecommendation` builds a valid
  INVESTIGATE recommendation; its resource is a placeholder fixture the caller replaces, as for
  `NewSpotRecommendation` and `NewLicenseRecommendation`.

### Owner questions

1. **Dimension-scoped anomalies have no resource, but the recommendation validator requires one.**
   `ValidateRecommendation` rejects a recommendation with no `resource` or with an empty resource id or
   provider. The issue's scope rule ("resource or at least one dimension") cannot hold unless that changes.
   - *Option A (provisional default)*: when the `anomaly` arm is set and `dimensions` is non-empty, `resource`
     may be absent. A resource that is present is validated as before. Cost: a relaxation of one existing
     rule, applying only to the new arm, so no old payload changes outcome; hosts must read `resource`
     through nil-safe getters (Go getters and TypeScript optional access already do).
   - *Option B*: keep `resource` required and have a dimension-scoped plugin send a placeholder resource
     (provider and a synthetic id). Cost: nothing relaxes, but the resource id lies, hosts cannot tell a
     placeholder from a real resource, and the scope rule becomes decorative.
   - Recommendation: A. Everything below is written for A.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A host reads an anomaly without parsing text (Priority: P1)

A plugin reports a cost spike its vendor detected on one resource. The recommendation carries the window,
the expected and observed cost, the deviation and its unit, and the vendor's anomaly type, as typed fields.
A host maps them directly instead of reading the `metadata` map.

**Why this priority**: This is the issue's goal. Without it a host cannot show an anomaly's size or period.

**Independent Test**: Build an anomaly recommendation with the SDK helper, validate it, and read every field
back through a Go and a TypeScript client.

**Acceptance Scenarios**:

1. **Given** an ANOMALY recommendation with the arm set, a window start, both costs, and a resource, **When**
   it is validated, **Then** it is valid.
2. **Given** the same recommendation with a currency in `RecommendationImpact`, **When** a host reads it,
   **Then** the costs are in that currency and the savings are untouched.
3. **Given** an anomaly with a deviation of 3.2 and the unit "stddev", **When** a host reads it, **Then** it
   gets the number and the unit, and no value is computed by the SDK.

---

### User Story 2 - A vendor anomaly with no resource is scoped by dimensions (Priority: P1)

A vendor keys anomalies by billing dimensions such as account, region, and service. The plugin reports the
anomaly with a `dimensions` map and no resource. A host shows the dimensions as the scope.

**Why this priority**: Without it the vendor's main shape can only be carried in a string map.

**Independent Test**: Validate a dimension-scoped anomaly with no resource, and one with neither a resource
nor a dimension.

**Acceptance Scenarios**:

1. **Given** an anomaly with one dimension and no resource, **When** validated, **Then** it is valid
   (Owner question 1, option A).
2. **Given** an anomaly with no resource and no dimensions, **When** validated, **Then** validation rejects
   it and names the scope.
3. **Given** an anomaly with a resource and dimensions both, **When** validated, **Then** it is valid.

---

### User Story 3 - An ongoing anomaly has no end (Priority: P2)

An anomaly is still happening. The plugin sets the window start and leaves the end unset. A host reads that
as ongoing.

**Why this priority**: Vendors report open anomalies; a required end would force a made-up value.

**Independent Test**: Validate an anomaly with no `window_end`, one whose end equals the start, and one whose
end precedes the start.

**Acceptance Scenarios**:

1. **Given** an anomaly with a start and no end, **When** validated, **Then** it is valid.
2. **Given** an end equal to or before the start, **When** validated, **Then** validation rejects it.
3. **Given** no window start, **When** validated, **Then** validation rejects it.

---

### User Story 4 - Bad values and misplaced arms are rejected (Priority: P2)

The validator rejects a negative or non-finite cost, a non-finite deviation, an over-long text field, an
oversized dimensions map, and the arm on a category other than ANOMALY.

**Why this priority**: A host must be able to trust a validated anomaly.

**Independent Test**: A table test covers every rule with the field named in the error.

**Acceptance Scenarios**:

1. **Given** an expected cost of -1, NaN, or infinity, **When** validated, **Then** it is rejected and the
   field is named.
2. **Given** a deviation of -2.5, **When** validated, **Then** it is valid.
3. **Given** the arm on a RIGHTSIZING recommendation, **When** validated, **Then** it is rejected.
4. **Given** a recommendation of category ANOMALY with no arm, **When** validated, **Then** it is valid, as
   before.

---

### User Story 5 - Plugin authors see the arm in the testing tools (Priority: P3)

The mock plugin and the conformance tests carry resource-scoped, dimension-scoped, and ongoing anomalies,
and the examples cover four providers, so a plugin author can test against typed data.

**Why this priority**: Conformance and examples are how plugin authors learn the contract.

**Independent Test**: Run the anomaly conformance tests and the every-file examples test.

**Acceptance Scenarios**:

1. **Given** the mock plugin, **When** a client lists anomaly recommendations, **Then** it gets one
   resource-scoped, one dimension-scoped, and one ongoing anomaly, all passing the anomaly rule.
2. **Given** each file under `examples/anomaly/`, **When** the examples test loads it, **Then** it decodes
   and validates.

---

### Edge Cases

- A recommendation with the arm and an unspecified action type is rejected by the existing action type rule.
- An arm with every field unset except the start and one dimension is valid.
- `window_end` set and `window_start` unset reports the missing start first.
- A `detected_at` after `window_end`, or before `window_start`, is valid.
- Two anomalies with the same dimensions are two recommendations with different ids.
- A `deviation_unit` is optional. A deviation with no unit is valid; the host shows the number only.
- A plugin built before this change sends no arm and no dimensions; nothing changes for it.
- A vendor's anomaly type, metric, or method is free text, never an enum. An unknown value is shown as is.
- `metadata` and `resource.tags` stay valid and unchanged beside the arm.
- The scorer request validator accepts a recommendation whose arm is malformed.

## Requirements *(mandatory)*

### Functional Requirements

#### Message and wire contract

- **FR-001**: `Recommendation.action_detail` MUST gain an `anomaly` arm of a new `AnomalyAction` message,
  field 23, the next free tag on `origin/main` (22 is `target_license_model`).
- **FR-002**: `AnomalyAction` MUST carry: `window_start`, `window_end`, `detected_at` (timestamps);
  optional `expected_cost`, `observed_cost`, `deviation` (doubles); `deviation_unit`, `detection_method`,
  `anomaly_type`, `metric` (strings); and `dimensions` (a string map), with the field numbers and comments
  in the issue.
- **FR-003**: The change MUST be additive: no renumbering, no `reserved` statement, no new RPC, no new
  capability value, and `buf breaking` passes against `main`.
- **FR-004**: Amounts MUST use `RecommendationImpact.currency`. The arm MUST NOT carry a currency.
  `RecommendationImpact` MUST keep its meaning and stay required.
- **FR-005**: The `RECOMMENDATION_CATEGORY_ANOMALY` and `RECOMMENDATION_ACTION_TYPE_INVESTIGATE` comments
  MUST name the arm.

#### Validation

- **FR-006**: The recommendation validator MUST reject an anomaly arm whose `window_start` is unset or
  not well formed.
- **FR-007**: It MUST reject a `window_end` that is set and not after `window_start`.
- **FR-008**: It MUST reject an `expected_cost` or `observed_cost` that is set and negative, NaN, or
  infinite, and a `deviation` that is set and NaN or infinite. A negative deviation is valid.
- **FR-009**: It MUST reject an anomaly with no scope: no resource and no `dimensions` entry.
- **FR-010**: It MUST reject the arm on a category other than ANOMALY. A recommendation of category ANOMALY
  with no arm MUST stay valid.
- **FR-011**: It MUST reject a `deviation_unit`, `detection_method`, `anomaly_type`, or `metric` over 128
  bytes, and a `dimensions` map that breaks the metadata map rules (entries, key, and value).
- **FR-012**: When the arm is set with a non-empty `dimensions` map, `resource` MAY be absent. A resource
  that is present MUST be validated as before. (Owner question 1, option A, provisional.)
- **FR-013**: The validator MUST NOT read the clock, compute a deviation or a percent drift, or compare the
  costs with `deviation` or with `RecommendationImpact`.
- **FR-014**: The rule MUST live in `sdk/go/testing` with `pluginsdk` delegating (import cycle), expose
  sentinel errors, be guarded at the call site in `ValidateRecommendation`, and keep any `fmt.Errorf` wrap
  in a helper outside the public validator. A table test MUST cover each rule.
- **FR-015**: The scorer request validator MUST ignore the arm, pinned by a test as for the spot pair.

#### SDKs, mock, and conformance

- **FR-016**: The Go SDK MUST provide `NewAnomalyRecommendation` (an INVESTIGATE recommendation of category
  ANOMALY carrying the arm with a window start; placeholder resource, documented); callers set the other
  arm fields on the returned message. The TypeScript SDK MUST provide an `AnomalyActionBuilder` that sets
  every field of the arm.
- **FR-017**: The mock plugin MUST report a resource-scoped, a dimension-scoped, and an ongoing anomaly, all
  passing the anomaly rule. The mock keeps its existing negative overspend savings (spec 040 requires them),
  which `ValidateRecommendationImpact` rejects, so the full recommendation validator runs on a copy with the
  savings zeroed. The anomaly conformance tests MUST assert them and the rules.
- **FR-018**: A Standard conformance check MAY be added only if it fits the 604 pattern (it follows
  pagination, skips plugins that do not declare recommendations, and judges no values). The plan decides.

#### Cross-cutting

- **FR-019**: The valid path of `ValidateRecommendation` MUST stay at zero allocations and within 10 percent
  of `main` on `BenchmarkValidateRecommendation` for a recommendation with no arm.
- **FR-020**: Examples under `examples/anomaly/` MUST cover AWS, Azure, GCP, and Kubernetes (Constitution
  II), and an every-file test MUST load and validate each one.
- **FR-021**: The documentation MUST describe the arm where the anomaly category is documented, the README
  sync lists MUST be updated, and CLAUDE.md MUST gain a pattern section, a Recent Changes entry, and an
  Active Technologies entry, by hand.
- **FR-022**: The Go and TypeScript SDKs, generated bindings, tests, and docs MUST change in the same pull
  request. Generated connect code MUST NOT change.

### Key Entities

- **Anomaly action**: The typed details of one vendor-detected cost anomaly: window, costs, deviation, and
  scope.
- **Anomaly window**: A start (required, inclusive), an end (optional, exclusive; unset means ongoing), and a
  detection time.
- **Anomaly scope**: A resource, billing dimensions, or both.
- **Deviation**: The vendor's number and its unit. The SDK never derives it.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can read the window, costs, deviation, and scope of an anomaly from typed fields, with
  no text parsing, in each of the four provider examples.
- **SC-002**: A plugin built before this change passes every existing test and `buf breaking` unchanged.
- **SC-003**: Every one of the five issue rules, the finite-number rule, and each length cap has a failing
  and a passing test case.
- **SC-004**: `BenchmarkValidateRecommendation` on an anomaly-free recommendation stays at 0 allocs/op and
  within 10 percent of `main`.
- **SC-005**: The mock plugin's resource-scoped, dimension-scoped, and ongoing anomalies all pass the anomaly rule, and
  the examples test passes for every file under `examples/anomaly/`.
- **SC-006**: The TypeScript builder can set every field of the arm, and a built arm round-trips through
  a `Recommendation`.

## Assumptions

- On 2026-12-06 the highest `Recommendation` field is 22 (`target_license_model`, spec 609) and there is no
  reserved or held number above it, so the arm is 23. The issue's "22" is out of date.
- Core maps the typed fields to its anomaly view in a separate change (rshade/finfocus#2379); each plugin
  maps its vendor's data in its own repository (for example rshade/finfocus-plugin-flexera#38).
- A vendor's expected and observed amounts over the window are totals in the recommendation's currency.
- Out of scope: a dedicated anomaly RPC (rejected in issue 315), how core displays anomalies, how a plugin
  maps its vendor, and any enum for anomaly type or deviation unit.
