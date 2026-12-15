# Problem Definition: Go hosts lack one client for every plugin service

- **Slug**: client-parity
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A Go host that has configured one plugin client still cannot call four cost-source operations or
any of the nine other plugin-served services through that client, and it has no safe page walk for
recommendations, emissions, supplemental datasets, or license entitlements. The TypeScript client
already covers those calls.

## Affected Users & Stakeholders

- **Users**: Go host authors — they reimplement transport setup and page loops, or they skip the
  operations. [source: research.md]
- **Stakeholders**: plugin authors and SDK maintainers — a second, partial client surface drifts
  from the TypeScript package and from the proto contract the host is supposed to call.

## Goals

- One configured Go client can perform every plugin-served call the issue lists.
- Page walks leave the caller's request unchanged, treat tokens as opaque text, and stop when a
  continuation token repeats or when empty tokened pages keep coming.
- Failures keep the plugin status the host already knows how to read.

## Non-Goals

- New RPCs, protobuf fields, or schema changes.
- Wrapping `PluginRegistryService` or `ObservabilityService`.
- Changing `ActualCostIterator`.
- Client-side copies of server validation (batch size, descriptor limits, and the rest).
- A TypeScript behavior change. Go may be stricter where the issue requires a stuck-token guard.

## Success Metrics

- All 15 RPCs named by the issue succeed on one client against one test server.
  (baseline: 4 cost RPCs and 9 services have no `pluginsdk.Client` method)
- A nil request fails before a dial, with `request cannot be nil`. (baseline: older methods already
  do this; the new methods do not exist)
- A walk of two pages returns both pages' items, leaves the caller's page size and token unchanged,
  and forwards an opaque token byte for byte. (baseline: no iterator for those RPCs)
- A repeated next token ends the walk with a dedicated error and withholds that page's items.
  (baseline: none)

## Cost of Inaction

Go hosts keep a client that cannot see plugin metadata, dry-run mappings, resource-type
resolution, emissions, or the nine newer services without a second stack. Paged reads stay as
hand-rolled loops that can spin on a stuck token or edit the caller's request.

## Open Questions

- None. Research settled the page-size split, the repeated-token rule, and the service list.
