# Feature Specification: Plan format conventions

**Feature Branch**: `621-plan-formats`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Define conventions, validation, conformance test cases, and SDK helpers so
Terraform Plan JSON, OpenTofu plans, and CloudFormation change sets use the existing parse action
values. Closes #741."

Clarification was not required. The assessment handoff in
`.specify/assessments/plan-formats/decision.md` fixes the format names, the replacement reading, and
the template compatibility rule.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a plan change as one action (Priority: P1)

A host receives a parse result for a Terraform plan, an OpenTofu plan, or a CloudFormation change set and
reads one change kind per returned resource: create, update, delete, replace, or unchanged.

**Why this priority**: Without a single reading, two plugins price the same plan differently.

**Independent Test**: Submit each normative change token from the shared case table and observe exactly one
defined action, or an unmapped failure for a token the table does not list.

**Acceptance Scenarios**:

1. **Given** a Terraform or OpenTofu plan format, **When** the change tokens are create, update, delete, or
   no-op, **Then** the result action is create, update, delete, or unchanged respectively.
2. **Given** a Terraform or OpenTofu plan format, **When** the change tokens are delete-then-create or
   create-then-delete, **Then** both orders produce the replace action.
3. **Given** a CloudFormation change-set format, **When** the change is add, modify-in-place, modify-with-replacement,
   modify-with-conditional-replacement, or remove, **Then** the actions are create, update, replace, replace,
   and delete respectively.
4. **Given** a listed format, **When** the tokens are a data-source read, an import, a dynamic action, or any
   other unlisted combination, **Then** the classification fails as unmapped and no action is invented.

---

### User Story 2 - Identify the same plan resource the same way (Priority: P2)

Two plugins that return the same plan resource use the same source identity, and a host can reject an identity
that does not belong to that format.

**Why this priority**: Pricing and deduplication key on source identity. A logical id and a plan address are
not interchangeable.

**Independent Test**: Accept the documented identity shapes and reject identities from the other format family,
including data-source addresses and hyphenated logical ids.

**Acceptance Scenarios**:

1. **Given** a Terraform or OpenTofu plan format, **When** the source identity is a managed resource address,
   including module prefixes and decimal or quoted indexes, **Then** it is accepted.
2. **Given** a CloudFormation change-set format, **When** the source identity is a logical id of 1 to 255
   letters and digits starting with a letter, **Then** it is accepted.
3. **Given** either family, **When** the identity uses the other family's shape, **Then** it is rejected.
4. **Given** a plan format, **When** a returned resource has no action or an identity outside the grammar,
   **Then** the result is rejected. Action is reported before identity when both are wrong.

---

### User Story 3 - Keep declared templates working (Priority: P1)

A parser of a declared template, such as a CloudFormation template, a Helm chart, or a Kustomize tree, still
returns resources with no action, and hosts still accept that result.

**Why this priority**: Those results already ship. A plan rule that applies to every format would break them.

**Independent Test**: Validate a non-plan format result whose action is unset and whose source identity is the
format's existing native id. It remains valid. An empty plan result also remains valid.

**Acceptance Scenarios**:

1. **Given** a format other than the three plan names, **When** every returned resource leaves action unset,
   **Then** the result is valid.
2. **Given** a plan format, **When** the result contains no resources, **Then** the result is valid. Omitted
   unchanged resources are not implied deletions.
3. **Given** a plan format, **When** a returned resource is unchanged, **Then** its action is unchanged, and
   the plugin may instead omit that resource.

---

### User Story 4 - Tell unknown values from unchanged values (Priority: P2)

A host can see which proposed properties are unresolved, and does not treat a missing unchanged property as
unknown or as a deletion.

**Why this priority**: Shift-left plans often contain computed values. Pricing must not invent them, and must
not drop known zeros.

**Independent Test**: A plan resource lists an unknown property path that is absent from its attributes, and
that result is valid. The same path present in attributes is invalid. A known zero, false, or empty string
may remain in attributes and is not unknown.

**Acceptance Scenarios**:

1. **Given** a plan resource, **When** a property is unresolved, **Then** its path is listed in unknown
   properties and the value is absent from attributes, including null.
2. **Given** a plan resource, **When** a property is unchanged and known, **Then** the plugin may include the
   known value or omit the property. Omission is not an unknown and is not a deletion.
3. **Given** create, update, replace, or unchanged, **When** attributes are set, **Then** they describe the
   proposed configuration. **Given** delete, **When** attributes are set, **Then** they describe the
   configuration being removed.

### Edge Cases

- A plan format name that is not one of the three canonical names is not a plan format. The stricter action
  and identity rules do not apply.
- Extra tokens beyond the documented arity are unmapped.
- Token matching is case-sensitive. `Create` and `true` are unmapped.
- Add and remove carry no replacement flag. A replacement flag on either is unmapped. Modify without a
  replacement flag is unmapped.
- An unknown numeric action remains invalid for every format, including templates.
- A plan address longer than 2048 bytes is invalid. A logical id longer than 255 bytes is invalid.
- Quoted address indexes may contain spaces and non-ASCII text. They may not be empty, and they may not
  contain a backslash or a raw quote.
- Data-source addresses are not managed plan identities.
- The shared structural rules still apply: unique source identities, safe unknown paths, and warnings.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The canonical plan format names are `terraform_plan`, `opentofu_plan`, and
  `cloudformation_changeset`. Each matches the existing format grammar. No other string is a plan format.
- **FR-002**: `terraform_plan` and `opentofu_plan` share one change-token table and one address grammar.
  `cloudformation_changeset` has its own change-token table and logical-id grammar.
- **FR-003**: Callers can relate `terraform_plan` and `opentofu_plan` to the existing Terraform resource-type
  vocabulary, and `cloudformation_changeset` to the existing CloudFormation resource-type vocabulary. The
  request format field remains a string.
- **FR-004**: The token tables in the acceptance scenarios are exhaustive for the tokens they list. Unlisted
  tokens fail as unmapped. Classification does not read document bytes and does not invent an action.
- **FR-005**: Both Terraform and OpenTofu replacement orders classify as replace. The order itself is not
  retained.
- **FR-006**: CloudFormation conditional replacement classifies as replace. In-place modify classifies as
  update. Add classifies as create. Remove classifies as delete.
- **FR-007**: A returned resource in a plan-format result must carry a defined action other than unset, and a
  source identity in that format's grammar. Unset action is reported before a bad identity when both are wrong.
- **FR-008**: A result whose format is not a plan format keeps today's rules. Unset action stays valid.
  Existing native identities stay valid.
- **FR-009**: A plan-format result may contain zero resources. That does not mean every template resource was
  deleted. An included unchanged resource uses the unchanged action.
- **FR-010**: Unknown properties keep the existing absence rule. Known zeros stay known. Unchanged known
  properties may be present or omitted. Create, update, replace, and unchanged attributes are the proposed
  configuration. Delete attributes are the configuration being removed. Nothing in this feature prices those
  attributes.
- **FR-011**: The same normative case table drives the Go and TypeScript helpers. Cases are not added to the
  shared parser conformance registration.
- **FR-012**: Helpers reject classification of a non-plan format name. Checking a whole result for plan rules
  is a no-op for a non-plan format, so template results are not rejected by that check.

### Key Entities

- **Plan format name**: One of the three canonical strings carried in the existing format field.
- **Change tokens**: The ordered native words for one resource change. Terraform and OpenTofu use one to two
  words. CloudFormation uses an action word and, for modify, a replacement word.
- **Plan action**: The existing create, update, delete, replace, unchanged, or unset value.
- **Canonical source identity**: A managed plan address of at most 2048 bytes, or a logical id of at most 255
  bytes, depending on the format family.
- **Unknown property path**: An existing absent-attribute path. It does not gain a new encoding.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every row of the shared case table produces the documented action or the documented failure,
  in both SDK helpers, with no row left unclassified.
- **SC-002**: A declared-template result that was valid before this feature remains valid, including a result
  whose action is unset.
- **SC-003**: Both replacement orders produce one replace classification, and a caller cannot observe the
  order from the action value.
- **SC-004**: An empty plan result and a plan result that marks a resource unchanged are both acceptable.
  A plan result that returns a resource with no action is not.
- **SC-005**: A host can tell an unresolved property from an omitted unchanged property using only the
  existing unknown-property list and attribute presence.

## Assumptions

- OpenTofu plan JSON uses the same change words and address grammar as Terraform plan JSON. The two format
  names still differ so a plugin can advertise one without the other.
- Conditional replacement is replace, so a host does not treat a possible replacement as a guaranteed in-place
  update. The deciding property, when unresolved, is an unknown property.
- Data-source reads, imports, and dynamic change-set actions are omitted by the plugin, with a skip warning
  when a resource was skipped. They are not given a guessed action.
- No parser in this repository currently advertises the three format names. Adopting them does not rename an
  existing fixture or template format.
- Replacement order, create-before-destroy, and vendor document versions are out of band. Plugins that need
  the order keep it in their own storage. This result shape does not grow a field for it.
- Attribute population for proposed versus removed configuration is a convention. The shared check enforces
  identity, action, and the existing unknown-property absence rule. It does not compare attributes to a document.
