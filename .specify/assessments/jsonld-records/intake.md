# Idea Intake: JSON-LD for carbon, recommendation, and allocation records

- **Slug**: jsonld-records
- **Created**: 2026-12-14
- **Source**: pasted issue #742 (not fetched). Worktree branch `617-jsonld-records`.
- **Type**: new-capability

## Idea (as captured)

> feat(jsonld): add Schema.org JSON-LD serializers for CarbonEmissionRecord, Recommendation, and
> AllocationRow
>
> Extend `sdk/go/jsonld` (today serializes FOCUS billing records: FocusCostRecord,
> ContractCommitment, BillingPeriod, InvoiceDetail) to serialize `CarbonEmissionRecord`,
> `Recommendation` (including `AnomalyAction` and `ImpactMetric` deltas), and `AllocationRow`, with
> streaming NDJSON, privacy-safe defaults, benchmarks, and docs. CONTEXT.md boundary: OK — stateless
> serialization.

Additional notes on the issue were empty.

## Restated

Extend the existing JSON-LD serializer so carbon emission rows, recommendations, and allocation rows
can be exported as linked data, with a line-oriented stream, privacy-safe defaults, benchmarks, and
documentation.

## Origin & Context

- **Raised by**: GitHub issue #742, already claimed, with spec number 617 reserved for this worktree.
- **Trigger**: Hosts that already export FOCUS billing records as JSON-LD have no equivalent export
  for carbon, recommendation, or allocation messages that the proto already defines.

## First-Glance Unknowns

- [NEEDS CLARIFICATION: Which free-form fields are personal data, and which identity fields stay in
  the clear?]
- [NEEDS CLARIFICATION: Does NDJSON replace the existing JSON-array stream, or sit beside it?]
- [NEEDS CLARIFICATION: Is an impact-metric delta a new calculation, or a presentation of values the
  proto already carries?]
- [NEEDS CLARIFICATION: Does a TypeScript JSON-LD package need to land in the same change?]
