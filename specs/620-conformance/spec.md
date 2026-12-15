# Feature Specification: Conformance Gaps for Usage, Cost RPCs, and Connect

**Feature Branch**: `620-conformance`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "feat(testing): close conformance suite gaps across UsageSource,
CostSource RPCs, and Connect transport. Add RunUsageSourceConformance. Wire GetCarbonEmissions,
GetRecommendationHistory, DismissRecommendation, DryRun, BatchCost, and ResolveResourceTypes into
RunStandardConformance. Add a Connect/HTTP verification pass alongside bufconn gRPC. Closes #736"

## Clarifications

`/speckit-clarify` was not required. The assessment
(`.specify/assessments/conformance-suite-gaps/decision.md`, verdict go) settled the choices that
change who passes:

- Dry run, dismiss, and historical carbon are strict. A plugin that advertises the capability
  must answer. A plugin that publishes a capability list and omits one of those three must
  return Unimplemented. An empty capability list keeps today's legacy rule: the real check runs.
- Batch cost and resource-type resolution are lenient. A successful answer is validated whether
  or not the capability is advertised, because the SDK answers both without a provider.
  Unimplemented passes only when the capability is not advertised.
- Recommendation history is not gated on a capability. Unimplemented passes even when
  recommendations are advertised. Issue #738 will add that capability later.
- Dismiss and history use an id the suite invented. NotFound for that id passes. The suite does
  not dismiss an id it learned from GetRecommendations.
- Connect is a separate parity pass. It is not a second Standard suite. The suite harness does
  not expose the implementation, so the pass cannot be a suite check.

### Issue claims verified in this worktree

- **Confirmed**: `RPCCorrectnessTests` does not call the six operations. Usage has a harness and
  no runner. The other auxiliary services have runners.
- **Confirmed**: `pluginsdk.Server` returns Unimplemented for dry run, dismiss, and historical
  carbon when the provider is missing, and it answers batch cost and type resolution anyway.
- **Confirmed**: `sdk/go/testing` cannot import `pluginsdk`. Connect status conversion lives in
  pluginsdk, so the harness needs its own conversion.
- **Confirmed**: Standard certification on the declared-capability plugin skips exactly two
  checks. Those are the Advanced checks.
- **Not re-checked**: No published plugin repository was surveyed. This session made no remote
  calls.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Standard certification calls the six operations (Priority: P1)

A plugin author runs Standard certification. The report includes a result for dry run, batch
cost, resource-type resolution, historical carbon, dismiss, and recommendation history. An
advertised strict capability that is not served fails. An SDK plugin that answers batch cost and
type resolution through the fallback still passes those two checks.

**Why this priority**: This is the gap the author hits on every Standard run.

**Independent Test**: Run Standard certification on the reference mock. All six results pass.
Run it again on a plugin that advertises historical carbon and returns Unimplemented. That
result fails, and the other strict probes still pass.

**Acceptance Scenarios**:

1. **Given** a plugin with no capability list, **When** Standard certification runs, **Then**
   each of the six operations is called and a successful mock answer passes.
2. **Given** a plugin that advertises dry run, dismiss, or historical carbon and returns
   Unimplemented, **When** the check runs, **Then** that check fails.
3. **Given** a plugin that publishes capabilities and does not advertise one of those three,
   **When** the check runs, **Then** Unimplemented passes and any other status fails.
4. **Given** a plugin that does not advertise batch cost or type resolution and still returns a
   well-formed answer, **When** the check runs, **Then** the answer is validated and passes.
5. **Given** a plugin that advertises batch cost or type resolution and returns Unimplemented,
   **When** the check runs, **Then** that check fails.

---

### User Story 2 - Usage sources have a conformance runner (Priority: P1)

A usage-source author runs one runner. It checks run-rate, a historical window, a broken
window, a selector, and an unknown metric, over gRPC and over Connect.

**Why this priority**: Usage is the auxiliary service that still has no runner.

**Independent Test**: A source that returns a valid run-rate, rejects historical mode, and
warns on an unknown metric without returning it passes both transports. A source that returns
an unspecified mode fails the run-rate scenario.

**Acceptance Scenarios**:

1. **Given** a run-rate request, **When** the runner calls GetStats, **Then** the mode is
   run-rate and the response satisfies the usage response rules.
2. **Given** a window with both bounds, **When** the source answers historical mode, **Then**
   the response satisfies the same rules. **When** the source returns InvalidArgument, **Then**
   that answer also passes.
3. **Given** a window with one bound, or a start after the end, **When** the runner calls
   GetStats, **Then** the status is InvalidArgument on both transports.
4. **Given** a selector, **When** the runner calls GetStats, **Then** the answer is still a
   valid run-rate. The runner does not judge which rows were kept.
5. **Given** an unknown metric name, **When** the call succeeds, **Then** the mode is run-rate,
   the response is valid, at least one warning is non-empty, and no row uses that metric. A
   warning does not make a returned unknown metric valid.

---

### User Story 3 - Connect reports the same status as gRPC (Priority: P2)

A cost-source author runs the Connect pass beside the gRPC suite. The plugin name matches, and
each of the six operations returns the same status code on both transports.

**Why this priority**: A dropped status code is a host-visible defect, and it is not what
Standard certification calls.

**Independent Test**: Run the pass on the reference mock. The name matches, and each operation
has one status code.

**Acceptance Scenarios**:

1. **Given** one cost plugin, **When** the pass calls Name on both transports, **Then** both
   calls share a status code and, on success, the same non-empty name.
2. **Given** the six operations, **When** the pass calls each one on both transports, **Then**
   the status codes match. Each dismiss call uses a fresh id, stable for that call's echo
   comparison. History uses a different disposable id per transport.

---

### Edge Cases

- A dry-run answer may say the resource type is unsupported. The check does not require support.
- A dry-run field mapping that is nil fails. A status outside the defined range fails.
- An empty carbon page is a valid "no data" answer. A record with no explicit value fails.
- A dismiss answer with success false passes. Success true must echo the id sent on that call.
  Run dismiss probes on an isolated test plugin. A passing result does not inspect the plugin's
  other recommendations.
- History events may be empty. A nil event fails. A set timestamp must be valid. Order is not
  judged.
- A batch result may be a resource error. The error code must be non-zero. The check does not
  judge the cost.
- A type-resolution map may be empty. A key outside the request, or a mapping with no token,
  fails.
- The carbon check does not enforce the one-month calendar rule the SDK validator enforces.
  The request itself is one UTC month, so a plugin that validates the request can answer.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Standard certification MUST include one result each for DryRun, BatchCost,
  ResolveResourceTypes, GetCarbonEmissions, DismissRecommendation, and
  GetRecommendationHistory.
- **FR-002**: Those results MUST be Standard checks. Basic certification MUST skip them.
  Advanced certification MUST run them. The two existing Advanced skips MUST stay two at
  Standard.
- **FR-003**: Dry run, dismiss, and historical carbon MUST use the existing strict capability
  rule, including an Unimplemented probe when a non-empty capability list omits them.
- **FR-004**: Batch cost and resource-type resolution MUST validate a successful answer even
  when the capability is not advertised, and MUST fail Unimplemented when it is advertised.
- **FR-005**: Recommendation history MUST NOT require a capability. Unimplemented and NotFound
  MUST pass. Any other error MUST fail.
- **FR-006**: History MUST send the non-empty id `conformance-disposable`. Each dismiss probe
  MUST send a fresh high-entropy id, generated once for that call and reused for the echo
  comparison. The suite MUST NOT take the dismiss id from GetRecommendations. Dismiss probes
  MUST run on an isolated test plugin. A passing dismiss result does not show that the plugin's
  other recommendations are unchanged.
- **FR-007**: The usage runner MUST run the scenarios in User Story 2 over bufconn gRPC and
  over a Connect handler mounted on an HTTP test server. A missing status conversion MUST
  surface as a failed InvalidArgument scenario.
- **FR-008**: The Connect pass MUST compare Name and the six operation status codes. It MUST
  NOT be a check inside the Standard suite.
- **FR-009**: The harness MUST NOT import pluginsdk. Carbon structural checks in the harness
  MUST be narrower than the SDK validator and MUST document that limit.
- **FR-010**: Checks MUST send the suite sample resource where a resource is required, and MUST
  NOT hardcode a vendor resource type.
- **FR-011**: Docs for conformance, the usage source, and the testing README MUST name the new
  entry points. Shared agent docs MUST stay unchanged except for the coordinated Recent Changes
  entries for this feature. The generated changelog MUST stay unchanged.

### Key Entities

- **Capability snapshot**: the capability list already read once from GetPluginInfo. Empty means
  legacy. The new checks read it and do not add a discovery call of their own beyond that
  snapshot.
- **Disposable recommendation id**: history uses `conformance-disposable`. A dismiss probe uses
  a fresh high-entropy id that the suite did not read from the plugin.
- **Transport pair**: one gRPC client over bufconn and one Connect client over the HTTP test
  server, both aimed at the same implementation.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Standard certification on the reference mock reports a passing result for each of
  the six operations, and still skips exactly two checks.
- **SC-002**: A plugin that advertises historical carbon and does not serve it fails that one
  result. A plugin that serves dismiss as NotFound for the probe id passes.
- **SC-003**: The usage runner passes on the reference source for both transports, and the
  run-rate scenario fails when the mode is unspecified.
- **SC-004**: The Connect pass on the reference mock reports one status code per operation and
  one shared plugin name.
- **SC-005**: A plugin author can find the three entry points in the conformance doc, the usage
  doc, and the testing README.

## Assumptions

- The reference mock is the legacy plugin: it serves dry run, batch cost, and type resolution,
  and it returns Unimplemented for carbon, dismiss, and history.
- Dismiss probes run on an isolated test plugin. A passing dismiss result answers the probe id
  and does not inspect the plugin's other recommendations.
- A resource-level batch error is a successful RPC. The check judges the envelope only.
- Historical mode is optional for a usage source. InvalidArgument is the decline.
- One Connect protocol over the HTTP test server is enough. gRPC-web is out of scope.
- The carbon unit is `gCO2e`. The harness does not reimplement the SDK month-boundary rule.
