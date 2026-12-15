# Contract: plugin-info comments

No fields are added or renumbered. `make generate` copies these comments into the Go and TypeScript bindings.

`supported_resources` (field 8):

- Optional `billing_modes` and `regions` are allow-lists.
- Empty list, missing key, or missing map: no hint for that dimension or cloud.
- Skip only when the cloud is present and the kind misses, or a named region is absent from a non-empty region list, or
  a supplied billing mode is absent from a non-empty mode list.
- An omitted region or an omitted billing mode does not skip.
- `Supports` stays the authority.
- Billing modes are manifest modes, exact, unique. Regions are 2 to 30 characters, exact, case-sensitive, unique, at
  most 1024. No patterns.
- The list is not copied into metadata.

`supported_lifecycle` (field 9) and `supported_vulnerabilities` (field 10):

- Resource-type rules match `supported_resources`.
- `billing_modes` and `regions` must be empty.
- Keys on those maps still need not appear in `providers`.
