# Resource ownership

A catalog plugin implements `OwnershipSourceService.ResolveOwnership` to associate resources
with teams without quoting prices. A host can look up an AWS instance, an Azure resource group,
a GCP project or a Kubernetes workload in one request. The service keeps no session state.

## Catalog plugins

Implement `pluginsdk.OwnershipSourceProvider` and call `ValidateResolveOwnershipRequest` first.
Return its error unchanged. A request needs 1–100 descriptors with provider and resource type.
An oversized request returns InvalidArgument with reason `BATCH_TOO_LARGE` and domain
`finfocus.v1.OwnershipSourceService`. Serve registers gRPC and Connect automatically.
A catalog-only plugin should explicitly advertise `PLUGIN_CAPABILITY_OWNERSHIP_SOURCE` (27)
with `WithCapabilities` to avoid advertising inferred pricing capabilities.

Return one result per descriptor in request order, including duplicate inputs.

| Catalog answer | Result |
| --- | --- |
| Known owner | Set `record.lineage`, `record.virtual_tags` or both. Optionally identify the catalog in `source`. |
| No matching entry | Return an empty result with the oneof unset. |
| Lookup failed | Set `error` with a non-OK code and leave `resource_type_unsupported` unset. |

For example, a Backstage entry can supply `{"record":{"virtualTags":{"team":"ops"},"source":"Backstage"}}`.
Derived tag keys must be nonempty. Keep these labels separate from original resource tags.
Use node metadata for attributes specific to a hierarchy level.

## Hosts

In Go, call `client.OwnershipSource().ResolveOwnership(ctx, req)` and check the answer with
`pluginsdk.ValidateResolveOwnershipResponse(req, resp)`. In TypeScript, call
`new OwnershipSourceClient({ baseUrl }).resolveOwnership(request)`. Configure
`ownershipSourceClient` on the REST gateway to expose the same lookup.

The optional [allocation row](allocator.md#row-provenance) field `lineage` carries the same
leaf-first chain. Every node needs a type. Partial chains are valid and cycles are invalid.
Pass opaque identifiers through unchanged. Never synthesize parents, query a provider to
validate an ID or reject a disagreement with FOCUS billing or subaccount identifiers.
