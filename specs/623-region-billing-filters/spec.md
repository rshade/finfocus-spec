# Feature Specification: Region and billing-mode pre-filters

**Feature Branch**: `623-region-billing-filters`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Enable regions and billing_modes pre-filtering in
GetPluginInfoResponse.supported_resources. Closes #740."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Skip a plugin the announcement excludes (Priority: P1)

A host has a resource and knows its region, its billing mode, or both. Several pricing plugins claim that kind of
resource. The host wants to skip a plugin that has said it does not cover that region or that billing mode, and still
ask a plugin that has not said.

**Why this priority**: This is the routing decision the announcement exists to support. Without it the lists have no
effect.

**Independent Test**: Walk the shared decision cases. A listed exclusion skips the plugin. An empty list, a missing
cloud, or an omitted request dimension does not.

**Acceptance Scenarios**:

1. **Given** a plugin that lists the resource kind and lists regions that do not include the request region, **When**
   the host knows the region, **Then** the host may skip the plugin.
2. **Given** the same plugin, **When** the host does not know the region, **Then** the host still asks the plugin.
3. **Given** a plugin that lists billing modes which do not include the mode the host has, **When** the host passes that
   mode, **Then** the host may skip the plugin.
4. **Given** a plugin that lists billing modes, **When** the host does not pass a mode, **Then** the host still asks the
   plugin.
5. **Given** a plugin that lists the kind, the region, and the mode, **When** the host asks the plugin, **Then** the
   plugin's answer is final even if the lists included the request.
6. **Given** a plugin that lists the kind but no regions and no billing modes, **When** the host knows both, **Then**
   the host still asks the plugin.

---

### User Story 2 - Publish an optional filter, or be told it is unusable (Priority: P2)

A plugin author wants to name the regions and billing modes a pricing plugin covers, and wants an announcement that only
names resource kinds to keep working. An author of a lifecycle or vulnerability source must not be able to put those
filters on that announcement.

**Why this priority**: Authors cannot get the skip in story 1 until a filled list is accepted, and a bad list must fail
closed so a host does not trust it.

**Independent Test**: Accept a pricing list with known billing modes and regions of the allowed length. Reject an
unknown billing mode, a duplicate, a region of the wrong length, and any region or billing mode on the other two
announcements. Accept a list that names only resource kinds.

**Acceptance Scenarios**:

1. **Given** a pricing announcement with a known billing mode and a region of the allowed length, **When** it is
   checked, **Then** it is accepted.
2. **Given** a pricing announcement that names only resource kinds, **When** it is checked, **Then** it is accepted, as
   it is today.
3. **Given** a pricing announcement with an unknown billing mode, a duplicate, or a region outside 2 to 30 characters,
   **When** it is checked, **Then** it is rejected and the message names the entry.
4. **Given** a lifecycle or vulnerability announcement with a region or a billing mode, **When** it is checked, **Then**
   it is rejected because those lists must be empty.

---

### User Story 3 - Catch a hint that hides a plugin the host would have asked (Priority: P3)

A conformance run already fails a pricing announcement that hides a resource kind the plugin actually answers yes to.
The same run should fail an announcement that hides the sample resource's region. A billing mode is judged only when the
run is given one, because the sample resource has no billing mode.

**Why this priority**: A wrong hint drops a price the plugin would have returned. The check is what stops that from
shipping.

**Independent Test**: A plugin that answers yes for the sample and lists other regions fails the check. The same plugin
with no region list passes. With a billing-mode hint that the list excludes, the check fails. With no hint, a
billing-mode list is not judged.

**Acceptance Scenarios**:

1. **Given** a plugin that answers yes for the sample and lists regions that exclude the sample region, **When** the
   standard check runs, **Then** the check fails.
2. **Given** the same plugin with an empty region list, **When** the check runs, **Then** it passes.
3. **Given** a run that was given a billing mode the plugin does not list, **When** the plugin answers yes, **Then** the
   check fails.
4. **Given** a run that was not given a billing mode, **When** the plugin lists billing modes and answers yes, **Then**
   the check does not fail for those modes.
5. **Given** a plugin that answers no for the sample, **When** its lists would have hidden the sample, **Then** the
   check passes, because nothing the plugin accepts was hidden.

### Edge Cases

- A cloud key that is absent, or a map that is empty, never skips the plugin.
- A resource kind that does not match skips the plugin even when the region and the billing mode are listed.
- Region and billing-mode comparison is exact and case-sensitive. `East` does not match `east`. Patterns are not
  patterns in these two lists.
- A request region longer than 30 characters cannot be placed in the announcement. A plugin that prices only such a
  region leaves the region list empty and lets the ask decide.
- More billing modes than the known set, or more than 1024 regions, is rejected.
- The type-only decision ignores region and billing mode. Callers that only know the kind keep that decision.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A pricing announcement MAY include billing modes and regions. An empty list means the announcement has no
  hint for that dimension.
- **FR-002**: A host MAY skip a plugin only when the announcement has a key for the resource's cloud and at least one of
  these is true: no resource-kind entry matches; the request names a region, the region list is non-empty, and the
  region is absent; the host supplies a billing mode, the billing-mode list is non-empty, and the mode is absent.
- **FR-003**: A request that omits the region MUST NOT be skipped because of the region list. A host that does not
  supply a billing mode MUST NOT be skipped because of the billing-mode list.
- **FR-004**: When the announcement does not exclude the request, the plugin's own yes-or-no answer MUST remain the
  final answer.
- **FR-005**: The existing decision that looks only at resource kind MUST keep its current answers and MUST ignore
  regions and billing modes.
- **FR-006**: Billing modes on a pricing announcement MUST be members of the manifest's billing-mode set, unique, and
  matched exactly. Regions MUST be 2 to 30 characters, unique, at most 1024, and matched exactly. Neither list uses
  patterns.
- **FR-007**: A lifecycle announcement and a vulnerability announcement MUST still reject any billing mode and any
  region.
- **FR-008**: An announcement that names only resource kinds MUST stay valid.
- **FR-009**: The standard check MUST fail when the plugin answers yes for the sample and the announcement excludes the
  sample's region or, when the run supplied a billing mode, that mode. It MUST NOT invent a billing mode.
- **FR-010**: The lists MUST NOT be copied into the legacy metadata map. A malformed pricing list MUST still fail
  startup and a provider that returns one MUST still fail the info call with the existing invalid-list outcome.
- **FR-011**: Go and TypeScript MUST answer the same shared decision cases, including the fail-open cases.

### Key Entities

- **Pricing announcement**: Per cloud, the resource kinds a plugin prices, plus optional regions and billing modes.
- **Request dimension**: The region on the resource, which may be absent, and the billing mode the host may pass
  alongside it.
- **Source announcement**: The lifecycle or vulnerability coverage map. Resource kinds only.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In the shared decision cases, every listed exclusion is a skip and every omitted dimension or empty list
  is an ask.
- **SC-002**: Kind-only pricing announcements that pass today still pass, and lifecycle or vulnerability announcements
  that name a region or a billing mode still fail.
- **SC-003**: A conformance run fails when an announcement hides the sample region of a plugin that answers yes, and
  does not fail a billing-mode list unless the run was given a mode.
- **SC-004**: The type-only decision's existing cases keep their answers after the filters exist.
- **SC-005**: A host can apply the decision without allocating on the accept path and on the skip path.

## Assumptions

- Clarification was not required. The issue states that the filters are optional, apply only to the pricing
  announcement, fail open when a request dimension is unknown, accept an explicit billing mode, leave the type-only
  decision intact, and leave the plugin's yes-or-no answer authoritative.
- "Unknown" means the host did not supply the dimension. A billing mode the host did supply is matched as written, even
  when it is not in the manifest set.
- Region length follows the manifest (2 to 30 characters), not the longer limit on a request region.
- Empty means "no hint", which is the same as "do not skip on this dimension", not "the plugin covers nothing".
- No new billing mode is introduced, so no new cross-provider price examples are required.
- Shared agent guides (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`) are updated outside this change.
