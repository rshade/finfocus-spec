# Feature Specification: Plugin manifest, info, and config commands

**Feature Branch**: `619-plugin-commands`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Add manifest, info, and validate-config subcommands to pluginsdk.Run. Emit a canonical
manifest from reported plugin info, print discovered capabilities and settings, and validate plugin configuration. Keep
the port handshake intact. Prevent manifest and binary drift alongside #726. Keep author and installation metadata
explicit. Do not leak sensitive settings. Closes #737."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Emit a manifest from the binary (Priority: P1)

A plugin author runs the plugin binary and receives a manifest document whose name, version, spec version, providers,
capabilities, and advertised resource types are the ones the binary itself reports. The author supplies the author name,
the description, and the installation method, because the binary does not know them.

**Why this priority**: This is the drift the feature exists to stop. Without it, the other commands are conveniences.

**Independent Test**: Run the manifest command with an author, a description, and an installation method. The document
validates as a plugin manifest, its spec version is the binary's spec version with one leading "v" removed, and a
template's copy of those binary-owned fields does not survive.

**Acceptance Scenarios**:

1. **Given** a plugin that reports a name, a version, a spec version, and at least one provider, **When** the author
   runs the manifest command with an author, a description of at least 10 characters, and an installation method,
   **Then** the command writes a canonical manifest and exits successfully.
2. **Given** the same plugin and a template that names a different spec version, name, and version, **When** the author
   runs the manifest command with that template, **Then** the written manifest uses the binary's name, version, and spec
   version and keeps the template's author when the author did not pass one.
3. **Given** a plugin with no author, description, or installation method anywhere, **When** the author runs the
   manifest command, **Then** the command fails, names each missing field, and does not write a manifest file.
4. **Given** a plugin that advertises no resource-type hint, **When** the template lists resource types, **Then** those
   template resource types remain. **Given** the plugin does advertise resource types, **Then** those replace the
   template's resource types for the same providers, while billing modes and regions from the template are kept.

---

### User Story 2 - Inspect capabilities and settings (Priority: P2)

An author or operator runs the info command and sees the capabilities and settings the running plugin reports, including
whether each setting is required and whether it is secret.

**Why this priority**: Authors need to see what the binary discovered before they trust a manifest or a host.

**Independent Test**: Run the info command for a plugin with one secret setting and one ordinary setting. The secret's
value and default are absent. The ordinary default is present. The capability list matches what the plugin reports.

**Acceptance Scenarios**:

1. **Given** a plugin that reports capabilities and settings, **When** the author runs the info command, **Then** the
   output names the plugin, its version, its spec version, its providers, its capabilities, and each setting's key,
   type, environment name, required flag, and secret flag.
2. **Given** a setting marked secret, with a default and with a value in the environment, **When** the author runs the
   info command, **Then** neither the default nor the environment value appears.
3. **Given** a setting that is not secret and has a default, **When** the author runs the info command, **Then** the
   default is shown.

---

### User Story 3 - Check configuration without printing secrets (Priority: P3)

An author runs the validate-config command in the environment the plugin will see. The command reports missing required
settings and values that do not match the declared type. It does not print the values.

**Why this priority**: It depends on the same reported settings as the info command, and it is the safety check for
secrets.

**Independent Test**: Run the command once with a required setting unset and no default, and once with a secret value of
the wrong type. Both fail. Neither output contains the wrong value or a secret default.

**Acceptance Scenarios**:

1. **Given** a required setting with no default and no environment value, **When** the author runs validate-config,
   **Then** the command fails and names the setting key and the environment name.
2. **Given** a required setting with a non-empty default and no environment value, **When** the author runs
   validate-config, **Then** the command succeeds and does not print the default.
3. **Given** an environment value that does not match the setting's type, **When** the author runs validate-config,
   **Then** the command fails, names the setting and the type rule, and does not include the value.
4. **Given** a plugin that advertises no settings, **When** the author runs validate-config, **Then** the command
   succeeds and reports that it checked zero settings.

---

### Edge Cases

- No arguments, `--port`, and `serve` without agent flags still print only `PORT=<n>` on stdout and do not print a
  manifest.
- `serve` with agent flags still previews the port and does not bind solely because a new command exists.
- A plugin with no plugin info fails every new command with a validation error and does not print a port line.
- A spec version that is not major.minor.patch after removing one leading "v" fails the manifest command. The extra
  suffix is not stripped.
- An unknown installation method fails the manifest command. Accepted methods are binary, container, script, and
  package.
- A provider list that is empty fails the manifest command. The command does not invent a provider.
- Explicit capabilities replace discovered ones, matching the info the binary already reports.
- A template's configuration block is kept as the author wrote it. The command does not add setting values to that
  block.
- Declared settings that fail the existing settings rules fail the command without quoting a default, a description, or
  an enum value.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The plugin binary MUST offer `manifest`, `info`, and `validate-config` in addition to the existing serve
  and dry-run commands.
- **FR-002**: Invocations with no arguments, with `--port`, or with `serve` and no agent flags MUST keep today's stdout
  handshake: a single `PORT=<n>` line and no manifest, info, or error document on stdout.
- **FR-003**: `manifest` MUST build the manifest from the plugin info the binary reports, using a dynamic provider when
  the plugin has one and the configured info otherwise.
- **FR-004**: `manifest` MUST set name, version, spec version, providers, capabilities, and the cost-service method list
  from the binary. A template or flag MUST NOT override those fields.
- **FR-005**: Version and spec version written to the manifest MUST drop one leading "v" or "V" and otherwise keep the
  binary's text. Spec version MUST be major.minor.patch with no prerelease and no build metadata.
- **FR-006**: Author, description, and installation method MUST come from the command flags, otherwise from the
  template, otherwise from the supplemental metadata keys `manifest_author`, `manifest_description`, and
  `manifest_installation_method`. The command MUST fail when any of the three is missing. It MUST NOT invent them.
- **FR-007**: Optional license, homepage, repository, and download URL MUST follow flag, then template, then metadata
  (`--license`, `--homepage`, `--repository`, `--download-url`; keys `manifest_license`, `manifest_homepage`,
  `manifest_repository`, `manifest_download_url`).
- **FR-008**: When the binary advertises resource types, those types MUST replace the template's resource types. Billing
  modes and regions that exist only on the template MUST be kept for providers the binary still lists. When the binary
  advertises no resource-type hint, the template's resource types MUST be left as written.
- **FR-009**: The manifest command MUST refuse to write a document that fails the existing manifest rules. Stdout, when
  no output path is given, MUST be the canonical document itself. An output path MUST be a `.json`, `.yaml`, or `.yml`
  file in that same canonical form.
- **FR-010**: `info` MUST print the reported name, version, spec version, providers, capabilities, and settings. Secret
  settings MUST omit `default_value`. The command MUST NOT read the environment in order to display a value.
- **FR-011**: `validate-config` MUST check each reported setting against the process environment. An empty value counts
  as unset. A non-empty default satisfies a required setting. A present value MUST match the setting's type. Failures
  MUST name the key, the environment name, and the rule, and MUST NOT include the value or the default.
- **FR-012**: Failures of these commands MUST be structured errors on stderr and MUST NOT write `PORT=` to stdout.
- **FR-013**: The capability list and the method list MUST follow the binary. Cost-service methods the SDK always serves
  are listed. Optional methods are listed only when the plugin implements that behavior or, for resource-type
  resolution, when a type registry is configured. Capabilities stay the list plugin info reports, including the rule
  that an explicit list replaces discovery.

### Key Entities

- **Reported plugin info**: The name, version, spec version, providers, capabilities, settings, and resource hints the
  running plugin would return to a host.
- **Manifest supplements**: Author, description, installation method, and the optional license, homepage, repository,
  and download URL. They are explicit author input.
- **Advertised setting**: A key, a type, a required flag, a secret flag, an environment name, an optional default, and
  optional enum values. Secret means the value and the default are display-forbidden.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An author with the three explicit identity fields can produce a manifest that passes the published
  manifest rules on the first successful run.
- **SC-002**: In a manifest produced from a template, the binary's name, version, and spec version differ from the
  template whenever the template disagreed, in 100% of such runs.
- **SC-003**: Across info and validate-config output, a secret default and a secret environment value appear zero times.
- **SC-004**: A no-argument or port-only launch still produces stdout that matches a single port line, with no JSON
  object.
- **SC-005**: A missing author, description, or installation method is named in the error, and no manifest file is
  created.

## Assumptions

- Clarification was not required. The assessment decision records a go, and the issue text plus the existing manifest
  and settings rules fix the behavior above.
- "Canonical" means the document the current manifest writer already emits and the current manifest rules already
  accept.
- Configuration means the advertised settings in the process environment, not a free-form configuration schema stored on
  a manifest.
- Comparing a manifest spec version with the binary for conformance is issue #726 and is not part of this feature. This
  feature makes the written spec version the binary's spec version, normalized as FR-005 describes.
- A template may contain a configuration section. Authors must not put secrets in that section. The commands do not try
  to find secrets in free-form template text.
- The conformance suite stays unchanged. The SDK README CLI table names `manifest`, `info`, and `validate-config`.
