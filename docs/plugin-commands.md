# Plugin commands

`pluginsdk.Run` adds the `manifest`, `info`, and `validate-config` subcommands to a plugin binary, and any
[optional commands](#optional-commands) the plugin supports, such as `refresh-data`. A launch with no
arguments, with `--port`, or with `serve` and no agent flags still prints only `PORT=<n>` on stdout.

`manifest` writes a canonical manifest. `info` prints the same plugin info a host would see.
`validate-config` checks advertised settings against the process environment. `refresh-data` downloads
or refreshes local plugin data without starting the gRPC server.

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
omits `default_value`. The command does not read the environment. `commands` lists the
[optional commands](#optional-commands) the plugin supports, and is an empty list when it has none.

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

## Optional commands

A plugin opts in to a command by adding it to `ServeConfig.Commands`:

```go
Commands: map[pluginsdk.Command]pluginsdk.CommandFunc{
    pluginsdk.CommandRefreshData: refreshData, // func(ctx context.Context) error
},
```

The keys are a fixed set, so a host knows what each command means for every plugin. An unknown key or a
nil function makes every launch exit `2` with a `validation_error`. A command the plugin does not add
returns an unknown-command error. Hosts read the `commands` list from `info`.

Every optional command follows these rules:

- Exit `0` means it succeeded. Any other exit code means it failed.
- Progress goes to stderr. The SDK does not print `PORT=` for these commands, and the function must not
  print it either, because hosts read it as "command not supported".
- `SIGINT` and `SIGTERM` cancel the function's context. The command then exits non-zero, even if the
  function returns no error. A second signal ends a function that ignores its context.
- Extra arguments are an error, and the function does not run.
- `--dry-run` prints the planned action as an agent envelope and does not call the function.
- A function that returns an `*ax.Error` keeps its error code, exit code, and hints, such as an
  `actionable_fix` that tells the user to log in. Any other error is `internal_error` with exit code `1`.

| Command | Key | Purpose |
| --- | --- | --- |
| `refresh-data` | `CommandRefreshData` | Download or refresh local plugin data |

### refresh-data

```text
<plugin> refresh-data [--dry-run]
```

Exit `0` means the data is ready to use. The function should keep the previous data when it fails.

The first download (init) is a refresh with nothing on disk yet, so one command covers both init
and later refreshes.

## Init contract and `ExitDataMissing`

Plugins that need local data before serving should set `ServeConfig.PrepareServe` instead of loading
data in their constructor. `Serve` calls `PrepareServe` before binding a listener or printing
`PORT=<n>`. Non-serving commands (`info`, `manifest`, `validate-config`, `refresh-data`, and `dry-run`)
skip it so they work when data is missing.

If data is missing, `PrepareServe` returns `pluginsdk.ErrDataMissing` (directly or wrapped). `Run`
writes nothing to stdout, writes the error to stderr, and exits with `pluginsdk.ExitDataMissing` (`10`).
This code is distinct from `ax-go`'s built-in exit codes (`0`..`4`) and is still a non-zero failure for
hosts that do not recognize it. A plugin that returns `ErrDataMissing` should also support
`refresh-data`, because that is what the host runs next.

Any other error exits `1` as `internal_error`, except that an `*ax.Error` keeps its error code, exit code,
and hints. If a signal arrives while `PrepareServe` runs, no `PORT=` line is printed. An error caused
by that cancellation is a clean shutdown and exits `0`, even when it is an `*ax.Error`. `ErrDataMissing`
still exits `10`.

A host handles init as follows:

1. Start the plugin as usual.
2. If it exits with code `10`, decide whether to initialize (interactive hosts prompt the user;
   non-interactive hosts report the failure and the `<plugin> refresh-data` command).
3. Run `<plugin> refresh-data`.
4. When it exits `0`, start the plugin again.

A plugin whose data is old but usable starts normally. Old data is a reason to refresh, not to init.

## Older plugins

Plugins that call `pluginsdk.Serve` directly instead of `pluginsdk.Run` ignore subcommand arguments and
start serving, printing `PORT=<n>`. Hosts invoking `info` or `refresh-data` on unknown binaries must
enforce a time limit and treat `PORT=` output as "command not supported".

## Limits

These commands do not compare the `Name` RPC with the name in plugin info. They do not evaluate a
template's configuration schema. Comparing the written spec version with the binary for conformance is a
separate check.
