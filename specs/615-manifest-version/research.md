# Research: Manifest Spec Version Matches Plugin Info

## Decision: Ignore one leading `v`

**Decision**: `semver.SameSpecVersion` strips one leading `v` from each side and compares the
remainder exactly. Empty remainder matches nothing.

**Rationale**: `schemas/plugin_manifest.schema.json` requires `MAJOR.MINOR.PATCH`.
`pluginsdk.ValidateSpecVersion` requires `vMAJOR.MINOR.PATCH`. A correct manifest and a correct
plugin-info response are different strings for the same release. Any wider normalization (case,
spaces, prerelease, leading zeros) would accept versions both validators reject.

**Alternatives considered**: Raw string equality (fails every correct pair). Full semver parse
(pulls prerelease rules the runtime validator deliberately excludes).

## Decision: Store spec_version on the existing snapshot

**Decision**: `discoverCapabilities` copies `GetSpecVersion()` onto `capabilityProfile`. The check
reads that field.

**Rationale**: The issue requires no extra RPC. The suite already snapshots plugin info once.
Adding a field to that snapshot is the same pattern as `infoName`.

**Alternatives considered**: A second `GetPluginInfo` call inside the check. A new discovery RPC.

## Decision: Register only when the version is non-empty

**Decision**: `WithManifestSpecVersion` / `SuiteConfig.ManifestSpecVersion`. Empty means the check
is not registered. `RPCCorrectnessTests()` stays unchanged.

**Rationale**: `WithExpectedName` is the precedent that keeps published check counts stable.

**Alternatives considered**: Always compare with `pluginsdk.SpecVersion` (changes every current run,
and testing cannot import pluginsdk).

## Decision: Unimplemented plugin info passes

**Decision**: When `infoProvided` is false, the check succeeds and says the version was not
compared.

**Rationale**: There is no reported version. Failing would make the opt-in unusable for legacy
plugins. The name check does the same.

## Decision: Helper signature

**Decision**: `CheckManifestSpecVersion(m *pbc.PluginManifest) error`, comparing
`specification.spec_version` with `pluginsdk.SpecVersion`.

**Rationale**: `LoadManifest` returns `*pbc.PluginManifest`. There is no `Manifest` type. The issue's
`*Manifest` names that value. The helper cannot see a `PluginInfoProvider` override; certification
can, and the spec says so.

**Alternatives considered**: A new type alias only to match the issue's type name. Rejected as an
extra exported name with one use.
