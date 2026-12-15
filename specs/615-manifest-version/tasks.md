# Tasks: Manifest Spec Version Matches Plugin Info

**Input**: Design documents from `/specs/615-manifest-version/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/spec-version-check.md

**Tests**: Required by the spec (match, mismatch, not configured, PluginInfoProvider).

## Phase 1: Comparison rule

- [x] T001 Add `SameSpecVersion` in `sdk/go/internal/semver/semver.go` and table tests in
  `semver_test.go` (one leading `v`, empty, double `v`, capital `V`, space).

## Phase 2: Opt-in check (US1, US2, US3)

- [x] T002 Store `spec_version` on the capability snapshot in `sdk/go/testing/capabilities.go`.
- [x] T003 Add `SuiteConfig.ManifestSpecVersion`, `WithManifestSpecVersion`, and the harness copy in
  `sdk/go/testing/conformance.go` and `harness.go`.
- [x] T004 Register `RPCCorrectness_SpecVersionMatchesManifest` only when the version is non-empty in
  `sdk/go/testing/rpc_correctness.go`.
- [x] T005 Implement the check and `ErrSpecVersionMismatch` in
  `sdk/go/testing/spec_version_consistency.go`.
- [x] T006 Cover match, both spellings, mismatch text, opt-in absence, empty option, unimplemented
  plugin info, and `RunCategory` registration in `spec_version_consistency_test.go`.

## Phase 3: Plugin SDK (US1, US4)

- [x] T007 Re-export the option and the sentinel from `sdk/go/pluginsdk/conformance.go`.
- [x] T008 Add `CheckManifestSpecVersion` in `sdk/go/pluginsdk/manifest_spec_version.go`.
- [x] T009 Test the helper, including `LoadManifest`, in `manifest_spec_version_test.go`.
- [x] T010 Test a `PluginInfoProvider` and configured plugin info in
  `conformance_spec_version_test.go`.

## Phase 4: Documentation (FR-008)

- [x] T011 List the check in `docs/conformance.md`, `sdk/go/testing/README.md`,
  `sdk/go/pluginsdk/README.md`, and `PLUGIN_DEVELOPER_GUIDE.md`.

## Phase 5: Verification

- [x] T012 Focused `go test` for semver, testing, and pluginsdk. Lint the touched Go files.
  Markdown lint on the edited docs.
