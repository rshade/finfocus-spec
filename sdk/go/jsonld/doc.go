// Package jsonld provides JSON-LD 1.1 serialization for FOCUS data.
//
// This package transforms protobuf messages into JSON-LD with Schema.org vocabulary mappings
// and a FOCUS namespace. Billing datasets are FocusCostRecord, ContractCommitment,
// BillingPeriod, and InvoiceDetail. The same serializer writes CarbonEmissionRecord,
// Recommendation, and AllocationRow. Free-form recommendation and allocation text,
// including termination reasons and allocation method details, is hashed unless
// WithRawPersonalFields is set. That option does not reveal requester details.
//
// # Basic Usage
//
//	serializer := jsonld.NewSerializer()
//	output, err := serializer.Serialize(record)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(string(output))
//
// # Context Customization
//
//	ctx := jsonld.NewContext().
//		WithCustomMapping("billingAccountId", "yourOrg:accountIdentifier")
//	serializer := jsonld.NewSerializer(
//		jsonld.WithContext(ctx),
//	)
//
// # Batch Serialization (Streaming)
//
//	serializer := jsonld.NewSerializer()
//	err := serializer.SerializeStream(recordChannel, writer)
//
// Carbon, recommendation, and allocation batches can also be written as NDJSON, one compact
// JSON object per line (WriteCarbonEmissionNDJSON and the matching recommendation and
// allocation methods). PrettyPrint is compacted for NDJSON and is left unchanged for Serialize.
//
// # Performance
//
// This package is optimized for high-throughput serialization:
//   - Single record: ~15.3µs for fully-populated FocusCostRecord
//   - Batch: ~182ms for 10,000 records
//   - Streaming: ~197ms for 10,000 records with bounded memory usage
//
// Carbon, recommendation, and allocation benchmarks are in README.md. JSON encoding allocates.
//
// # JSON-LD 1.1 Compliance
//
// Output conforms to JSON-LD 1.1 specification:
//   - @context defines vocabulary mappings (Schema.org + FOCUS namespace)
//   - @id provides unique identifiers (user-provided or SHA256 fallback)
//   - @type declares record types
//   - Property names use compact IRIs defined in context
//
// See README.md for detailed examples and configuration options.
package jsonld
