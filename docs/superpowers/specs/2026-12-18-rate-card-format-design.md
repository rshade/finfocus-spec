# Design: a shared rate card format

Date: 2026-12-18. Status: approved by the owner. Target: v0.8.5.

This document records the decisions. The current rules are in the
[spec](../../../specs/630-rate-card-format/spec.md) and its
[format contract](../../../specs/630-rate-card-format/contracts/card-format.md).

## 1 Intent

A rate card is a price list the user writes. Some plugins cannot get a price any other way: a GPU cloud may report
usage without money, and negotiated rates are not published. Without a shared format, each plugin invents its own
file, number rules and error messages. This design defines one document, one strict parser and one set of test cases.

## 2 Who needs it

| Plugin | Where a price can come from today | Use of this format |
| --- | --- | --- |
| CoreWeave | Public on-demand and spot prices on a web page; reserved prices are negotiated. The FOCUS export returns usage quantities and no "cost or dollar amounts" (public preview; cost fields are planned). Its SKU page tells users to "apply your own rates" | Needed |
| Nebius | Public prices. The calculator API accepts `OFFER_TYPE_CONTRACT_PRICE`. The usage export carries `BilledCost` and `ContractedUnitPrice` | Optional: offline or no-credential use |
| Self-hosted VMs | The owner of the hardware sets the rates, per host and tier | Needed. The plugin is unreleased and adapts to this format |

CoreWeave picks a rate by SKU and capacity plan. Nebius picks one by platform, region, and regular or preemptible.
The VM plugin picks one by host and tier. All three are a lookup in a list of final rates.

## 3 Goals, non-goals, anti-goals

Goals:

- A CoreWeave, a Nebius and a self-hosted VM card use the same fields, and the format names none of them.
- A card that loads has one possible rate for each lookup.
- Every parser that claims support passes the same test cases.

Non-goals for v0.8.5:

- Price calculation in the spec or an SDK: no quantity times rate, totals, discounts, multipliers, unit conversion,
  currency conversion or volume tiers.
- A new RPC, capability, manifest field or protobuf message.
- Fetching a card, or merging two cards.
- Live spot prices. They can change every 15 minutes; a plugin reads them from the vendor. A spot line in a card is a
  planning rate.
- The CoreWeave Flex holding fee. It applies to reserved capacity, which the usage export does not report.

Anti-goals (a build that does these has failed even if it runs):

- A detectable mistake, such as an unknown plan, unit or region, that gives a cheaper price instead of an error.
- A rate changed by a float conversion.
- A missing rate reported as zero.

No parser can catch a wrong but valid number, such as `0.04` typed for `0.40`.

## 4 Approaches

- **Catalog only (chosen).** One table of final rates, matched exactly. One body, no precedence rule, no arithmetic.
  Cost: a VM card has one line per host, tier and meter, so 3 hosts and 3 tiers need 18 compute lines.
- **Envelope with kinds.** One header and a body per `kind`, with the VM plugin's current card as a second body. It is
  shorter to write. Cost: the shared format would define a multiplication (host rate times tier factor), and two
  bodies would share only a header.
- **Envelope with an opaque body.** Each plugin still invents its rates and number rules.

Draft 1 proposed the envelope with kinds. Three outside reviews each rejected it and chose a single table
(section 10). On 2026-12-18 the owner decided that this spec is the source of truth and the VM plugin adapts to it,
which removes the only reason for a second body.

## 5 The document

```yaml
version: 1
kind: catalog
name: coreweave-contract-2027
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gd-8xh100ib-i128, plan: on_demand, unit: instance-hour, rate: 1.00 }
  - { sku: gd-8xh100ib-i128, plan: reserved, unit: instance-hour, rate: 1.00, effective_until: 2028-01-01 }
  - { sku: gd-8xh100ib-i128, plan: flex_usage, unit: instance-hour, rate: 1.00 }
  - { sku: object-storage-hot, plan: on_demand, unit: gb-month, rate: 1.00 }
  - { sku: public-ip, plan: on_demand, unit: ip-month, rate: 1.00 }
```

```yaml
version: 1
kind: catalog
name: nebius-offline
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gpu-h200-sxm, plan: regular, unit: gpu-hour, rate: 1.00, region: eu-north1, effective_until: 2027-04-01 }
  - { sku: gpu-h200-sxm, plan: regular, unit: gpu-hour, rate: 1.00, region: eu-north1, effective_from: 2027-04-01 }
  - { sku: gpu-h200-sxm, plan: regular, unit: gpu-hour, rate: 1.00, region: us-central1 }
  - { sku: gpu-l40s-a, plan: preemptible, unit: gpu-hour, rate: 1.00, region: eu-north1 }
  - { sku: gpu-l40s-a, plan: preemptible, unit: vcpu-hour, rate: 1.00, region: eu-north1 }
  - { sku: gpu-l40s-a, plan: preemptible, unit: gib-hour, rate: 1.00, region: eu-north1 }
  - { sku: network-ssd, plan: regular, unit: gib-month, rate: 1.00 }
  - { sku: object-standard-class-a, plan: regular, unit: thousand-requests, rate: 1.00 }
```

```yaml
version: 1
kind: catalog
name: homelab
currency: USD
review_due: 2027-06-30
rates:
  - { sku: pve2, plan: gold, unit: vcpu-hour, rate: 1.00 }
  - { sku: pve2, plan: gold, unit: gib-hour, rate: 1.00 }
  - { sku: pve2, plan: standard, unit: vcpu-hour, rate: 1.00 }
  - { sku: pve2, plan: standard, unit: gib-hour, rate: 1.00 }
  - { sku: fast-ssd, plan: standard, unit: gib-month, rate: 1.00 }
```

| Field | Rule |
| --- | --- |
| `version` | Required, `1`. A newer version is an error |
| `kind` | Required, `catalog`. Leaves room for another shape later. Checked with `version` before the other fields |
| `name` | Required. Explanations show it |
| `currency` | Required, one ISO 4217 code |
| `review_due` | Required. After this date, in UTC, the rates still apply and the plugin marks the price stale |
| `rates` | Required, at least one line |
| `sku` | Required. The plugin documents which vendor identifier it is |
| `plan` | Required. How the resource is bought or tiered, such as `reserved` or `gold` |
| `unit` | Required, one of the units the plugin supports |
| `rate` | Required. Zero is a real price |
| `region` | Optional, under the rule in 5.1 |
| `effective_from` | Optional, inclusive, 00:00 UTC |
| `effective_until` | Optional, exclusive, 00:00 UTC. For a contract that ends |

### 5.1 One possible rate

A lookup gives a SKU, plan, unit, region and date. It returns the line whose SKU, plan and unit are equal, whose
region is equal if the lines for that SKU, plan and unit name regions, and that is in force on that date. Lines that
name no region are one price for every region. Anything else is a "no rate" error naming those five values. There is
no fallback. Two load-time rules make that safe:

1. For one SKU, plan and unit, either every line names a region or none does. A mix is an error.
2. Two lines for the same SKU, plan, unit and region may not be in force on the same day. Overlap is an error.

When the lines name regions and the plugin does not know the resource's region, the lookup is an error.

### 5.2 Plugin vocabulary

The plugin gives the parser the units it supports, and its plans, SKUs and regions where it knows them. Anything else
is a load error, so `gpu-huor` fails at once, and a new kind of plugin needs no spec change to use a unit such as
`credit`. Where the user invents the names, as with VM hosts and tiers, a typo loads but can never match: the lookup
finds no rate.

The spec lists standard unit names so that plugins spell them alike: `instance-hour`, `gpu-hour`, `vcpu-hour`,
`gib-hour`, `gib-month`, `gb-month`, `gib`, `ip-hour`, `ip-month`, `thousand-requests`. GB and GiB are different units:
CoreWeave publishes object storage per GB a month and reports usage in GiB-hours. The plugin documents what it takes a
month to be and converts.

### 5.3 Strictness

- A rate matches `^(0|[1-9][0-9]{0,11})(\.[0-9]{1,18})?$` as written. That excludes `010`, `0_10`, `1_50`, `0x10`,
  `1:30`, `4e-2`, `+1`, `-0`, `.5`, `1.`, `.inf`, `true`, an empty value and a quoted number.
- A date matches `YYYY-MM-DD`, is a real day, and may be quoted. Year `0000` is an error.
- Text is not empty, has no leading or trailing spaces, and has no control characters. Without quotes it starts with a
  letter and is not one of `y`, `n`, `yes`, `no`, `on`, `off`, `true`, `false` or `null` in any case, because YAML
  libraries disagree on those. So `region: "no"` and `sku: "00123"` need quotes. Comparison is exact, including case.
- No value is a YAML block (`|` or `>`).
- An unknown field, a duplicate key, an anchor, an alias, a merge key, an explicit tag, a second document, or a file
  over 1 MiB is an error.
- JSON text loads through the same YAML parser. A parser may refuse two escapes that JSON allows, `\/` and surrogate
  pairs such as `\ud83d\ude00`. That is an error, never a wrong rate.
- The rules read the text of each value, not the type a YAML library gives it, so every language can follow them.
- Every error names the field path and line. An overlap or a region mix names both lines.

## 6 What ships in v0.8.5

1. `sdk/go/ratecard`: parse, validate and look up. Rates are decimal strings with an exact accessor. No function takes
   a quantity.
2. `sdk/go/ratecard/testdata/cases.json`, the contract for parsers in every language. Each case holds the card as raw
   text, so the fixture cannot alter a number, plus the plugin vocabulary and the expected error path or lookup result.
3. `schemas/rate_card.schema.json`, for editor completion only. It cannot express most of section 5.
4. `docs/rate-card.md` and two example cards, a GPU cloud and a self-hosted VM, with fake `1.00` rates. These and
   the test cases use invented SKUs and regions, per this repository's provider-neutral rule. Vendor cards belong in
   the vendor's plugin.

**Changed on 2026-12-19:** the owner decided that the Python SDK ships a parser too. It is `finfocus.ratecard`, written
in Python, so the concerns about a Go process below don't apply to it. The original text was:

No Python or TypeScript parser ships in v0.8.5. The VM plugin is the only Python user and already has a loader; it
adapts that loader and runs the shared cases. Sending its card through the Python SDK's Go helper would put a Go process
in its serving path, and the SDK has no Windows wheel while the plugin ships a Windows executable. A second Python
plugin would be the reason to move a loader into the SDK.

No protobuf message: a card never crosses the gRPC boundary,
`double` cannot hold an exact rate, and the strict rules are about the text.

## 7 What a plugin must do

- Do the arithmetic itself: quantity times the rate it looked up, month length, unit conversion. The card, the parser
  and the SDK only supply the rate (section 11).
- List every billable part of a resource that the plugin claims to price, and report no price if any has no rate. A
  Nebius L40S without its RAM rate is unpriced, not cheaper.
- Split usage at a UTC date where a rate changes, or decline it.
- Report actual cost from usage and a card as `COST_PROVENANCE_ESTIMATED`.
- Name the card and any staleness: in `billing_detail` on a projected cost, and in the free-text `source` on an actual
  cost, which has no `billing_detail`. `EstimateCost` has neither, so the plugin logs it.
- Say what a price leaves out. A `flex_usage` line prices Flex usage only; the holding fee is not in it.
- Never retry a failed lookup with a different key. The card has no `default` line for an unlisted host.

### 7.1 What the VM plugin changes

- `compute.hosts` and `tier_factor` become lines with the final rate: host as `sku`, tier as `plan`.
- `memory_gb_hour` and `storage_gb_month` become the units `gib-hour` and `gib-month`, which is what they meant.
- The `default` host, tier and datastore go. An unlisted host or datastore has no price. A VM with no tier tag uses
  one plan name that the plugin documents, such as `standard`.
- Disks always use that same plan name, whatever the VM's tier, because the tier has never applied to storage.
- It keeps its own Python loader, adapted to this format, and tests it with a copy of `cases.json` from a spec release,
  as it already does with the manifest schema.
- `tier_map` (a tag that selects a tier) becomes a plugin setting. It chooses a plan; it is not a rate.

## 8 Relation to other work

`GetSkuPrices` (#768) reports prices out of a plugin; a card brings them in. No field mapping between them, or to
FOCUS, is promised here.

`PricingSpec` is also separate. It is one resource's price as a plugin reports it; a card is the user's input. A
card-backed plugin still answers `GetPricingSpec`. It uses the closest `billing_mode` (`per_hour` for GPU, instance and
IP hours) and puts the card's unit in `unit`. No `billing_mode` is added.

## 9 Risks

- The CoreWeave export plans to add cost fields. That would weaken the actual-cost case, not the projected one.
- CoreWeave GPU nodes appear in a Pulumi preview as a Kubernetes `NodePool` custom resource. Which plugin is asked to
  price them is an open question in core.
- Several CoreWeave instance types can share one billing SKU. The plugin owns that mapping.
- Two parsers, Go and Python, can drift. Only the shared cases stop that, so every rule in section 5 needs a case.
- A VM card with many hosts and tiers is long and repeats numbers. If that hurts, the answer is a script or a plugin
  setting that groups hosts, not arithmetic in the format.

## 10 Outside review of draft 1

Codex, Grok and Gemini (through `agy`) reviewed draft 1 separately on 2026-12-18. All three rejected it.

| Finding | Raised by | Result |
| --- | --- | --- |
| The VM body puts a multiplication in the shared format | All three | Accepted: removed, and the VM plugin uses the catalog |
| A region typo or an old regional line silently gives a cheaper rate | All three | Accepted, reproduced: rules in 5.1 |
| No end date for a contract | All three | Accepted: `effective_until` |
| The closed unit list is too small and cannot grow | All three | Accepted: 5.2 |
| Number and YAML rules have gaps | All three | Accepted: 5.3 |
| "A month is 730 hours" does not belong in the format | All three | Accepted: removed |
| A multi-part resource can be priced with a part missing | Codex | Accepted: section 7 |
| No protobuf message is the right call | All three | Agreed |
| Multiplying usage by a rate in the plugin conflicts with principle III | All three | Not accepted: owner decision, section 11 |
| Treat a card past `review_due` as unpriced | Grok | Not accepted: a review reminder is not a contract end |
| Add a TypeScript parser now | Gemini offered it as one option | Not accepted: no plugin needs it |

## 11 Owner decisions, 2026-12-18

- **The spec is the source of truth.** The VM plugin adapts to this format (section 4).
- **Plugins do the calculations.** A plugin multiplies a quantity by a rate from the card. Constitution III excludes
  "complex pricing logic (e.g., tiered pricing, committed-use discounts)", and one final rate times a quantity is
  neither. The public AWS plugin already works this way. `docs/rate-card.md` states this boundary.

## 12 Sources, read 2026-12-18

- [CoreWeave FOCUS export API](https://docs.coreweave.com/billing/focus-export-api.md)
- [CoreWeave instance SKUs](https://docs.coreweave.com/platform/instances/instance-skus.md)
- [CoreWeave capacity plans](https://docs.coreweave.com/platform/capacity-plans.md)
- [CoreWeave pricing](https://coreweave.com/pricing)
- [Nebius compute pricing](https://docs.nebius.com/compute/resources/pricing.md)
- [Nebius object storage pricing](https://docs.nebius.com/object-storage/resources/pricing.md)
- [Nebius FOCUS fields](https://docs.nebius.com/signup-billing/usage/focus-fields.md)
- [Nebius calculator API](https://github.com/nebius/api/tree/main/nebius/billing/v1)
