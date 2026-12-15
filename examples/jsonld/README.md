# JSON-LD Examples

This directory contains example JSON-LD outputs for FOCUS cost data serialization.

## Examples

### focus_cost_record.jsonld

A single FocusCostRecord serialized to JSON-LD format. Demonstrates:

- Required `@context` with Schema.org and FOCUS vocabularies
- `@type` and `@id` for linked data semantics
- Cost fields serialized as Schema.org `MonetaryAmount`
- Tags as key-value pairs
- FOCUS 1.3 provider fields

### batch_output.jsonld

Multiple FocusCostRecords serialized as a JSON-LD array. Demonstrates:

- Batch serialization for enterprise pipelines
- Streaming output format
- Shared context across records

### contract_commitment.jsonld

A ContractCommitment record with linked data references. Demonstrates:

- Commitment dataset serialization
- Cross-record linking via `@id` references
- FOCUS 1.3 contract commitment fields

### carbon_emission.jsonld

One `CarbonEmissionRecord`. An explicit zero is a Schema.org `QuantitativeValue`. The document has
no billed cost and no resource id.

### carbon_emissions.ndjson

Two carbon records, one compact JSON object per line. Pretty-print on the serializer is compacted
so a line stays a single JSON value.

### recommendation.jsonld

One `Recommendation` with an anomaly action and impact metrics. The description, reasoning, tag
values, and dimension values are SHA-256 pseudonyms. `estimatedSavings` stays negative. The carbon
metric has a delta of projected minus current (`-20` gCO2e). The energy metric is only on the
projected list, so it has no delta.

### allocation_row.jsonld

One `AllocationRow`. The subject, including `kind`, is in the clear. CPU, memory, and total cost
are monetary amounts of zero. The note is hashed. The `@id` does not include the costs or the note.

## Validation

Validate examples against JSON-LD specification:

```bash
# Using jsonld.js playground
# Visit: https://json-ld.org/playground/

# Or validate programmatically
go test ./sdk/go/jsonld/... -v
```

## Usage

See the [JSON-LD Serialization Package README](../../sdk/go/jsonld/README.md) for usage examples.
