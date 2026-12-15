# Feature Specification: REST gateway coverage and call headers

**Feature Branch**: `616-rest-gateway`

**Created**: 2026-12-14

**Status**: Implemented

**Input**: User description: "Wire the remaining eight services into the JSON gateway and add TypeScript helpers for
per-request credentials and trace ids. Issue #739."

Clarification was not required. Specs 055 and 056 already fix the trace id and credential header rules. This feature
brings the TypeScript surface to those rules.

The route names and header names below are the product contract. Naming them is the requirement.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Reach every service over JSON (Priority: P1)

A host that already speaks JSON to a plugin can call every finfocus.v1 service that has a TypeScript client, and can
leave a service out without breaking the services it does configure.

**Why this priority**: The missing routes are the gap issue #739 names first. Header helpers are useless to a host that
cannot reach the service.

**Independent Test**: Configure one of the eight services, post an empty JSON object to its method, and receive that
service's response. Repeat with the client omitted and receive not found.

**Acceptance Scenarios**:

1. **Given** a gateway whose usage client is configured, **When** the host posts `{}` to
   `/finfocus.v1.UsageSourceService/GetStats`, **Then** the usage client handles the call and the host receives its
   response.
2. **Given** a gateway with no allocator client, **When** the host posts to `/finfocus.v1.AllocatorService/Allocate`,
   **Then** the host receives not found and no other configured service is called.
3. **Given** a configured service, **When** the host posts to a method that service does not have, **Then** the host
   receives not found.

---

### User Story 2 - Send the published call headers (Priority: P2)

A TypeScript caller attaches a per-request credential set and an optional trace id that match the rules the Go SDK
already publishes.

**Why this priority**: Without these helpers, TypeScript callers invent a second header dialect or omit the headers.

**Independent Test**: Build a one-entry set and a valid trace id, call through the Node transport, and observe both
headers on the outgoing request. Repeat with an invalid set and observe a refusal that does not quote the secret.

**Acceptance Scenarios**:

1. **Given** a set whose name is `Token` and whose value is printable ASCII, **When** the caller sends it on a Node
   transport inside the active call, **Then** the outgoing header is `x-finfocus-credential-token` and a string form of
   the set does not contain the value.
2. **Given** no active call context, **When** the caller uses the Node transport, **Then** no credential or trace header
   is added.
3. **Given** an empty set, a name that breaks the grammar, a value outside bytes 0x20 through 0x7E, or a set past the
   size limits, **When** the caller builds the set, **Then** the build fails and the message contains neither the name
   nor the value.
4. **Given** a 32-character lowercase hex trace id that is not all zeros, **When** the caller asks for its header,
   **Then** the header is `x-finfocus-trace-id`. An empty id produces no header. Any other id is refused and the message
   does not contain the id.

---

### User Story 3 - Forward incoming call headers only when asked (Priority: P3)

A gateway host can opt in to copying incoming credential and trace headers onto the upstream call, and can leave that
behavior off.

**Why this priority**: Forwarding is how a JSON front door participates in the same contract. It must not become the
default, because the headers carry secrets.

**Independent Test**: Post a valid credential header with forwarding off and observe that the upstream call has no call
context. Turn forwarding on and observe the context. Repeat with a repeated credential value and observe HTTP 400
without the secret and without an upstream call.

**Acceptance Scenarios**:

1. **Given** forwarding is left at its default, **When** a request carries credential headers, **Then** the upstream
   call runs with no call-header context.
2. **Given** forwarding is on and the headers are valid, **When** the request arrives, **Then** the upstream call sees
   the set and the first valid trace id.
3. **Given** forwarding is on and a credential header is repeated, has no name, or otherwise breaks the set rules,
   **When** the request arrives, **Then** the host receives HTTP 400 with the malformed-credentials message and code
   `invalid_argument`, the upstream method is not called, and neither the response nor the error log contains the
   secret.
4. **Given** forwarding is on and the trace id is unusable, **When** the request arrives, **Then** the trace id is
   omitted and the upstream call still runs.

---

### Edge Cases

- An empty JSON object is a valid request body for every route.
- A credential header that is absent means no credentials, not an error.
- The first trace value is the one that counts. Later values are ignored.
- Two names that differ only by ASCII case are one name. The second is a duplicate.
- A header that is only the credential prefix is malformed.
- Headers that do not use the credential prefix or the trace id name are ignored.
- A header the caller already set is left as-is when the active context is applied.
- A Fetch `Headers` object cannot show a repeated credential value. The gateway reads Node's incoming header map so a
  repeated value is still malformed.
- The upstream call receives forwarded headers only when its transport installs the call-header interceptor. The Node
  transport does.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The JSON gateway MUST expose every finfocus.v1 service that already has a TypeScript client. The cost
  source client stays required. Every other client is optional.
- **FR-002**: `POST /finfocus.v1.<Service>/<Method>` MUST call the matching client method when that client is configured
  and the method exists. An empty JSON object MUST be accepted as the request body.
- **FR-003**: The gateway MUST answer 404 when the service client is omitted, the method is unknown, or the path is not
  an RPC method. It MUST NOT dispatch that request to a different configured service.
- **FR-004**: Callers MUST be able to build a credential set and a trace header that follow the published rules: prefix
  `x-finfocus-credential-`, header `x-finfocus-trace-id`, at most 16 entries, a name of 64 characters, a value of 4096
  characters, 16384 value characters in total, a name that starts with a letter and then uses letters, digits, `_`, and
  `-`, values limited to bytes 0x20 through 0x7E, and a trace id of 32 lowercase hex characters that is not all zeros.
- **FR-005**: Building an empty credential set MUST fail. Reading headers with no credential header MUST mean no
  credentials. A present but unusable set MUST be reported as malformed and MUST NOT return the values. Refusal text
  MUST NOT contain a name, a value, or a rejected trace id.
- **FR-006**: The Node transport MUST attach a valid active credential set and trace id without replacing headers
  already set, and MUST NOT log them. No active context MUST leave the call unchanged.
- **FR-007**: Gateway forwarding MUST default to off. While it is off, incoming credential and trace headers MUST NOT
  enter the call context.
- **FR-008**: When forwarding is on, a valid set and the first valid trace value MUST be visible to the upstream call. A
  repeated credential value, an empty name, or any other unusable set MUST yield HTTP 400 with the malformed-credentials
  message and code `invalid_argument`, MUST NOT call upstream, and MUST NOT appear in the response or the error log. An
  unusable trace id MUST be omitted and the call MUST still run.
- **FR-009**: Documentation MUST describe the optional clients, the forwarding flag, the header helpers, and the Fetch
  `Headers` duplicate limitation.

The eight services this feature adds to the gateway are usage (`GetStats`), allocation (`Allocate`), supplemental
datasets (`GetContractCommitments`, `GetBillingPeriods`, `GetInvoiceDetails`), recommendation scoring
(`ScoreRecommendations`), support lifecycle (`GetSupportLifecycles`), vulnerabilities (`GetVulnerabilities`), license
entitlements (`GetLicenseEntitlements`), and policy evaluation (`EvaluatePolicies`).

### Key Entities

- **Credential set**: Named secret values for one call. String and JSON forms report only how many entries are present.
- **Trace id**: Optional 32-character lowercase hex identifier carried in one header. It is not part of the credential
  set.
- **Call context**: The credential set and trace id that apply to the call currently running.
- **Gateway route**: One `POST /finfocus.v1.<Service>/<Method>` binding. A route exists for dispatch only when its
  client is configured.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can post an empty JSON body to each of the eight services, when that client is configured, and
  receive that service's response.
- **SC-002**: The same posts answer not found when the client is omitted, and an unknown method on a configured service
  also answers not found.
- **SC-003**: A valid one-entry set and a valid trace id appear on a Node transport request, and a string form of the
  set does not contain the secret.
- **SC-004**: Every rejected set and every rejected trace id fails with text that contains neither the secret nor the
  rejected id.
- **SC-005**: With forwarding off, incoming credential headers do not enter the call. With forwarding on, a valid pair
  is visible upstream and a repeated credential header is refused before the upstream method runs.

## Assumptions

- Specs 055 and 056 remain the source of the trace and credential rules. This feature does not change those rules or the
  Go SDK.
- Existing gateway constructors that pass only a cost source client stay valid.
- The Node transport is the TypeScript caller that sends the headers. Browser transports are out of scope.
- The default CORS allow-list stays unchanged, so a browser origin still cannot send credential headers under that
  policy.
- "Clarification was not required" is recorded here so later stages do not reopen the header rules.
