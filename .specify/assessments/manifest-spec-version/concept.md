# Concept: Manifest spec version agrees with plugin info

- **Slug**: manifest-spec-version
- **Created**: 2026-12-14
- **Recommended option**: Opt-in agreement check

## Options

### Option A — Opt-in agreement check

- **Sketch**: A plugin author passes the manifest spec version into the certification they already
  run. The suite compares it with the version the running plugin already reported, and fails with
  both versions named when they differ. One leading `v` does not count as a difference. Authors who
  pass nothing see no new check. A small helper lets a test do the same comparison for a loaded
  manifest against the version the SDK binary was built with.
- **Appetite**: small
- **Trade-offs**: Catches the drift only when someone turns the check on. Leaves every current
  certification result unchanged. Accepts the two spellings the manifest schema and the runtime
  response already require.
- **Rabbit holes**: Treating any other prefix, prerelease, or build metadata as equivalent.
  Validating the version again instead of comparing it. Calling `GetPluginInfo` a second time.
  Editing the shared agent context files for a testing-only change.

### Option B — Always-on check against the compiled SDK version

- **Sketch**: Every certification compares `GetPluginInfo` spec_version with the SDK version the
  suite was compiled with. No manifest is required.
- **Appetite**: small
- **Trade-offs**: No opt-in, so every existing result can change. It does not read the manifest at
  all, which is the document the issue says misleads hosts. A plugin that intentionally reports the
  version it implements, on an older SDK, fails.
- **Rabbit holes**: Deciding which plugins are allowed to lag the SDK.

### Option C — Do nothing

- **Sketch**: Leave the gap. Authors keep aligning the manifest by hand.
- **Appetite**: small
- **Trade-offs**: No new API and no false failures. The next stale manifest still ships silently.
- **Rabbit holes**: None.

## Recommendation

Option A. It matches the goal (the manifest and the running plugin agree), the non-goal (existing
runs stay put), and the success metrics. Option B answers a different question, "does this binary
match the SDK that compiled the suite", and would move certification counts. Option C leaves the
stated problem in place for a change the issue already scoped as small.

## Out of Scope (for the recommended option)

- Documentation copies of the spec version, including the opencost docs fix.
- A compatibility range (`min_spec_version` / `max_spec_version`).
- Rewriting manifest examples that still say `0.1.0`.
- A proto, schema, or wire change.

## Assumptions to Validate

- Agreement ignores exactly one leading `v` and compares the remainder exactly.
- A plugin with no `GetPluginInfo` passes the opted-in check without a comparison.
- The helper takes the manifest `LoadManifest` returns and compares it with the compiled SDK
  version. There is no separate `Manifest` type to introduce.
- The check is Basic and is absent from the default check list until the suite is given a version.
