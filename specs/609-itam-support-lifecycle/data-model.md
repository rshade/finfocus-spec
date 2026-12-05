# Data Model: Support Lifecycle, License Model, and Source Services

Field names are proto names. Tags are in `research.md` R1. "Optional" means the field may be unset; presence
is a non-nil pointer in Go.

## Enums (`enums.proto`)

| Enum | Values |
| --- | --- |
| `SupportPhase` | `UNSPECIFIED` (0), `STANDARD` (1), `EXTENDED` (2), `END_OF_LIFE` (3) |
| `LicenseModel` | `UNSPECIFIED` (0), `INCLUDED` (1), `BRING_YOUR_OWN` (2), `NONE` (3) |
| `LicenseMetric` | `UNSPECIFIED` (0), `CORE` (1), `PROCESSOR` (2), `USER` (3), `DEVICE` (4), `OTHER` (5) |
| `PluginCapability` (adds) | `LIFECYCLE_SOURCE` (21), `LICENSE_ENTITLEMENTS` (22), `VULNERABILITY_SOURCE` (23) |

## SupportPhaseWindow

| Field | Type | Rule |
| --- | --- | --- |
| `phase` | `SupportPhase` | Required, known, not `UNSPECIFIED` |
| `start` | `Timestamp`, optional | Inclusive. Unset = open at the start |
| `end` | `Timestamp`, optional | Exclusive. Unset = open-ended. When both are set, `end` is after `start` |
| `monthly_cost` | `optional double` | Finite, at least 0. Parent currency and hours basis. Unset = unknown. Must be unset in a source answer |

## SupportLifecycle

| Field | Type | Rule |
| --- | --- | --- |
| `product` | `string` | Optional. Lowercase slug of `a-z0-9._-`, at most 128 bytes |
| `version` | `string` | Optional. Provider string verbatim, at most 128 bytes |
| `current_phase` | `SupportPhase` | The phase the plugin reports as of when it computed the response. Unspecified in a source answer |
| `as_of` | `Timestamp`, optional | When the phase data was last checked. Well-formed only; never compared with the clock |
| `phases` | `repeated SupportPhaseWindow` | At most 16, in chronological list order. Present dates must agree with it. No nil entry. Windows may have no dates |

A record on a cost response carries a product, a `current_phase`, or at least one window (a product and
version alone is a valid hint). A window contains a time when its start is unset or not after it and its
effective end is set and after it or open-ended; a window with neither date settles nothing. An
source result with no record means "unknown". Never summed into, or compared with, the primary cost.

## Cost response additions (both responses)

| Field | Type | Rule |
| --- | --- | --- |
| `support_lifecycle` | `SupportLifecycle` | Optional. Rejected on dry-run |
| `license_model` | `LicenseModel` | Known value. `UNSPECIFIED` default. Rejected on dry-run when set |
| `license_included_monthly_cost` | `optional double` | Finite, at least 0. Whole-resource monthly cost on the parent's basis. Advisory |
| `bring_your_own_monthly_cost` | `optional double` | Finite, at least 0. Advisory |
| `license_publisher` | `string` | Optional hint, at most 128 bytes |
| `license_product` | `string` | Optional hint, at most 128 bytes |
| `license_edition` | `string` | Optional hint, at most 128 bytes |

## Recommendation addition

| Field | Type | Rule |
| --- | --- | --- |
| `target_license_model` | `LicenseModel` | Known. `UNSPECIFIED` is valid on every action. A set value needs a `MODIFY` or `MIGRATE` action |

## ProductLookup (`costsource.proto`)

| Field | Type | Rule |
| --- | --- | --- |
| `resource` | `ResourceDescriptor` | Required. Descriptor rules (length-only) apply |
| `product` | `string` | Optional hint, slug, at most 128 bytes |
| `version` | `string` | Optional hint, at most 128 bytes |

## VulnerabilitySummary (`costsource.proto`)

| Field | Type | Rule |
| --- | --- | --- |
| `critical`, `high`, `medium`, `low` | `optional int32` | At least 0 when set. CVSS v3 qualitative bands. Unset = unknown, 0 = none known |
| `as_of` | `Timestamp`, optional | When the source read the data |

## Scorer info additions (`ResourceRecommendationInfo`)

| Field | Type |
| --- | --- |
| `support_lifecycle` (9) | `SupportLifecycle` |
| `vulnerabilities` (10) | `VulnerabilitySummary` |

## LicenseEntitlement (`license_entitlement.proto`)

| Field | Type | Rule |
| --- | --- | --- |
| `publisher` | `string` | Required |
| `product` | `string` | Required |
| `edition` | `string` | Optional |
| `metric` | `LicenseMetric` | Known, not `UNSPECIFIED` |
| `owned` | `double` | Finite, at least 0 |
| `consumed`, `available` | `optional double` | Finite, at least 0 when set. Unset = unknown. Arithmetic not checked |
| `agreement_id` | `string` | Optional, at most 128 bytes. Distinguishes agreements with the same key |

Unique key: publisher, product, edition, metric, agreement id. Hosts sum records they want combined.

## Service messages

| Message | Fields |
| --- | --- |
| `GetSupportLifecyclesRequest` | `items` (`repeated ProductLookup`, 1 to 100) |
| `SupportLifecycleResult` | `oneof result { SupportLifecycle lifecycle; ResourceError error }`; neither set = unknown |
| `GetSupportLifecyclesResponse` | `results` (`repeated SupportLifecycleResult`, one per item, in order) |
| `GetVulnerabilitiesRequest` | `items` (`repeated ProductLookup`, 1 to 100) |
| `VulnerabilityResult` | `oneof result { VulnerabilitySummary summary; ResourceError error }`; neither set = unknown |
| `GetVulnerabilitiesResponse` | `results` (`repeated VulnerabilityResult`, one per item, in order) |
| `GetLicenseEntitlementsRequest` | `publisher`, `product`, `edition`, `as_of`, `page_size`, `page_token` |
| `GetLicenseEntitlementsResponse` | `entitlements`, `next_page_token`, `total_count` |

## State and relationships

- A pricing response carries a lifecycle. A source answer fills the same message with no costs and no current
  phase. Core matches windows by phase and occurrence, keeps the plugin's phase and costs, and takes missing
  dates from the source.
- `license_publisher`, `license_product`, and `license_edition` on a cost response are the keys a host passes as
  entitlement
  filters. `ProductLookup` hints come from `SupportLifecycle.product` and `version`.
- No state machine: every value is a snapshot as of when it was computed.
