# Feature Specification: Support Lifecycle, License Model, and Source Services

**Feature Branch**: `609-itam-support-lifecycle`

**Created**: 2026-12-04

**Status**: Draft

**Input**: User description: "feat(proto): typed support lifecycle, license model, license entitlements, and
price-free lifecycle and vulnerability sources. One design for issues 692, 693, and 694, shipped as one
minor version. The decision is recorded in `.specify/assessments/support-lifecycle-placement/`
(issue 691): a typed support lifecycle on both cost responses; a price-free lifecycle-source service; a
license model flag, the price of the other license model, and a typed license target on recommendations; a
license entitlements dataset; a price-free vulnerability-source service; and lifecycle and vulnerability
context on the scorer's resource info. Closes #692, #693, #694"

## Clarifications

### Session 2026-12-04 (`/speckit-clarify`)

- Q: When one lookup in a source batch fails, per-item error or fail the whole call? → A: Per-item error:
  each answer is a result holding the record or a `ResourceError`, or neither for unknown (FR-011, FR-012,
  FR-028).
- Q: Should the lifecycle record say how fresh it is? → A: Yes, an optional `as_of` timestamp on the
  lifecycle record, well-formed only (no clock check) (FR-001, FR-006).
- Q: Reported phase disagrees with the phase the dates imply: which one shows? → A: Plugin's phase prices;
  a later implied phase also raises a "past support end" flag (FR-010).
- Q: Two agreements for the same publisher, product, edition and metric: one summed record or separate
  records? → A: Separate. An optional agreement id joins the unique key; hosts sum (FR-023, FR-026).
- Q: When a source has a window the pricing plugin lacks (for example END_OF_LIFE), add it or ignore it? → A:
  Add it with its cost unset (the existing merge rule in the design choices, FR-016).

### Design choices

`/speckit-clarify` was not required for the design choices: the repository owner made them area by area on
2026-12-04 (issue 691). The rules the issues left open were settled from the repository. Items marked
*default* were chosen here and can be overruled in clarify.

- **One advisory record, never summed.** The support lifecycle and the license prices are advisory, like
  price options (557) and region prices (586). They never change, and are never checked against, the
  response's primary cost. A host that wants a saving computes it from two plugin-supplied prices (603).
- **Dates are optional and anyone may supply them.** A window may carry a start and an end. The spec does
  not care whether a pricing plugin computed them or a lifecycle source supplied them.
- **The pricing plugin wins a conflict.** Phase and per-phase cost come from the plugin that priced the
  resource. A source only fills dates the plugin left unset. A disagreement between the plugin's phase and
  the phase the source's dates imply never changes the plugin's phase or price. When the dates imply a later
  phase, hosts also show a "past support end" flag (see FR-010).
- **Only what is true now matters.** The current phase is the phase the plugin reports as of when it computed
  the response. Nothing in the contract recomputes it from the clock.
- **No `source` field anywhere.** Core does not read one. A field can be added later without breaking anyone.
- **Hints are plugin-supplied and optional.** A pricing plugin names the catalog product and version it
  priced. Core passes them to a source and never maps provider products itself. A source maps the resource
  descriptor and the hints to its own catalog and answers "unknown" for what it does not cover.
- **Coverage has one field per service (owner decision).** The existing `supported_resources` (607, released)
  stays and means the types the plugin prices. Two new plugin info fields, `supported_lifecycle` and
  `supported_vulnerabilities`, have the same shape and list the types each source covers. Nothing existing
  changes, so no break. The license entitlements service has no coverage field: it is not resource-scoped.
- **Merging is deterministic (*default*).** A host matches windows by phase and occurrence: the first
  EXTENDED window of the plugin to the first EXTENDED window of the source, the second to the second. A
  matched window keeps the plugin's phase and cost and takes any date it lacks from the source. A plugin
  window with no match is unchanged. A source window with no match (for example END_OF_LIFE) is appended
  with its cost unset. When the plugin reports no windows, the source's windows stand. A merge that would
  break the ordering rule is not applied, and a warning explains why. A host never attaches one window's
  price to another's dates.
- **Source answers carry no phase and no price (*default*).** A source answer leaves the current phase
  unspecified and every monthly cost unset, so it does not depend on the clock. A host derives the calendar
  phase from the dates when the plugin reports unspecified. When the plugin reports a phase and the dates
  imply another, the plugin's phase stands for pricing, and a later implied phase raises the flag (FR-010).
- **Source batch results carry a per-item error (clarified).** Each answer is a result holding either the
  record or a per-item error (`ResourceError`, as the batch cost and scorer RPCs use), or neither, which means
  unknown. A failed lookup is therefore never mistaken for unknown. The whole call fails only for a bad
  request or a source outage (standard status).
- **Windows are listed in chronological order (*default*).** List order is the order of the phases. Dates,
  where present, must agree with it. A window may have no dates at all, as when a plugin knows the phases
  and prices but no calendar. Unset never means "unbounded in both directions": an unset end on the last
  window is open-ended, and an unset end on an earlier window runs to the next window's start when that is
  set, and is otherwise unknown.
- **Time queries need a date (*default*).** A window contains a time when its start is unset or not after
  the time, and its effective end (above) is set and after the time or open-ended. A window with neither
  date settles nothing. When no window, or more than one window, contains the time, the answer is unknown.
  When a plugin reports an unspecified current phase, a host may derive it from the dates with this rule.
- **Sources are not asked through `Supports` (*default*).** A source has no `Supports` call. A host consults
  a source unless its own coverage map (`supported_lifecycle` or `supported_vulnerabilities`) has a key for
  the resource's provider and no entry matches. A source with no map, or no key for that provider, is
  consulted. The `providers` subset rule of `supported_resources` does not apply to the source maps. Its per-item
  answer is authoritative.
- **The two AWS extended-support tiers (*default*).** Two windows may both be EXTENDED. They are told apart
  by list order and by their dates when present. No tier label is added; one can be added later.
- **Length caps (*default*).** `product`, `version`, `license_publisher`, `license_product`, and
  `license_edition` hold at most 128 bytes. A lifecycle holds at most 16 windows. A source request holds at most 100
  items.
- **Dry-run (*default*).** A dry-run projected response carries no lifecycle, license, or price fields. A
  validator rejects them there, as it does for price options.
- **License recommendation (*default*).** A recommendation may name a target license model. It is valid only
  on a modify recommendation. The saving stays in the recommendation's impact.
- **Vulnerability counts are counts only.** Four optional counts by CVSS v3 qualitative rating. No CVE
  identifiers.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A host sees when a price will jump (Priority: P1)

A pricing plugin prices a managed database that is about to leave standard support. It reports the version's
product and version, the current phase, and each phase with its dates and monthly cost. A host reads one
response and can say: "this price rises by about X on this date." No text parsing is needed.

**Why this priority**: This is the epic's goal. Plugins already price extended support, but nothing says
when the phase changes or what comes next.

**Independent Test**: Configure the reference plugin to report a lifecycle with three windows, call projected
cost, and read the phase at a chosen time, the next transition, and the time to end of life through the SDK
helper. Repeat for the estimate response.

**Acceptance Scenarios**:

1. **Given** a response with a standard window ending on a date and an extended window after it, **When** a
   host asks for the phase at a time inside the standard window, **Then** it gets standard, and the next
   transition is the extended window with its monthly cost.
2. **Given** a window with no end, **When** a host asks for the time to end of life, **Then** the answer is
   unknown, not zero.
3. **Given** windows that overlap, are out of order, or have an end before the start, **When** the response
   is validated, **Then** validation names the offending window.
4. **Given** a response from a plugin that sets no lifecycle, **When** it is validated, **Then** it is
   valid, as before.
5. **Given** a dry-run response with a lifecycle, **When** it is validated, **Then** validation rejects it.

---

### User Story 2 - A source fills dates a pricing plugin does not have (Priority: P2)

A pricing plugin reports the phase and the phase prices but no dates. Core asks a lifecycle source. The
request carries the resource descriptor plus the plugin's product and version hints. The source answers with
the same lifecycle record, dates filled, and no prices. If the source does not know the product, it answers
that it does not know, which is not an error.

**Why this priority**: Calendars live in catalogs, not in pricing plugins. Without this service a catalog
plugin has nowhere to plug in.

**Independent Test**: Run the reference source over the in-memory harness, send a batch of two resources, one
known and one unknown, and check one filled answer and one empty answer. Check the conformance runner passes
for the reference source.

**Acceptance Scenarios**:

1. **Given** a batch with a known and an unknown product, **When** a host calls the source, **Then** the
   known item has a lifecycle and the unknown item has an empty answer with no error.
2. **Given** a source whose plugin info lists the resource types it covers, **When** a host routes a resource
   outside that list, **Then** it skips the source.
3. **Given** a pricing plugin says extended and the source's dates imply standard, **When** a host merges
   them, **Then** the plugin's phase and cost are kept and the mismatch is reported.
   If the dates imply a later phase than the plugin reports, **Then** the host flags it as past support end.
4. **Given** the source's answer carries a monthly cost, **When** it is validated, **Then** validation
   rejects it: a source carries no prices.

---

### User Story 3 - A host knows which license model was priced (Priority: P2)

A plugin prices a virtual machine with a license model and says which one: included, bring your own, or
none. When it can price both, it reports the other model's price too. A recommender that also knows which
licenses the organization owns may emit a recommendation naming the target model. A host shows "this VM
could use a license you already have, saving X" from the two prices.

**Why this priority**: The model is today implied by an amount. An absent license key could mean bring your
own or no license.

**Independent Test**: Call projected cost on the reference plugin with each model configured, read the model
and both prices, then build a license recommendation through the SDK helper and validate it.

**Acceptance Scenarios**:

1. **Given** a response with the model set to bring-your-own and a license-included price, **When** a host
   reads it, **Then** it can show both without recomputing.
2. **Given** a response that sets neither price, **When** it is validated, **Then** it is valid.
3. **Given** a recommendation naming a license target on a non-modify action, **When** it is validated,
   **Then** validation rejects it.
4. **Given** a negative or non-finite license price, **When** the response is validated, **Then**
   validation rejects it and names the field.

---

### User Story 4 - A host reads the licenses an organization owns (Priority: P3)

A source plugin reports the organization's license entitlements: publisher, product, edition, the metric
(cores, processors, users, devices, other), how many are owned, consumed, and available, and as of when. A
host asks for them with optional filters, using the license product and edition the pricing plugin reported.
They are served by their own service, because they are neither a FOCUS dataset nor windowed by time. Results
follow the same paging rules as the supplemental datasets.

**Why this priority**: The saving in story 3 only means something if a license is available.

**Independent Test**: Run the reference source, page through its entitlements with a page size of two, then
repeat with a product filter, and run the conformance runner.

**Acceptance Scenarios**:

1. **Given** entitlements for three products, **When** a host filters on one product, **Then** only its
   entitlements return, with an exact total.
2. **Given** a plugin that does not implement the dataset, **When** a host calls it, **Then** the answer is
   the standard unimplemented status.
3. **Given** an entitlement where owned minus consumed differs from available, **When** it is validated,
   **Then** it is valid. An opt-in check can warn.

---

### User Story 5 - A scorer ranks an upgrade by support and vulnerabilities (Priority: P3)

A scorer receives, for each recommendation's resource, its support lifecycle and a vulnerability summary:
counts of known vulnerabilities by CVSS v3 band, from a vulnerability source. An upgrade near end of support,
or off a vulnerable version, ranks above a small resize. A count that is not reported is unknown, not zero.

**Why this priority**: It completes the epic's ranking use, and it needs the source from story 2's pattern.

**Independent Test**: Send a scoring request whose resource info carries a lifecycle and a vulnerability
summary to the reference scorer, and run the vulnerability source conformance runner.

**Acceptance Scenarios**:

1. **Given** a summary with critical set to 0 and high unset, **When** a host reads it, **Then** it can tell
   "none known" from "unknown".
2. **Given** a negative count, **When** the summary is validated, **Then** validation rejects it.
3. **Given** a scoring request with neither field, **When** it is validated, **Then** it is valid, as before.

---

### Edge Cases

- A lifecycle with only a current phase and no windows is valid. A lifecycle with neither is not.
- A window with an end and no start is valid. Two windows with the same phase are valid.
- A phase value the SDK does not know reads as unspecified, with a one-time warning (the 606 and 608
  pattern). A window with the unspecified phase is rejected.
- A source answers with a hint the pricing plugin got wrong: the source may ignore it and use the
  descriptor, or answer unknown.
- Two EXTENDED windows, or a price-only plugin window against a differently sized source list: no dates are
  merged, and a warning explains why.
- A vulnerability item the source knows but has no counts for is not representable: a result with no summary
  means unknown.
- A result that holds an error with an OK code, or the unsupported-resource flag, is invalid.
- A batch of descriptors with large attributes can exceed the transport limit before it exceeds 100 items:
  hosts size batches to the transport, and the SDK applies the descriptor length rules per item.
- A batch larger than the advertised limit is an invalid-argument error that names the limit.
- A plugin built before this change sends none of the new fields, and every old test still passes.

## Requirements *(mandatory)*

### Functional Requirements

#### Support lifecycle

- **FR-001**: The projected and estimate cost responses MUST each carry an optional support lifecycle record
  with a product, a version, the current phase, an optional as-of time (when the data was last checked), and
  an ordered list of phase windows.
- **FR-002**: The phase set MUST be unspecified, standard, extended, and end of life.
- **FR-003**: A window MUST carry a phase, an optional inclusive start, an optional exclusive end, and an
  optional monthly cost in the response's currency on the same hours basis as the response.
- **FR-004**: A lifecycle on a cost response MUST carry at least one of: a product, a current phase, or a
  window. A product and version alone is a valid hint for a source. An empty lifecycle is not valid;
  a source's "unknown" answer is a result with no record (FR-012).
- **FR-005**: The lifecycle MUST be advisory: it MUST NOT be summed into, or compared with, the primary cost,
  the cost breakdown, price options, or region prices.
- **FR-006**: The validators MUST reject: a nil window, an unspecified or unknown phase in a window,
  dates that contradict the list order (a window starting before the previous window starts, or ending
  after the next window starts, among the dates that are present), an end not after the start, a non-finite
  or negative monthly cost, an invalid as-of timestamp,
  more than 16 windows, and a product or version over 128 bytes. They MUST NOT read the clock.
- **FR-007**: The product MUST be a lowercase slug of `a-z`, `0-9`, `.`, `_`, and `-`. The version MUST be
  the provider's string verbatim. Both are optional.
- **FR-008**: A dry-run projected response MUST NOT carry a lifecycle, and the validator MUST reject one.
- **FR-009**: The Go SDK MUST provide readers for the phase at a given time, the next transition, and the
  time to end of life. They take the time as an argument, apply the time-query rule in the clarifications,
  and return unknown, not zero, when dates are missing. The TypeScript SDK MUST provide the same readers.
- **FR-010**: The Go SDK, with TypeScript parity, MUST provide a mismatch reader returning the reported phase,
  the phase the dates imply at a given time, and whether they differ, and an opt-in warning check built on it.
  Hosts MUST show a "past support end" flag when the implied phase is later than the reported one (the
  order is STANDARD, EXTENDED, END_OF_LIFE). Neither changes a response, the plugin's phase or price, or
  fails validation.

#### Lifecycle-source service

- **FR-011**: A new price-free service MUST answer a batched request. Each item carries a resource
  descriptor and optional product and version hints. Each answer reuses the lifecycle record, leaving the
  current phase unspecified and every monthly cost unset. An empty batch, a batch over 100 items, or an
  invalid item MUST be `InvalidArgument`
  (the oversize case carries the `BATCH_TOO_LARGE` reason). Each answer is a result message holding the
  lifecycle record or a per-item `ResourceError` (non-OK code, never `resource_type_unsupported`).
- **FR-012**: An unknown product MUST be a normal answer, not an error: a result with neither record nor
  error. The results MUST align one to one with the items, in order. A lookup that failed MUST be a per-item
  error, never an empty result. A host
  merges a source's answer into a plugin's lifecycle only by the deterministic rule in the clarifications.
- **FR-013**: A source's answer MUST be rejected by its validator if any window carries a monthly cost or
  the current phase is set.
- **FR-014**: A source plugin MUST advertise coverage through its own plugin info map:
  `supported_lifecycle` or `supported_vulnerabilities` (same shape as `supported_resources`, validated and
  matched by the same rules, without the providers-subset rule). A host MAY skip a source that has a key for
  the resource's provider and no matching entry, and MUST NOT skip it for a missing map or key. A source's per-item
  answer is authoritative, and no `Supports` call applies.
- **FR-015**: The service MUST have its own capability value, a provider interface that `Serve` registers
  automatically in gRPC and Connect mode, a reference mock, a conformance runner, and a TypeScript client.
- **FR-016**: The documented merge rule MUST be the phase-and-occurrence match in the clarifications: the
  pricing plugin's phase and costs win, and a source fills missing dates.

#### License model

- **FR-017**: Both cost responses MUST carry an optional license model: unspecified, included, bring your
  own, or none. Unspecified is the default.
- **FR-018**: Both cost responses MUST carry two optional prices, one per model, with presence meaning "the
  plugin priced it". A real zero is distinct from unset. Each is a whole-resource monthly cost in the
  response's currency, on the same monthly basis and assumptions as the primary cost, so core can subtract
  them. Either may be set alone, with any model value. They are advisory and never summed.
- **FR-019**: Both cost responses MUST carry optional license publisher, license product, and license edition
  hints, capped at 128 bytes. They are the keys a host passes as entitlement filters. Hints are the provider's
  strings verbatim, and a source matches them case-insensitively.
- **FR-020**: Validators MUST reject an unknown model value, a non-finite or negative price, an over-long
  hint, and any of these fields on a dry-run projected response.
- **FR-021**: A recommendation MUST carry an optional typed target license model. Unspecified MUST be valid
  on every action, so every existing recommendation stays valid. A validator MUST reject a known
  non-unspecified value on any action other than modify or migrate (the same two actions the spot fields
  allow), and an unknown value.
- **FR-022**: The SDK MUST provide a helper that builds a valid license recommendation from plugin-supplied
  values, a reference mock option, and an example. It MUST NOT compute the saving.

#### License entitlements

- **FR-023**: A new `LicenseEntitlementSourceService` MUST provide a license entitlements RPC returning
  records with
  publisher, product, edition, a metric, owned, consumed, available, an optional agreement id, and nothing
  else. Consumed and
  available are optional, so unknown is distinct from zero.
- **FR-024**: The metric MUST be one of unspecified, core, processor, user, device, or other.
- **FR-025**: The request MUST carry optional filters on publisher, product, and edition, and an optional
  as-of time. Unset as-of means now.
- **FR-026**: Paging, duplicate checks, and the capability and provider pattern MUST follow the other
  supplemental datasets, reusing their shared page helpers. The supplemental service is unchanged. A record is unique
  by publisher, product, edition, metric, and agreement id (an empty id is one value, so a source that does
  not split agreements returns one record per key). Hosts sum records they want combined.
  Records MUST come back in a stable order by that key. A page token MUST be scoped to the original filters
  and page size. A completed filtered walk is a snapshot as of the request's as-of time, and replaces what a
  host cached for those same filters. A plugin implementing the provider registers the
  service and lists it in the Connect health checker.
- **FR-027**: Validators MUST reject non-finite or negative quantities, whether owned, consumed, or
  available. They MUST NOT check that available
  equals owned minus consumed. An opt-in check MAY warn.

#### Vulnerability source and scorer input

- **FR-028**: A new price-free service MUST answer a batched request of resource descriptors with optional
  product and version hints. Each answer is a result holding the summary or a per-item `ResourceError`, or neither for
  unknown.
- **FR-029**: A summary MUST carry optional counts for critical, high, medium, and low and an optional as-of
  time. The bands are the CVSS v3 qualitative ratings and are counted as the source reports them. Unset
  means unknown and zero means none known.
- **FR-030**: Validators MUST reject a negative count. An unknown product MUST be a normal answer. Coverage
  MUST be advertised as in FR-014. The service MUST have the full SDK set from FR-015.
- **FR-031**: The scorer's resource info MUST carry the support lifecycle and the vulnerability summary as
  optional fields. The earlier proposed risk-context message MUST NOT be added.
- **FR-032**: The scoring conformance test MUST send a recommendation whose resource info carries both.
  The scoring request validator MUST stay envelope-only: it MUST NOT reject a request for a malformed lifecycle
  or summary, because one failing entry never fails a batch, and a scorer reports an unusable entry per item.
  A host that wants to withhold the fields names them in the request's omitted fields. The score cache key
  MUST ignore the as-of times of the lifecycle record and the vulnerability summary, so a refresh of unchanged counts
  does not invalidate
  cached scores.

#### Cross-cutting

- **FR-033**: Every addition MUST be backward compatible: new fields and RPCs only, no renumbering, and
  `buf breaking` passes against `main`.
- **FR-034**: The Go and TypeScript SDKs, the mock plugin, the conformance suites, the READMEs, and the
  guides MUST change in the same pull request. Each new RPC MUST have Go and TypeScript coverage over a
  reference provider, including the unknown-product and missing-provider answers, and a test that old
  payloads without the new fields still decode and validate.
- **FR-035**: The valid path of every changed validator MUST stay at zero allocations and at most 10 percent
  slower than its baseline on `main`. A lifecycle-free response MUST not slow down.
- **FR-036**: The examples MUST cover AWS, Azure, GCP, and Kubernetes.
- **FR-037**: The documentation MUST tell plugin developers to fill both license prices when they can price
  both, to emit a license recommendation only when they also know the entitlement, and never to infer the
  phase from the presence of a price.

### Key Entities

- **Support lifecycle**: The product, version, current phase, and ordered windows of one priced resource.
- **Support phase window**: One phase with optional dates and an optional monthly cost.
- **Lifecycle source**: A service that answers lifecycle records for resources, with no prices.
- **License model**: Which license arrangement the primary price assumed.
- **License entitlement**: An owned, consumed, and available quantity of a licensed product, edition, and
  metric.
- **Vulnerability summary**: Counts of known vulnerabilities by CVSS v3 band, and when they were read.
- **Vulnerability source**: A service that answers summaries for resources, with no prices.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A host can tell the phase, the next transition, and the time to end of life from one cost
  response, with no text parsing, in each of the four provider examples.
- **SC-002**: A plugin built before this change passes every existing test and the `buf breaking` check
  unchanged.
- **SC-003**: A host can show a license saving from two plugin-supplied prices without recomputing either.
- **SC-004**: A lifecycle source, a vulnerability source, and a license entitlement source each pass their
  conformance runner in Go, and the TypeScript client covers the same calls.
- **SC-005**: A lifecycle-free response validates with no extra allocations and at most 10 percent slower
  than `main`.
- **SC-006**: A reader is never misled: unknown phases, dates, and counts read as unknown, never as zero.
- **SC-007**: The posted design (issue 691) and this spec agree on every field, rule, and default.

## Assumptions

- Pricing plugins can name a catalog product and version from the descriptor they already receive, without
  an external call.
- A source plugin can map a descriptor plus hints to its own catalog.
- Core computes savings, joins entitlements through the hints, and shows the position. That work belongs to
  the core repository and is not specified here.
- Which plugin or catalog fills each field is each plugin owner's decision. The spec precedes the plugins.
- Exact field tags and capability values are the next free ones on `origin/main` when the plan is written.
  On 2026-12-04 those are 19 and 9 on the cost responses, 22 on the recommendation, 9 and 10 on the
  scorer's resource info, and capability values from 21.
- A displayed license saving is conditional: the spec does not carry the quantity a resource needs, so core
  cannot know the entitlement fits. Core treats the saving as "if a license is available".
- Out of scope: any plugin or core change, license compliance, CVE identifiers, and a `source` field.
- Hints are matched case-insensitively and are the provider's strings verbatim (owner decision: a publisher hint is
  included, so two publishers sharing a product name are told apart).
