# Contract: TypeScript helpers

```typescript
export function advertisesResource(
  info: GetPluginInfoResponse | undefined,
  provider: string,
  resourceType: string,
  region: string,
  billingMode: string,
): boolean
```

`advertisesResourceType` stays type-only. Both read `sdk/go/testing/testdata/supported_resource_filters.json`. An empty
`region` or `billingMode` does not exclude the plugin. Comparison is exact and case-sensitive. The client index exports
`advertisesResource`.
