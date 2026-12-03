# Feature Specification: Supported Resource Types on Plugin Info

**Feature Branch**: `607-plugin-info-supported-resources`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "feat(plugin): let a running plugin report its resource types
through GetPluginInfo. A running plugin reports only cloud names (providers). Let it also report
the resource types it prices, reusing the registry's ProviderResources shape, so the host can skip
plugins that never handle a type before calling Supports. Supports stays the authority: the list is
a pre-filter hint, and an empty or missing list means no hint. Closes #685"

## Clarifications

`/speckit-clarify` was not required. The issue fixes the field's purpose (a pre-filter hint),
its authority (Supports decides), its default (no list means no hint), the reuse of the registry's
per-provider resource shape, and glob patterns. The choices the issue left open were settled from
the repository and from the host's routing code before this spec was written:

- **Keys are clouds.** A list is keyed by the same cloud names a resource descriptor carries as its
  provider (`aws`, `azure`, `gcp`, `kubernetes`, `custom`). A cloud with no key has no hint: the
  host asks the plugin as it does today. A plugin can hint for one cloud and stay unhinted for
  another.
- **Entries match the resource type the host sends.** An entry is compared with the descriptor's
  resource type exactly as the host sends it, for example a short key such as `ec2` or a full
  token such as `aws:ec2/instance:Instance`. A plugin whose Supports accepts both forms lists both.
- **The pattern grammar is a strict subset of the host's routing glob.** `*` matches any run of
  characters, including `/` and `:`. `?` matches exactly one character. There are no character
  classes and no escapes. The host's routing configuration already accepts globs with this meaning
  for `*` and `?` (it neutralizes `/` before matching), so a pattern means the same thing in a hint
  and in routing configuration. Character classes and escapes are left out because the host's
  matcher treats escapes differently by platform.
- **Only resource types are used for now.** The reused shape also carries billing modes and
  regions. In a plugin-info hint both must be empty. Allowing them later is a compatible change;
  forbidding them after plugins have shipped values would not be.
- **The conformance check covers only the testable direction.** A hint that leaves out a type the
  plugin supports makes the host skip a plugin that would have priced the resource, so cost data
  silently goes missing. One probe can detect that. A hint that lists a type the plugin declines in
  every region and for every SKU cannot be proven with a finite probe, so that rule is documented
  and not checked.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A host skips plugins that never price a resource type (Priority: P1)

A host routes each resource to the plugins that advertise its cloud and asks each one, through
Supports, whether it handles the resource. Each call can take up to five seconds. With this change a
plugin also lists, per cloud, the resource types it prices, as exact names or patterns. Before
calling Supports, the host checks the list: when the plugin lists types for the resource's cloud and
none of them matches, the host skips the plugin. When one matches, or the plugin lists nothing for
that cloud, the host calls Supports as it does today.

**Why this priority**: This is the gap the issue reports. Today the only pre-filter is the cloud
name, so every plugin that names a cloud is asked about every resource of that cloud.

**Independent Test**: Configure the reference plugin to advertise two resource types for the
`custom` cloud, one exact and one pattern, and call plugin info. The response lists both. The SDK
decision helper answers "may handle" for a matching type and "skip" for a non-matching one.

**Acceptance Scenarios**:

1. **Given** a plugin that advertises `custom:storage:*` and `custom:compute:Instance` for `custom`,
   **When** a host evaluates `custom:storage:Bucket`, **Then** the plugin may handle it and the host
   still calls Supports.
2. **Given** the same plugin, **When** a host evaluates `custom:network:Gateway`, **Then** the
   plugin is skipped and no Supports call is made.
3. **Given** the same plugin, **When** a host evaluates a resource of a cloud the plugin lists no
   types for, **Then** the plugin may handle it and the host calls Supports as today.
4. **Given** a plugin whose Supports declines a resource that matches its list, **When** the host
   calls Supports, **Then** the decline stands. The list never overrides Supports.

---

### User Story 2 - Plugins and hosts that ignore the list keep working (Priority: P1)

A plugin built before this change returns no list. A host built before this change does not read
the new field. A plugin that implements its own plugin-info method and returns no list is
unchanged.

**Why this priority**: The addition is wire-compatible, and every current plugin and host is in this
state.

**Independent Test**: Call plugin info on the reference plugin with no list configured. The list is
empty, the rest of the response is unchanged, and the decision helper answers "may handle" for every
resource.

**Acceptance Scenarios**:

1. **Given** a plugin that advertises no resource types, **When** the host calls plugin info,
   **Then** the list is empty and the rest of the response is unchanged.
2. **Given** an empty list, **When** the host evaluates any resource, **Then** the plugin may handle
   it and Supports is called as today.
3. **Given** a host that does not know the new field, **When** it calls a plugin that returns a
   list, **Then** the host ignores it and routing is unchanged.
4. **Given** a plugin that advertises resource types, **When** a host built before this change reads
   the legacy metadata map, **Then** the list does not appear there.

---

### User Story 3 - A plugin author declares the list and gets a malformed list rejected (Priority: P2)

A plugin author declares the list once when building plugin info. The SDK copies it so later
changes by the caller do not leak in, checks it when the plugin starts, and refuses to serve a
malformed list. A plugin that builds plugin info itself at request time and returns a malformed list
gets an internal error back, not a malformed response.

**Why this priority**: A malformed hint is worse than none, because the host would skip plugins
based on it. Catching it at start-up keeps it from reaching a host.

**Independent Test**: Start the reference plugin with each malformed list from the edge cases. Each
fails before the plugin listens and the error names the offending cloud and entry. A well-formed
list starts normally.

**Acceptance Scenarios**:

1. **Given** a list that names an unknown cloud, an empty entry, a duplicate entry, an entry with a
   character outside the allowed set, an entry that is too long, too many entries, a cloud key with
   no entries, or any billing mode or region, **When** the plugin starts, **Then** start-up fails
   and the error names the cloud and, where there is one, the entry.
2. **Given** a list keyed by a cloud the plugin does not name in its providers (when its providers
   are not empty and are not the wildcard), **When** the plugin starts, **Then** start-up fails.
3. **Given** a plugin that computes plugin info itself and returns a malformed list, **When** the
   host calls plugin info, **Then** the host receives an internal error with a generic message, and
   the plugin's log holds the rule that failed.
4. **Given** a list passed to the SDK, **When** the caller changes its own copy afterwards, **Then**
   the advertised list does not change.

---

### User Story 4 - Conformance catches a list that hides a supported type (Priority: P2)

A plugin author runs the conformance suite. When the plugin advertises types for the sample
resource's cloud and its Supports accepts the sample resource, the suite checks that the list
matches the sample's type. A plugin that advertises no list, or no list for that cloud, passes
unchanged.

**Why this priority**: The dangerous mistake is a list that leaves out a type the plugin prices. The
host would skip the plugin and the cost would go missing with no error.

**Independent Test**: Run the suite against the reference plugin with a list that includes the
sample type (passes), a list for the sample cloud that leaves the sample type out (fails), and no
list (passes).

**Acceptance Scenarios**:

1. **Given** a plugin whose list for the sample's cloud matches the sample type and whose Supports
   accepts the sample, **When** the suite runs, **Then** the check passes.
2. **Given** a plugin whose list for the sample's cloud does not match the sample type and whose
   Supports accepts the sample, **When** the suite runs, **Then** the check fails and names the
   sample type and the cloud.
3. **Given** a plugin with no list, or no list for the sample's cloud, **When** the suite runs,
   **Then** the check passes, so updating the SDK changes no existing result.
4. **Given** a plugin whose Supports declines the sample, **When** the suite runs, **Then** the
   check passes whatever the list holds, because nothing in the probe was hidden.

---

### User Story 5 - TypeScript hosts make the same decision (Priority: P3)

A host written in TypeScript reads the same list from plugin info and uses an SDK helper with the
same pattern grammar and the same "no hint means ask" rule as the Go helper.

**Why this priority**: The constitution requires SDK parity. Hosts in either language must skip
exactly the same plugins.

**Independent Test**: Run the shared table of pattern cases through both SDKs' matchers. Every case
gives the same answer in both.

**Acceptance Scenarios**:

1. **Given** the shared table of patterns and resource types, **When** each case runs in both SDKs,
   **Then** both give the same answer.
2. **Given** a plugin-info response with no list or no key for the resource's cloud, **When** the
   TypeScript helper evaluates a resource, **Then** it answers "may handle".

---

### Edge Cases

- An entry of `*` alone matches every type for that cloud. It is valid, and equivalent to no hint
  for that cloud.
- `?` matches exactly one character, so `custom:db?` matches `custom:db1` but not `custom:db` or
  `custom:db12`.
- Matching is case-sensitive, as resource types are.
- A pattern with several `*` (for example `custom:*:*`) matches when each `*` can absorb any run,
  including an empty one.
- A resource type that the host sends with a package prefix the plugin did not list (for example a
  native package's token where the plugin lists only the short key) does not match. The plugin must
  list every form its Supports accepts.
- A key that is a package name rather than a cloud (for example `azure-native`) is rejected. Types
  from a native package go under their cloud, as in the registry.
- A cloud key with an empty type list is rejected. A plugin that wants no hint for a cloud omits the
  key.
- An entry containing `[`, `]`, `\`, whitespace, or any character outside the resource-type set
  plus `*` and `?` is rejected.
- An entry longer than 256 characters is rejected, as is a cloud with more than 1024 entries.
- Two identical entries under one cloud are rejected. Two different patterns that both match the
  same type are allowed.
- A provider list of `*` or an empty provider list places no restriction on which clouds may be
  keys.
- A host evaluating a resource whose cloud it cannot map treats the plugin as unhinted for that
  resource.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Plugin info MUST be able to carry a per-cloud list of the resource types the plugin
  prices, using the same per-provider resource shape the plugin registry already defines.
- **FR-002**: The list MUST be a hint only. A host MAY skip a plugin for a resource only when the
  list has an entry for the resource's cloud and no entry matches the resource type. In every other
  case the host asks Supports, and Supports' answer is final.
- **FR-003**: An empty list, and a list with no key for the resource's cloud, MUST mean "no hint"
  for that resource.
- **FR-004**: Keys MUST be one of the clouds a resource descriptor may name as its provider. When the
  plugin's provider list is non-empty and does not contain the wildcard `*`, every key MUST also be
  in the provider list.
- **FR-005**: Each present key MUST have between 1 and 1024 resource-type entries. A key whose value
  is null counts as a key with no entries. Each entry MUST be 1 to 256 characters, unique within its
  cloud, start with an ASCII letter or a wildcard, and use only ASCII letters, digits, `_`, `-`,
  `:`, `/`, `*`, and `?`. Because every allowed character is ASCII, characters and bytes count the
  same.
- **FR-006**: In a pattern, `*` MUST match any run of characters, including an empty run, `/`, and
  `:`. `?` MUST match exactly one character, where a character is one Unicode code point in every
  SDK. Every other character MUST match itself, case-sensitive. The whole resource type MUST match
  the whole pattern. The matcher MUST give a defined answer for any input, valid or not.
- **FR-007**: Billing modes and regions MUST be empty in a plugin-info list. They are reserved for a
  later revision.
- **FR-008**: The SDK MUST let a plugin author declare the list when building plugin info, and MUST
  copy it so that later changes to the caller's data do not change what the plugin advertises.
- **FR-009**: The SDK MUST validate a declared list when the plugin starts, and MUST refuse to start
  with a malformed list, naming the cloud and the entry that failed.
- **FR-010**: When a plugin builds plugin info itself at request time and returns a malformed list,
  the SDK MUST answer with an internal error and a generic message, and MUST log the failed rule.
- **FR-011**: The list MUST NOT be copied into the legacy metadata map.
- **FR-012**: The SDK MUST give hosts a helper that answers, for a plugin-info response, a cloud, and
  a resource type, whether the plugin may handle the resource under FR-002 and FR-003, and a helper
  that matches one pattern against one resource type under FR-006.
- **FR-013**: The TypeScript SDK MUST provide the same two helpers with the same answers for the
  same inputs.
- **FR-014**: The reference mock plugin MUST let tests configure an advertised list, and MUST
  advertise none when nothing is configured, so its existing plugin-info output is unchanged.
- **FR-015**: The conformance suite MUST include a check that fails when the plugin's list has an
  entry for the sample resource's cloud, Supports (asked for any capability) accepts the sample, and
  no entry matches the sample's resource type. It MUST also fail when the plugin returns a list that
  breaks FR-004, FR-005, or FR-007, and when Supports returns an error instead of an answer. It MUST
  pass a plugin that does not implement plugin info, advertises no list, has no list for that
  cloud, or whose Supports declines the sample. It MUST read the list from the plugin info the suite
  already fetched and make no extra plugin-info call.
- **FR-016**: Validating plugin info that has no list MUST cost no more than it does today.
- **FR-017**: The documentation MUST state that a plugin must not advertise a type its Supports
  declines in every region and for every SKU, and must list every resource-type form its Supports
  accepts.

### Key Entities

- **Advertised resource list**: A per-cloud map on plugin info. Each value is the registry's
  per-provider resource shape, of which only the resource-type list is used in plugin info.
- **Resource-type pattern**: One entry of that list. An exact resource type, or a pattern using `*`
  and `?` under the grammar in FR-006.
- **Pre-filter decision**: The host's answer for one plugin and one resource: "skip" or "may handle".
  Only "may handle" leads to a Supports call.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For a plugin that advertises a list, a host using the SDK helper makes zero Supports
  calls to that plugin for resource types of a listed cloud that match none of its entries.
- **SC-002**: 100% of existing plugin-info, Supports, and conformance tests pass unchanged. A plugin
  with no list keeps the same pass or fail verdict at every level; the Standard level gains one
  check, which that plugin passes.
- **SC-003**: Every malformed-list case in the edge cases is rejected at plugin start, and each error
  names the cloud and the entry.
- **SC-004**: The Go and TypeScript helpers give the same answer for every case in a shared table of
  at least 20 pattern and resource-type pairs.
- **SC-005**: The conformance check fails for a plugin whose list hides the sample type that its
  Supports accepts, and passes for each of the three passing cases in User Story 4.
- **SC-006**: Validating plugin info without a list, and matching a pattern against a type, add no
  memory allocations.

## Assumptions

- The host change that reads the list before Supports, in routing and in route previews, is a
  follow-up in finfocus core. This feature delivers the protocol field, the SDK helpers, and the
  conformance check.
- Choosing between a billed actual cost and a list-price estimate when two plugins both support a
  type is out of scope. Both plugins legitimately support the type, so patterns cannot separate
  them.
- The plugin manifest and registry index keep their existing `supported_resources` rules. This
  feature does not change them. Those rules already accept `*` and `?` in an entry, because they
  check only length.
- The cloud names allowed as keys are the provider names the registry already accepts.
- Hosts already map a package prefix to its cloud before sending a descriptor, so the cloud a host
  evaluates is the same cloud a plugin keys its list by.
