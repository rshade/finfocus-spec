# Problem Definition: Plan results are not comparable

- **Slug**: plan-formats
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

Hosts and parser plugins cannot agree on what a shift-left plan or change set means in a parse result.
The result shape can already name a per-resource change, but nothing says which format names, identities,
replacement orders, unchanged resources, or unknown properties that change corresponds to. Each integration
invents its own reading, so the same plan becomes different cost inputs.

## Affected Users & Stakeholders

- **Users**: host authors who turn a parse result into a priceable resource set, and plugin authors who
  advertise a plan or change-set format
- **Stakeholders**: spec maintainers, who must keep declared-template results valid, and plugin maintainers,
  who must not be forced to embed a document parser in this repository

## Goals

- One reading of create, update, delete, replace, and unchanged for the named plan formats
- One identity string per returned plan resource, stable across plugins
- Unknown proposed values stay distinct from values that are known, including known zeros
- Results that describe a declared template keep working when they report no action

## Non-Goals

- Reading Terraform, OpenTofu, or CloudFormation document bytes in this repository
- Calculating a price, a savings figure, or a replacement cost
- Adding wire fields, including a field for replacement order
- Registering these cases on the shared parser conformance suite
- Parsing Helm, Kustomize, or Pulumi plans
- Deciding how a host prices a delete, a replace, or an unchanged resource

## Success Metrics

- Every normative change token in the shared case table maps to exactly one defined action, or to an
  explicit unmapped failure (baseline: no shared table exists)
- A declared-template result with no action remains acceptable under the existing response rules
  (baseline: those results are valid today)
- Both documented replacement orders classify as the same replace action (baseline: order is unspecified)
- A change set that lists no resources is a successful empty result (baseline: empty results are already
  successful; the plan rule must not start requiring a full inventory)

## Cost of Inaction

Parser plugins that grow up around the unused action field will ship incompatible source identities and
incompatible replace readings. Hosts will special-case each plugin, and a later attempt to standardize will
break those plugins. Declared-template behavior is at risk if a later change starts requiring an action on
every parse result.

## Open Questions

- None that block shaping. Vendor token spellings are adopted as this repository's normative table rather
  than re-fetched. New vendor tokens stay unmapped until the table is revised.
