# Data Model: Region and billing-mode pre-filters

No new messages or field numbers. `GetPluginInfoResponse.supported_resources` (field 8) keeps `ProviderResources`.

## Pricing entry (`supported_resources`)

| Field | Rule when set | When empty |
| ----- | ------------- | ---------- |
| `resource_types` | Unchanged: 1 to 1024 unique patterns | Invalid (at least one kind) |
| `billing_modes` | Manifest billing modes, unique, at most one of each (38) | No billing-mode hint |
| `regions` | 2 to 30 characters, unique, at most 1024 | No region hint |

Match is exact and case-sensitive. Patterns apply only to `resource_types`.

## Source entries

`supported_lifecycle` and `supported_vulnerabilities` keep today's rule: any `billing_modes` or `regions` entry is `must
be empty`.

## Skip decision

Ask the plugin (do not skip) unless the map has the cloud key and any line below is true:

| Request | List | Result |
| ------- | ---- | ------ |
| Any kind | No pattern matches | Skip |
| Region omitted | Any | Do not skip for region |
| Region set | Empty | Do not skip for region |
| Region set | Non-empty and absent | Skip |
| Billing mode omitted | Any | Do not skip for mode |
| Billing mode set | Empty | Do not skip for mode |
| Billing mode set | Non-empty and absent | Skip |

A missing map or a missing key never skips. The type-only helper evaluates only the kind line.

## Conformance inputs

| Input | Default | Effect |
| ----- | ------- | ------ |
| Sample region | The sample resource's region | Judged when both the sample and the list name one |
| Billing-mode hint | Empty | Judged only when the suite sets one |
