# Contract Checklist: Billed Coverage on Actual Cost Answers

**Purpose**: Check that the coverage, pagination, and compatibility requirements are well written

**Created**: 2026-12-27

**Feature**: [spec.md](../spec.md)

**Ownership**: Reviewer-owned. `[x]` means the reviewer found the requirement well written, not that the work is done.

## Requirement Completeness

- [ ] CHK001 Are presence, boundary, and ordering rules specified for every coverage field? [Completeness, Spec
  §FR-005]
- [ ] CHK002 Are the rules for both answers that can carry coverage documented? [Completeness, Spec §FR-001, §FR-003]
- [ ] CHK003 Are host obligations separated from plugin obligations? [Completeness, Spec §FR-014]

## Requirement Clarity

- [ ] CHK004 Is "settled day" defined with exact inclusive and exclusive bounds? [Clarity, Key Entities]
- [ ] CHK005 Is "known to be partial" defined by observable conditions? [Clarity, Spec §FR-010]
- [ ] CHK006 Is it explicit whether a $0 result and an impact-only result satisfy the billed rule? [Clarity, Edge
  Cases]

## Requirement Consistency

- [ ] CHK007 Does the replacement ranking agree with the existing host ranking? [Consistency, Spec §FR-016,
  Assumptions]
- [ ] CHK008 Do the single-answer and joined-page rules agree on which failures each reports? [Consistency, Spec
  §FR-010, §FR-011]

## Acceptance Criteria Quality

- [ ] CHK009 Can "validates exactly as before" be verified objectively? [Measurability, Spec §FR-002, §SC-003]
- [ ] CHK010 Is "not measurably slower" tied to a comparison method? [Measurability, Spec §SC-004]

## Scenario and Edge Case Coverage

- [ ] CHK011 Are last pages without a total count addressed? [Coverage, Edge Cases]
- [ ] CHK012 Are answers in which nothing or everything has settled addressed? [Edge Case]
- [ ] CHK013 Are provenance values from newer plugins addressed? [Coverage, Edge Cases]
- [ ] CHK014 Is the outcome defined for plugins that refuse the conformance request? [Coverage, Spec §FR-013]

## Dependencies and Assumptions

- [ ] CHK015 Is work in other repositories listed as out of scope? [Dependency, Assumptions]
- [ ] CHK016 Is the batch addition, which goes beyond the issue, justified? [Assumption, Assumptions]

## Notes

- `/speckit-implement` reads the state of this checklist but does not change it.
