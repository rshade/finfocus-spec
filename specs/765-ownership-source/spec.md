# Ownership lookup and allocation lineage

Closes #765. Clarification was unnecessary because the existing descriptor batch and
LineageNode contracts cover the edge cases.

## US1 Catalog lookup (P1)

FR1 A host sends 1–100 descriptors with provider and resource type to an optional stateless
catalog. Requests and responses carry no pricing fields. Empty, malformed and oversized batches
return InvalidArgument. Oversize reports BATCH_TOO_LARGE.

FR2 Each input gets one ordered answer, including duplicates. A record carries a partial lineage,
virtual tags or both, with optional provenance. Unknown is an empty result. A lookup failure uses
ResourceError. Neither implies an owner. Preserve original tags and opaque IDs.

## US2 Allocation (P2)

FR3 Allocators can attach a lineage to a row. Accept old rows and partial ancestry.
Reject cycles and missing node types. Never infer parents or compare account IDs.

## Success criteria

SC1 Both SDKs can query a catalog. Conformance accepts a full batch and rejects 101 items.
SC2 Validating a typical chain allocates nothing. Existing allocation clients remain compatible.
