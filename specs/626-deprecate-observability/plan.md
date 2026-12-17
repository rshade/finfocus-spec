# Plan for issue 758

Start with a descriptor assertion against the current contract. Mark only the service and method
options in costsource.proto, then regenerate Go and TypeScript together. Compare against origin/main
and check the generated surface. Reconcile the operator guide, migration checklist and indexes.

## Constitution

Principles I, VI, IX and XIII apply. Preserve legacy wire access throughout v1. No new fields,
capabilities, SDK handlers, mocks or provider-specific calculations are needed.
