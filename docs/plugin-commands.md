# Plugin commands

`pluginsdk.Run` adds three subcommands to a plugin binary. A launch with no arguments, with `--port`, or
with `serve` and no agent flags still prints only `PORT=<n>` on stdout.

`manifest` writes a canonical manifest. `info` prints the same plugin info a host would see.
`validate-config` checks advertised settings against the process environment.

Author, description, and installation method are never invented. Supply them with flags, a template, or
these metadata keys on plugin info:

| Key | Manifest field |
| --- | -------------- |
| `manifest_author` | `metadata.author` |
| `manifest_description` | `metadata.description` |
| `manifest_installation_method` | `installation.installation_method` |
| `manifest_download_url` | `installation.download_url` |
| `manifest_license` | `metadata.license` |
| `manifest_homepage` | `metadata.homepage` |
| `manifest_repository` | `metadata.repository` |

A flag wins, then the template, then the metadata key. License, homepage, repository, and download URL
are optional. Installation method accepts `binary`, `container`, `script`, `package`, or the full enum
name such as `INSTALLATION_METHOD_BINARY`.

## manifest

```text
<plugin> manifest [--template <path>] [--output <path>]
  [--author <name>] [--description <text>]
  [--installation-method binary|container|script|package]
  [--license <spdx>] [--homepage <url>] [--repository <url>]
  [--download-url <url>] [--format json|yaml|human]
```

Stdout is the canonical document when `--output` is omitted. `.json`, or format `json`, selects JSON.
`.yaml`, `.yml`, or format `yaml`, `yml`, or `human`, selects YAML. When the format and the output
extension disagree, the command fails and does not create the file.

The binary always overwrites name, version, spec version, providers, capabilities, and the cost-service
method list. One leading `v` or `V` is removed from version and spec version. Spec version must then be
`major.minor.patch`. A prerelease is kept on the plugin version and rejected on the spec version. `info`
prints the original strings, including the leading `v`.

An empty provider list fails. The command does not add `custom` for you.

Resource types on plugin info replace the template's types for the providers the binary still lists.
A non-empty billing-mode list on plugin info replaces the template's modes, and a non-empty region
list replaces the template's regions. A list the binary omits is kept from the template. An empty
resource map means the binary has no hint, so the template's resource section is kept.

`BatchCost` is always listed as a method, because the server implements a fallback. The `batch_cost`
capability is present only when the plugin implements the handler or advertises it. `ResolveResourceTypes`
is listed when the plugin implements it or when a type registry is configured. An explicit capability list
replaces discovery, including the resource-type capability a registry would otherwise add.

These parts of a template are kept: keywords, timestamps, security, configuration, checksum, install
script, service port, and health-check path. Do not put secrets in a template. The command does not scrub
one, and it does not copy settings or secret defaults into the manifest.

## info

```text
<plugin> info [--format json|human]
```

JSON is the default and is an agent envelope. `human` prints the same fields as lines. A secret setting
omits `default_value`. The command does not read the environment.

## validate-config

```text
<plugin> validate-config [--format json|human]
```

Each advertised setting is checked. An empty variable is unset. A non-empty default, including a secret
default, satisfies `required` and is not printed. A present value must match the setting type. A failure
looks like `setting "<key>": <rule> (env <ENV>)` or `required setting "<key>" (env <ENV>) is unset`. The
value and the default are not part of the text.

Success JSON is `{"ok": true, "checked": N}`. A plugin with no settings succeeds with `checked` 0.

A `PluginInfo` set on the serve config is checked before the command reads plugin info, so a bad static
setting reports the rule without the value. A `PluginInfoProvider` that returns an invalid list gets
`plugin settings are invalid` instead of that detailed rule. Either way the value is not printed.

## Limits

These commands do not compare the `Name` RPC with the name in plugin info. They do not evaluate a
template's configuration schema. Comparing the written spec version with the binary for conformance is a
separate check.
