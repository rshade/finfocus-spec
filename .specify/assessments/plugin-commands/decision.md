# Decision: Plugin manifest, info, and config commands

- **Slug**: plugin-commands
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Hand-written manifests drift from the binary, and secret settings have no safe inspection command. |
| Evidence strength | adequate | The CLI, the manifest writer, the schema, and the settings rules are all in the tree. There is no usage telemetry. |
| Value vs. inaction | strong | Doing nothing leaves the drift #726 would only detect, and leaves configuration failures to process start. |
| Feasibility / appetite | strong | The writer, the info RPC, and the CLI router already exist. The missing piece is three commands. |
| Strategic fit | strong | `CONTEXT.md` accepts stateless plugin-creator CLI work, and the constitution's proto-first rule is untouched because no contract changes. |
| Risk posture | strong | Handshake, secret redaction, and "do not invent author" are explicit. Scope stops at the Go CLI. |

## Verdict & Rationale

Go. The problem is real, the evidence is the current code rather than a guess, and the recommended option fits a small
change that does not alter the protocol. Evidence strength is adequate, not weak: every behavioral claim cites a file in
this repository.

## If go — Handoff to `/speckit-specify`

- **Problem**: Plugin authors cannot make the running binary emit its own manifest, capabilities, settings, or
  configuration check without risking the port handshake or a secret.
- **Chosen approach**: Three built-in commands. Manifest identity comes from reported plugin info. Author and
  installation stay explicit. Info and config checks redact secrets.
- **In scope / out of scope**: In scope are the three commands, their tests, and a short author doc. Out of scope are
  conformance edits, the #726 check, proto and schema changes, the shared SDK README, and free-form configuration
  schemas.
- **Success metrics**: A generated manifest passes the existing manifest rules; secret values are absent from output; a
  no-argument launch still prints only the port.
- **Carried-forward open questions**: None. Clarification is not required.
