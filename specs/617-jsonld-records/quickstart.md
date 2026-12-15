# Quickstart: carbon, recommendation, and allocation JSON-LD

From the module that already imports the SDK:

```go
serializer := jsonld.NewSerializer()

carbon, err := serializer.SerializeCarbonEmission(carbonRecord)
if err != nil {
    return err
}

recommendation, err := serializer.SerializeRecommendation(recommendationRecord)
if err != nil {
    return err
}

row, err := serializer.SerializeAllocationRow(allocationRow)
if err != nil {
    return err
}
```

Raw personal text, when the reader is allowed to see it:

```go
serializer := jsonld.NewSerializer(jsonld.WithRawPersonalFields(true))
```

That option does not write FOCUS `requesterDetails`. Use `WithRawRequesterDetails` for that field.

NDJSON for a slice or a channel:

```go
var buf bytes.Buffer
result, err := serializer.WriteCarbonEmissionNDJSON(ctx, records, &buf)
if err != nil {
    return err
}
if result.HasErrors() {
    // A bad record was skipped. Lines already written are whole JSON objects.
}
```

The matching recommendation and allocation methods are `WriteRecommendationNDJSON`,
`StreamRecommendationNDJSON`, `WriteAllocationRowNDJSON`, and `StreamAllocationRowNDJSON`.

Generated samples:

- `examples/jsonld/carbon_emission.jsonld`
- `examples/jsonld/carbon_emissions.ndjson`
- `examples/jsonld/recommendation.jsonld`
- `examples/jsonld/allocation_row.jsonld`

Checks:

```bash
go test ./sdk/go/jsonld/ -count=1
golangci-lint run ./sdk/go/jsonld/...
```
