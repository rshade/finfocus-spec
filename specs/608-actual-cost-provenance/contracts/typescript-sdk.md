# Contract: TypeScript SDK

`sdk/typescript/packages/client/src/utils/cost-provenance.ts`, exported from the package index.

```ts
/** Reports whether p is UNSPECIFIED, BILLED, or ESTIMATED. */
export function isValidCostProvenance(p: CostProvenance): boolean;

/**
 * Returns a result's provenance for host ranking. undefined and values this
 * client does not know return CostProvenance.UNSPECIFIED; each distinct unknown
 * value is warned about once (console.warn), up to 64 values.
 */
export function actualCostProvenance(result: ActualCostResult | undefined): CostProvenance;
```

`CostProvenance` and `ActualCostResult.provenance` come from the regenerated bindings
(`costsource_pb.js`). Answers match the Go reader for every defined value, an unknown value, and a
missing result.
