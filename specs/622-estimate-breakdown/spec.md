# Feature Specification: Estimate Cost Component Breakdown

**Feature Branch**: `622-estimate-breakdown`

**Created**: 2026-12-14

**Status**: Implemented

**Input**: Issue #734. Add an optional component breakdown to a pre-deployment cost
estimate, matching the breakdown already returned for projected cost. Closes #734.

Clarification was not required. The issue, the shipped projected-cost breakdown, and
the boundary note in CONTEXT.md fix the map, the monthly total it must match, the
shared rule, copying, and dry-run behavior.

## User Scenarios & Testing

### User Story 1 - Read the components of an estimate (Priority: P1)

A plugin that knows how a pre-deployment monthly total is split can name each
component. A host can show those names and amounts without parsing free text and
without a second request.

**Why this priority**: This is the gap the roadmap item exists to close.

**Independent Test**: Request an estimate that supplies two components and read both
amounts. Their sum matches the monthly total within the same tolerance used for
projected cost.

**Acceptance Scenarios**:

1. **Given** an estimate whose monthly total is split into compute and a root volume,
   **When** the host reads the estimate, **Then** it receives both names and amounts.
2. **Given** an estimate with no component list, **When** the host reads it,
   **Then** the list is empty and the monthly total is unchanged.
3. **Given** the same estimate nested in a batch result, **When** the host reads the
   batch, **Then** the component list is still present.

### User Story 2 - Reject a list that does not add up (Priority: P1)

A plugin author gets a hard error when a component list is too large, uses a bad
name, contains a negative or non-finite amount, or misses the monthly total by more
than the allowed tolerance. The same error identities used for projected cost are
used here.

**Why this priority**: A list that does not add up would show the host two different
totals for one estimate.

**Independent Test**: Submit valid and invalid lists to both the plugin checker and
the conformance checker and compare the error identity.

**Acceptance Scenarios**:

1. **Given** components that miss the monthly total by more than the tolerance,
   **When** the estimate is checked, **Then** the check fails with the sum error.
2. **Given** a negative, non-finite, oversized, or badly named entry, **When** the
   estimate is checked, **Then** the check fails with that entry's error before the
   sum error.
3. **Given** a list that matches the monthly total and a separate list of other
   prices, **When** the estimate is checked, **Then** the other prices are not
   compared with the components.

### User Story 3 - Leave projected cost behavior in place (Priority: P2)

Hosts and plugins that already use the projected-cost breakdown see the same dry-run
rejection and the same error identities. An estimate has no dry-run result, so that
rejection does not apply to estimates.

**Why this priority**: The new field must not change the response that already shipped.

**Independent Test**: Repeat the projected dry-run and sum-mismatch cases and confirm
the same error identities. Confirm an estimate never produces the dry-run error.

**Acceptance Scenarios**:

1. **Given** a projected dry-run response that includes components, **When** it is
   checked, **Then** the dry-run error is returned.
2. **Given** an estimate that includes components, **When** it is checked,
   **Then** the dry-run error is not returned.
3. **Given** an older estimate without the field, **When** a new reader decodes it,
   **Then** the component list is empty and the monthly total is unchanged.

### Edge Cases

- An empty list means "no breakdown", including when the monthly total is zero. It
  does not mean the total is zero.
- A zero component is a real amount. A present zero total may include a component up
  to the absolute tolerance.
- A negative monthly total is still reported by the conformance checker as a negative
  total before the component rule runs.
- At a zero total the absolute tolerance still applies.
- Component amounts are not added into the monthly total, and they are not checked
  against other prices or other-region prices.

## Requirements

### Functional Requirements

- **FR-001**: A pre-deployment estimate MUST carry an optional map from component
  name to monthly amount, wire field 16.
- **FR-002**: An empty map MUST mean the plugin did not supply a breakdown. Readers
  MUST NOT treat that as a zero total.
- **FR-003**: A non-empty map MUST contain at most 32 entries. Each name MUST be 1
  to 64 bytes of lowercase snake_case (`[a-z][a-z0-9_]*`). Each amount MUST be
  finite and non-negative.
- **FR-004**: A non-empty map MUST sum to the estimate's monthly total within
  `max(0.01, 0.001 × monthly total)`. The mismatch is a hard error.
- **FR-005**: Entries MUST be checked before the sum, so a bad amount is reported
  as a bad amount rather than as a mismatch.
- **FR-006**: The component map MUST NOT be summed into the monthly total and MUST
  NOT be compared with other prices or other-region prices.
- **FR-007**: The projected-cost breakdown MUST keep its dry-run exclusion and its
  current error identities. Estimates MUST NOT apply that dry-run exclusion.
- **FR-008**: Both the plugin checker and the conformance checker for estimates MUST
  apply FR-003 through FR-006. Conformance MUST NOT fail a plugin that omits the map.
- **FR-009**: A builder MUST copy the caller's map. Later edits to the caller's map
  MUST NOT change the response.
- **FR-010**: Go and TypeScript readers MUST expose the same map. Generated bindings
  MUST come from the proto, not from hand edits.
- **FR-011**: The SDK MUST NOT compute component prices. It only checks numbers the
  plugin already supplied.

### Key Entities

- **Estimate monthly total**: The single pre-deployment monthly cost the plugin
  stands behind.
- **Component breakdown**: Optional names and monthly amounts that add up to that
  total. Empty means not supplied.
- **Projected breakdown**: The existing map on a projected cost. Its dry-run rule
  stays. It is the rule this estimate map reuses.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A host can name every supplied component of an estimate in one read.
- **SC-002**: An estimate whose components miss the monthly total by more than the
  tolerance is rejected, and an estimate with no components is accepted.
- **SC-003**: A projected dry-run response that includes components is still rejected
  with the same error identity as before this change.
- **SC-004**: Checking a valid 32-entry estimate breakdown does not allocate.

## Assumptions

- Field 16 was free. Fields 1 through 15 stay as they are.
- The tolerance numbers stay those already used for projected cost.
- "Both estimate validators" means the plugin checker and the conformance checker.
- The projected conformance checker continues not to apply the breakdown rule, as
  spec 053 decided. The plugin checker for projected cost still does.
- Batch results carry the estimate message, so they need no new batch field.
- Clarification questions were not required.
