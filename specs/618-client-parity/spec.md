# Feature Specification: Go client parity

**Feature Branch**: `618-client-parity`

**Created**: 2026-12-14

**Status**: Implemented

**Input**: User description: issue #735, assessment `.specify/assessments/client-parity` (verdict go,
option B). Clarification was not required. The issue, `CONTEXT.md`, and the TypeScript client
already fix the service list, the shared transport, the nil-request rule, and the page-size split.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Call the remaining cost-source operations (Priority: P1)

A host that already holds a configured plugin client can ask for plugin metadata, a dry-run field
map, resource-type resolution, and one page of historical emissions on that same client.

**Why this priority**: Those four operations are on the cost-source service the host already uses.
They are the smallest slice that removes a reason to drop down to the raw client.

**Independent Test**: Point one client at a plugin and call each of the four operations. Each
returns the plugin's answer. A nil request fails before a dial.

**Acceptance Scenarios**:

1. **Given** a configured client and a plugin that implements the four operations, **When** the host
   calls each one with a request, **Then** the host receives that operation's response.
2. **Given** a configured client, **When** the host passes a nil request, **Then** the call fails
   with `request cannot be nil` and the plugin is not contacted.
3. **Given** a plugin that returns a status, **When** the call fails, **Then** the host can still
   read that status from the error.

---

### User Story 2 - Call the other plugin services on that client (Priority: P2)

A host can call usage, allocation, supplemental datasets, scoring, parsing, support lifecycle,
license entitlements, vulnerabilities, and policy through typed clients taken from the same
configured client.

**Why this priority**: Each of these services is already in the protocol. A second connection would
split timeout, protocol, and credentials.

**Independent Test**: Register all nine services and the cost-source service on one server. One
client calls one method on each and receives a response. Credential headers from the context appear
on a cost-source call and on a usage call.

**Acceptance Scenarios**:

1. **Given** one client, **When** the host calls each of the nine services, **Then** every call uses
   the transport, protocol, and timeout of that client.
2. **Given** credentials on the context, **When** the host calls plugin info and usage stats,
   **Then** both requests carry the credential header.
3. **Given** a nil request to any of the nine methods, **When** the host calls it, **Then** the
   error is `request cannot be nil`.

---

### User Story 3 - Walk paged results safely (Priority: P3)

A host can read every page of recommendations, historical emissions, contract commitments, billing
periods, invoice details, and license entitlements. The walk leaves the host's request unchanged,
forwards tokens as opaque text, and stops when a continuation token repeats or when empty tokened
pages keep arriving.

**Why this priority**: The unary calls are useful alone. The walk is what makes the paged RPCs
safe to consume.

**Independent Test**: Serve two pages whose second token is not a number. Collect both pages.
Confirm the original request's page size and token are unchanged, and that a repeated next token
withholds the repeated page.

**Acceptance Scenarios**:

1. **Given** two pages and an opaque next token, **When** the host iterates, **Then** both pages'
   items arrive in order and the plugin receives that token unchanged.
2. **Given** a request value the host still holds, **When** the walk runs, **Then** that value's
   page size and page token stay as the host set them.
3. **Given** a supplemental or license request with page size 0, **When** the host iterates,
   **Then** the plugin sees page size 50. A negative size is forwarded unchanged. Recommendations
   and emissions forward 0 unchanged.
4. **Given** a next token the walk already followed, **When** the plugin sends it again, **Then**
   the walk stops with the repeated-token error and the host does not receive that page's items.
5. **Given** ten empty pages that each carry a new token, **When** the host iterates, **Then** the
   walk stops with the empty-page error. Nine empty pages followed by an item still yield the item.

---

### Edge Cases

- A nil iterator's `Next` returns false, `Err` reports `iterator is nil`, and `Record` is the zero
  value.
- A nil context fails with `iterator context is nil` before the first fetch.
- A canceled context fails with `context.Canceled` before the first fetch when it is already
  canceled.
- A fetch error on a later page keeps the items already returned and surfaces that error.
- An empty last page with an empty token ends the walk with a nil error.
- The token on the original request is sent first and is not treated as already seen.
- After `Next` returns false, `Record` is the zero value.
- gRPC, as well as Connect, carries plugin info and usage on the shared client.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The configured client MUST expose `GetPluginInfo`, `DryRun`, `ResolveResourceTypes`,
  and `GetCarbonEmissions`.
- **FR-002**: The same client MUST expose typed accessors for `UsageSource`, `Allocator`,
  `SupplementalDataset`, `RecommendationScorer`, `CostParse`, `SupportLifecycleSource`,
  `LicenseEntitlementSource`, `VulnerabilitySource`, and `PolicySource`, each sharing that client's
  transport.
- **FR-003**: Every new unary method MUST reject a nil request with `request cannot be nil` before
  dialing.
- **FR-004**: An RPC failure MUST remain wrapped as `<Operation> RPC failed` and MUST still carry
  the plugin status code. A canceled call MUST use the existing cancellation wrap.
- **FR-005**: Credential headers from the call context MUST be applied on the new methods by the
  existing per-call path.
- **FR-006**: Iterators MUST exist for recommendations, carbon emissions, contract commitments,
  billing periods, invoice details, and license entitlements.
- **FR-007**: An iterator MUST clone the request. The caller's message MUST stay unchanged. The
  walk MUST write the page token on the clone only. Supplemental and license walks MUST also send
  page size 50 when the caller sent 0, and MUST forward a negative size unchanged. Recommendations
  and carbon MUST forward the caller's page size, including 0.
- **FR-008**: Page tokens MUST be forwarded as opaque strings. A next token that the walk has
  already followed MUST stop the walk with `ErrRepeatedPageToken`, and that page's items MUST NOT
  be returned. The caller's original token MUST NOT be pre-seeded as a seen next token.
- **FR-009**: Ten consecutive empty pages that still carry a new token MUST stop the walk with the
  empty-page safety error. An empty page with an empty token MUST end the walk successfully.
- **FR-010**: A nil context, a nil iterator, a missing fetch function, and a canceled context MUST
  fail as described in the edge cases, without a successful item after the failure.
- **FR-011**: Benchmarks MUST cover a one-page walk and a multi-page walk that uses opaque tokens.
- **FR-012**: The SDK README and `docs/go-client.md` MUST document the accessors, the page-size
  split, the token rule, and the limits.

### Key Entities

- **Configured client**: The host's one plugin connection. Cost-source calls live on it. Other
  services are reached from it.
- **Service client**: The typed view of one plugin service. It has the unary methods of that
  service and, where listed, a page walk.
- **Page walk**: A single-goroutine cursor over items. It owns the clone, the next token, and the
  set of next tokens already followed.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host completes each of the 15 newly wrapped RPCs through one client aimed at one
  plugin process.
- **SC-002**: Every nil request among those RPCs and their iterators fails with
  `request cannot be nil` and does not dial.
- **SC-003**: A plugin status on a failed new call is still visible to `status.FromError` and to
  `connect.CodeOf`.
- **SC-004**: A two-page walk returns both pages in order, leaves the host's request unchanged, and
  delivers an opaque token to the plugin unchanged.
- **SC-005**: A repeated next token and a run of ten empty tokened pages each stop the walk with
  the safety error for that case.

## Assumptions

- The plugin process already implements the RPCs. This feature adds client calls only.
- Several service clients may share the connect client created with the HTTP transport.
- Hosts want the Go nil-request error even where the TypeScript client substitutes an empty
  message for plugin info and dry run.
- The TypeScript recommendations iterator does not remember tokens. The Go recommendations and
  carbon walks do, because FR-008 applies to every new walk.
- `ActualCostIterator` stays as it is, including its lack of a repeated-token check.
- `PluginRegistryService` and `ObservabilityService` stay unwrapped.
- The client does not re-validate requests the plugin already validates.
- Agent-context files (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`) are updated by the user, outside
  this change.
