# Data Model: Shared Rate Card Format

The rules for each field are in [contracts/card-format.md](contracts/card-format.md).

## Card

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `version` | integer | Yes | `1` |
| `kind` | text | Yes | `catalog` |
| `name` | text | Yes | Shown in explanations |
| `currency` | ISO 4217 code | Yes | Applies to every rate |
| `review_due` | date | Yes | The card is stale from the next UTC day |
| `rates` | list of rate lines | Yes | At least one |

## Rate line

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `sku` | text | Yes | The plugin documents what it identifies |
| `plan` | text | Yes | How the resource is bought or tiered |
| `unit` | text | Yes | Must be in the plugin's list |
| `rate` | exact decimal | Yes | Zero is a real price |
| `region` | text | No | All lines for a SKU, plan and unit name one, or none do |
| `effective_from` | date | No | Inclusive. Absent means always until the end date |
| `effective_until` | date | No | Exclusive. Absent means no end |

Identity: SKU, plan, unit, region and a period that overlaps no other line with the same four values.

## Vocabulary

Given by the plugin. `units` is required. `plans`, `skus` and `regions` are optional; an absent or empty list means any
value is allowed.

## Query and result

A query has a SKU, plan, unit, region and date. Region may be empty when the plugin doesn't know it.

| Lines for the SKU, plan and unit | Query region | Result |
| --- | --- | --- |
| None | Any | No rate |
| Name no region | Any, or empty | The line in force on the date, or no rate |
| Name regions | Empty | Region required |
| Name regions | Given | The line for that region in force on the date, or no rate |

## Errors

| Error | When | Carries |
| --- | --- | --- |
| Card error | A rule in the card format is broken | Path, lines, reason |
| No rate | No line covers the query | The query |
| Region required | Lines name regions and the query has none | The query |
| Argument error | The plugin gave no units, or an incomplete query | Reason |
