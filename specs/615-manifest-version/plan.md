# Implementation Plan: Manifest Spec Version Matches Plugin Info

**Branch**: `615-manifest-version` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/615-manifest-version/spec.md`

## Summary

Add an opt-in Basic conformance check, `RPCCorrectness_SpecVersionMatchesManifest`, registered only
when `SuiteConfig.ManifestSpecVersion` is set (`WithManifestSpecVersion`). The check compares that
version with `spec_version` stored on the existing `capabilityProfile` snapshot. One leading `v` is
ignored by `semver.SameSpecVersion`. A mismatch wraps `ErrSpecVersionMismatch` and quotes both
versions. `pluginsdk.CheckManifestSpecVersion` performs the same comparison for a
`*pbc.PluginManifest` against `pluginsdk.SpecVersion`.

## Technical Context

**Language/Version**: Go 1.27.1

**Primary Dependencies**: existing gRPC conformance harness, `google.golang.org/protobuf`,
`internal/semver`

**Storage**: N/A

**Testing**: `go test` for `sdk/go/internal/semver`, `sdk/go/testing`, and `sdk/go/pluginsdk`

**Target Platform**: library (Go plugin SDK and conformance suite)

**Project Type**: protocol specification repository with Go and TypeScript SDKs

**Performance Goals**: the check adds no RPC. `SameSpecVersion` allocates nothing beyond the two
string headers `TrimPrefix` returns.

**Constraints**: no proto change, no default-check-count change, testing must not import pluginsdk,
Apache 2.0 header on new source files, do not edit `AGENTS.md`, `CLAUDE.md`, or `GEMINI.md`

**Scale/Scope**: one opt-in check, one helper, docs that list the check

## Constitution Check

*GATE: Passed before implementation. Re-checked after design.*

- **Proto first**: No proto change. Both fields already exist. Gate satisfied by not inventing a
  field.
- **SDK parity**: No new RPC or message field. The TypeScript client has nothing new to call. The
  check and the helper are Go certification tools.
- **Test-first**: Tests cover match, both spellings, mismatch text, opt-in absence, empty option,
  unimplemented plugin info, a `PluginInfoProvider`, configured plugin info, and `LoadManifest`.
- **Backward compatibility**: The check is absent unless the suite is given a non-empty version.
  `RPCCorrectnessTests()` does not include it.
- **Headers**: New Go files carry the Apache 2.0 header.
- **Documentation integrity**: `docs/conformance.md`, both READMEs, and the plugin developer guide
  name the check. `CHANGELOG.md` stays under release-please.
- **Agent context**: `update-agent-context.sh` was not run. Shared agent files are left for the
  session owner.

## Project Structure

### Documentation (this feature)

```text
specs/615-manifest-version/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/spec-version-check.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
sdk/go/internal/semver/semver.go                         # SameSpecVersion
sdk/go/testing/capabilities.go                           # snapshot spec_version
sdk/go/testing/conformance.go                            # SuiteConfig + option
sdk/go/testing/harness.go                                # harness copy of the version
sdk/go/testing/rpc_correctness.go                        # register when set
sdk/go/testing/spec_version_consistency.go               # check + sentinel
sdk/go/testing/spec_version_consistency_test.go
sdk/go/pluginsdk/conformance.go                          # option + sentinel alias
sdk/go/pluginsdk/manifest_spec_version.go                # CheckManifestSpecVersion
sdk/go/pluginsdk/manifest_spec_version_test.go
sdk/go/pluginsdk/conformance_spec_version_test.go
docs/conformance.md
sdk/go/testing/README.md
sdk/go/pluginsdk/README.md
PLUGIN_DEVELOPER_GUIDE.md
```

## Design Notes

`discoverCapabilities` already calls `GetPluginInfo` once per harness. The check calls that method
and reads `infoSpecVersion`. It does not call the client.

`RegisterRPCCorrectnessTests` reads `ManifestSpecVersion` at registration time, same as
`ExpectedName`. `SetConfig` after registration does not add the check.

`pluginsdk.ErrSpecVersionMismatch` is the testing sentinel, so `errors.Is` works from either
package. The helper wraps it with `manifest %q, SDK %q`. The check wraps it with
`manifest %q, GetPluginInfo %q`.

A nil manifest says `manifest is nil` and still quotes the SDK version. That is the one failure
that has no manifest string to quote.

## Post-design Constitution Check

Gates still pass. No proto, schema, or generated code changed. Default certification counts are
unchanged because the new test is not in `RPCCorrectnessTests()`.
