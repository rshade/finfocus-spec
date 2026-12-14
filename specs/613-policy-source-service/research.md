# Research: Policy Source Service

## R1. Request items are resource descriptors, not product lookups

- **Decision**: `repeated ResourceDescriptor resources`.
- **Rationale**: Rules read tags, attributes, size, and region. `ProductLookup` identifies a product and version.
- **Alternative**: `ProductLookup`, as the other sources use. It would add a product field a policy never reads.

## R2. Descriptor rules without the provider list

- **Decision**: each resource needs a non-empty `provider` and `resource_type`, within the production limits of
  `pluginsdk.ValidateResourceDescriptor` (256 tags and a cap on every field). The provider value is free.
- **Rationale**: the issue forbids a provider vocabulary, and one unlisted provider must not fail a batch of 100.
- **How**: the limits move to `sdk/go/internal/descriptorlimits`, which `pluginsdk` and `testing` share. The
  `pluginsdk` error text does not change.
- **Alternative**: the contract validator in `testing`, which allows 50 tags and no unlisted provider. One
  GCP resource with 51 labels would fail a batch of 100.

## R3. Batch limit and oversize signal

- **Decision**: `MaxSourceBatchSize` (100) with a `BATCH_TOO_LARGE` detail in a new
  `PolicySourceErrorDomain`. The private batch helper takes the field name, so errors say `resources`, and
  `ValidateBatchSize` keeps saying `items`.
- **Note**: 100 descriptors with 64 KiB attributes exceed a 4 MB transport limit. Hosts also split by size.

## R4. Own conformance scenarios

- **Decision**: a policy-specific scenario list run by the existing `runSourceScenarios`.
- **Rationale**: `runSourceConformance` is typed to product lookups.
- **Scenarios**: single resource; batch of 100; unlisted provider accepted; empty rejected; over cap rejected
  with reason; missing resource type rejected. None depends on which rules a plugin has.
- **Not checked**: result order and "no pass when unevaluated". Neither is observable without knowing rules.

## R5. Duplicate rule identifiers

- **Decision**: reject within one evaluation, using the existing `findDuplicate`.

## R6. Mock keyed by resource type

- **Decision**: `MockPolicySource` answers from maps keyed by `resource_type`; an unlisted type is unknown.
- **Rationale**: an unlisted resource gets no pass, which is the contract rule.

## R7. Undefined enum values

- **Decision**: reject outcome or severity numbers outside the defined range, in every position.
