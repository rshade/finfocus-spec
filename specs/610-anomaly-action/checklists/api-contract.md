# API Contract Requirements Quality Checklist: Anomaly Details

**Purpose**: Reviewer check of the wire and SDK contract requirements, before implementation

**Created**: 2026-12-06

**Feature**: [spec.md](../spec.md)

**Note**: This checklist is reviewer-owned. `[x]` means the reviewer judged the requirement text adequate;
it does not mean work is done.

## Wire Compatibility

- [ ] CHK001 Is the tag of the new arm stated with its verification source, and is the issue's outdated number called
  out? [Traceability, Spec §FR-001, Assumptions]
- [ ] CHK002 Are the additive-only guarantees (no renumber, no `reserved`, no RPC, no capability) explicit and
  testable by `buf breaking`? [Measurability, Spec §FR-003]
- [ ] CHK003 Is the generated-code boundary (which files may change, which may not) specified? [Completeness, Spec
  §FR-022]
- [ ] CHK004 Is it stated which existing fields keep their meaning (`RecommendationImpact`, `metadata`, `resource`)?
  [Consistency, Spec §FR-004]
- [ ] CHK005 Is the currency source defined once, with no second currency on the arm? [Clarity, Spec §FR-004]

## Validator Rules

- [ ] CHK006 Is each of the five issue rules mapped to one requirement with a stated failure outcome? [Completeness,
  Spec §FR-006..FR-010]
- [ ] CHK007 Is "well formed" for a timestamp defined, and is "after" defined for equal timestamps? [Clarity, Spec
  §FR-006, FR-007]
- [ ] CHK008 Is the treatment of negative, NaN, and infinite values stated per field, including that a negative
  deviation is valid? [Clarity, Spec §FR-008]
- [ ] CHK009 Are the length and map caps quantified for every free-text field and for `dimensions`? [Measurability,
  Spec §FR-011]
- [ ] CHK010 Is the interaction with action type and with the existing resource rule defined without conflict?
  [Consistency, Spec §FR-010, FR-012]
- [ ] CHK011 Is the first reported error defined when several rules fail at once? [Gap]
- [ ] CHK012 Is the exclusion of computed checks (deviation, drift, savings agreement) explicit? [Clarity, Spec §FR-013]
- [ ] CHK013 Is the owner question on the resource requirement stated with both options, costs, and a provisional
  default? [Completeness, Spec Owner questions]

## Go and TypeScript Parity

- [ ] CHK014 Are the Go builder, options, and sentinels named, and is the TypeScript counterpart required to match?
  [Completeness, Spec §FR-016]
- [ ] CHK015 Is it stated that the TypeScript side does not repeat validation? [Clarity, plan R10]
- [ ] CHK016 Is the placeholder resource of the builder documented as a placeholder? [Clarity, Spec §FR-016]

## Performance

- [ ] CHK017 Is the performance bound quantified (allocations, percent of `main`) and tied to one named benchmark?
  [Measurability, Spec §FR-019]
- [ ] CHK018 Is the A/B method specific enough to repeat, including how drift is controlled? [Clarity, plan R6]
- [ ] CHK019 Is a fallback defined if the guard exceeds the bound? [Coverage, plan R6]

## Scenarios and Edge Cases

- [ ] CHK020 Are resource-scoped, dimension-scoped, both-scoped, and neither-scoped cases each covered by an
  acceptance scenario? [Coverage, Spec User Stories 1-2]
- [ ] CHK021 Is the ongoing anomaly (no end) covered, with the equal-end boundary? [Coverage, Spec User Story 3]
- [ ] CHK022 Is the behaviour for a pre-change plugin (no arm, category ANOMALY) stated? [Coverage, Spec §FR-010, Edge
  Cases]
- [ ] CHK023 Is the scorer's treatment of a malformed arm, and of a missing resource, specified? [Gap, Spec §FR-015]
- [ ] CHK024 Is the host risk of a nil resource documented as a requirement on the docs? [Gap, plan R3]

## Docs, Examples, and Dependencies

- [ ] CHK025 Are the examples required to cover four providers, with a test that fails if the directory is empty?
  [Measurability, Spec §FR-020]
- [ ] CHK026 Are the doc locations (guide, README sync lists, CLAUDE.md sections) enumerated? [Completeness, Spec
  §FR-021]
- [ ] CHK027 Are the downstream follow-ups (core and plugin) recorded as out of scope with references? [Dependency,
  Spec Assumptions]
- [ ] CHK028 Is the decision of whether to add a Standard conformance check made and justified? [Clarity, Spec
  §FR-018, plan R8]

## Notes

- `/speckit-implement` reads checklist state but does not modify markers.
