# Idea Research: Plugin manifest, info, and config commands

- **Slug**: plugin-commands
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

## Users & Demand

- Plugin authors are the audience. `CONTEXT.md` limits this repository to stateless plugin-creator tooling, and the
  issue's own boundary check says the idea is in bounds. — [source: `CONTEXT.md`, issue #737 as pasted] (confidence:
  high, cited)
- `ROADMAP.md` lists the work as a small proposed feature next to #726 (manifest spec version matches GetPluginInfo). —
  [source: `ROADMAP.md`] (confidence: high, cited)
- No usage metrics or support tickets are in this repository. Demand is the filed issue plus the existing hand-written
  manifests under `examples/plugins/`. — [source: `examples/plugins/`] (confidence: medium, cited)

## Prior Art

- `pluginsdk.Run` already routes no-args, `--port`, and `serve` to a handshake that prints only `PORT=<n>`, and routes
  `dry-run`, `--help`, and `--version` through ax-go. — [source: `sdk/go/pluginsdk/cli.go`,
  `sdk/go/pluginsdk/cli_test.go`] (confidence: high, cited)
- `SaveManifest` / `MarshalManifestJSON` / `MarshalManifestYAML` already write the canonical manifest the schema
  accepts. `LoadManifest` reads a template. — [source: `sdk/go/pluginsdk/manifest.go`] (confidence: high, cited)
- The manifest schema requires `metadata` (name, version, description, author), `specification` (spec_version,
  supported_providers, service_definition), and `installation` (installation_method). PluginInfo carries name, version,
  spec version, providers, capabilities, settings, and supported resources. It does not carry author, description, or
  installation method. — [source: `schemas/plugin_manifest.schema.json`, `sdk/go/pluginsdk/plugin_info.go`] (confidence:
  high, cited)
- Manifest capability strings are `registry.ManifestCapabilityName` (lowercase, no `PLUGIN_CAPABILITY_` prefix). Spec
  595 already says plugins can build `specification.capabilities` from the same values they report through
  GetPluginInfo. — [source: `sdk/go/registry/domain.go`] (confidence: high, cited)
- `GetPluginInfo` is the binary's report: a `PluginInfoProvider` wins, otherwise `ServeConfig.PluginInfo`, and an empty
  capability list is filled from interface discovery. Settings validation refuses to quote defaults. — [source:
  `sdk/go/pluginsdk/sdk.go`, `sdk/go/testing/plugin_settings.go`] (confidence: high, cited)
- Spec version on the binary is `v0.8.1` (leading v). The manifest schema's `spec_version` and `version` patterns do not
  allow that prefix. Examples store `1.0.0` and `0.1.0`. — [source: `sdk/go/pluginsdk/version.go`,
  `schemas/plugin_manifest.schema.json`, `examples/plugins/minimal-plugin.json`] (confidence: high, cited)
- Issue #726 is a separate small conformance check. It is not implemented here, and the issue boundary forbids
  `conformance.go` edits. — [source: `ROADMAP.md`, issue #737 boundary] (confidence: high, cited)

## Market & Context

- Today an author copies identity fields into `plugin.manifest.yaml` by hand. The cost of doing nothing is the drift
  #726 exists to detect. — [source: `ROADMAP.md`, `examples/plugins/README.md`] (confidence: high, cited)
- Hosts already inject each setting under its `env` name and must not display secret values. A config check that prints
  those values would break that contract. — [source: `proto/finfocus/v1/costsource.proto` `PluginSetting`] (confidence:
  high, cited)

## Data & Constraints

- No proto change is required. The commands read types that already exist. — [source: issue boundary and the proto
  messages above] (confidence: high, cited)
- Handshake stdout must stay `PORT=<n>` only. New subcommands must take the CLI path, which `isCLIInvocation` already
  does for any positional other than `serve`. — [source: `sdk/go/pluginsdk/cli.go`] (confidence: high, cited)
- Shared SDK README and `conformance.go` are out of scope for this issue. — [source: issue #737 boundary] (confidence:
  high, cited)
- `registry.ValidatePluginManifest` checks structure and semver, and its spec-version check allows a prerelease. The
  JSON schema's `spec_version` pattern does not. A canonical emit has to satisfy the schema, not only the Go validator.
  — [source: `sdk/go/registry/validate.go`, `schemas/plugin_manifest.schema.json`] (confidence: high, cited)

## Evidence Against the Idea

- Author, description, and installation method cannot be discovered from the running plugin. A command that invents them
  would create a different kind of drift. The manifest command is useless for a valid file until the author supplies
  those fields. — [source: schema required fields vs `PluginInfo`] (confidence: high, cited)
- `BatchCost` is implemented for every plugin by the SDK fallback, while the `batch_cost` capability is only inferred
  when a custom handler exists. A generated method list and a generated capability list will not be identical, and a
  reader can mistake that for a bug. — [source: `sdk/go/pluginsdk/sdk.go` `BatchCost`, `inferCapabilities`] (confidence:
  high, cited)
- Validating an arbitrary JSON config document against `ConfigurationSpec.schema` would be a second product. Settings
  are environment variables, not that document. — [source: `PluginSetting` comments, `ConfigurationSpec` in
  `registry.proto`] (confidence: medium, cited)

## Gaps & Open Questions

- None that block a decision. The unknowns from intake are answered by the schema, the settings contract, and the "do
  not leak" boundary.

## Sources

- `CONTEXT.md` (local file, not fetched)
- `ROADMAP.md` (local file, not fetched)
- `schemas/plugin_manifest.schema.json` (local file, not fetched)
- `sdk/go/pluginsdk/cli.go` (local file, not fetched)
- `sdk/go/pluginsdk/manifest.go` (local file, not fetched)
- `sdk/go/pluginsdk/plugin_info.go` (local file, not fetched)
- `sdk/go/pluginsdk/sdk.go` (local file, not fetched)
- `sdk/go/registry/domain.go` (local file, not fetched)
- `sdk/go/registry/validate.go` (local file, not fetched)
- `proto/finfocus/v1/costsource.proto` (local file, not fetched)
- `examples/plugins/minimal-plugin.json` (local file, not fetched)
