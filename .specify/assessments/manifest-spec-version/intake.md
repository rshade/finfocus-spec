# Idea Intake: Manifest spec version agrees with plugin info

- **Slug**: manifest-spec-version
- **Created**: 2026-12-14
- **Source**: pasted text (GitHub issue #726, already claimed; spec number 615 reserved)
- **Type**: improvement

## Idea (as captured)

> feat(testing): opt-in check that the manifest spec_version matches GetPluginInfo
>
> A plugin states its spec version in three places, and nothing in the SDK checks that they agree:
>
> 1. At run time. `GetPluginInfoResponse.spec_version` defaults to `pluginsdk.SpecVersion`.
>    `WithSpecVersion` can override it.
> 2. In the manifest. `specification.spec_version`. `registry/validate.go` checks only that it is
>    valid semver.
> 3. In the plugin's docs. These are outside the SDK's reach. rshade/finfocus-plugin-opencost#139
>    already fixes this case locally.
>
> A manifest that names an older spec than the binary reports misleads any host or registry that
> reads the manifest before it starts the plugin.
>
> Proposed: opt-in conformance check `RPCCorrectness_SpecVersionMatchesManifest` (Basic), registered
> only when the suite carries the manifest spec version, following `WithExpectedName`. It compares
> that version with the `GetPluginInfo` snapshot already held by `capabilityProfile`. Optional helper
> `pluginsdk.CheckManifestSpecVersion` for a plugin's own test against `LoadManifest` output.
>
> Evidence: no mismatch between a published manifest and its binary was found in the plugin repos.
> The one known drift (opencost#139) is in docs, not the manifest. Prevention, suitable as a
> community issue.

## Restated

Plugin authors can state a spec version in the manifest and a different one at runtime, and the
conformance suite does not notice. The proposal is an opt-in check, plus a helper a plugin test can
call on a loaded manifest.

## Origin & Context

- **Raised by**: issue #726 (roadmap/future, community). The session owner assigned implementation
  in the prepared worktree `615-manifest-version`.
- **Trigger**: a host or registry can read the manifest before it starts the plugin, so a stale
  manifest spec version misleads that reader. The issue presents this as prevention, not as a fix
  for a mismatch found in a published manifest.

## First-Glance Unknowns

- [NEEDS CLARIFICATION: Does "match" mean the exact string, or the same version under the two
  spellings the repository already uses (`0.8.1` in the manifest schema, `v0.8.1` in GetPluginInfo)?]
- [NEEDS CLARIFICATION: What should the check do when GetPluginInfo is Unimplemented?]
- [NEEDS CLARIFICATION: Should the helper compare the manifest to the compiled SDK constant, or to a
  caller-supplied plugin-info response?]
