# Concept: JSON-LD for carbon, recommendation, and allocation records

- **Slug**: jsonld-records
- **Created**: 2026-12-14
- **Recommended option**: Extend the existing serializer

## Options

### Option A — Extend the existing serializer

- **Sketch**: Callers keep `jsonld.NewSerializer` and gain three more document types, a line-oriented
  writer, and one more privacy switch. Billing exports stay as they are. Personal free-form text is
  hashed the way requester details already are. Identity fields stay readable. A metric delta is
  shown only when both sides were published with the same unit, and it is never treated as money.
- **Appetite**: small
- **Trade-offs**: One package and one context. The privacy switch must not uncover requester
  details. NDJSON cancel behavior will differ from the JSON-array stream, which callers must see in
  the docs. No TypeScript parity.
- **Rabbit holes**: Re-validating recommendation and carbon business rules inside the serializer.
  Hashing identity fields that hosts must read. Folding the delta into `estimatedSavings`.

### Option B — Documents only, callers build JSON

- **Sketch**: Publish examples of the desired JSON-LD and leave encoding to each host.
- **Appetite**: small
- **Trade-offs**: No new code and no privacy bug in the SDK. Every host invents its own hash, id,
  and omit-empty behavior, which is the problem the billing serializer already solved.
- **Rabbit holes**: The examples drift from proto comments, and hosts disagree about zeros.

### Option C — Do nothing

- **Sketch**: Leave the three messages out of JSON-LD until a host builds the export outside this
  repository.
- **Appetite**: small
- **Trade-offs**: No risk of a bad privacy default. The gap in the only shared serializer remains,
  so the graph of billing records stays incomplete.
- **Rabbit holes**: A later export invents a second context and a second hash format.

## Recommendation

Option A. The goals are an export that matches the billing serializer's context, privacy default,
and tests. Option B does not give one implementation of those rules. Option C leaves the gap that
issue #742 names. The appetite stays small because the messages, the context builder, and the hash
helper already exist.

## Out of Scope (for the recommended option)

- Protobuf changes, new RPCs, and a TypeScript JSON-LD package.
- Replacing or redefining the JSON-array stream.
- Carbon cross-row rules, recommendation business rules, and allocation fairness.
- Putting the metric delta into a money field.

## Assumptions to Validate

- Hashing free-form text and leaving identity fields readable matches the requester-details split
  closely enough that no new owner decision is required.
- A delta that is omitted unless both sides exist, share a unit, and are finite is a presentation
  of published numbers, not a pricing engine.
- NDJSON can be added beside the JSON-array stream without changing that stream's cancel behavior.
- Benchmarks must report allocations. They must not claim zero allocations.
