# Concept: Region and billing-mode pre-filters

- **Slug**: region-billing-filters
- **Created**: 2026-12-14
- **Recommended option**: Optional exact lists on the pricing announcement

## Options

### Option A — Optional exact lists on the pricing announcement

- **Sketch**: Stop requiring the two lists to be empty on the pricing announcement. An empty list means no hint for that
  dimension. A host skips a plugin only when the cloud is listed and the resource kind does not match, or the request
  names a region or billing mode that a non-empty list excludes. An omitted request dimension does not exclude the
  plugin. The billing mode is an explicit hint from the host, because the resource does not carry one. Lifecycle and
  vulnerability announcements keep the empty-list rule. The type-only skip decision stays as it is. `Supports` stays
  final. Values follow the manifest: known billing modes, regions of 2 to 30 characters, exact case-sensitive match, no
  patterns.
- **Appetite**: medium, one comment change plus both SDKs, the mock, the existing conformance check, and the docs that
  still say the lists must be empty
- **Trade-offs**: Plugin authors learn the manifest's lists a second time. A request region longer than 30 characters
  cannot be named in the hint, so a plugin that prices only such a region leaves the list empty. The wire format does
  not change.
- **Rabbit holes**: Glob patterns on regions, a new billing-mode field on the resource, judging billing modes in the
  default conformance run, or copying the lists into legacy metadata.

### Option B — Same lists on every coverage map

- **Sketch**: Allow the lists on lifecycle and vulnerability announcements too, with the same skip rule.
- **Appetite**: medium
- **Trade-offs**: One rule for three maps. Those services are not priced, and a region filter there would skip a source
  the issue said to leave type-only.
- **Rabbit holes**: Inventing a billing mode for a vulnerability lookup.

### Option C — Do nothing

- **Sketch**: Keep rejecting both lists on plugin info. Manifests keep accepting them.
- **Appetite**: small
- **Trade-offs**: No compatibility risk. The reserved lists stay unused on the announcement hosts actually read before
  `Supports`.
- **Rabbit holes**: None.

## Recommendation

Option A. It matches the issue notes: optional, pricing-only, fail open when a dimension is unknown, explicit billing
mode, `Supports` authoritative, type-only helpers unchanged. Option B widens the issue. Option C leaves the roadmap item
open.

## Out of Scope (for the recommended option)

- Patterns (`*` or `?`) in regions or billing modes
- A billing mode on the resource descriptor
- Requiring every plugin to fill either list
- A default conformance billing mode that would fail plugins which do not know the suite's choice
- Editing the manifest schema or the descriptor's 64-byte region limit
