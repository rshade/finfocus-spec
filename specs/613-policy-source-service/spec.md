# Feature Specification: Policy Source Service

**Feature Branch**: `613-policy-source-service`

**Created**: 2026-12-13

**Status**: Draft

**Input**: User description: "feat(proto): add PolicySourceService so plugins can supply policy rules" (issue #707)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Report policy results for planned resources (Priority: P1)

A person who already has rules for their infrastructure (required tags, allowed sizes) writes a small plugin.
The host sends the plugin a batch of planned resources. The plugin answers, for each resource, which of its
rules passed, failed, or did not apply, so the host can show how much monthly spend each failing rule covers.

**Why this priority**: This is the whole feature. Without a channel for results, a host cannot relate policy
outcomes to projected cost.

**Independent Test**: Run a plugin that implements the policy source, send a batch of resources over both
supported transports, and confirm one answer per resource comes back in request order.

**Acceptance Scenarios**:

1. **Given** a plugin with a policy source, **When** a host sends 3 resources, **Then** it receives 3 results
   in the same order.
2. **Given** a resource that breaks a rule, **When** it is evaluated, **Then** the result names the rule,
   says it failed, and says whether the rule is advisory or mandatory.
3. **Given** a rule that cannot apply to a resource type, **When** it is evaluated, **Then** the result says
   "not applicable", so the host can leave the resource out of the compliance total.
4. **Given** a resource the plugin cannot evaluate, **When** it answers, **Then** the result is either a
   per-resource error or unset (unknown), and never a pass.
5. **Given** a plugin with a policy source, **When** a host asks for plugin information, **Then** the policy
   source capability is listed. A plugin without one does not list it.

---

### User Story 2 - Reject malformed requests and answers (Priority: P2)

A host and a plugin author both use the same published checks, so a broken answer is reported clearly instead
of being counted as compliance.

**Why this priority**: A wrong or misaligned answer would attribute spend to the wrong resource or rule.

**Independent Test**: Feed each invalid request and answer to the checks and confirm each is rejected with a
message that names the offending position.

**Acceptance Scenarios**:

1. **Given** a request with no resources or more than 100, **When** it is checked, **Then** it is rejected as
   an invalid argument.
2. **Given** an answer whose result count differs from the request, **When** it is checked, **Then** it is
   rejected.
3. **Given** an outcome with an empty rule identifier, an unspecified or unknown outcome value, or a failure
   with no severity, **When** it is checked, **Then** it is rejected.
4. **Given** a per-resource error with code OK, **When** it is checked, **Then** it is rejected.
5. **Given** one resource whose answer lists the same rule identifier twice, **When** it is checked, **Then**
   it is rejected.

---

### User Story 3 - Write and certify a policy plugin (Priority: P3)

A plugin author follows a short guide, copies a minimal example, and runs a conformance suite to confirm the
plugin meets the contract.

**Why this priority**: The feature is only useful if people can write their own rules quickly.

**Independent Test**: Run the conformance suite against the reference mock source, and compile the guide's
example.

**Acceptance Scenarios**:

1. **Given** the reference mock source, **When** the conformance suite runs, **Then** every check passes,
   including a batch of 100 resources.
2. **Given** the guide, **When** an author copies its example, **Then** it compiles and serves the policy
   source.
3. **Given** a TypeScript host, **When** it uses the client, **Then** it can call the policy source and read
   the same results.

### Edge Cases

- A batch of exactly 1 and exactly 100 resources is accepted; 0 and 101 are rejected. An oversize batch is
  distinguishable from other invalid requests so a host can split and retry.
- One result with neither an evaluation nor an error means "unknown" and is valid.
- An evaluation with no outcomes is valid and means no rule of this plugin applies to the resource. It is not
  a pass.
- Severity on a pass or not-applicable outcome is allowed but not required.
- A resource from a provider the specification does not name is accepted, because policy rules are not tied
  to any provider list.
- A plugin that has no policy source answers the call as not implemented.
- One resource's failure does not fail the other resources in the batch.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The protocol MUST offer a price-free operation that takes a batch of resource descriptions and
  returns one result per resource, in request order. No price or cost is sent to the plugin.
- **FR-002**: A request MUST hold 1 to 100 resources. Each resource MUST be present and MUST name a provider
  and a resource type, within the existing descriptor size limits. The provider value MUST NOT be restricted
  to a fixed list.
- **FR-003**: Each result MUST be one of: an evaluation, a per-resource error, or unset (unknown).
- **FR-004**: An evaluation MUST list zero or more rule outcomes, each with a rule identifier, an outcome
  (pass, fail, not applicable), a severity (advisory, mandatory), and an optional message.
- **FR-005**: A rule identifier MUST be non-empty and unique within one resource's evaluation. It is an
  opaque string chosen by the plugin.
- **FR-006**: An outcome MUST be a defined, specified value. A failed outcome MUST carry a specified
  severity. A severity, when set, MUST be a defined value.
- **FR-007**: A per-resource error MUST carry a non-OK code and MUST NOT claim the resource type is
  unsupported.
- **FR-008**: A plugin MUST NOT report a pass for a resource it could not evaluate. This is a stated contract
  rule; it cannot be verified mechanically.
- **FR-009**: The plugin toolkit MUST advertise a policy source capability only for a plugin that provides
  one, and MUST also expose it in the legacy capability map.
- **FR-010**: The toolkit MUST publish request and response checks that hosts and plugins share, and a valid
  response MUST be checked without allocating memory when no resource has more than 64 outcomes.
- **FR-011**: The toolkit MUST provide a reference mock source and a policy source conformance section that
  does not depend on any particular rules.
- **FR-012**: Both the Go and TypeScript SDKs MUST expose the operation in the same release.
- **FR-013**: A short guide MUST describe the contract, show a minimal example, state FR-008, and say that the
  host removes credential-named keys and secret values from resource inputs before sending them.
- **FR-014**: Plugin manifests MUST accept the new capability.
- **FR-015**: The change MUST be additive. Existing plugins and hosts MUST keep working without change.

### Key Entities

- **Policy evaluation request**: 1 to 100 resource descriptions.
- **Policy result**: the answer for one resource: evaluation, error, or unknown.
- **Policy rule outcome**: rule identifier, outcome, severity, message.

## Out of Scope

- A policy language, rule catalogue, exemption handling, remediation, or any tag, region, or provider
  vocabulary.
- Sending prices to a policy plugin.
- Host behavior such as cost weighting, exit codes, and display (rshade/finfocus#2501, #2502).
- Advertising which resource types a policy source covers. "Not applicable" answers that per resource.
- Cost-weighted totals computed by this specification or its toolkit.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can tell, for every resource it sends, whether each reported rule passed, failed, or did
  not apply, or that the resource was not checked.
- **SC-002**: A plugin author can produce a working policy plugin from the guide with one operation to
  implement.
- **SC-003**: 100% of the invalid cases listed in User Story 2 are rejected with a message naming the
  position.
- **SC-004**: The reference source passes every conformance check, including a batch of 100 resources.
- **SC-005**: No existing plugin or host needs a change after upgrading.

## Assumptions

These fill gaps the issue leaves open. Clarification was not run; each has a reasonable default.

- **Duplicate rule identifiers** within one resource are rejected, from the issue's "pass, fail or not
  applicable per rule per resource".
- **Provider names are not checked against a list.** The issue forbids a provider vocabulary. This differs
  from the cost operations, which accept only a fixed list of providers.
- **Invalid resources fail the whole request**, as the other source services do for an invalid item.
- **No length limit** is added for rule identifiers or messages. The issue calls identifiers opaque, and the
  transport already limits message size.
- **The per-resource error rule** about "resource type unsupported" matches the other source services, since
  the issue asks for the same error semantics.
- **The batch limit** of 100 is the same as the other source services.
