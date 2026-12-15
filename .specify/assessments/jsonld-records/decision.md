# Decision: JSON-LD for carbon, recommendation, and allocation records

- **Slug**: jsonld-records
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Billing JSON-LD exists; carbon, recommendation, and allocation messages exist and are not exported. |
| Evidence strength | adequate | The gap, the requester-details precedent, principle III, and the empty issue notes are all in-repo. No usage telemetry. |
| Value vs. inaction | strong | One shared export avoids a private JSON dialect per host. |
| Feasibility / appetite | strong | Option A reuses the serializer, context, and hash helper. Appetite is small. |
| Strategic fit | strong | CONTEXT.md allows stateless serialization. Principle III is respected if the delta is not money. |
| Risk posture | adequate | Privacy scope and the NDJSON cancel rule are named, and the concept excludes business-rule validation. |

## Verdict & Rationale

Go, with Option A. The problem is a missing export for messages the protocol already defines, the
evidence is the code and issue #742 rather than a survey, and the recommended option fits the
existing serializer. Evidence strength is adequate: the unknowns in the problem statement are
resolved by precedents already shipped (requester-details hashing, nil-versus-zero presence, the
JSON-array stream left unchanged), not by new product choices. A kill would leave every host to
invent those rules. Needs-clarification is not required for specify, because those precedents decide
the open questions below.

## If go — Handoff to `/speckit-specify`

- **Problem**: Hosts cannot put carbon rows, recommendations, or allocation rows into the JSON-LD
  export that already carries FOCUS billing records.
- **Chosen approach**: Extend `sdk/go/jsonld` with three serializers, NDJSON beside the existing
  array stream, and a personal-text hash that does not reveal requester details.
- **In scope / out of scope**: In scope: the three documents, privacy defaults, impact-metric deltas
  as a non-money presentation, benchmarks, and docs. Out of scope: proto changes, TypeScript,
  business-rule validation, and any change to the JSON-array stream.
- **Success metrics**: Explicit-zero carbon with no cost link; hashed free-form text by default;
  no delta on a unit mismatch; zero allocation costs still written; one JSON line per record.
- **Carried-forward open questions**: None. Specify should record that a separate clarify pass was
  not required, and should state the privacy split, the delta rule, and the NDJSON cancel rule as
  requirements.
