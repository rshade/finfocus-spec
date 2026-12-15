# Implementation Plan: Plugin manifest, info, and config commands

**Branch**: `619-plugin-commands` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/619-plugin-commands/spec.md`

## Summary

Add `manifest`, `info`, and `validate-config` to the existing `pluginsdk.Run` command tree. Manifest identity is taken
from the same GetPluginInfo path Serve uses. Author and installation stay explicit (flags, then template, then
supplemental metadata). Info and validate-config redact secret settings. The handshake path is unchanged.

## Technical Context

**Language/Version**: Go 1.27.1

**Primary Dependencies**: existing `pluginsdk` CLI (ax-go, cobra), `SaveManifest` / `LoadManifest`,
`registry.ValidatePluginManifest`, `registry.ManifestCapabilityName`, `plugintesting.ValidatePluginSettings`

**Storage**: N/A. The manifest command can write one file the author names. No new persistent store.

**Testing**: `go test` in `sdk/go/pluginsdk` and `sdk/go/testing`

**Target Platform**: The plugin process CLI on the platforms the SDK already supports

**Project Type**: Go SDK CLI extension

**Performance Goals**: One-shot commands. No hot-path or zero-alloc budget. Handshake routing stays a flag scan.

**Constraints**: No proto change, no schema change, no `conformance.go` edit, no shared SDK README edit, no `CLAUDE.md`
/ `AGENTS.md` / `GEMINI.md` edit. Apache-2.0 header on every new source file. Secret values never appear in stdout,
stderr, or the generated manifest.

**Scale/Scope**: Three commands, one settings-value checker, one author doc

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Proto first**: No `.proto` change. The commands read existing messages. Gate passes.
- **SDK parity**: No new RPC or field. TypeScript, the mock plugin, and conformance are unchanged on purpose (issue
  boundary). Gate passes because there is no new wire contract.
- **Cross-provider examples**: No new billing mode. Gate passes.
- **Headers**: New Go files carry the Apache-2.0 header.
- **Test first**: Command tests are written with the implementation and cover handshake preservation, manifest
  overwrite, and secret absence.
- **Documentation integrity**: Author behavior lives in `docs/plugin-commands.md` and
  `specs/619-plugin-commands/quickstart.md`. The shared SDK README is intentionally untouched.
- **Agent-context script**: Not run. The owner asked that shared `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` stay unedited
  in this worktree.

Post-design re-check: the same gates hold. No contract file under `proto/` changes.

## Project Structure

### Documentation (this feature)

```text
specs/619-plugin-commands/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── cli.md
├── checklists/
│   ├── requirements.md
│   └── cli.md
└── tasks.md
```

### Source Code (repository root)

```text
sdk/go/pluginsdk/
├── cli.go                 # register commands; handshake unchanged
├── cli_manifest.go        # manifest build and command
├── cli_info.go            # reported info, info, validate-config
├── cli_commands_test.go   # command tests
sdk/go/testing/
├── plugin_settings.go     # CheckPluginSettingValue
docs/plugin-commands.md
docs/README.md             # index link only
```

## Complexity Tracking

No constitution violations.

## Phase 0 and Phase 1

Research is in [research.md](./research.md). The model is in [data-model.md](./data-model.md). The command contract is
in [contracts/cli.md](./contracts/cli.md). The author walkthrough is in [quickstart.md](./quickstart.md).
