# Problem Definition: Plugin manifest and binary drift

- **Slug**: plugin-commands
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A plugin author who ships a manifest next to a binary has to copy the binary's identity, spec version, providers,
capabilities, and resource hints by hand. Those copies drift. The same author cannot ask the binary what it discovered
or whether the configuration it will actually read is present, and a careless print of that configuration can expose
secret settings.

## Affected Users & Stakeholders

- **Users**: plugin authors — they maintain the manifest, the capability list, and the settings their process reads
- **Stakeholders**: host operators — they trust the manifest and GetPluginInfo to describe the same binary, and they
  must not see secret setting values
- **Stakeholders**: spec maintainers — issue #726 depends on a manifest whose spec version can be compared with the
  binary

## Goals

- An author can produce a manifest whose identity, spec version, providers, capabilities, and advertised resource types
  come from the binary's own plugin info
- An author can read discovered capabilities and declared settings from the binary
- An author can check that required settings are present and well typed in the process environment
- Secret setting values and secret defaults never appear in command output
- Host launches that pass no arguments, `--port`, or `serve` still announce only the port

## Non-Goals

- Editing the conformance suite or adding the #726 check
- Changing the manifest schema, the proto, or the shared SDK README
- Inventing author, description, or installation method
- Evaluating an arbitrary configuration-schema document
- Reading or printing live secret values

## Success Metrics

- A generated manifest passes the existing manifest rules when the author supplies the fields the binary does not know
  (baseline: authors copy those fields by hand)
- Command output for a secret setting contains the key, the type, the environment name, and the secret flag, and omits
  the value and the default (baseline: no command prints settings today)
- A no-argument launch still prints a single `PORT=<n>` line (baseline: current handshake tests)

## Cost of Inaction

Manifests keep drifting from the binaries they describe. #726 would then fail closed on hand-written files, or hosts
would keep trusting a document the binary never produced. Authors keep discovering missing environment variables only
after a host has started the process. A later debug print is the likely place a secret leaks.

## Open Questions

- None. Research settled the source of author and installation metadata (explicit template or supplemental metadata,
  never invented) and the meaning of configuration (advertised settings against the process environment).
