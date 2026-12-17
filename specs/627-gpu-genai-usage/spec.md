# GPU usage and token attribution (issue 760)

## User stories

1. P1. A host receives a fractional accelerator share or token count without assigning a price.
   FR-001 accepts open metric names, including `gpu_*` and `gen_ai.*`. Require a nonblank metric and
   unit and a finite, non-negative amount. Preserve subject, duplicate and unknown-request rules.
2. P1. An allocator reports a complete component breakdown. FR-002 requires every populated map
   to contain only finite non-negative amounts and reconcile with its row total within the existing
   tolerance. CPU and memory entries, when present, must match the legacy fields. Empty maps
   retain all prior rules, including the cluster exception. Global conservation is independent.
3. P2. A plugin identifies the requested model, system, GPU type and fractional count.
   FR-003 gives Go and TypeScript callers typed access to literal descriptor keys without exposing
   other attributes. Missing counts and explicit zero must be distinguishable.

## Acceptance and scope

A workload can report half a GPU and cached tokens. A mismatched component fails validation even
when the global total balances. Legacy responses still pass. Both SDKs round-trip field 11.
No token pricing, SKU Price changes or new personal identifiers. Existing contract rules resolve
the cluster exception and field numbering. No clarification required.
