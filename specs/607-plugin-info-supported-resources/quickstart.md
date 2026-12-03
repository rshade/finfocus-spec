# Quickstart: Supported Resource Types on Plugin Info

Run from the repository root unless noted.

## Prerequisites

- `npm ci` at the root, `make generate` (installs or uses buf)
- `npm ci` in `sdk/typescript` for the TypeScript tests

## Validate

1. Proto and bindings are current and compatible:

   ```bash
   make generate && git diff --exit-code -- sdk/
   buf breaking --against 'https://github.com/rshade/finfocus-spec.git#branch=main'
   ```

   Expected: no diff after generation; no breaking changes.

2. Rules, matcher, and the shared case table (US1, US3, SC-003, SC-004):

   ```bash
   go test ./sdk/go/testing/ -run 'SupportedResources|ResourceTypePattern'
   ```

   Expected: every malformed case in the spec's edge cases is rejected with the cloud and entry
   named; every table case matches.

3. SDK options, start-up refusal, and both plugin-info paths (US2, US3):

   ```bash
   go test ./sdk/go/pluginsdk/ -run 'SupportedResources|AdvertisesResourceType'
   ```

   Expected: a bad static list fails `Serve` with `ErrInvalidSupportedResources`; a bad provider
   list returns `Internal` with `plugin reported invalid supported resources`; metadata never holds
   the list; caller edits after `WithSupportedResources` do not leak.

4. Conformance (US4, SC-005):

   ```bash
   go test ./sdk/go/testing/ -run 'SupportedResourcesMatchSupports'
   go test -v -run TestConformance ./sdk/go/testing/
   ```

   Expected: the hiding list fails with `ErrSupportedResourcesHideType`; no list, no key for the
   sample cloud, and a Supports decline all pass; existing conformance tests pass.

5. Allocations (SC-006):

   ```bash
   go test -run '^$' -bench 'ResourceTypePattern|AdvertisesResourceType|ValidateSupportedResources|PluginInfoValidate' \
     -benchmem ./sdk/go/testing/ ./sdk/go/pluginsdk/
   ```

   Expected: 0 allocs/op for the matcher, the decision helper, and a valid list of up to 64 entries.

6. TypeScript parity (US5):

   ```bash
   cd sdk/typescript && npm run build && cd packages/client && npx vitest run test/supported-resources.test.ts
   ```

   Expected: every shared table case gives the Go answer; undefined info and a missing key answer
   true.
