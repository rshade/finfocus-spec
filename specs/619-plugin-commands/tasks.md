# Tasks: Plugin manifest, info, and config commands

**Input**: Design documents from `/specs/619-plugin-commands/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md

**Tests**: Required. The spec's stories are independently testable, and secret absence is a failure if untested.

**Organization**: By user story. Handshake preservation is foundational because every story can break it.

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [x] T001 Confirm `619-plugin-commands` is the working branch and specs live in `specs/619-plugin-commands/`

## Phase 2: Foundational

- [x] T002 Add `CheckPluginSettingValue` in `sdk/go/testing/plugin_settings.go` so a value can be type-checked without
      quoting it, and cover it in `sdk/go/testing/plugin_settings_test.go`
- [x] T003 Add reported-info loading in `sdk/go/pluginsdk/cli_info.go` (server path, nop logger, type registry,
      validation errors that do not quote secrets)

## Phase 3: User Story 1 - Manifest (P1)

**Goal**: A canonical manifest whose binary-owned fields come from reported plugin info

**Independent Test**: `go test ./sdk/go/pluginsdk/ -run TestRunManifest`

- [x] T004 [US1] Implement manifest assembly and the `manifest` command in `sdk/go/pluginsdk/cli_manifest.go` and
      register it from `sdk/go/pluginsdk/cli.go`
- [x] T005 [US1] Test success, missing supplements, template overwrite, metadata keys, flag precedence, and no output
      file on failure in `sdk/go/pluginsdk/cli_commands_test.go`

## Phase 4: User Story 2 - Info (P2)

**Goal**: Print capabilities and settings with secrets redacted

**Independent Test**: `go test ./sdk/go/pluginsdk/ -run TestRunInfo`

- [x] T006 [US2] Implement the `info` command in `sdk/go/pluginsdk/cli_info.go`
- [x] T007 [US2] Test capability names, ordinary defaults, and absence of secret defaults and environment values in
      `sdk/go/pluginsdk/cli_commands_test.go`

## Phase 5: User Story 3 - Validate config (P3)

**Goal**: Check advertised settings against the process environment without printing values

**Independent Test**: `go test ./sdk/go/pluginsdk/ -run TestRunValidateConfig`

- [x] T008 [US3] Implement `validate-config` in `sdk/go/pluginsdk/cli_info.go`
- [x] T009 [US3] Test unset required settings, secret defaults that satisfy required, and type failures that omit the
      value in `sdk/go/pluginsdk/cli_commands_test.go`

## Phase 6: Polish

- [x] T010 Keep handshake tests passing and extend `TestIsCLIInvocation` and help coverage for the new commands in
      `sdk/go/pluginsdk/cli_test.go` and `sdk/go/pluginsdk/cli_commands_test.go`
- [x] T011 Write `docs/plugin-commands.md` and link it from `docs/README.md`
- [x] T012 Run `gofmt` and focused `go test` for `sdk/go/pluginsdk` and `sdk/go/testing`, then `golangci-lint` on the
      touched packages

## Dependencies

- T002 and T003 block the three stories
- US2 and US3 share T003 and can follow US1
- T010 and T011 follow the stories
- T012 is last

## Parallel opportunities

- T005, T007, and T009 touch one test file, so they are sequential
- T011 can be written beside T004 once the command flags are stable

## Parallel example: User Story 1

```text
T004 manifest command
T011 author doc (wording only, after flags settle)
```

## Implementation strategy

MVP is User Story 1: a manifest the schema accepts, with the handshake still a single port line. Stories 2 and 3 add
inspection and the secret-safe check on the same reported info.

## Notes

- No proto generation. No conformance suite edits. No shared SDK README edits.
- Agent context files (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`) are left for the owner.
