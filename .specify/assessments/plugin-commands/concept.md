# Concept: Plugin manifest, info, and config commands

- **Slug**: plugin-commands
- **Created**: 2026-12-14
- **Recommended option**: Built-in binary commands

## Options

### Option A — Built-in binary commands

- **Sketch**: The plugin binary gains three commands. One writes a canonical manifest whose binary-owned fields are
  taken from the info the process would report, with author and installation supplied by the author. One prints
  capabilities and settings with secrets redacted. One checks the process environment against those settings and reports
  problems without values. The port handshake is unchanged.
- **Appetite**: small
- **Trade-offs**: Authors get one binary that is the source of the manifest. The command must refuse to invent author
  and installation fields, so the first run is not a one-flag operation. Method lists and capability lists will not
  match one-for-one where the SDK serves a fallback RPC.
- **Rabbit holes**: Generating every optional manifest section, implementing the #726 conformance check, or validating
  free-form configuration schemas.

### Option B — A separate generator flag file

- **Sketch**: Authors keep a hand-written manifest and run a repository tool that diffs it against a built plugin. The
  binary itself grows no commands.
- **Appetite**: small
- **Trade-offs**: No CLI surface to get wrong, and no handshake risk. Authors still maintain two artifacts, and the
  check runs outside the binary a host will execute. It does not print settings or validate configuration.
- **Rabbit holes**: Teaching the external tool how to execute every plugin's handshake just to call GetPluginInfo.

### Option C — Do nothing

- **Sketch**: Leave manifest authoring as a hand edit. Wait for #726 to fail when the copies diverge.
- **Appetite**: small
- **Trade-offs**: No new code. Drift stays invisible until a later check, and that check still needs a manifest someone
  wrote by hand. Secret-safe inspection does not appear.
- **Rabbit holes**: None.

## Recommendation

Option A. It is the change the issue asks for, it fits the small appetite, and it makes the binary the source of the
fields #726 will compare. Option B leaves configuration and settings inspection unsolved. Option C keeps the drift.

## Out of Scope (for the recommended option)

- The #726 conformance check and any edit to the conformance suite
- Proto, schema, and TypeScript changes
- Shared SDK README edits
- Inventing author, description, or installation method
- Checking a free-form configuration schema
- Printing secret values or secret defaults

## Assumptions to Validate

- Canonical manifest bytes are the command's stdout (or the output file), not an agent envelope, so a redirect is a
  valid manifest
- A single leading `v` on the binary's version and spec version is removed so the manifest schema accepts them, and the
  remaining text is otherwise unchanged
- Empty supported-resource hints do not wipe resource types an author put in a template
- A non-empty secret default counts as present for a required setting and is never printed
