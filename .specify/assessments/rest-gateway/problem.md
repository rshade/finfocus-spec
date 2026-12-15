# Problem Definition: JSON hosts cannot reach every service or send call headers

- **Slug**: rest-gateway
- **Created**: 2026-12-14
- **Inputs used**: intake.md, research.md

## Problem Statement

A host that calls a FinFocus plugin through the JSON gateway can use only four
services, even though the TypeScript client already wraps all twelve. The same
host cannot attach the per-request credential headers or the trace id that the
Go SDK already defines, so a TypeScript caller cannot follow the published
call-header contract.

## Affected Users & Stakeholders

- **Users**: plugin hosts that expose or consume the JSON gateway
- **Users**: TypeScript callers that must pass a per-request secret or a trace id
- **Stakeholders**: SDK maintainers, who need one header contract across Go and TypeScript

## Goals

- Every finfocus.v1 service that has a TypeScript client is reachable through the
  JSON gateway when the host configures that client
- A TypeScript caller can build, send, and read credential and trace headers that
  follow the existing Go rules
- Secrets and rejected trace ids do not appear in errors, logs, or string forms

## Non-Goals

- Changing protobuf, regenerating bindings, or changing Go header behavior
- Turning credential forwarding on for every gateway
- Adding the credential prefix to the default CORS allow-list
- Carrying these headers from a browser
- Computing, storing, or logging secret values

## Success Metrics

- Each of the eight previously missing services accepts an empty JSON body when
  its client is configured, and answers not found when it is not
  (baseline: those routes answer not found today)
- A valid credential set and a valid trace id leave a Node client as the published
  headers, and a malformed set is refused without quoting the secret
  (baseline: TypeScript has no helper)

## Cost of Inaction

JSON hosts keep using a side channel for eight services, and TypeScript callers
keep inventing their own header format or omitting the headers the Go contract
requires.

## Open Questions

- None. The first-glance questions in intake are resolved in research.md.
