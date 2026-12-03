# Contract: TypeScript SDK

`sdk/typescript/packages/client/src/utils/supported-resources.ts`, exported from the package index.

```ts
/**
 * Reports whether resourceType matches pattern. "*" matches any run of characters,
 * including "/" and ":"; "?" matches one code point; everything else matches itself.
 */
export function matchResourceTypePattern(pattern: string, resourceType: string): boolean;

/**
 * Reports whether a host should ask the plugin's Supports about a resource. True when
 * info is undefined, has no supportedResources entry for provider, or an entry matches;
 * false only when the plugin lists types for provider and none matches.
 */
export function advertisesResourceType(
  info: GetPluginInfoResponse | undefined,
  provider: string,
  resourceType: string,
): boolean;
```

The generated `GetPluginInfoResponse.supportedResources` is
`{ [key: string]: ProviderResources }`; `ProviderResources` is already exported through
`registry_pb.js`.

Parity: `test/supported-resources.test.ts` runs every case in
`sdk/go/testing/testdata/resource_type_patterns.json` and expects the same answers as the Go
matcher.
