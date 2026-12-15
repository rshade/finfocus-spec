# Idea Research: Manifest spec version agrees with plugin info

- **Slug**: manifest-spec-version
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: medium

## Users & Demand

- Plugin authors who publish a manifest and a binary are the people who can drift. Hosts and
  registries that read the manifest before starting the plugin are the people who are misled.
  — [source: issue #726 problem statement, pasted in this session] (confidence: high)
- The issue says no mismatch between a published manifest and its binary was found in the plugin
  repos, and that opencost#139 is docs drift. This session did not re-query those repositories.
  — [source: issue #726 "Evidence (honest scope)"] (confidence: medium)

## Prior Art

- `WithExpectedName` already adds Basic checks only when `SuiteConfig.ExpectedName` is set, reads
  the install name from the suite, and reads the plugin name from the `capabilityProfile` snapshot
  taken by `discoverCapabilities`. Unimplemented `GetPluginInfo` passes without a comparison.
  — [source: `sdk/go/testing/name_consistency.go`, `sdk/go/testing/conformance.go`,
  `sdk/go/testing/rpc_correctness.go`] (confidence: high)
- `capabilityProfile` stores the plugin name, providers, and supported resources from one
  `GetPluginInfo` call. It does not store `spec_version`.
  — [source: `sdk/go/testing/capabilities.go`] (confidence: high)
- `registry.ValidatePluginManifest` checks that `specification.spec_version` matches a semver
  pattern with no `v` prefix. `pluginsdk.ValidateSpecVersion` requires `vMAJOR.MINOR.PATCH`.
  The manifest JSON schema pattern is `MAJOR.MINOR.PATCH` with no `v`.
  — [source: `sdk/go/registry/validate.go` `validateSemanticVersion`,
  `schemas/plugin_manifest.schema.json` `spec_version`, `sdk/go/pluginsdk/version.go`]
  (confidence: high)
- `LoadManifest` returns `*pbc.PluginManifest` and does not validate. There is no `Manifest` type
  alias. — [source: `sdk/go/pluginsdk/manifest.go`] (confidence: high)
- `docs/conformance.md` lists performance thresholds and does not list individual RPC checks. The
  check catalog lives in `sdk/go/testing/README.md`. — [source: those files] (confidence: high)

## Market & Context

- Doing nothing leaves the three statements of spec version unchecked. The issue treats the docs
  copy as out of the SDK's reach. — [source: issue #726] (confidence: high)
- A byte-for-byte compare would fail every schema-valid manifest against a valid `GetPluginInfo`
  response, because one spelling has `v` and the other does not. — [source: the two validators
  above] (confidence: high)

## Data & Constraints

- The check must not change results or counts for suites that do not opt in. That is how
  `WithExpectedName` keeps existing certification results stable.
  — [source: `sdk/go/testing/name_consistency_test.go` `TestConformanceNameChecksAreOptIn`]
  (confidence: high)
- `sdk/go/testing` cannot import `pluginsdk`. A shared comparison belongs in `internal/semver`,
  which both already can import. — [source: `sdk/go/internal/semver/semver.go` package comment]
  (confidence: high)
- No proto change is required. The fields already exist. — [source: `registry.proto`
  `PluginSpecification.spec_version`, `costsource.proto` `GetPluginInfoResponse.spec_version`]
  (confidence: high)

## Evidence Against the Idea

- The issue itself says this is prevention, not a fix for an observed manifest/binary mismatch, and
  that the only known drift is in docs. A check nobody enables catches nothing.
  — [source: issue #726] (confidence: medium)
- Exact string equality, the simplest reading of "matches", fights the two spellings the repository
  already requires. Shipping that reading would make the opt-in check fail correct plugins.
  — [source: schema pattern and `ValidateSpecVersion`] (confidence: high)

## Gaps & Open Questions

- The opencost docs fix was not re-read in this session (no remote calls). It does not change the
  in-repo gap.
- Whether hosts compare the two spellings today is not specified. The in-repo formats are.

## Sources

- Issue #726, pasted in the session (host: none, policy: not fetched)
- Repository files cited above (read in this worktree)
