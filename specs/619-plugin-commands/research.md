# Research: Plugin manifest, info, and config commands

## Decision: Read plugin info through the server path

**Decision**: Build a `Server` with `NewServerWithOptions`, apply `setTypeRegistry` the way `Serve` does, and call
`GetPluginInfo`. Use a nop logger.

**Rationale**: That is the report a host already sees, including provider precedence, inferred capabilities, and
settings rejection. A second copy of those rules would drift.

**Alternatives considered**: Reading `ServeConfig.PluginInfo` fields directly. Rejected because a `PluginInfoProvider`
would be ignored, which is the drift this feature is meant to prevent.

## Decision: Canonical bytes, not an agent envelope

**Decision**: `manifest` writes `MarshalManifestJSON` or `MarshalManifestYAML` to stdout or to `--output`. It validates
the JSON form with `registry.ValidatePluginManifest` plus a strict spec-version pattern before any write.

**Rationale**: A redirected stdout must be a file the schema accepts. `dry-run` uses an envelope because its payload is
not a file format. The manifest is a file format.

**Alternatives considered**: Wrapping the manifest in an ax envelope. Rejected because the wrapper would fail schema
validation.

## Decision: Supplements are explicit

**Decision**: Flags win, then the template, then metadata keys `manifest_author`, `manifest_description`,
`manifest_installation_method`, and the optional `manifest_license`, `manifest_homepage`, `manifest_repository`, and
`manifest_download_url`. License, homepage, and repository have the same flags as download URL: `--license`,
`--homepage`, and `--repository`. Missing author, description, or installation method is a validation error. Nothing is
invented.

**Rationale**: The schema requires those fields and `PluginInfo` does not have them. The issue says to keep them
explicit.

**Alternatives considered**: Defaulting author to the plugin name, description to a sentence, and installation to
`binary`. Rejected because that hides missing author input inside a valid-looking manifest.

## Decision: Strip one leading v

**Decision**: `v1.2.3` and `V1.2.3` become `1.2.3`. Spec version must then match `MAJOR.MINOR.PATCH` with no prerelease.
A prerelease is an error, not something the command strips.

**Rationale**: `SpecVersion` is `v0.8.1`. The schema rejects the prefix. Stripping the suffix would make the manifest
disagree with the binary.

**Alternatives considered**: Writing the raw `v0.8.1` and skipping schema validation. Rejected because the command would
emit a document the schema refuses.

## Decision: Resource hints

**Decision**: A non-empty `supported_resources` map from plugin info replaces resource types and drops providers the
binary does not list. Template billing modes and regions are copied onto providers that remain. An empty map leaves the
template's resource section unchanged.

**Rationale**: An empty map means "no hint" in the existing supported-resources contract, not "supports nothing".

**Alternatives considered**: Always clearing template resources. Rejected because a cost plugin that has not advertised
hints would lose author-maintained type lists.

## Decision: validate-config checks the environment

**Decision**: For each advertised setting, an empty or missing environment variable is unset. A non-empty default
satisfies `required`. A present value must match the type rule already used for defaults. Errors name the key, the env
name, and the rule. They omit the value and the default. `CheckPluginSettingValue` lives next to
`ValidatePluginSettings`.

**Rationale**: Settings are defined as environment values the host injects. The type rule already exists and already
refuses to quote the value.

**Alternatives considered**: Evaluating `ConfigurationSpec.schema` from the template. Rejected as a second product the
issue does not require, and as a place secret examples would be re-printed.

## Decision: Secrets

**Decision**: Info omits `default_value` when `secret` is set and never reads the environment for display. The manifest
builder does not copy settings into the document. Validate-config does not interpolate values into errors. These
commands use a nop logger so a server-side settings error is not logged with its rule text beside the CLI error.

**Rationale**: The settings contract says hosts must not display secret values. The CLI is acting as that display.

**Alternatives considered**: Showing secret defaults because the author typed them into `PluginInfo`. Rejected. The flag
exists so defaults of secrets stay off screens and out of manifests.

## Decision: Methods versus capabilities

**Decision**: Capabilities are whatever `GetPluginInfo` returns. Methods are the `CostSourceService` names the server
actually implements: the always-on set (including `BatchCost`, which has a fallback), plus optional RPCs the plugin
implements, plus `ResolveResourceTypes` when a type registry is configured. A test fails if a new cost-service RPC is
absent from that decision table.

**Rationale**: The schema's method enum is the cost service only. Other services are represented by capabilities.
Listing `BatchCost` for every plugin matches the server, not the optional capability.

**Alternatives considered**: Listing only methods whose capability is advertised. Rejected because `BatchCost` and
`Supports` are served without a matching extra capability on a minimal plugin.
