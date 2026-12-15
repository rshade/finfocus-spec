# Problem Definition: Region and billing-mode pre-filters

- **Slug**: region-billing-filters
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A host choosing which pricing plugin to ask can see which resource kinds that plugin claims, and can skip it when the
kind is absent. It cannot see which regions or billing modes the plugin claims, even though the announcement already has
those two lists. They are required to be empty. The host asks every plugin that claims the kind, including plugins that
only price other regions or other billing modes.

## Affected Users & Stakeholders

- **Users**: hosts that route a resource to a pricing plugin, and plugin authors who only price some regions or some
  billing modes
- **Stakeholders**: spec maintainers, who already publish one region rule and one billing-mode list on the plugin
  manifest and do not want a second meaning for the same fields

## Goals

- A pricing announcement may name regions and billing modes, and a host may skip a plugin those lists exclude
- A host that does not know the region, or does not know the billing mode, still asks the plugin
- Asking the plugin remains the final answer
- Announcements that name only resource kinds keep working
- Lifecycle and vulnerability announcements stay limited to resource kinds

## Non-Goals

- Deciding the price, or choosing a region for the caller
- Changing the manifest's region or billing-mode rules
- Letting lifecycle or vulnerability announcements name regions or billing modes
- Changing the type-only skip decision
- Treating `Supports` as optional once a list matches

## Success Metrics

- A host that knows the region skips a plugin whose region list excludes it, and still asks a plugin whose region list
  is empty (baseline: every region list on plugin info is rejected)
- A host that does not know the billing mode still asks a plugin that lists billing modes (baseline: the host cannot
  pass a billing mode into the skip decision)
- A lifecycle or vulnerability announcement that names a region or a billing mode is still rejected (baseline: rejected
  today)
- An announcement that names only resource kinds is still accepted (baseline: accepted today)

## Cost of Inaction

Hosts keep calling `Supports` on plugins that have already said they do not price that region or that billing mode, or
plugin authors keep leaving the lists empty because filling them fails startup.

## Open Questions

- None that block a concept. The issue states the filters are optional, pricing-only, fail open when a request dimension
  is absent, and accept an explicit billing mode. `Supports` stays authoritative.
