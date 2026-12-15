# Problem Definition: Carbon, recommendation, and allocation records cannot be exported as linked data

- **Slug**: jsonld-records
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

Hosts that publish FOCUS billing records as JSON-LD cannot publish the carbon, recommendation, and
allocation messages the protocol already defines. Those records stay outside the same linked-data
export, so a graph of cost data omits emissions, advice, and how a cost was split.

## Affected Users & Stakeholders

- **Users**: Host and plugin authors who call `sdk/go/jsonld` — they can export billing datasets and
  have no matching export for the other three messages.
- **Stakeholders**: FinFocus spec maintainers — the export must stay stateless, must not become a
  pricing engine, and must not publish personal text by default.

## Goals

- A caller can turn one carbon row, one recommendation, and one allocation row into JSON-LD that
  uses the same context as billing records.
- A caller can write many of those records as one JSON value per line.
- Free-form text that can name a person is not written in the clear unless the caller opts in.
- The export reports measured serialization cost, and the docs match the bytes that are written.

## Non-Goals

- Changing protobuf, adding an RPC, or generating TypeScript bindings for a package that does not
  exist.
- Replacing the existing JSON-array stream of billing records.
- Deciding carbon accounting rules, recommendation ranking, or whether an allocation is fair.
- Storing records, calling a plugin, or combining carbon rows with cost rows.

## Success Metrics

- A carbon export of an explicit zero contains that zero and contains no cost or resource link
  (baseline: no carbon export).
- Default exports of recommendation descriptions and allocation notes do not contain the original
  text (baseline: no export).
- An impact comparison is absent when the two sides do not share a unit (baseline: no export).
- A batch of records is one JSON line each, and one bad record does not discard the lines already
  written (baseline: only the JSON-array stream exists, and only for billing records).

## Cost of Inaction

Hosts keep hand-building JSON for these messages, or they leave emissions, recommendations, and
allocations out of the graph that already contains billing records. Privacy behavior then differs
for every caller instead of following the requester-details default.

## Open Questions

- Which fields are personal, and which identity fields stay readable? The issue does not list them.
  The requester-details rule is the closest precedent.
- Does "streaming NDJSON" replace the JSON-array stream?
- Is a metric delta a display of published numbers, or new pricing math?
