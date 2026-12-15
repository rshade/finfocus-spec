# Idea Research: JSON-LD for carbon, recommendation, and allocation records

- **Slug**: jsonld-records
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

## Users & Demand

- Plugin and host authors already import `sdk/go/jsonld` to export billing records. The package
  documents FocusCostRecord, ContractCommitment, BillingPeriod, and InvoiceDetail, and it does not
  export CarbonEmissionRecord, Recommendation, or AllocationRow. — [source: `sdk/go/jsonld/doc.go`
  and `serializer.go` before this change] (confidence: high)
- Issue #742 asks for those three exports, NDJSON, privacy-safe defaults, benchmarks, and docs. The
  issue's additional notes were empty. — [source: pasted issue #742] (confidence: high)

## Prior Art

- `specs/032-jsonld-serialization/` already specified the billing-record serializer: Schema.org
  MonetaryAmount, SHA-256 `@id` fallback, omit-empty, and a JSON-array stream. Later FOCUS 1.5 work
  added `requesterDetailsHash` (`sha256:` plus hex) with `WithRawRequesterDetails` as the opt-in.
  — [source: `specs/032-jsonld-serialization/`, `sdk/go/jsonld/README.md`] (confidence: high)
- `streaming.go` writes a JSON array. Cancelling after any record has been written sets
  `CorruptedOnCancel` and then writes the closing `]`. — [source: `sdk/go/jsonld/streaming.go`]
  (confidence: high)
- Carbon rows, recommendations (including `AnomalyAction` and `ImpactMetric`), and allocation rows
  already exist as protobuf messages. No JSON-LD package exists under `sdk/typescript/`.
  — [source: `proto/finfocus/v1/carbon.proto`, `costsource.proto`, `allocation.proto`; TypeScript
  tree has no jsonld package] (confidence: high)

## Market & Context

- CONTEXT.md states that this repository is a stateless interface and transport definition. It does
  not store historical cost data. — [source: `CONTEXT.md`] (confidence: high)
- Callers who need linked data today have to hand-build JSON for these messages, or drop them from
  the graph that already contains billing records. — [source: ASSUMPTION drawn from the gap in
  `sdk/go/jsonld`] (confidence: medium)

## Data & Constraints

- Constitution principle III says the spec consumes pre-calculated costs and does not embed pricing
  engines. — [source: `.specify/memory/constitution.md`] (confidence: high)
- Optional proto doubles use a nil pointer for absent and a set pointer for present, including zero.
  — [source: generated `CarbonEmissionRecord.Value *float64` and the same pattern on impact and
  anomaly fields] (confidence: high)
- JSON serialization allocates. A zero-allocation claim would be false for this work.
  — [source: `encoding/json` behavior and existing jsonld benchmarks] (confidence: high)
- commitlint `scope-enum` has `sdk` and does not have `jsonld`. — [source:
  `commitlint.config.js`] (confidence: high)

## Evidence Against the Idea

- Hashing every free-form string makes the export less useful for a knowledge graph, and a hash is
  a pseudonym: anyone who can guess the text can match it. Leaving the allocation subject in the
  clear means a caller can still publish personal data by putting it in the subject.
  — [source: the requester-details README already states the hash is a pseudonym, not
  anonymization] (confidence: high)
- An impact delta is arithmetic. If it is treated as a price, it conflicts with principle III.
  — [source: `.specify/memory/constitution.md` principle III] (confidence: high)
- A second stream format (NDJSON beside the JSON array) is another behavior for hosts to learn,
  including a different cancel rule. — [source: `streaming.go`] (confidence: medium)
- There is no TypeScript JSON-LD package to extend, so this change would not have language parity.
  — [source: `sdk/typescript/` has no jsonld package] (confidence: high)

## Gaps & Open Questions

- The pasted issue does not list which fields are personal. The requester-details precedent is the
  closest rule, and it is an analogy, not an explicit decision in #742.
- The issue says "streaming NDJSON" and does not say whether the JSON-array stream changes.

## Sources

- Pasted GitHub issue #742 (host: not fetched; policy: auto-refused remote action for this session)
- `CONTEXT.md`, `.specify/memory/constitution.md`, `commitlint.config.js`
- `sdk/go/jsonld/`, `proto/finfocus/v1/`, `specs/032-jsonld-serialization/`, `sdk/typescript/`
