# Feature Specification: JSON-LD for carbon, recommendation, and allocation records

**Feature Branch**: `617-jsonld-records`

**Created**: 2026-12-14

**Status**: Implemented

**Input**: Issue #742, from the go decision in `.specify/assessments/jsonld-records/decision.md`.
Closes #742.

## Clarifications

### Session 2026-12-14

A separate `/speckit-clarify` pass was not required. The issue text, the existing JSON-LD rules, and
the protobuf comments decide the behavior:

- Q: Which text is personal? → A: Hash free-form recommendation and allocation text (description,
  reasoning, metadata values, tag values, anomaly dimension values, modify-action config values,
  termination reasons, the allocation note, and allocation method details). Leave identity fields
  in the clear, including the allocation subject. The same split already applies to FOCUS requester
  details versus billing account and resource ids.
- Q: Does the new privacy switch reveal requester details? → A: No. Requester details still follow
  their own switch.
- Q: Does NDJSON replace the JSON-array stream? → A: No. The array stream is unchanged. Completed
  NDJSON lines stay valid if the caller cancels between records.
- Q: Is an impact-metric delta a price? → A: No. It is projected minus current only when both sides
  exist, share a unit, and are finite. A missing side is not zero. The delta is not added to money.
- Q: TypeScript and protobuf? → A: Neither. There is no TypeScript JSON-LD package, and the messages
  already exist.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Export a carbon row (Priority: P1)

A host that already exports billing records as JSON-LD adds a carbon emission row to the same
graph. The row states the measured emissions, including an explicit zero, and does not pretend to
be a cost line.

**Why this priority**: Carbon data is the smallest new document and proves the serializer can carry
a non-billing record without linking it to money.

**Independent Test**: Serialize one carbon record with a set zero and one with no value. The first
contains a quantitative emissions value of zero. The second omits emissions. Neither contains a
billed cost or a resource id.

**Acceptance Scenarios**:

1. **Given** a carbon row with id `row-1` and value 0 gCO2e, **When** it is serialized, **Then**
   the document type is a carbon emission record, the id is `urn:focus:carbon:row-1`, and emissions
   are a quantitative value of 0 with unit text `gCO2e`.
2. **Given** a carbon row with no value, **When** it is serialized, **Then** the document has no
   emissions field.
3. **Given** two rows that differ only by model version or measured value, and neither has an id,
   **When** both are serialized, **Then** they share an id. A different account id changes the id.
4. **Given** a nil record, invalid UTF-8, or a non-finite value, **When** it is serialized,
   **Then** serialization fails and names the problem.

---

### User Story 2 - Export a recommendation without publishing personal text (Priority: P1)

A host exports a recommendation, including an anomaly and impact metrics, for a knowledge graph.
People named in free-form text are not readable unless the host opts in. The graph can show how
projected carbon compares with current carbon when both were supplied in the same unit.

**Why this priority**: Recommendations carry the personal-data risk and the only arithmetic in this
feature. Both must be visible in one document.

**Independent Test**: Serialize the sample recommendation with the default serializer and again
with raw personal fields. Compare the description, the anomaly dimensions, the negative savings,
and the carbon delta.

**Acceptance Scenarios**:

1. **Given** a recommendation whose description and anomaly dimensions contain free-form text,
   **When** it is serialized with the default options, **Then** those values are `sha256:`
   pseudonyms, the anomaly type stays readable, and estimated savings of -12.5 USD stay negative.
2. **Given** current carbon 100 gCO2e and projected carbon 80 gCO2e, **When** the impact is
   written, **Then** one delta has value -20, the same unit, and both source values.
3. **Given** a metric kind on only one list, or the same kind with two units, **When** the impact
   is written, **Then** that kind has no delta.
4. **Given** the raw-personal-fields option, **When** the same recommendation and a FOCUS cost
   record are serialized, **Then** the description is readable and requester details are still only
   the hash.

---

### User Story 3 - Export an allocation row that can be zero (Priority: P2)

A host exports an allocation row whose costs are zero and whose note names a person. The subject
that identifies the row stays readable. Changing only the total cost does not change the document
id.

**Why this priority**: Allocation rows are a third document shape. Zero costs are meaningful, so
the usual omit-empty rule must not hide them.

**Independent Test**: Serialize one row with zero CPU, memory, and total cost, a note, and a
subject that includes `kind`. Serialize it again after changing only the total cost.

**Acceptance Scenarios**:

1. **Given** an allocation whose costs are zero and whose currency is USD, **When** it is
   serialized, **Then** each cost is a monetary amount of 0 and the subject, including `kind`, is
   the original text.
2. **Given** a note that names a person, **When** the default serializer runs, **Then** the note is
   a `sha256:` pseudonym. The raw-personal-fields option restores the note.
3. **Given** two rows that differ only by total cost, **When** both are serialized, **Then** the
   document ids match.

---

### User Story 4 - Stream the new records as NDJSON (Priority: P2)

A pipeline writes many carbon, recommendation, or allocation records as one JSON object per line,
including when the serializer is configured to indent single documents.

**Why this priority**: The issue asks for streaming NDJSON. It is only useful after the documents
exist, and it must not change the billing array stream.

**Independent Test**: Write three carbon records, one of them nil, with pretty-print enabled, a
max of one record, a tiny max size, and a cancelled context on an empty channel.

**Acceptance Scenarios**:

1. **Given** a pretty-print serializer and a list that includes a nil record, **When** the list is
   written as NDJSON, **Then** each non-empty line is one JSON object, the nil record is an error
   and is not counted, and the other records are written.
2. **Given** a max record count of one and two valid records, **When** the list is written,
   **Then** the call fails because the max was exceeded, after the first line.
3. **Given** a max record size smaller than a document, **When** the record is written, **Then**
   the result records the size error and writes nothing.
4. **Given** an already cancelled context and a channel that sends nothing, **When** the stream
   runs, **Then** the error is cancellation and the buffer is empty.
5. **Given** a writer that fails mid-line, **When** the stream stops, **Then** the result is marked
   corrupted and line validation fails.

### Edge Cases

- An explicit numeric zero is present. An unset optional value is absent. Allocation costs are the
  exception: zero is always written.
- Non-finite numbers fail serialization and name the field. The serializer does not reject a carbon
  unit other than gCO2e, and it does not enforce recommendation window order or score bounds.
- The first impact metric of a kind wins. Later duplicates do not create a second delta.
- A clean cancel between NDJSON records does not mark the buffer corrupted. A writer error does.
- Invalid UTF-8 fails before any personal field is hashed.
- An unknown recommendation action arm fails. A recommendation with no action omits `action`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The serializer MUST write a carbon emission document, a recommendation document, and
  an allocation document with the existing JSON-LD context.
- **FR-002**: A set carbon value, including zero, MUST be a quantitative value. An unset value
  MUST be omitted. The carbon document MUST NOT contain a billed cost, a resource id, or a cost-row
  link.
- **FR-003**: A carbon document with an id MUST use `urn:focus:carbon:` plus that id. Without an
  id, the id MUST be a stable hash of provider, source, account, region, service, period, method,
  and scope, and MUST ignore model version, value, unit, and retrieved time.
- **FR-004**: A recommendation document MUST include at most one action object, corresponding to
  the set action. Unknown arms MUST fail. Nested resource, impact, support lifecycle, and
  vulnerability data MUST be included when set.
- **FR-005**: Free-form recommendation and allocation text listed in the clarifications MUST be
  hashed with the existing `sha256:` digest by default. Keys MUST stay readable. Empty values MUST
  NOT be hashed. `WithRawPersonalFields` MUST restore that text and MUST NOT reveal requester
  details.
- **FR-006**: The allocation subject, including `kind`, MUST be written in the clear. Callers MUST
  NOT rely on the serializer to hide personal data placed in the subject.
- **FR-007**: Allocation CPU, memory, and total cost MUST be written even when zero, as monetary
  amounts when a currency is set. The document id MUST depend on the sorted subject, currency,
  allocated method id, and allocated resource id, and MUST NOT depend on the costs or the note.
- **FR-008**: Impact-metric deltas MUST be projected minus current for the first entry of each kind
  present on both lists with the same unit and finite values. A one-sided kind, a unit mismatch, or
  a non-finite value MUST produce no delta. A missing side MUST NOT be treated as zero. Deltas MUST
  NOT be added to money fields. Negative estimated savings MUST be kept.
- **FR-009**: NDJSON methods MUST write one compact JSON object and a newline per carbon,
  recommendation, or allocation record. Pretty-print MUST still apply to single-document methods
  and MUST be compacted for NDJSON without changing the serializer's options.
- **FR-010**: A serialization failure or an oversized NDJSON record MUST be reported on the stream
  result and skipped. Exceeding the max record count MUST return the existing max-records error
  after lines already written. A writer error MUST stop the stream and mark it corrupted. A cancel
  between records MUST NOT mark completed lines corrupted.
- **FR-011**: The existing JSON-array stream and requester-details behavior MUST stay as they are.
- **FR-012**: Package docs and examples MUST show the new documents, the privacy default, the delta
  rule, the zero-cost rule, and measured benchmark numbers. Benchmarks MUST NOT claim zero
  allocations.

### Key Entities

- **Carbon emission document**: A linked-data record of one emissions measurement. It is not a cost
  line.
- **Recommendation document**: A linked-data record of one recommendation, its action, and its
  impact, with personal free-form text hashed by default.
- **Allocation document**: A linked-data record of one cost split. The subject identifies the row.
  Zero costs are reported amounts.
- **Impact-metric delta**: A quantitative comparison present only when both sides were supplied in
  the same unit. It is not money.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An explicit-zero carbon export contains that zero and no cost or resource link.
- **SC-002**: Default exports of a recommendation description and an allocation note do not contain
  the original text, and the same text always produces the same `sha256:` pseudonym.
- **SC-003**: A unit mismatch or a one-sided impact metric produces no delta. A matching pair
  produces projected minus current.
- **SC-004**: An allocation whose costs are zero still shows three monetary zeros, and a cost-only
  edit does not change the document id.
- **SC-005**: A batch of valid records is one JSON object per line. One bad record is reported and
  does not remove the other lines.

## Assumptions

- Callers treat the personal-field hash as a pseudonym, not as anonymization. Anyone who can guess
  the text can match the hash.
- The serializer does not re-check carbon cross-row rules or recommendation business rules. Those
  stay with the producers and the existing validators.
- No protobuf change is required, so there is no generated-code update and no TypeScript JSON-LD
  port in this feature.
- Shared agent context files are updated separately from this change.
