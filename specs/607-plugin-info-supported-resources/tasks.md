# Tasks: Supported Resource Types on Plugin Info

**Input**: Design documents from `specs/607-plugin-info-supported-resources/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Required. Constitution Principle V (test-first) applies. Tests that name generated
types cannot compile before Phase 2. After `make generate`, write each story's tests before the
code they cover and confirm they fail (a compile failure on a missing symbol counts). Stories share
the `sdk/go/testing` and `sdk/go/pluginsdk` test packages, so a story's tests cannot run until the
symbols every written test names exist: write a story's tests, then its code, then run it, before
starting the next story. Do not mark `checklists/contract.md`; those items stay reviewer-owned.

**Organization**: Tasks are grouped by user story so each story can be checked on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: The user story the task belongs to (US1-US5)
- New Go and TypeScript files carry the Apache 2.0 header used by their neighbors
- Tests are provider-neutral: use the `custom` provider and `custom:*` resource types only

## Phase 1: Setup

- [X] T001 Confirm the worktree baseline on branch `607-plugin-info-supported-resources`:
  `make generate && git diff --exit-code -- sdk/` is clean, and
  `go test ./sdk/go/pluginsdk/ ./sdk/go/testing/` passes before any change. Re-check
  `gh issue list --label processing:roadmap` and stop if another proto-lane issue holds the label
  besides #685

## Phase 2: Foundational (proto first, blocks every story)

- [X] T002 In proto/finfocus/v1/costsource.proto add `import "finfocus/v1/registry.proto";` after
  the existing `finfocus/v1/*.proto` imports, and add
  `map<string, ProviderResources> supported_resources = 8;` as the last field of
  `GetPluginInfoResponse`, with the comment text from contracts/proto.md verbatim. Do not change
  registry.proto, the manifest schema, or the registry index schema. Do not add a
  `PluginCapability`
- [X] T003 Run `make generate` to regenerate sdk/go/proto/finfocus/v1/ and
  sdk/typescript/packages/client/src/generated/. Confirm `GetSupportedResources()` exists in Go and
  `supportedResources` in TypeScript. Restore with `git checkout` any `*.connect.go` file rewritten
  to `connectrpc.com/connect/v2` (the `buf.gen.yaml` pin must hold)
- [X] T004 Run `make buf-lint` and `buf breaking`. In this worktree
  `buf breaking --against '.git#branch=main'` can fail to read the git object; `git archive
  origin/main proto buf.yaml` into a scratch directory and run `buf breaking --against` that
  directory. Both must report nothing

**Checkpoint**: Field 8 exists in the Go and TypeScript bindings; nothing reads it yet.

## Phase 3: User Story 1 - A host skips plugins that never price a resource type (Priority: P1) MVP

**Goal**: A plugin can declare a per-cloud list, the mock can advertise one, and hosts get a
matcher and a decision helper that skip a plugin only when its list for the cloud matches nothing.

**Independent Test**: `go test ./sdk/go/testing/ -run 'ResourceTypePattern|MockPluginAdvertised'`
and `go test ./sdk/go/pluginsdk/ -run 'SupportedResources_Configured|AdvertisesResourceType'`.

### Tests (write first, confirm they fail)

- [X] T005 [P] [US1] Create sdk/go/testing/testdata/resource_type_patterns.json: a JSON array of
  at least 20 objects `{"pattern": string, "resourceType": string, "match": bool}`. Cover: an exact
  match and a near miss; `*` alone against a type and against `""`; `*` absorbing an empty run
  (`custom:db*` vs `custom:db`); `*` crossing `/` and `:` (`custom:*` vs
  `custom:storage/bucket:Bucket`); several stars (`custom:*:*` vs `custom:a:b` true and vs `custom:a`
  false); a leading star (`*:Bucket`); `?` matching one character (`custom:db?` vs `custom:db1`
  true, vs `custom:db` false, vs `custom:db12` false); `?` matching one multi-byte code point
  (`custom:?` vs `custom:é` true, vs `custom:éé` false); case sensitivity (`custom:DB` vs
  `custom:db` false); anchoring at both ends (`custom:db` vs `xcustom:db` and `custom:dbx` false);
  a pattern that needs backtracking (`custom:*b*c` vs `custom:abxbc` true); `[` and `\` matching
  themselves literally (`custom:[a]` vs `custom:[a]` true, vs `custom:a` false); and an empty
  pattern (true only against `""`)
- [X] T006 [P] [US1] Create sdk/go/testing/supported_resources_test.go (`package testing_test`)
  with `TestMatchResourceTypePatternTable`, which reads `testdata/resource_type_patterns.json`
  with `os.ReadFile`, fails when it holds fewer than 20 cases, and asserts
  `plugintesting.MatchResourceTypePattern(pattern, resourceType) == match` for each case, naming
  the case on failure. Add `TestMatchResourceTypePatternAllocs` (`testing.AllocsPerRun` is 0 for a
  matching and a non-matching backtracking case) and `BenchmarkMatchResourceTypePattern` with
  `b.ReportAllocs()`
- [X] T007 [P] [US1] Create sdk/go/testing/mock_plugin_supported_resources_test.go
  (`package testing_test`) with `TestMockPluginAdvertisedResourceTypes` over a `TestHarness` (no
  `t.Parallel()` on subtests that share a harness). With
  `AdvertisedResourceTypes = map[string][]string{"custom": {"custom:storage:*",
  "custom:compute:Instance"}}` and `SupportedProviders = []string{"custom"}`, `GetPluginInfo`
  returns one `ProviderResources` under `custom` whose `resource_types` equal that slice in order,
  with empty `billing_modes` and `regions`. Mutating the configured slice after the call does not
  change a response already returned
- [X] T008 [P] [US1] Create sdk/go/pluginsdk/supported_resources_test.go (`package pluginsdk`)
  with `TestSupportedResources_Configured`: build info with `NewPluginInfo("p", "v1.0.0",
  WithProviders("custom"), WithSupportedResourceTypes("custom", "custom:storage:*"),
  WithSupportedResourceTypes("custom", "custom:compute:Instance"))`, serve it through `NewServer`
  and `GetPluginInfo`, and assert the response lists both entries under `custom` in that order
  (the option appends). Also assert, on `info.SupportedResources` without serving it (T026 makes a
  served nil value an error), that `WithSupportedResources` keeps a nil value as a present nil key,
  and that mutating the caller's map, a caller's `ProviderResources`, or the caller's pattern slice
  after building `PluginInfo` does not change the served list (covers US3 scenario 4)
- [X] T009 [P] [US1] In sdk/go/pluginsdk/supported_resources_test.go add
  `TestAdvertisesResourceType`, a table over the data-model decision table: nil info → true; info
  with an empty map → true; map without the `custom` key → true; `custom` key with
  `custom:storage:*` and `custom:compute:Instance` → true for `custom:storage:Bucket`, true for
  `custom:compute:Instance`, false for `custom:network:Gateway`; and a `custom` key whose value is
  nil → false for any type (present key, no entry matches). Add
  `TestMatchResourceTypePatternDelegates` (the pluginsdk function gives the plugintesting answer
  for three cases), `TestAdvertisesResourceTypeAllocs` (0 allocs for the true, false, and no-hint
  paths), and `BenchmarkAdvertisesResourceType` with `b.ReportAllocs()`

### Implementation

- [X] T010 [US1] Create sdk/go/testing/supported_resources.go with
  `MatchResourceTypePattern(pattern, resourceType string) bool`, godoc as in contracts/go-sdk.md.
  Iterative wildcard algorithm with one backtrack point (the most recent `*`): `*` matches any run
  of code points including an empty run, `/`, and `:`; `?` matches exactly one code point, decoded
  with `utf8.DecodeRuneInString` on both strings; every other code point matches itself,
  case-sensitively; the whole type must match the whole pattern. No recursion, no allocation, no
  `path.Match` or `filepath.Match`. It does not validate and answers for any input
- [X] T011 [US1] In sdk/go/testing/mock_plugin.go add `AdvertisedResourceTypes map[string][]string`
  to `MockPlugin` (godoc: nil means the mock advertises no list). In `GetPluginInfo`, when the map
  is non-nil, set `resp.SupportedResources` to a new map with one
  `&pbc.ProviderResources{ResourceTypes: slices.Clone(types)}` per key. Do not validate. Do not
  derive the list from `SupportedResources`. `NewMockPlugin` leaves the field nil
- [X] T012 [US1] Create sdk/go/pluginsdk/supported_resources.go with `MatchResourceTypePattern`
  (delegates to plugintesting) and `AdvertisesResourceType(info *pbc.GetPluginInfoResponse,
  provider, resourceType string) bool`: true when `info` is nil, the map is empty, or the map has no
  key for `provider`; otherwise true only when some `resource_types` entry matches. It does not
  validate and does not allocate. Godoc both as in contracts/go-sdk.md
- [X] T013 [US1] In sdk/go/pluginsdk/plugin_info.go add `PluginInfo.SupportedResources
  map[string]*pbc.ProviderResources` (godoc: per-cloud resource types this plugin prices; empty
  means no hint; never copied into Metadata). In sdk/go/pluginsdk/supported_resources.go add
  `WithSupportedResources(resources map[string]*pbc.ProviderResources) PluginInfoOption` (new map;
  each non-nil value cloned with `proto.CloneOf`; nil values kept so Validate reports them) and
  `WithSupportedResourceTypes(provider string, patterns ...string) PluginInfoOption` (creates the
  map and the key's value when missing, then appends a copy of `patterns`)
- [X] T014 [US1] In sdk/go/pluginsdk/sdk.go `handleConfiguredPluginInfo`, when
  `len(s.pluginInfo.SupportedResources) > 0`, set `SupportedResources` on the response to a deep
  copy (new map, `proto.CloneOf` per non-nil value). Validation on this path is added in T026. Do
  not write anything into `metadata`
- [X] T015 [US1] Run T005-T009 and confirm they pass, including 0 allocs/op from both benchmarks

**Checkpoint**: A host can read a declared list and decide skip or ask; the mock can advertise one.

## Phase 4: User Story 2 - Plugins and hosts that ignore the list keep working (Priority: P1)

**Goal**: No list stays an empty map on every path, nothing reaches legacy metadata, and
validating plugin info without a list costs what it does today.

**Independent Test**: `go test ./sdk/go/pluginsdk/ -run 'SupportedResources_Empty|SupportedResources_NotInMetadata|TestGetPluginInfo|TestPluginInfoValidate'`
and `go test ./sdk/go/testing/ -run 'MockPluginAdvertised|TestConformance'`.

### Tests (write first)

- [X] T016 [P] [US2] In sdk/go/pluginsdk/supported_resources_test.go add
  `TestSupportedResources_Empty`: `NewPluginInfo` without either option returns an empty
  `GetSupportedResources()` from `GetPluginInfo`, and the whole response is `proto.Equal` to a
  literal expected response with the same name, version, spec version, providers, capabilities, and
  metadata and no `SupportedResources`. A `PluginInfoProvider` that leaves the map unset also
  returns an empty map. `AdvertisesResourceType` on both responses is true for any
  type
- [X] T017 [P] [US2] In sdk/go/pluginsdk/supported_resources_test.go add
  `TestSupportedResources_NotInMetadata`: on the configured path and on the provider path, a list
  holding `custom:storage:*` produces `metadata` with no key or value containing `custom:storage`,
  `supported_resources`, or `resource_types`
- [X] T018 [P] [US2] In sdk/go/testing/mock_plugin_supported_resources_test.go assert the default
  mock (nil `AdvertisedResourceTypes`) returns an empty `GetSupportedResources()` and the same
  name, version, spec version, and providers as before
- [X] T019 [P] [US2] In sdk/go/pluginsdk/supported_resources_test.go add
  `TestPluginInfoValidateNoListAllocs`: `testing.AllocsPerRun` of `PluginInfo.Validate` for a valid
  info with no list is 0. Keep `BenchmarkPluginInfoValidate` in plugin_info_test.go unchanged; it is
  the A/B guard in T047

### Implementation

- [X] T020 [US2] Confirm T014 leaves the response map nil when the declared map is empty, that the
  provider path passes an unset map through untouched, and that no code adds a capability or a
  legacy metadata key for the list. Run T016-T019,
  `go test ./sdk/go/pluginsdk/ -run 'TestGetPluginInfo|TestPluginInfoValidate'`, and
  `go test ./sdk/go/testing/ -run TestConformance`; existing plugin-info checks pass unchanged

**Checkpoint**: A plugin that advertises nothing looks like today's plugin info, apart from the
new empty field on the wire.

## Phase 5: User Story 3 - A malformed list is rejected (Priority: P2)

**Goal**: One validator rejects every malformed list. `Serve` refuses a bad static list before it
listens. Both plugin-info paths answer a bad list with `codes.Internal` and the message
`plugin reported invalid supported resources`.

**Independent Test**: `go test ./sdk/go/testing/ -run 'ValidateSupportedResources'` and
`go test ./sdk/go/pluginsdk/ -run 'SupportedResources_Reject'`.

### Tests (write first, confirm they fail)

- [X] T021 [P] [US3] In sdk/go/testing/supported_resources_test.go add
  `TestValidateSupportedResources`. Nil and an empty map return nil. Every rejection satisfies
  `errors.Is(err, plugintesting.ErrInvalidSupportedResources)`, and `Error()` is exactly the text
  below (no sentinel prefix):
  - key `azure-native` → `supported_resources["azure-native"]: unknown provider`; with keys `zz`
    and `aa` both unknown, the error names `"aa"` (lowest in byte order)
  - providers `["aws"]` and key `custom` → `supported_resources["custom"]: provider not in providers`;
    providers `[]` and providers `["*"]` both accept key `custom`
  - nil value, and a value with no `resource_types` → `supported_resources["custom"]: no resource_types`
  - 1025 entries → `supported_resources["custom"]: more than 1024 resource_types`; exactly 1024
    unique entries pass
  - any `billing_modes` → `supported_resources["custom"].billing_modes: must be empty`; any
    `regions` → `supported_resources["custom"].regions: must be empty`
  - entry `""` → `supported_resources["custom"].resource_types[0]: empty`
  - a 257-byte entry → `supported_resources["custom"].resource_types[0]: longer than 256 bytes`; a
    256-byte entry passes
  - entries `1abc`, `-x`, `:x`, `/x` → `supported_resources["custom"].resource_types[0]: must start
    with a letter, "*", or "?"`
  - entries `custom:[a]`, `custom:a]`, `custom:a\b`, `custom:a b`, `custom:é` →
    `supported_resources["custom"].resource_types[0]: invalid character in "<entry>"` (Go `%q` of the
    entry)
  - entries `custom:db`, `custom:x`, `custom:db` →
    `supported_resources["custom"].resource_types[2]: duplicate of resource_types[0]`
  - two keys `aws` and `custom` each with one bad entry → the `aws` error is reported (present keys
    are checked in `ValidProviders` order: aws, azure, gcp, kubernetes, custom)
  Accept: `*`, `?`, `custom:*`, `custom:storage/bucket:Bucket`, `Custom_Type-1`, and two different
  patterns that match the same type (`custom:*` and `custom:db`)
- [X] T022 [P] [US3] In sdk/go/testing/supported_resources_test.go add
  `TestValidateSupportedResourcesAllocs`: 0 allocs/op for nil, for an empty map, and for a valid map
  with 64 unique entries under `custom` and providers `["custom"]`. Add
  `BenchmarkValidateSupportedResources` over that 64-entry map with `b.ReportAllocs()`
- [X] T023 [P] [US3] In sdk/go/pluginsdk/supported_resources_test.go add
  `TestSupportedResources_RejectStatic`: `PluginInfo.Validate` with a duplicate entry wraps
  `ErrInvalidSupportedResources` and names the plugin, and `Serve` with that info returns the error
  before listening (same shape as `TestServe_InvalidPluginInfoReturnsError` in
  sdk/go/pluginsdk/sdk_test.go). Add `TestSupportedResources_RejectProvider`: a
  `PluginInfoProvider` whose response has providers `["aws"]` and a `custom` key, and one whose
  response has a duplicate entry, each yield `codes.Internal`, message exactly
  `plugin reported invalid supported resources`, and a nil response. A provider returning a valid
  list gets it back unchanged. Build these servers with `NewServerWithOptions(plugin, nil, &logger,
  nil)` over a `bytes.Buffer` logger (as in sdk/go/pluginsdk/handler_status_test.go) and assert the
  log holds `plugin supported resources are invalid` and the rule text, for example
  `duplicate of resource_types[0]`. Add `TestSupportedResources_RejectConfiguredWithoutServe`: a server
  built with a bad configured list but never served answers `GetPluginInfo` the same way.
  Connect needs no new method: `ConnectHandler.GetPluginInfo` already delegates to the server

### Implementation

- [X] T024 [US3] In sdk/go/testing/supported_resources.go add `MaxSupportedResourceTypes = 1024`,
  `ErrInvalidSupportedResources`, a private `supportedResourcesError` whose `Unwrap` returns the
  sentinel (the 601 `pluginSettingsError` shape), and `ValidateSupportedResources(resources
  map[string]*pbc.ProviderResources, providers []string) error` implementing data-model.md in
  order: "An empty or nil map is valid and allocates nothing"; "Every key is one of `aws`, `azure`,
  `gcp`, `kubernetes`, `custom`. With several unknown keys, the lowest one in byte order is
  reported"; "When `providers` is non-empty and contains no `*`, every key is in `providers`";
  then per present key in `ValidProviders` order: "The value is non-nil and has at least one
  `resource_types` entry", "It has at most `MaxSupportedResourceTypes` (1024) entries",
  "`billing_modes` and `regions` are empty", "Each entry is 1 to 256 bytes, its first byte is a
  letter, `*`, or `?`, and every byte is a letter, digit, `_`, `-`, `:`, `/`, `*`, or `?`", and "No
  entry repeats an earlier entry exactly". Use `MaxResourceTypeLength` for 256, a byte switch for
  the character set (no `regexp`), and `findDuplicate` from supplemental.go with a top-level
  identity key func (no closure). Error texts are exactly those in T021
- [X] T025 [US3] In sdk/go/pluginsdk/supported_resources.go alias `MaxSupportedResourceTypes` and
  `ErrInvalidSupportedResources` from plugintesting. In sdk/go/pluginsdk/plugin_info.go
  `PluginInfo.Validate`, after the settings check, call
  `plugintesting.ValidateSupportedResources(info.SupportedResources, info.Providers)` only when
  `len(info.SupportedResources) > 0`, wrapping as `plugin info validation failed for plugin %q: %w`
- [X] T026 [US3] In sdk/go/pluginsdk/sdk.go add `rejectBadSupportedResources(resources, providers)`
  next to `rejectBadSettings`: on failure it logs `plugin supported resources are invalid` with the
  error and returns `status.Error(codes.Internal, "plugin reported invalid supported resources")`.
  Call it in `handleProviderPluginInfo` on the clone after the settings check, against the clone's
  own providers, when the map is non-empty. Call it in `handleConfiguredPluginInfo` before the copy
  from T014, against `s.pluginInfo.Providers`. Do not use `InvalidArgument`. Do not return a partial
  list
- [X] T027 [US3] Run T021-T023. `BenchmarkValidateSupportedResources` reports 0 allocs/op

**Checkpoint**: A malformed list fails start-up or the plugin-info call, and the host never
receives it.

## Phase 6: User Story 4 - Conformance catches a list that hides a supported type (Priority: P2)

**Goal**: A Standard check reads the list from the harness's one `GetPluginInfo` call and fails
only when the list is malformed, Supports errors, or Supports accepts the sample while the list for
its cloud matches nothing.

**Independent Test**: `go test ./sdk/go/testing/ -run 'SupportedResourcesMatchSupports|TestConformance|TestRPCCorrectness'`.

### Tests (write first, confirm they fail)

- [X] T028 [P] [US4] Create sdk/go/testing/supported_resources_conformance_test.go
  (`package testing_test`) with `TestSupportedResourcesMatchSupports`. Each case gets its own
  harness and a mock with `SupportedProviders = []string{"custom"}` and
  `SupportedResources = map[string][]string{"custom": {"custom:widget:Thing"}}`, uses
  `plugintesting.SetSampleResourceForTest` with provider `custom`, resource type
  `custom:widget:Thing`, region `custom-region-1`, and runs the check found by name in
  `plugintesting.RPCCorrectnessTests()`. Cases:
  - list `{"custom": {"custom:widget:*"}}` → pass
  - list `{"custom": {"custom:gadget:*"}}` → fail; `errors.Is(result.Error,
    plugintesting.ErrSupportedResourcesHideType)`; the error text holds `"custom"` and
    `"custom:widget:Thing"`
  - nil list → pass
  - a stub plugin embedding the mock whose `GetPluginInfo` returns providers `["custom", "gcp"]` and
    a list only under `gcp` → pass (no key for the sample's cloud). A stub is needed because the
    mock's providers are `["custom"]`, so a `gcp` key on the mock would fail validation
  - the hiding list with `SupportedResources` that does not include `custom:widget:Thing` (Supports
    declines) → pass
  - list `{"custom": {"custom:widget:*", "custom:widget:*"}}` → fail with
    `ErrInvalidSupportedResources`
  - `ShouldErrorOnSupports` with the passing list present → fail
  - a stub whose `GetPluginInfo` returns `codes.Unimplemented` → pass
  - `ShouldErrorOnGetPluginInfo` → fail with details `Capability discovery failed`
  - a stub embedding the mock that counts `GetPluginInfo` calls, with the passing list: running the
    check on a fresh harness makes exactly one `GetPluginInfo` call (FR-015: no extra call)
  Do not use `t.Parallel()` on subtests that share a harness
- [X] T029 [P] [US4] In sdk/go/testing/supported_resources_conformance_test.go add
  `TestSupportedResourcesCheckRegistered`: `RPCCorrectnessTests()` holds exactly one test named
  `RPCCorrectness_SupportedResourcesMatchSupports`, with `CategoryRPCCorrectness` and
  `ConformanceLevelStandard`; `RunStandardConformance(NewMockPlugin())` still passes overall

### Implementation

- [X] T030 [US4] In sdk/go/testing/capabilities.go add `providers []string` and
  `supportedResources map[string]*pbc.ProviderResources` to `capabilityProfile`, filled from the
  same `GetPluginInfo` response in `discoverCapabilities` (`slices.Clone` the providers; keep the
  map the response owns). No extra RPC
- [X] T031 [US4] In sdk/go/testing/supports_capability.go add
  `supportsAnswer(harness, resource, capability) (bool, error)` holding the body of
  `askSupportsFor` (send, then `ValidateSupportsResponse`) and returning `resp.GetSupported()`;
  `askSupportsFor` becomes a wrapper that discards the answer. Error text is unchanged
- [X] T032 [US4] Create sdk/go/testing/supported_resources_conformance.go with
  `ErrSupportedResourcesHideType` (godoc and text as in contracts/go-sdk.md) and
  `supportedResourcesMatchSupportsTest()` returning Name
  `RPCCorrectness_SupportedResourcesMatchSupports`, Category `CategoryRPCCorrectness`, MinLevel
  `ConformanceLevelStandard`, and a description stating that only the hiding direction is checked.
  The test func: discovery error → fail with `detailsCapabilityDiscoveryFailed` (Method
  GetPluginInfo); `!infoProvided` → pass; empty list → pass;
  `ValidateSupportedResources(list, profile.providers)` error → fail (Method GetPluginInfo); no key
  for `harness.SampleResource().GetProvider()` → pass; `supportsAnswer(..., UNSPECIFIED)` error →
  fail (Method Supports); answer false → pass; any entry matches the sample type → pass; otherwise
  fail with `fmt.Errorf("%w: provider %q, resource_type %q", ErrSupportedResourcesHideType, ...)`.
  Each result's Details says which branch decided it
- [X] T033 [US4] In sdk/go/testing/rpc_correctness.go append `supportedResourcesMatchSupportsTest()`
  to the list `RPCCorrectnessTests()` returns, after `supportsCapabilityTest()`
- [X] T034 [US4] Run T028-T029 and `go test -v -run 'TestConformance|TestRPCCorrectness'
  ./sdk/go/testing/`. Existing conformance tests pass unchanged; no existing test asserts an
  exact Standard check count, so none needs editing

**Checkpoint**: A plugin whose list hides a type its Supports accepts fails Standard; every plugin
without a list keeps its verdict.

## Phase 7: User Story 5 - TypeScript hosts make the same decision (Priority: P3)

**Goal**: The TypeScript client exports the same matcher and decision helper, checked against the
shared case table.

**Independent Test**: `cd sdk/typescript/packages/client && npx vitest run
test/supported-resources.test.ts test/index-exports.test.ts`.

### Tests (write first, confirm they fail)

- [X] T035 [P] [US5] Create sdk/typescript/packages/client/test/supported-resources.test.ts
  (Apache 2.0 header, vitest). Read `../../../../go/testing/testdata/resource_type_patterns.json`
  with `readFileSync(fileURLToPath(new URL(..., import.meta.url)))`, assert it holds at least 20
  cases, and run `matchResourceTypePattern` on each with `it.each`, expecting `match`. Test
  `advertisesResourceType` over the data-model decision table, building responses with
  `create(GetPluginInfoResponseSchema, ...)` and `create(ProviderResourcesSchema, ...)`: undefined
  info → true; empty map → true; no `custom` key → true; `custom:storage:*` → true for
  `custom:storage:Bucket`, false for `custom:network:Gateway`
- [X] T036 [P] [US5] In sdk/typescript/packages/client/test/index-exports.test.ts assert the
  package index exports `matchResourceTypePattern` and `advertisesResourceType` as functions

### Implementation

- [X] T037 [US5] Create sdk/typescript/packages/client/src/utils/supported-resources.ts with
  `matchResourceTypePattern(pattern, resourceType)` and `advertisesResourceType(info, provider,
  resourceType)`, doc comments from contracts/typescript-sdk.md. Iterate code points
  (`Array.from`) so `?` consumes one code point, as Go does; same single-backtrack algorithm as
  T010. Import `GetPluginInfoResponse` as a type from the generated costsource module
- [X] T038 [US5] Export both functions from sdk/typescript/packages/client/src/index.ts next to the
  other `./utils/*.js` exports
- [X] T039 [US5] Run `cd sdk/typescript && npm ci && npm run build`, then T035-T036 with
  `npx vitest run` from packages/client (the client `tsconfig.json` excludes `test/`, so `tsc`
  cannot show a failing test). The middleware `TS7006` is pre-existing and out of scope

**Checkpoint**: Both SDKs give the same answer for every shared case.

## Phase 8: Polish and cross-cutting

- [X] T040 [P] In PLUGIN_DEVELOPER_GUIDE.md, after the **Settings** paragraph under
  `GetPluginInfo`, add a **Supported resources** paragraph and a Go example: declare with
  `WithSupportedResourceTypes` or `WithSupportedResources`, or return the map from
  `PluginInfoProvider`; keys are clouds; list every resource-type form Supports accepts; the
  grammar (`*` any run including `/` and `:`, `?` one character, case-sensitive, anchored); a host
  skips the plugin only when the cloud is listed and nothing matches; never list a type Supports
  declines in every region and for every SKU (FR-017); `billing_modes` and `regions` must be empty;
  a malformed list fails `Serve` and a provider gets `codes.Internal` with
  `plugin reported invalid supported resources`; the list is not in legacy metadata
- [X] T041 [P] In sdk/go/pluginsdk/README.md section `## Plugin Info (GetPluginInfo RPC)` add the
  option example from contracts/go-sdk.md and a host-side `AdvertisesResourceType` example; state
  that Supports stays final
- [X] T042 [P] In sdk/go/testing/README.md add `RPCCorrectness_SupportedResourcesMatchSupports` to
  the Standard check list next to `RPCCorrectness_GetRecommendationsSpot` (about line 900), with
  its pass and fail conditions and that the reverse direction is documented only. Add a
  `### Supported Resource Helpers` section after `### Spot Recommendation Helpers` documenting
  `ValidateSupportedResources`, `MatchResourceTypePattern`, `ErrInvalidSupportedResources`,
  `ErrSupportedResourcesHideType`, and `MockPlugin.AdvertisedResourceTypes`
- [X] T043 [P] In sdk/typescript/README.md add a short "Supported resources" subsection under
  `## Core API` showing `advertisesResourceType(info, provider, resourceType)` before a `supports`
  call. Compile-check the block from packages/client as a `.mts` file with `export {};` and
  `--types node`
- [X] T044 [P] Add a "Supported Resources Pattern (607-plugin-info-supported-resources)" section to
  CLAUDE.md after the 606 section, by hand, recording what implementation taught (exact error
  texts, the conformance branch order, the TS code-point iteration, the shared table path). The 607
  Active Technologies and Recent Changes entries in CLAUDE.md, AGENTS.md, and GEMINI.md already
  exist; check they still match what shipped. Do not run
  `.specify/scripts/bash/update-agent-context.sh`. Do not edit CHANGELOG.md
- [X] T045 Run `goimports -w` on new Go files, `make lint-go` (baseline 0 issues), and
  `make lint-markdown`. Fix every finding in changed files. Compile-check every Go block added in
  T040-T042 (Constitution XIV): paste each into a scratch `_test.go` file in a throwaway package of
  this module, run `go vet` on it, then delete it
- [X] T046 Run quickstart.md end to end: `make generate && git diff --exit-code -- sdk/`,
  `make buf-lint`, `buf breaking` (archive form from T004), `make test`,
  `go test -v -tags=integration ./sdk/go/testing/`, `go test -v -run TestConformance
  ./sdk/go/testing/`, `make lint-yaml`, `make validate-npm`, and the TypeScript build and tests
- [X] T047 A/B `BenchmarkPluginInfoValidate` against `origin/main` with prebuilt test binaries
  (`go test -c`) from a detached `origin/main` worktree, `-count=10`, alternating runs. The no-list
  path must stay 0 allocs/op and show no regression beyond noise; record the numbers in the PR body

## Dependencies & Execution Order

- Phase 1 → Phase 2 → stories. Phase 2 blocks everything (proto first).
- US1 (Phase 3) is the MVP and creates the files later stories extend
  (`supported_resources.go` in both packages, the shared table).
- US2 (Phase 4) depends on US1's options and server copy.
- US3 (Phase 5) depends on US1 (it adds the validator beside the matcher and validation beside
  the copy in `handleConfiguredPluginInfo`).
- US4 (Phase 6) depends on US1 (mock list, matcher) and US3 (validator).
- US5 (Phase 7) depends only on Phase 2 and the shared table (T005); it can run in parallel with
  US2-US4 because it touches only TypeScript files.
- Phase 8 follows every story.

## Parallel Examples

- US1 tests: T005, T006, T007, T008, T009 touch different files (T008 and T009 share
  sdk/go/pluginsdk/supported_resources_test.go: write them in one pass).
- US3 tests: T021 and T022 (sdk/go/testing) alongside T023 (sdk/go/pluginsdk).
- US5 (T035-T039) alongside US3 or US4 once T005 exists.
- Docs: T040-T043 in parallel after Phase 7.

## Implementation Strategy

1. MVP: Phases 1-3. A host can read a list and decide; the mock can advertise one.
2. Compatibility: Phase 4 proves nothing changes for plugins and hosts without a list.
3. Safety: Phase 5 keeps a malformed list away from hosts.
4. Certification: Phase 6 adds the Standard check.
5. Parity: Phase 7 brings the TypeScript helpers.
6. Polish: Phase 8 docs, lint, gates, and the A/B benchmark.
