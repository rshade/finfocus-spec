# Data Model: Plugin manifest, info, and config commands

No new proto messages. The commands assemble existing ones.

## Reported plugin info

Source: `GetPluginInfo` on a server built like `Serve`.

| Field | Role in this feature |
| ----- | -------------------- |
| name | Manifest `metadata.name`. Not rewritten to fit the schema. |
| version | Manifest `metadata.version` after one leading `v`/`V` is removed. |
| spec_version | Manifest `specification.spec_version` after the same prefix rule. Must be major.minor.patch. |
| providers | Manifest `specification.supported_providers`. Empty fails the manifest command. |
| capabilities | Manifest `specification.capabilities` via `ManifestCapabilityName`, and the info list. |
| settings | Info output and validate-config. Not copied into the manifest. |
| supported_resources | When non-empty, authoritative resource types. Billing modes and regions are not on this report. |
| metadata | Read only for the supplemental keys below. Not copied as a bag into the manifest. |

## Manifest supplements

| Input | Manifest field | Required |
| ----- | -------------- | -------- |
| `--author`, else template, else `manifest_author` | `metadata.author` | yes |
| `--description`, else template, else `manifest_description` | `metadata.description` | yes |
| `--installation-method`, else template, else `manifest_installation_method` | `installation.installation_method` | yes |
| `--download-url`, else template, else `manifest_download_url` | `installation.download_url` | no |
| `--license`, else template, else `manifest_license` | `metadata.license` | no |
| `--homepage`, else template, else `manifest_homepage` | `metadata.homepage` | no |
| `--repository`, else template, else `manifest_repository` | `metadata.repository` | no |

Precedence for each row is flag, then template, then metadata key. An empty string does not count.

Installation method values: `binary`, `container`, `script`, `package`. The full enum name (`INSTALLATION_METHOD_BINARY`
and its siblings) is accepted and stored as the short schema value.

## Template

A YAML or JSON manifest read by `LoadManifest`. Binary-owned fields on it are discarded. These parts are kept when the
binary does not replace them: keywords, timestamps, security, configuration, checksum and install-script fields, service
port, health-check path, and resource billing modes and regions for providers that remain.

## Info setting view

| Field | When present |
| ----- | ------------ |
| key, type, required, secret, env | always |
| description | when non-empty |
| enum_values | when the setting has them |
| default_value | when non-empty and `secret` is false |

## Config check result

Success: a count of settings examined. Failure: one problem per setting, with key, env name, and rule, and without the
value or the default.

## State

None. Each command reads the process and exits. The only write is the optional manifest path, and only after validation
succeeds.
