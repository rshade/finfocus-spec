# JSON-LD Serialization Package

High-performance JSON-LD serialization for FOCUS cost data, enabling enterprise knowledge graph
integration with Schema.org vocabulary mapping.

## Features

- **JSON-LD 1.1 Compliant** - Valid JSON-LD output with `@context`, `@type`, and `@id`
- **Schema.org Integration** - MonetaryAmount, DateTime, and PropertyValue type mappings
- **FOCUS Vocabulary** - Custom namespace for FinOps-specific fields
- **Streaming Support** - Bounded memory for large datasets (10,000+ records)
- **Carbon, recommendations, and allocation rows** - Same context and privacy defaults, plus NDJSON
- **Customizable Context** - Enterprise ontology integration
- **Minimal Dependencies** - Only protobuf required, no JSON-LD libraries

## Installation

```go
import "github.com/rshade/finfocus-spec/sdk/go/jsonld"
```

## Quick Start

The examples below assume the following imports:

```go
import (
    "bytes"
    "context"
    "fmt"
    "log"
    "time"

    "google.golang.org/protobuf/types/known/timestamppb"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
    "github.com/rshade/finfocus-spec/sdk/go/jsonld"
)
```

### Serialize a Single Record

```go
serializer := jsonld.NewSerializer()

record := &pbc.FocusCostRecord{
    BillingAccountId:  "123456789012",
    ChargePeriodStart: timestamppb.Now(),
    ServiceName:       "Amazon EC2",
    BilledCost:        125.50,
    BillingCurrency:   "USD",
}

output, err := serializer.Serialize(record)
if err != nil {
    log.Fatal(err)
}

fmt.Println(string(output))
```

### Batch Serialization (Streaming)

```go
serializer := jsonld.NewSerializer()

records := []*pbc.FocusCostRecord{...} // 10,000+ records

var buf bytes.Buffer
result, err := serializer.SerializeSlice(context.Background(), records, &buf)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Wrote %d records\n", result.RecordsWritten)
```

### Custom Context Configuration

```go
ctx := jsonld.NewContext().
    WithRemoteContext("https://your-org.com/ontology/v1").
    WithCustomMapping("billingAccountId", "yourOrg:accountIdentifier")

serializer := jsonld.NewSerializer(
    jsonld.WithContext(ctx),
)
```

### User-Provided IDs

```go
serializer := jsonld.NewSerializer(
    jsonld.WithUserIDField("invoice_id"),
)
```

## Configuration Options

| Option | Default | Description |
|--------|---------|-------------|
| `WithContext(ctx)` | Default FOCUS context | Custom JSON-LD context |
| `WithOmitEmpty(bool)` | `true` | Omit empty/zero/nil fields |
| `WithIRIEnums(bool)` | `false` | Serialize enums as full IRIs |
| `WithDeprecated(bool)` | `true` | Include deprecated fields |
| `WithPrettyPrint(bool)` | `false` | Indent JSON output |
| `WithUserIDField(field)` | none | Field to use as @id |
| `WithIDPrefix(prefix)` | `urn:focus:cost:` | Prefix for generated IDs |
| `WithRawRequesterDetails(bool)` | `false` | Write FOCUS 1.5 `requesterDetails` as is instead of its hash |
| `WithRawPersonalFields(bool)` | `false` | Write recommendation and allocation free-form text in the clear |

### Requester Details

FOCUS 1.5 `requester_details` can identify a person (names, email addresses). By default the
serializer writes `requesterDetailsHash`, `"sha256:"` followed by the hex SHA-256 digest of the
value, and leaves `requesterDetails` out. Only byte-identical values share a hash: the same
requester written with another key order or spacing hashes differently, so the hash is not a
requester identity. It is a pseudonym, not anonymization: anyone holding a candidate value can hash
it and match. Pass `WithRawRequesterDetails(true)` only when the output's readers may see personal data.
`allocatedServiceName`, `principalId`, and `credentialId` are written as plain strings.
Invalid UTF-8 in the value fails serialization in both modes, as for any other string column.
With `WithOmitEmpty(false)`, an empty value writes `"requesterDetails": ""` and no hash.

### Personal fields on recommendations and allocations

Free-form text that can name a person or hold a secret uses the same `sha256:` digest as
`requesterDetailsHash`. Hashed by default:

- `Recommendation.description` and each `reasoning` entry
- recommendation `metadata` values, resource tag values, anomaly dimension values, and modify-action
  config values
- `TerminateAction.terminationReason`
- `AllocationRow.note` and `AllocationRow.allocatedMethodDetails`

Keys stay in the clear. Empty values are omitted. Invalid UTF-8 fails before hashing.
`WithRawPersonalFields(true)` writes those values as is. It does not reveal FOCUS
`requesterDetails`; that option still follows `WithRawRequesterDetails` only.

Identity fields stay in the clear: record ids, account ids, resource ids and names, providers,
regions, services, SKUs, anomaly category strings (`anomalyType`, `metric`, `deviationUnit`,
`detectionMethod`), and the allocation `subject`, including `kind`. The subject is the row
identity. Do not put personal data in it. FOCUS cost-record tags stay raw.

## Output Format

### FocusCostRecord

```json
{
  "@context": {
    "schema": "https://schema.org/",
    "focus": "https://focus.finops.org/v1#",
    "xsd": "http://www.w3.org/2001/XMLSchema#"
  },
  "@type": "focus:FocusCostRecord",
  "@id": "urn:focus:cost:a1b2c3d4...",
  "billingAccountId": "123456789012",
  "serviceName": "Amazon EC2",
  "billedCost": {
    "@type": "schema:MonetaryAmount",
    "value": 125.50,
    "currency": "USD"
  },
  "chargePeriodStart": "2025-01-01T00:00:00Z"
}
```

### ContractCommitment

```go
serializer := jsonld.NewSerializer()

commitment := &pbc.ContractCommitment{
    ContractCommitmentId:   "commit-001",
    ContractId:             "contract-001",
    ContractCommitmentCost: 10000.00,
    BillingCurrency:        "USD",
}

output, err := serializer.SerializeCommitment(commitment)
if err != nil {
    log.Fatal(err)
}

fmt.Println(string(output))
```

### CarbonEmissionRecord

`SerializeCarbonEmission` writes `@type` `focus:CarbonEmissionRecord`. A set value, including an
explicit zero, is `schema:QuantitativeValue` under `emissions`. An unset value is omitted, so the
serializer does not invent a zero. The document has no billed cost and no resource id, and it does
not link a carbon row to a cost row. An empty id is a hash of provider, source, account, region,
service, period, method, and scope. Model version, the measured value, the unit, and
`retrieved_at` are not part of that hash. See
[carbon_emission.jsonld](../../../examples/jsonld/carbon_emission.jsonld).

### Recommendation

`SerializeRecommendation` writes `@type` `focus:Recommendation`, a nested resource, one `action`
object for the set oneof arm, and `focus:RecommendationImpact`. Money fields are
`schema:MonetaryAmount` when a currency is set. A negative `estimatedSavings` is kept. Impact
metrics are `schema:QuantitativeValue` lists. `impactMetricDeltas` holds projected minus current
for a kind that appears on both lists with the same unit and finite values. The first entry of a
kind wins. A one-sided kind, a unit mismatch, or a non-finite value produces no delta, and a
missing side is never treated as zero. The delta is not added to any money field. See
[recommendation.jsonld](../../../examples/jsonld/recommendation.jsonld).

### AllocationRow

`SerializeAllocationRow` always writes `cpuCost`, `memCost`, and `totalCost`, including zero,
because a zero share is a reported amount. With a currency they are `schema:MonetaryAmount`. The
`subject` is written in the clear. The `@id` hashes the sorted subject, currency, allocated method
id, and allocated resource id. Costs and the note are not part of the id. See
[allocation_row.jsonld](../../../examples/jsonld/allocation_row.jsonld).

### NDJSON

`WriteCarbonEmissionNDJSON`, `WriteRecommendationNDJSON`, and `WriteAllocationRowNDJSON` (and the
matching `Stream*` methods) write one compact JSON object and a newline per record.
`WithPrettyPrint` still indents `Serialize*` output; NDJSON compacts that output and does not
change the serializer. A nil channel or a nil slice writes nothing. A record that fails
serialization, or that exceeds `MaxRecordSize`, is a `StreamError` and is not counted. Exceeding
`MaxRecords` returns `ErrMaxRecordsExceeded` after the lines already written. A writer error stops
the stream, sets `CorruptedOnCancel`, and returns. Cancelling between records does not set
`CorruptedOnCancel`: completed lines are valid NDJSON. `ValidateOutputNDJSON` checks those lines
only when `CorruptedOnCancel` is set. See
[carbon_emissions.ndjson](../../../examples/jsonld/carbon_emissions.ndjson).

```go
result, err := serializer.WriteCarbonEmissionNDJSON(context.Background(), records, &buf)
if err != nil {
    log.Fatal(err)
}
```

## Performance

| Operation | Records | Time | Allocations |
|-----------|---------|------|-------------|
| Single Record | 1 | ~15.3µs | ~134 |
| Batch | 100 | ~2ms | ~13K |
| Batch | 1,000 | ~18ms | ~134K |
| Batch | 10,000 | ~182ms | ~1.3M |
| Streaming | 10,000 | ~197ms | ~1.3M |

The figures above are for `FocusCostRecord`. One run on an AMD Ryzen AI 7 PRO 350, JSON encoding
included, for the record types added with carbon, recommendation, and allocation support:

| Benchmark | Time | Memory | Allocs |
|-----------|------|--------|--------|
| `BenchmarkSerializeCarbonEmission` | 6289 ns/op | 2611 B/op | 45 allocs/op |
| `BenchmarkSerializeRecommendation` | 28188 ns/op | 9977 B/op | 132 allocs/op |
| `BenchmarkSerializeAllocationRow` | 12770 ns/op | 4610 B/op | 73 allocs/op |
| `BenchmarkWriteCarbonEmissionNDJSON_32` | 294171 ns/op | 94241 B/op | 937 allocs/op |

These serializers allocate. Do not read the table as a zero-allocation claim.

Run benchmarks:

```bash
go test -bench=. -benchmem ./sdk/go/jsonld/...
```

## Schema.org Mappings

| FOCUS Field | Schema.org Type |
|-------------|-----------------|
| billed_cost, list_cost, effective_cost | MonetaryAmount |
| cpu_cost, mem_cost, total_cost, estimated_savings, current_cost, projected_cost | MonetaryAmount |
| carbon value, impact metrics, impact-metric deltas | QuantitativeValue |
| charge_period_start, charge_period_end | DateTime (ISO 8601) |
| service_name | Service.name |
| resource_name | Thing.name |
| region_name | Place.name |
| tags | PropertyValue[] |

Fields without Schema.org equivalents use the FOCUS namespace (`focus:fieldName`).

## Error Handling

### Validation Errors

```go
output, err := serializer.Serialize(record)
if err != nil {
    if valErr, ok := err.(*jsonld.ValidationError); ok {
        fmt.Printf("Field: %s, Message: %s\n", valErr.Field, valErr.Message)
    }
}
```

### Streaming Errors

```go
result, err := serializer.SerializeSlice(context.Background(), records, &buf)
if result.HasErrors() {
    for _, e := range result.Errors {
        fmt.Printf("Index %d: %v\n", e.Index, e.Err)
    }
}
```

### Context Cancellation and Output Validation

When using context cancellation with streaming operations, the output may be corrupted if
cancellation occurs mid-stream. Use the helper methods to validate output safety:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

var buf bytes.Buffer
result, err := serializer.SerializeStream(ctx, recordsChan, &buf)

// Always check the error first
if err != nil {
    // For non-cancel errors (e.g., write failures), the output is unusable
    if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
        return fmt.Errorf("serialization failed: %w", err)
    }
    // Context was cancelled — check if the partial output is still valid
    if !result.IsOutputValid() {
        // ValidateOutputJSON checks if the buffer contains parseable JSON.
        // This only proves syntactic validity, not that serialization completed.
        if valErr := result.ValidateOutputJSON(buf.Bytes()); valErr != nil {
            // Output is corrupted - must retry from scratch
            return retry()
        }
        // Output is parseable JSON despite cancellation - safe to use
    }
}
// err == nil && result.IsOutputValid(): serialization completed successfully
```

**Helper Methods**:

- `IsOutputValid()` - Returns `false` if context cancellation may have corrupted the output
- `ValidateOutputJSON(data []byte) error` - Checks if the buffer contains parseable JSON
  when `CorruptedOnCancel` is true; does **not** guarantee serialization completed successfully
- `ValidateOutputNDJSON(data []byte) error` - When `CorruptedOnCancel` is true, checks that each
  non-empty NDJSON line is one JSON value. A cancel between records does not set that flag

**Best Practices**:

1. Always check the `err` return value before using the output buffer
2. Check `IsOutputValid()` when context cancellation is possible
3. Use `ValidateOutputJSON()` to verify JSON parseability for partial output
4. Consider transactional writes (write to temp file, rename on success) for critical operations

## Testing

```bash
# Run all tests
go test -v ./sdk/go/jsonld/...

# Run benchmarks
go test -bench=. -benchmem ./sdk/go/jsonld/...

# Run conformance tests only
go test -v -run TestConformance ./sdk/go/jsonld/...
```

## Related Documentation

- [Example Outputs](../../../examples/jsonld/)
