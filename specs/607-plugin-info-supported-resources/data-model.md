# Data Model: Supported Resource Types on Plugin Info

## GetPluginInfoResponse (changed)

| Field | Number | Type | Change |
| --- | --- | --- | --- |
| `supported_resources` | 8 | `map<string, ProviderResources>` | New. Empty map means no hint |

Fields 1-7 are unchanged. The map is never copied into `metadata` (field 5).

## ProviderResources (reused from `registry.proto`, unchanged)

| Field | Number | Type | Rule in plugin info |
| --- | --- | --- | --- |
| `resource_types` | 1 | `repeated string` | 1 to 1024 entries, each a resource-type pattern |
| `billing_modes` | 2 | `repeated string` | Must be empty (reserved) |
| `regions` | 3 | `repeated string` | Must be empty (reserved) |

The registry and manifest keep their own rules for this message; they are not changed.

## Validation rules (`ValidateSupportedResources(resources, providers)`)

Checked in this order. The first failure is returned; every failure wraps
`ErrInvalidSupportedResources` and names the cloud and, where there is one, the entry index.

1. An empty or nil map is valid and allocates nothing.
2. Every key is one of `aws`, `azure`, `gcp`, `kubernetes`, `custom`. With several unknown keys,
   the lowest one in byte order is reported.
3. When `providers` is non-empty and contains no `*`, every key is in `providers`.
4. Present keys are then checked in `ValidProviders` order:
   1. The value is non-nil and has at least one `resource_types` entry.
   2. It has at most `MaxSupportedResourceTypes` (1024) entries.
   3. `billing_modes` and `regions` are empty.
   4. Each entry is 1 to 256 bytes, its first byte is a letter, `*`, or `?`, and every byte is a
      letter, digit, `_`, `-`, `:`, `/`, `*`, or `?`.
   5. No entry repeats an earlier entry exactly (the lowest repeating index is reported, with the
      index it repeats).

## Pattern grammar (`MatchResourceTypePattern(pattern, resourceType)`)

- `*` matches any run of code points, including an empty run, `/`, and `:`.
- `?` matches exactly one code point.
- Every other code point matches itself, case-sensitively.
- The whole resource type must match the whole pattern.
- The matcher does not validate: it gives a defined answer for any input.

## Pre-filter decision (`AdvertisesResourceType(info, provider, resourceType)`)

| Plugin info | Key for `provider` | Any entry matches | Result |
| --- | --- | --- | --- |
| nil, or empty map | — | — | true (no hint) |
| map without that key | absent | — | true (no hint) |
| key present | present | yes | true (ask Supports) |
| key present | present | no | false (skip) |

The helper does not validate the list; hosts get validated lists from `pluginsdk.Serve`.

## Conformance profile (`capabilityProfile`, changed)

Adds `providers []string` and `supportedResources map[string]*pbc.ProviderResources` from the
harness's single `GetPluginInfo` call. No new RPC.

## MockPlugin (changed)

Adds `AdvertisedResourceTypes map[string][]string`. Nil means no list, and the mock's plugin-info
output is unchanged.
