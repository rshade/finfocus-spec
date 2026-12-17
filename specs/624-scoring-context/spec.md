# Feature Specification: Scoring context and history discovery

**Feature Branch**: `624-scoring-context`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Policy and sustainability scoring context, ScorerInfo cache hint, and recommendation
history capability. Closes #738."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Give a scorer the policy result the host already has (Priority: P1)

A host evaluated policy for a resource. It then asks a scorer to rank recommendations for that resource. The host wants
the scorer to see the same policy result, and it wants a mistaken attachment rejected before any score is used.

**Why this priority**: Policy context is the link between the policy source and scoring. Without it the host repeats
work or the scorer proceeds blind.

**Independent Test**: Attach a well-formed policy evaluation and score the recommendation. Attach a different kind of
message, or an evaluation that already fails the policy rules, and the request is refused.

**Acceptance Scenarios**:

1. **Given** a recommendation whose resource carries a policy evaluation with a passing rule, **When** the host scores
   it, **Then** the scorer receives that evaluation and a conforming scorer answers the recommendation.
2. **Given** the same request with no policy evaluation, **When** the host scores it, **Then** the request is accepted
   as it was before this field existed.
3. **Given** an attachment whose message is not a policy evaluation, **When** the host submits the score request,
   **Then** the request is refused and no score is returned.
4. **Given** a policy evaluation that fails the existing policy rules, **When** the host submits the score request,
   **Then** the request is refused and the error names the recommendation.
5. **Given** a malformed support lifecycle or vulnerability summary on the same resource, **When** the host submits the
   score request, **Then** the request is still accepted. Those records stay advisory per item.

---

### User Story 2 - Classify a sustainability recommendation (Priority: P2)

A plugin recommends a change whose primary outcome is carbon, energy, or water. The host needs a category for that
recommendation that is not cost, performance, security, reliability, or anomaly.

**Why this priority**: The quantities already exist on the impact. The category is what lets a host group and filter
them.

**Independent Test**: Build a recommendation with the sustainability category, a normal action, and a normal impact.
Validation accepts it. Money savings, when present, are summarized with other non-anomaly recommendations.

**Acceptance Scenarios**:

1. **Given** a recommendation whose category is sustainability and whose action is an existing action, **When** the host
   validates it, **Then** validation succeeds.
2. **Given** that recommendation has estimated money savings, **When** the host summarizes a list that includes it,
   **Then** those savings are included the same way as a cost recommendation.
3. **Given** the sample recommendation generator, **When** it builds its usual list, **Then** anomaly positions are
   unchanged.

---

### User Story 3 - Let a scorer suggest how long a score stays usable (Priority: P2)

A scorer knows whether its numbers should be reused for a period, not reused at all, or it has nothing to say. The host
wants that hint without treating it as another input that changes the score.

**Why this priority**: Hosts already keep a maximum age. The hint lets the scorer suggest that age instead of leaving
every host to guess.

**Independent Test**: Validate responses with no hint, a zero hint, a positive hint, and a negative hint.

**Acceptance Scenarios**:

1. **Given** a score response with no cache hint, **When** the host validates it, **Then** validation succeeds and the
   host keeps its own maximum age.
2. **Given** a zero hint, **When** the host validates it, **Then** validation succeeds and the hint means do not reuse
   the scores.
3. **Given** a positive hint, **When** the host caches, **Then** it may use that duration as the suggested maximum age
   and may apply a shorter cap of its own.
4. **Given** a negative or ill-formed hint, **When** the host validates the response, **Then** validation fails.
5. **Given** two responses that differ only in the hint, **When** the host builds a cache key, **Then** the key is the
   same. The hint is not a key part.

---

### User Story 4 - Discover recommendation history (Priority: P1)

A host wants to know which plugins serve recommendation history before it calls them. Certification should fail a plugin
that advertises history and does not serve it, and still pass a plugin that never advertised it.

**Why this priority**: The history call already exists and is ungated. Discovery is what makes the call routable.

**Independent Test**: Run the standard history check against a plugin that advertises history and returns not
implemented, and against one that does not advertise it.

**Acceptance Scenarios**:

1. **Given** a plugin that advertises recommendation history and returns a structurally valid history response, **When**
   it is certified, **Then** the history check passes.
2. **Given** a plugin that advertises recommendation history and returns not implemented, **When** it is certified,
   **Then** the history check fails.
3. **Given** a plugin that does not advertise recommendation history and returns not implemented, **When** it is
   certified, **Then** the history check passes.
4. **Given** a plugin that does not advertise it and returns some other error, **When** the host asked because the
   capability was absent from a non-empty list, **Then** certification expects not implemented.
5. **Given** a plugin whose information lists no capabilities, **When** history returns not implemented, **Then**
   certification still passes, as it does for other legacy plugins.
6. **Given** a plugin that implements the optional history discovery interface and reports that it serves history,
   and no explicit capability list, **When** the host reads plugin information, **Then** capability 25 is present.
7. **Given** that interface reporting that history is not served, or a plugin that implements only the history RPC,
   or a plugin that embeds the generated unimplemented server, **When** the host reads plugin information, **Then**
   capability 25 is absent.
8. **Given** an explicit capability list, **When** the host reads plugin information, **Then** that list is the
   advertisement, including when it adds history the discovery method would leave unset and when it omits history
   the discovery method would add.

### Edge Cases

- An empty policy evaluation (no rules) is a valid attachment. It means no rule of that plugin applies. It is not a
  pass.
- A policy attachment on a recommendation that has no resource is not a policy error. The recommendation fails the
  existing resource rules, or the scorer reports that item.
- A cache hint of zero seconds and zero nanos is present and means do not reuse. Absence is different from zero.
- History for an unknown id may still be not found. That remains a pass when the id is the disposable certification id.
- Declaring the history capability does not declare recommendations, and the reverse is also true.
- `SupportsRecommendationHistory` returning false leaves capability 25 unset while the history RPC stays implemented.
- Embedding the generated unimplemented server leaves capability 25 unset.
- An explicit capability list replaces inference.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Hosts MUST be able to attach one policy evaluation to the resource on a recommendation sent for scoring.
  Unset means the host sent none.
- **FR-002**: The attachment MUST carry the existing policy evaluation and MUST NOT accept another message type. Moving
  the policy message to another file is not allowed.
- **FR-003**: A score request that sets the attachment MUST be refused when the type is wrong or the evaluation fails
  the existing policy rules. The error names the recommendation. A malformed lifecycle or vulnerability summary on that
  resource MUST NOT fail the request.
- **FR-004**: Recommendations MUST have a sustainability category, distinct from cost, performance, security,
  reliability, and anomaly. No new action type is required. Money savings keep their current summary rules.
- **FR-005**: A scorer MAY set a cache hint on its identity. Unset means no hint. Zero means do not reuse the scores. A
  negative or ill-formed hint MUST fail response validation.
- **FR-006**: The cache hint MUST NOT be part of the score cache key. Hosts MAY use a positive hint as a suggested
  maximum age and MAY cap it with a shorter age of their own.
- **FR-007**: Plugins MUST be able to advertise recommendation history through plugin information. The value is
  capability 25. The SDK MUST infer it when a plugin implements the optional Go interface that embeds
  `RecommendationHistoryProvider` and adds `SupportsRecommendationHistory() bool`, and that method returns true.
  The SDK MUST leave it unset for `RecommendationHistoryProvider` alone and for the generated unimplemented server.
  An explicit capability list MUST replace inference. `RecommendationHistoryProvider` MUST stay source-compatible.
- **FR-008**: Standard certification of history MUST follow that advertisement the way historical carbon does. Not
  implemented passes only when the capability is not declared, including a legacy empty list. A non-empty list that
  omits the capability MUST observe not implemented.
- **FR-009**: Go and TypeScript callers MUST have the same pack, unpack, and type checks for the policy attachment, and
  the same reading of an unset, zero, and negative cache hint.
- **FR-010**: Docs that say history has no capability, or that no cache hint exists, MUST be updated in the same change.
  The recent-changes note records inference through `RecommendationHistorySupport`. The proto comment stays unchanged.

### Key Entities

- **Policy attachment**: The policy evaluation a host already holds, carried on the recommendation's resource for
  scoring. Unset means unknown to the scorer.
- **Sustainability category**: A recommendation class whose primary outcome is carbon, energy, or water. Impact metrics
  hold the quantities. Estimated savings stay money.
- **Cache hint**: The scorer's suggested lifetime for the scores in one response. Absence, zero, and a positive duration
  are three different answers.
- **History capability**: The plugin-information flag that says `GetRecommendationHistory` is served.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can attach a policy evaluation it already has and have a conforming scorer accept that
  recommendation, and a wrong attachment is refused in a single request with no score returned.
- **SC-002**: A sustainability recommendation validates with an existing action, and a list of fifteen sample
  recommendations still contains the same anomaly positions as before.
- **SC-003**: Hosts can tell "no hint", "do not reuse", and "reuse for this long" apart on every score response, and two
  responses that differ only by the hint share a cache key.
- **SC-004**: Certification fails when history is advertised and not implemented, and passes when history is not
  advertised and not implemented, including plugins that report no capabilities.
- **SC-005**: A plugin whose discovery method returns true advertises capability 25 without an explicit list. A
  plugin whose method returns false, a plugin that implements only the history RPC, and a plugin that embeds the
  generated unimplemented server leave capability 25 unset unless an explicit list adds it.

## Assumptions

- Clarification was not required for the attachment. Constitution XII requires automatic capability discovery.
  History is inferred from an optional interface that embeds `RecommendationHistoryProvider` and adds
  `SupportsRecommendationHistory() bool`, and only when that method returns true. That avoids advertising history
  for the generated unimplemented server and keeps existing `RecommendationHistoryProvider` implementations
  source-compatible. Historical carbon stays explicit. An explicit capability list still replaces inference.
- "Cache validity/version hint" means a suggested lifetime. Scorer version and model stay the existing cache-key parts.
  The hint does not replace them.
- Policy rule text is not repeated in score-request errors beyond the field path and the existing policy rule name. The
  serialized attachment is not quoted.
- The sample recommendation rotation is intentionally unchanged so existing anomaly coverage stays put. Sustainability
  is available to authors and is not inserted into that rotation.
- The recent-changes note in `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` records inference through
  `RecommendationHistorySupport`. The proto comment is unchanged.
