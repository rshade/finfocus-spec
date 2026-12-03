# Research: Supported Resource Types on Plugin Info

The Technical Context has no open questions. The decisions below settle the choices the issue left
open, using the repository and the host's routing code as evidence.

## R1. Reuse `ProviderResources` through an import of `registry.proto`

- **Decision**: Add `import "finfocus/v1/registry.proto";` to `costsource.proto` and declare
  `map<string, ProviderResources> supported_resources = 8;` on `GetPluginInfoResponse`.
- **Rationale**: The issue asks for the existing shape rather than a second one. Both files are
  package `finfocus.v1` with the same `go_package`, so Go needs no import alias, and the
  TypeScript `index.ts` already re-exports `registry_pb.js`, so `ProviderResources` is already
  public in both SDKs. `registry.proto` imports only `timestamp.proto`, so there is no cycle.
- **Alternatives considered**: A new `PluginResourceHint` message holding only `resource_types`.
  Rejected: it duplicates a shape plugins already fill for the registry, and the issue asks to
  reuse it. `repeated string` keyed by `provider:type` strings: rejected because it loses the
  per-cloud "no hint" rule.

## R2. Entries match the resource type the host sends

- **Decision**: An entry is compared with `ResourceDescriptor.resource_type` exactly as the host
  sends it. Plugins list every form their Supports accepts (for example `ec2` and
  `aws:ec2/instance:Instance`).
- **Rationale**: The host evaluates the hint before Supports, using only the descriptor it is
  about to send. `ResolveResourceTypes` (049) maps tokens inside a plugin; a host cannot know a
  plugin's internal keys. The descriptor's documented charset is `^[a-zA-Z][a-zA-Z0-9_\-:/]*$`.
- **Alternatives considered**: Normalizing tokens to short keys before matching. Rejected: there
  is no normalization that holds across plugins, and it would put routing logic in the spec.

## R3. Pattern grammar: `*` and `?` only

- **Decision**: `*` matches any run of characters (including empty, `/`, and `:`). `?` matches
  exactly one character (one Unicode code point). Everything else matches itself,
  case-sensitively, and the whole type must match the whole pattern. Entries may use only the
  resource-type charset plus `*` and `?`.
- **Rationale**: finfocus core's router (`internal/router/pattern.go`, `matchResourceTypeGlob`)
  replaces `/` with a sentinel and calls `filepath.Match`, so in core `*` already crosses `/` and
  `:` and `?` matches one non-separator rune. Restricting the hint to `*` and `?` makes it a
  strict subset: every valid entry means the same in a hint and in routing configuration.
  `filepath.Match` also supports `[...]` classes and `\` escapes, but escapes are disabled on
  Windows, so allowing them would give platform-dependent results. `path.Match` and
  `filepath.Match` themselves are not used, because their `*` stops at `/`.
- **Alternatives considered**: Regular expressions (core accepts `type: regex`). Rejected: costly
  to evaluate per resource, not allocation-free, and differ between Go RE2 and JavaScript.
  Prefix-only matching: rejected because the issue's own example (`aws:eks:*`) is a glob and core
  already accepts globs.

## R4. Keys, empties, and reserved fields

- **Decision**: Keys must be one of `ValidProviders` (`aws`, `azure`, `gcp`, `kubernetes`,
  `custom`). When `providers` is non-empty and does not contain `*`, each key must also appear in
  `providers`. A present key needs 1 to 1024 unique entries of 1 to 256 characters. A nil value
  counts as an empty entry list. `billing_modes` and `regions` must be empty.
- **Rationale**: Keys are what the host compares, which is the descriptor's provider. A key with
  no entries is ambiguous (skip everything, or no hint?), so it is rejected; omitting the key is
  the way to say "no hint". Forbidding `billing_modes` and `regions` now keeps the option to give
  them meaning later without breaking shipped plugins. The cap bounds the work a host does per
  resource and matches the SDK's other DoS caps.
- **Alternatives considered**: Allowing `*` as a key. Rejected: a wildcard key adds a precedence
  rule for no gain, since a plugin can repeat the entries per cloud. Treating an empty list as
  "skip this cloud": rejected because it turns a typo into silently missing costs.

## R5. Rules live in `sdk/go/testing`; `pluginsdk` delegates

- **Decision**: `sdk/go/testing/supported_resources.go` owns `ErrInvalidSupportedResources`,
  `MaxSupportedResourceTypes`, `ValidateSupportedResources(resources, providers)`, and
  `MatchResourceTypePattern`. `pluginsdk` aliases the sentinel and the constant, delegates the
  matcher, and adds `AdvertisesResourceType(info, provider, resourceType)`,
  `WithSupportedResources`, and `WithSupportedResourceTypes`.
- **Rationale**: `sdk/go/testing` cannot import `pluginsdk` (import cycle), and the conformance
  check needs both the rule and the matcher. This is the 601 settings and 586 region-price
  pattern. Errors follow `pluginSettingsError`: a private type whose `Unwrap` returns the
  sentinel, naming the cloud and the entry.
- **Alternatives considered**: A copy of the rules in each package. Rejected: two copies drift,
  and the conformance check would then disagree with `Serve`.

## R6. Allocation-free matching and validation

- **Decision**: The matcher is the classic iterative wildcard algorithm with a single backtrack
  point (the last `*`): linear in the common case, worst case O(len(pattern) × len(type)), no
  recursion, no allocation. It decodes runes with `utf8.DecodeRuneInString` so `?` consumes one
  code point. The validator walks `ValidProviders` in order for present keys (deterministic first
  error without sorting), finds unknown keys by a minimum-string scan, checks characters with a
  byte switch, and reuses `findDuplicate` (pairwise up to 64 entries, map above).
- **Rationale**: Hosts call the matcher per resource per plugin; the constitution holds such
  paths at zero allocations. `PluginInfo.Validate` guards the call with `len() > 0`, so plugins
  without a list are unchanged.
- **Alternatives considered**: Compiling patterns to regular expressions once per plugin.
  Rejected for the reasons in R3 and because it needs a cache.

## R7. Conformance: one Standard check, testable direction only

- **Decision**: `RPCCorrectness_SupportedResourcesMatchSupports` (Standard). The harness's
  `capabilityProfile` keeps `providers` and `supported_resources` from its one `GetPluginInfo`
  call. The check passes when plugin info is unimplemented or has no list. Otherwise it validates
  the list, then, when the list has a key for `harness.SampleResource().provider`, asks Supports
  with capability UNSPECIFIED; when Supports accepts the sample and no entry matches its type, the
  check fails with `ErrSupportedResourcesHideType`, naming the type and the cloud. A Supports error
  fails the check, as in the 606 check.
- **Rationale**: Hiding a supported type makes a host skip a plugin silently, and one probe can
  detect it. The reverse rule (listed but declined everywhere) cannot be proven by a finite probe,
  so it is documented only. A plugin without a list passes, so its pass/fail result is unchanged;
  the Standard total grows by one passing check, as it did for the 606 check.
- **Alternatives considered**: Opt-in registration like the 598 name checks. Rejected: those need
  host input (`ExpectedName`); this check needs none and is a no-op for plugins without a list.
  Probing every literal entry with Supports: rejected because a decline at one region and SKU
  proves nothing.

## R8. Mock: opt-in `AdvertisedResourceTypes`

- **Decision**: `MockPlugin.AdvertisedResourceTypes map[string][]string`; nil means no list. When
  set, `GetPluginInfo` returns one `ProviderResources` per key with a copy of the slice.
- **Rationale**: Deriving the list from the existing `SupportedResources` would change the mock's
  default plugin-info output and every test that compares it. A separate field also lets tests
  configure a list that disagrees with Supports, which the conformance tests need.

## R9. TypeScript parity through a shared case table

- **Decision**: `src/utils/supported-resources.ts` exports `matchResourceTypePattern` and
  `advertisesResourceType(info, provider, resourceType)`. `sdk/go/testing/testdata/
  resource_type_patterns.json` holds at least 20 `{pattern, resourceType, match}` cases; the Go
  test and the vitest test both read it.
- **Rationale**: A single table makes SC-004 mechanical: a case added for one SDK is checked in
  both. The TS matcher iterates code points (`Array.from`) to match Go's rune semantics.
- **Alternatives considered**: Duplicated tables per SDK. Rejected: they drift.

## R10. Server paths

- **Decision**: `handleConfiguredPluginInfo` validates and deep-copies a non-empty
  `PluginInfo.SupportedResources` (`proto.CloneOf` per value). `handleProviderPluginInfo` validates
  the provider's list against its own `providers` after the existing checks. Either failure logs
  the rule and returns `codes.Internal` with `plugin reported invalid supported resources`. `Serve`
  already calls `PluginInfo.Validate` before it listens, so a static list fails start-up.
- **Rationale**: Same shape as 601 `rejectBadSettings`. A malformed hint must never reach a host,
  because hosts act on it by skipping plugins.
