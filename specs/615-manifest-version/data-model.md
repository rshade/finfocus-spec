# Data Model: Manifest Spec Version Matches Plugin Info

No new messages. The check reads fields that already exist.

## Suite configuration

- `ManifestSpecVersion` (string). Empty means the check is not registered. A non-empty value is the
  manifest's `specification.spec_version`, in either accepted spelling.

## Plugin-info snapshot

- `infoSpecVersion` (string). Copied from `GetPluginInfoResponse.spec_version` when that call
  succeeds. Unset when the call is unimplemented or fails.

## Comparison

- Input: manifest spelling, reported spelling.
- Rule: strip one leading `v` from each; the remainders must be equal and non-empty.
- Failure: `ErrSpecVersionMismatch`, text quotes the original strings.

## Helper input

- `*pbc.PluginManifest`, the value `LoadManifest` returns.
- Compared field: `specification.spec_version`. Nil manifest or missing specification is a mismatch
  against `pluginsdk.SpecVersion`.
