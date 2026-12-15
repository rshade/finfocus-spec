# Research: JSON-LD for carbon, recommendation, and allocation records

## Decision: Extend `sdk/go/jsonld` rather than add a package

- **Decision**: New methods on `Serializer`. Same `@context` builder.
- **Rationale**: Hosts already configure one serializer. A second package would fork omit-empty,
  enum strings, and the hash helper.
- **Alternatives considered**: A sibling package. Rejected because privacy and id rules would drift.

## Decision: Hash free-form text, leave identity readable

- **Decision**: Default hash for description, reasoning, metadata values, tag values, anomaly
  dimension values, modify-action config values, termination reasons, the allocation note, and
  allocation method details. Keys stay clear. Subject,
  ids, account ids, and anomaly category strings stay clear. `WithRawPersonalFields` does not affect
  requester details.
- **Rationale**: Matches `requesterDetailsHash`. Identity fields are the join keys hosts already
  publish on billing records. The subject is the allocation row's identity, so hashing it would
  hide the row from the graph. Callers must not put personal data in the subject.
- **Alternatives considered**: Hash every string. Rejected because the document would not join to
  billing records. Hash nothing. Rejected because recommendation text often names a person.

## Decision: Delta is a presentation, not a price

- **Decision**: For the first entry of a kind on both lists, when units match and all three numbers
  are finite, write projected minus current plus both source values. Otherwise omit that kind.
- **Rationale**: Principle III. The proto already carries both lists. Treating a missing side as
  zero would invent a measurement. The delta is never added to `estimatedSavings`.
- **Alternatives considered**: Always emit a delta and use zero for a missing side. Rejected.
  Recompute savings from the delta. Rejected.

## Decision: NDJSON beside the JSON array

- **Decision**: New stream and slice writers. Compact pretty-printed JSON so a shared serializer is
  not mutated. Serialization and size errors skip the record. Writer errors set
  `CorruptedOnCancel` and stop. A cancel between records does not, because finished lines are valid
  NDJSON.
- **Rationale**: The array stream must close with `]` after a mid-stream cancel, so its corruption
  flag means something different. Copying that flag onto valid lines would make callers discard good
  output.
- **Alternatives considered**: Change `SerializeStream` to NDJSON. Rejected as a breaking change.
  Disable pretty-print for the whole serializer during NDJSON. Rejected because it races with
  concurrent `Serialize` calls.

## Decision: Presence follows the proto pointer

- **Decision**: Optional doubles and vulnerability counts are written when the pointer is set,
  including zero. Allocation costs are plain doubles and are always written. An unset carbon value
  is omitted.
- **Rationale**: The generated API has no `Has` method. Nil means absent. A zero allocation is a
  reported share, so omit-empty must not drop it.
- **Alternatives considered**: Drop every zero. Rejected for allocation rows and for an explicit
  carbon zero.

## Decision: No TypeScript and no proto edit

- **Decision**: Go only. Field numbers stay as they are.
- **Rationale**: Principle XIII applies to RPC and proto changes. There is no TypeScript JSON-LD
  package to update.
- **Alternatives considered**: Start a TypeScript port in this change. Rejected as a second
  feature.
