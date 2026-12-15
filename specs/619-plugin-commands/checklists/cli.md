# CLI Requirements Checklist: Plugin manifest, info, and config commands

**Purpose**: Requirements-quality review for the command contract before implementation is treated as done
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

**Note**: `[x]` means a reviewer accepts the requirement text. It does not record that code passed a test. Items below
are unchecked for the reviewer.

## Requirement Completeness

- [ ] CHK001 Are the three new commands named, and is the unchanged handshake listed as its own behavior? [Completeness,
      Spec §FR-001, Spec §FR-002]
- [ ] CHK002 Is every binary-owned manifest field enumerated, including the method list? [Completeness, Spec §FR-004,
      Spec §FR-013]
- [ ] CHK003 Are author, description, and installation method each given a source order and a failure when absent?
      [Completeness, Spec §FR-006]

## Requirement Clarity

- [ ] CHK004 Is the version normalization specified as removing one leading "v" and refusing to drop a prerelease?
      [Clarity, Spec §FR-005]
- [ ] CHK005 Is "canonical" tied to the existing manifest rules rather than left as a quality word? [Clarity, Spec
      §FR-009, Assumptions]
- [ ] CHK006 Is "configuration" defined as advertised settings in the process environment? [Clarity, Spec §FR-011,
      Assumptions]

## Requirement Consistency

- [ ] CHK007 Does the info command's raw spec version agree with the manifest command's normalized spec version, with
      both behaviors stated? [Consistency, Spec §FR-005, Spec §FR-010, contracts/cli.md]
- [ ] CHK008 Does an empty resource hint preserve template types in the spec, the data model, and the research note?
      [Consistency, Spec §FR-008]

## Acceptance Criteria Quality

- [ ] CHK009 Can a reader tell pass from fail when a template disagrees with the binary on name, version, and spec
      version? [Measurability, Spec §SC-002]
- [ ] CHK010 Is secret absence stated as zero occurrences of both the default and the environment value? [Measurability,
      Spec §SC-003]

## Scenario Coverage

- [ ] CHK011 Are success, missing-supplement, and template-overwrite scenarios all present for the manifest command?
      [Coverage, Spec §User Story 1]
- [ ] CHK012 Are unset-required, default-satisfies-required, and wrong-type scenarios all present for configuration
      checks? [Coverage, Spec §User Story 3]

## Edge Case Coverage

- [ ] CHK013 Is the empty-provider case required to fail rather than invent a provider? [Edge Case, Spec §Edge Cases]
- [ ] CHK014 Is a plugin with no plugin info specified for every new command, including stdout? [Edge Case, Spec §Edge
      Cases, Spec §FR-012]

## Non-Functional Requirements

- [ ] CHK015 Is the prohibition on quoting secret values, defaults, descriptions, and enum values in errors stated for
      both new output and existing settings failures? [Security, Spec §FR-011, Spec §Edge Cases]

## Dependencies & Assumptions

- [ ] CHK016 Is issue #726 named as a follow-on that this feature does not implement? [Dependency, Assumptions]
- [ ] CHK017 Is the decision to leave the conformance suite and the shared SDK README unchanged recorded? [Assumption,
      Assumptions]

## Ambiguities & Conflicts

- [ ] CHK018 Is the difference between always-served methods and advertised capabilities acknowledged so a reader does
      not treat a mismatch as an unspecified conflict? [Clarity, Spec §FR-013]

## Notes

- Focus: command contract and secret handling. Depth: standard. Audience: PR reviewer.
- Generated unchecked. The reviewer marks items.
