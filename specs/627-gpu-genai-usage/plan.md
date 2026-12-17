# Implementation plan

Write failing Go conformance and SDK tests first. Extend allocation.proto and document usage.proto
and costsource.proto, then regenerate Go and TypeScript. Share Go row checks through sdk/go/testing.
Use the existing conformance fixtures as mock providers. Export matching vocabulary, descriptor
readers and row checks in TypeScript. Verify transport, legacy fixtures and both SDKs.

## Constitution review

Principles I, III, V, VI and XIII require additive protobuf changes, no pricing math,
test-first development, wire compatibility and synchronized SDKs. No billing mode or RPC changes.
