# Idea Intake: Plugin manifest, info, and config commands

- **Slug**: plugin-commands
- **Created**: 2026-12-14
- **Source**: pasted text (GitHub issue #737, already claimed; spec number 619 reserved)
- **Type**: improvement

## Idea (as captured)

> feat(pluginsdk): add manifest, info, and validate-config subcommands to pluginsdk.Run
>
> Extend the `ax-go` CLI in `pluginsdk.Run` with built-in subcommands:
>
> - `manifest`: emit canonical `plugin.manifest.yaml`/JSON directly from `PluginInfo`.
> - `info`: print discovered capabilities and settings.
> - `validate-config`: validate plugin configuration.
> - Keep stdout handshake (`PORT=<n>`) intact for serve/no-args mode and prevent manifest↔binary drift alongside `#726`.
>
> Boundary check (`CONTEXT.md`): OK — stateless plugin-creator CLI DX.
> Additional notes: Work in Go CLI-specific files, no conformance.go edits or changes to shared SDK README.
> Keep author and installation metadata explicit via template or supplemental metadata.
> Do not leak sensitive settings. Use local sources and native file editing tools.

## Restated

Plugin authors want the plugin binary itself to print a schema-valid manifest, its discovered capabilities and settings,
and a configuration check, without changing the host's port handshake.

## Origin & Context

- **Raised by**: issue #737, listed under Proposed Features in `ROADMAP.md` as effort small
- **Trigger**: plugin manifests are written by hand beside the binary, so name, version, spec version, providers, and
  capabilities can drift from what the binary reports. Issue #726 asks for a later check that the manifest spec version
  matches the binary. The current CLI (`sdk/go/pluginsdk/cli.go`) already has `serve` and `dry-run`.

## First-Glance Unknowns

- [NEEDS CLARIFICATION: which fields a manifest requires that PluginInfo does not carry (author, description,
  installation)]
- [NEEDS CLARIFICATION: what "validate plugin configuration" checks, given settings are environment variables]
- [NEEDS CLARIFICATION: how secret settings stay out of command output]
