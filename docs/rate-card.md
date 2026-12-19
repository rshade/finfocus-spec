# Rate Cards

A rate card is a price list that you write in a YAML file. Some plugins can't get your prices any other way: a provider
may report usage without money, negotiated rates aren't published, and nobody publishes what your own servers cost.
Every plugin that uses rate cards reads this same format.

- [Write a card](#write-a-card) is for people who use a plugin.
- [Use cards in a plugin](#use-cards-in-a-plugin) is for plugin authors.

## Write a card

Start from an [example card](../examples/rate-cards/README.md), and replace every name and rate.

```yaml
version: 1
kind: catalog
name: gpu-contract-2027
currency: USD
review_due: 2027-06-30
rates:
  - { sku: node-8gpu, plan: on-demand, unit: instance-hour, rate: 1.00 }
  - { sku: node-8gpu, plan: reserved, unit: instance-hour, rate: 1.00, effective_until: 2028-01-01 }
  - { sku: block-storage, plan: on-demand, unit: gib-month, rate: 1.00 }
```

Each line gives the final price of one unit. Nothing is added to it or multiplied into it, so apply discounts and tiers
before you write the rate. Your plugin's documentation says where to put the file and which SKUs, plans, units and
regions it knows.

> A parser can't tell that a price is wrong when it's a valid number. If you type `10.00` for `1.00`, the card loads and
> every price is ten times too high. Compare each rate with your contract.

### Fields

| Field | Required | Meaning |
| --- | --- | --- |
| `version` | Yes | Always `1` |
| `kind` | Yes | Always `catalog` |
| `name` | Yes | A name for the card. The plugin shows it beside your prices |
| `currency` | Yes | One [ISO 4217](https://www.iso.org/iso-4217-currency-codes.html) code, such as `USD`, for every rate. A very new code may not be supported yet |
| `review_due` | Yes | Check your rates by this day. After it they still apply, and prices are marked stale |
| `rates` | Yes | One or more rate lines |

Each rate line has these fields:

| Field | Required | Meaning |
| --- | --- | --- |
| `sku` | Yes | What is priced |
| `plan` | Yes | How you buy it or which tier it's in, such as `on-demand`, `reserved` or `gold` |
| `unit` | Yes | What the rate is for, such as `gpu-hour` |
| `rate` | Yes | The price of one unit. `0` means free. If you don't know a price, leave the line out |
| `region` | No | The region the rate is for |
| `effective_from` | No | The first day the rate applies |
| `effective_until` | No | The first day the rate **no longer** applies |

### Units

A plugin supports some of these units, and may add its own.

| Unit | One unit is |
| --- | --- |
| `instance-hour` | One whole instance or node for an hour |
| `gpu-hour` | One GPU for an hour |
| `vcpu-hour` | One vCPU for an hour |
| `gib-hour`, `gib-month` | One GiB (2^30 bytes) of memory or storage, for an hour or a month |
| `gb-month` | One GB (10^9 bytes) for a month |
| `gib` | One GiB, such as data transferred |
| `ip-hour`, `ip-month` | One IP address, for an hour or a month |
| `thousand-requests` | 1,000 requests |

A GiB is about 7% larger than a GB, so check which one your price uses.

### Change a rate on a date

End the old line on the day the new one starts. Days start at 00:00 UTC.

```yaml
  - { sku: gpu-small, plan: on-demand, unit: gpu-hour, rate: 1.00, effective_until: 2027-04-01 }
  - { sku: gpu-small, plan: on-demand, unit: gpu-hour, rate: 1.00, effective_from: 2027-04-01 }
```

Two lines for the same SKU, plan, unit and region can't apply on the same day. If you add the new line and don't end the
old one, the card is refused.

Use `effective_until` for a contract that ends. From that day there's no price, until you add one.

### Prices by region

Leave `region` out when a price is the same everywhere. If it differs, give a region on **every** line for that SKU,
plan and unit. A mix is refused, because a missing region would otherwise get the wrong price without a warning.

### Write values plainly

- **Rates** are plain decimals without quotes: `0.04`, not `.04`, `4e-2`, `"0.04"` or `1,000`. At most 12 digits before
  the point and 18 after it.
- **Dates** are `YYYY-MM-DD`.
- **Text** needs quotes if it starts with anything but a letter from A to Z, such as `"00123"`, or is a word that YAML
  can read as something else: `y`, `n`, `yes`, `no`, `on`, `off`, `true`, `false` or `null`. It also needs them if it
  contains a space and then `#`: without quotes, YAML drops the rest, and `host #2` becomes `host`.
- **Names match exactly**, including capitals. `GPU-Small` and `gpu-small` are different.
- YAML anchors (`&`), aliases (`*`), tags (`!`) and blocks (`|`, `>`) aren't allowed. A card is at most 1 MiB.

You can also write a card as JSON.

### Fix a mistake

A plugin refuses a card with a mistake, and reports the field and line. If the file isn't valid YAML, the line is only
approximate. Positions count from 0 and lines from 1, so
`rates[0]` is the first rate line.

| Message | What to do |
| --- | --- |
| `rates[2].unit (line 9): the plugin does not know "gpu-huor"` | Fix the spelling, or check which units the plugin supports |
| `rates[0].rate (line 7): expected an unquoted decimal` | Write the rate as a plain number, such as `0.04` |
| `rates[1].discount (line 8): unknown field` | Remove the field. Put the final price in `rate` |
| `rates[3] (lines 8 and 10): conflicts with rates[1]: two rates ... apply on the same day` | End one line on the day the other starts |
| `rates[3].region (lines 8 and 10): conflicts with rates[1]: ... must all name a region` | Add a region to both lines, or to neither |

When the card loads but a resource has no price, no line matches its SKU, plan, unit, region and date. Where you choose
the names yourself, such as host names, a typo can't be found when the card loads. It shows up as a missing price.

### Check the card in your editor

Editors that support YAML schemas can complete field names and describe them. Add this as the first line of the card:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/rshade/finfocus-spec/main/schemas/rate_card.schema.json
```

The schema doesn't replace the plugin's own check. It can't find overlapping dates, a mix of regions, a repeated field,
or a unit the plugin doesn't support.

## Use cards in a plugin

A card gives your plugin a rate. Your plugin finds out what the resource uses, does the arithmetic, and explains the
result. In Go, use the [ratecard package](../sdk/go/ratecard/README.md). In Python, use
[finfocus.ratecard](../sdk/python/README.md#read-a-rate-card). In another language, write a parser from the
[format contract](../specs/630-rate-card-format/contracts/card-format.md) and test it with the
[shared cases](../sdk/go/ratecard/README.md#write-a-parser-in-another-language).

### What your plugin must do

1. **Do all the arithmetic.** Multiply the quantity by the rate and convert units. The SDK only supplies the rate. A
   full month is 730 hours in `cost_per_month` and `cost_monthly`, for anything billed by the hour.
2. **Price everything or nothing.** List each part of a resource that you claim to price, such as vCPU, memory and disk.
   If any part has no rate, report no price. A total that leaves out memory looks cheap, not incomplete.
3. **Never try another key.** When a lookup finds nothing, don't retry it with a default plan, another region or an
   earlier date. Say which SKU, plan, unit, region and date had no rate.
4. **Split usage where a rate changes.** If usage covers a day on which a rate changes, price each side separately, at
   00:00 UTC. If you can't split it, decline it. Check that a request has a date: an unset
   protobuf timestamp reads as 1970-01-01, and a rate line with no start date covers that day.
5. **Report actual cost as estimated.** Usage multiplied by a card is your calculation, not a bill. Set
   `COST_PROVENANCE_ESTIMATED` on each `ActualCostResult`.
6. **Show where the price came from.** Give the card's name, say when it's stale, and say what the price leaves out, such
   as a reservation fee.

| Response | Where to show it |
| --- | --- |
| `GetProjectedCostResponse` | `billing_detail` |
| `ActualCostResult` | `source` |
| `EstimateCostResponse` | It has no field for this, so log it |

### Choose the names you accept

Give the parser the names your plugin knows. It refuses any others when the card loads, so the user sees a typo at once
instead of a missing price later.

| List | When to give it |
| --- | --- |
| Units | Always. List only the units you can measure |
| Plans | When the provider or your plugin defines them |
| SKUs, regions | When you have a complete, current list. An old list refuses valid cards |

Leave a list empty when users choose the names, as with their own hosts and tiers. Use the standard units where they
fit, and add your own, such as `credit`, where they don't.

Document which provider identifier goes in `sku`, and what each plan means.

### Rate cards and `PricingSpec`

They go in opposite directions:

| | Rate card | `PricingSpec` |
| --- | --- | --- |
| Written by | The user | The plugin |
| Read by | The plugin | The host |
| Covers | A whole price list | One resource |
| Crosses gRPC | Never | Yes, from `GetPricingSpec` |

A plugin that uses a card still answers `GetPricingSpec`. Look up the rate for the resource, then fill in
`rate_per_unit` and `currency`. Put the card's unit in `unit`, and use the closest existing `billing_mode`: `per_hour`
for `gpu-hour`, `instance-hour` and `ip-hour`. `rate_per_unit` is a floating-point number, so convert the rate only
there.
