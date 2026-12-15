# Contract: Plugin CLI commands

The binary's command tree gains three commands. Exit codes match the existing CLI: success, validation, or internal.

## Handshake (unchanged)

| Invocation | Stdout |
| ---------- | ------ |
| no arguments | `PORT=<n>\n` only |
| `--port <n>` | `PORT=<n>\n` only |
| `serve` and `serve --port <n>` | `PORT=<n>\n` only |

Agent flags (`--help`, `--version`, `--dry-run`, `--format`, `--yes`, `--idempotency-key`) still take the CLI path.
`serve` combined with those flags previews the port and does not print a manifest.

## `manifest`

```text
<plugin> manifest [--template <path>] [--output <path>]
  [--author <name>] [--description <text>]
  [--installation-method binary|container|script|package]
  [--license <spdx>] [--homepage <url>] [--repository <url>]
  [--download-url <url>] [--format json|yaml|human]
```

| Condition | Result |
| --------- | ------ |
| Supplements complete and the document passes manifest rules | Exit success. Stdout is the canonical document when `--output` is omitted. `--output` creates that file and leaves stdout empty. |
| `.json` output, or format `json` or empty | Canonical JSON |
| `.yaml` or `.yml` output, or format `yaml`, `yml`, or `human` | Canonical YAML |
| Format and output extension disagree | Validation error, no file |
| Missing author, description, or installation method | Validation error names the field, no file |
| Empty providers, bad spec version, unknown capability, schema failure | Validation error, no file |
| Plugin info is not configured | Validation error, stdout has no `PORT=` |

Binary-owned fields always overwrite the template. See [data-model.md](../data-model.md).

## `info`

```text
<plugin> info [--format json|human]
```

JSON (the default) is an agent envelope whose data is:

```json
{
  "name": "example-plugin",
  "version": "v1.2.3",
  "spec_version": "v0.8.1",
  "providers": ["custom"],
  "capabilities": ["projected_costs"],
  "settings": [
    {
      "key": "api_token",
      "type": "string",
      "required": true,
      "secret": true,
      "env": "API_TOKEN",
      "description": "API token"
    }
  ]
}
```

`version` and `spec_version` here are the raw reported strings, including a leading `v`. The manifest command is what
normalizes them.

`format=human` prints the same fields as lines. A secret setting has no default line. The environment is not read.

Any other format is a validation error.

## `validate-config`

```text
<plugin> validate-config [--format json|human]
```

Success data:

```json
{"ok": true, "checked": 2}
```

Failure is a validation error. Each problem is `setting "<key>": <rule> (env <ENV>)` or `required setting "<key>" (env
<ENV>) is unset`. The value and the default are not part of the text.

A plugin with no settings succeeds with `checked` 0.

## Errors

Stderr is the existing structured CLI error. These commands do not write plugin logs.
