# Feature Specification: Manifest Spec Version Matches Plugin Info

**Feature Branch**: `615-manifest-version`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "feat(testing): opt-in check that the manifest spec_version matches
GetPluginInfo. A plugin states its spec version in the manifest and at runtime, and nothing checks
that they agree. Add opt-in Basic check RPCCorrectness_SpecVersionMatchesManifest, registered only
when the suite is given the manifest spec version, comparing it with the GetPluginInfo snapshot the
suite already holds. Add pluginsdk.CheckManifestSpecVersion for a loaded manifest. Closes #726"

## Clarifications

`/speckit-clarify` was not required. The assessment
(`.specify/assessments/manifest-spec-version/decision.md`, verdict go) settled the three choices
that change behavior:

- The two spellings of one release agree. The manifest schema writes `0.8.1` and plugin info writes
  `v0.8.1`. One leading `v` is ignored. The rest of each string is compared exactly.
- A plugin that does not implement plugin info passes the check without a comparison.
- The helper compares a loaded manifest with the spec version the SDK binary was built with.

### Issue claims verified in this worktree

- **Confirmed**: `GetPluginInfo` spec_version defaults to the compiled SDK version and can be
  overridden. The manifest spec version is checked only as a semver string. No conformance check
  compares them.
- **Confirmed**: The name checks are the pattern for an opt-in Basic check that reads the plugin-info
  snapshot and stays off the default list.
- **Confirmed**: The manifest schema rejects a leading `v`, and the runtime validator requires one.
  A raw string compare would fail a correct plugin.
- **Not re-checked**: The issue's survey of published plugin repositories, and the docs-only fix in
  opencost#139. This session made no remote calls. Those claims are not used as acceptance criteria.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Certification catches a stale manifest (Priority: P1)

A plugin author runs certification and supplies the spec version written in the plugin manifest.
When the running plugin reports a different spec version, certification fails and names both
versions. When they are the same release, certification passes.

**Why this priority**: This is the agreement the host needs before it starts the plugin.

**Independent Test**: Run Basic certification with a manifest version supplied. A plugin that reports
that release passes. A plugin that reports another release fails, and the failure names both
versions.

**Acceptance Scenarios**:

1. **Given** a manifest version and a plugin that reports the same release, **When** Basic
   certification runs with that version supplied, **Then** the spec-version check passes.
2. **Given** the manifest spelling without a leading `v` and a plugin that reports the same release
   with a leading `v`, **When** the check runs, **Then** it passes.
3. **Given** a manifest version and a plugin that reports a different release, **When** the check
   runs, **Then** it fails, the failure is recognizable as this check, and the failure text quotes
   both versions.
4. **Given** a plugin that implements plugin info itself and returns a chosen spec version, **When**
   the check runs, **Then** the comparison uses that returned version.

---

### User Story 2 - Existing certification is unchanged (Priority: P1)

A plugin author runs certification the way they do today and does not supply a manifest version.
The spec-version check is absent. Results and check counts stay as they were, including when the
plugin would have failed the check.

**Why this priority**: Certification counts are a published result. An SDK bump must not change them
for callers who did not ask for the new check.

**Independent Test**: Run Basic certification twice on a plugin whose reported version differs from
a version nobody supplied. The two runs have the same totals, and neither reports this failure.

**Acceptance Scenarios**:

1. **Given** no manifest version was supplied, **When** certification runs at Basic, **Then** the
   spec-version check is not in the run and the check count matches a run from before this feature.
2. **Given** an empty manifest version was supplied, **When** certification runs, **Then** the check
   is still absent.

---

### User Story 3 - A plugin with no plugin info is not punished (Priority: P2)

A plugin author supplies a manifest version, but the plugin does not implement plugin info. The
check passes without inventing a version to compare.

**Why this priority**: Older plugins have no runtime spec version. Failing them would make the
opt-in unusable.

**Independent Test**: Run the opted-in check against a plugin whose plugin-info call is
unimplemented. The check passes and does not report a version mismatch.

**Acceptance Scenarios**:

1. **Given** a manifest version and a plugin with no plugin info, **When** the check runs, **Then**
   it passes and does not name a mismatch.

---

### User Story 4 - A test can check a loaded manifest (Priority: P2)

A plugin author loads the manifest in a test and asks whether it names the spec version this SDK
binary was built with. They do not have to run certification.

**Why this priority**: Some plugin repos already load the manifest in tests and only need the
comparison.

**Independent Test**: Load a manifest whose spec version is the SDK release, with and without a
leading `v`. The helper accepts both. A different version, a missing specification, and a nil
manifest fail and name the SDK version.

**Acceptance Scenarios**:

1. **Given** a manifest loaded from its file whose spec version is the SDK release, **When** the
   helper runs, **Then** it succeeds.
2. **Given** a manifest whose spec version is a different release, **When** the helper runs,
   **Then** it fails and the failure quotes both versions.

### Edge Cases

- A second leading `v` (`vv1.2.3`) is not the same as one leading `v`.
- An empty version matches nothing, including another empty version.
- A capital `V`, or a space before the version, is not ignored.
- The check does not call plugin info on its own. It uses the snapshot certification already took.
- The helper does not start a plugin and does not read plugin info. It cannot see a runtime override.
  Certification is what sees that override.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Certification MUST compare a supplied manifest spec version with the spec version the
  running plugin reported, and MUST NOT add that comparison unless a version was supplied.
- **FR-002**: The comparison MUST treat one leading `v` as insignificant and MUST compare every
  other character exactly.
- **FR-003**: A mismatch MUST fail certification with an error that quotes both versions and can be
  recognized without reading the prose around it.
- **FR-004**: A plugin that does not implement plugin info MUST pass the opted-in check without a
  comparison.
- **FR-005**: The comparison MUST use the plugin-info answer the suite already recorded, including
  when the plugin supplies that answer itself.
- **FR-006**: Supplying no version, or an empty version, MUST leave check counts and results
  unchanged from a run that never heard of this check.
- **FR-007**: A caller MUST be able to compare a manifest loaded from a file with the spec version
  the SDK binary was built with, without running certification. Nil, a missing specification, and a
  different version MUST fail and MUST name the SDK version.
- **FR-008**: The conformance guide MUST list the check, including that it is opt-in and what a
  mismatch reports.

### Key Entities

- **Manifest spec version**: The release the manifest claims the plugin implements. Written without
  a leading `v`.
- **Reported spec version**: The release the running plugin reports. Written with a leading `v`
  when the SDK validator has accepted it.
- **Spec-version mismatch**: The recognizable failure that quotes the two versions that disagreed.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A certification run that is not given a manifest version reports the same number of
  checks as the same run before this feature, including a plugin whose reported version would fail
  the new check.
- **SC-002**: A certification run that is given a manifest version runs exactly one additional
  check. That check passes for both spellings of the reported release and fails for a different
  release, with both versions present in the failure text.
- **SC-003**: A plugin that answers plugin info itself is covered by the same check. A plugin that
  does not answer plugin info passes it.
- **SC-004**: A test that loads a manifest can accept the SDK release and reject a different release
  without starting the plugin.

## Assumptions

- Plugin authors run this check by choice. It is not part of the default certification list.
- "The same release" means the characters match after removing at most one leading `v`. No other
  normalization (leading zeros, prerelease, build metadata, case) is applied.
- The helper's notion of "the binary's spec version" is the SDK constant the default plugin-info
  answer uses. A plugin that overrides that answer is checked only by certification, not by the
  helper.
- Docs that mention a spec version stay out of scope. Shared agent context files are updated by the
  session owner, not by this change.
- The check is Basic, so Standard and Advanced runs include it once the version is supplied, and
  they do not include it otherwise.
