# SDK parity for issue 759

## User stories and acceptance

1. P1. As a plugin operator I can correlate a failed Connect or gRPC-Web call with its caller.
   FR-001 requires a validated first trace header in handler context and the failure log.
   Invalid and missing IDs get a fresh RPC ID. The absent-header HTTP middleware must allocate zero bytes.
   FR-002 requires the Go client to forward a context ID without changing caller headers or losing credentials.
2. P1. As a host I can enrich a priced lifecycle with source dates in either SDK.
   FR-003 requires both exports to pass every shared FR-016 case, preserve plugin metadata and costs,
   discard source costs, report ambiguous counts and reject invalid ordering without mutating inputs.

## Assumptions

Inputs are valid lifecycle records. Missing plugin data means an empty base. Existing gRPC rules and
shared fixtures settle the edge cases. No clarification required. No schema or wire format changes.
