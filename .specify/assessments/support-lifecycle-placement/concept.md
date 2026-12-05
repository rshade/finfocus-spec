# Concept: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Created**: 2026-12-04
- **Recommended option**: Option C (both): a typed record on the cost responses, plus price-free
  source services, designed together in one spec

The repository owner chose each part below area by area on 2026-12-04. The spec precedes the
plugins in the epic's order, so nothing is held back because no plugin fills it yet.

## Options

### Option A: Fields on the cost responses only (the issue's option 1)

- **Sketch**: Projected and estimate responses carry a typed support-lifecycle record. Pricing
  plugins fill all of it, including dates.
- **Appetite**: medium.
- **Trade-offs**: It follows the advisory side-list pattern (X) and costs the least SDK work
  (XIII). Every pricing plugin must then carry or compute its own calendar, and a catalog source
  such as Flexera or endoflife.date has nowhere to plug in.
- **Rabbit holes**: Plugins might infer the phase from price-list presence, which aws-public#510
  forbids.

### Option B: A lifecycle-source service only (the issue's option 2)

- **Sketch**: A price-free service returns phases and dates by product and version. Pricing plugins
  never carry dates.
- **Appetite**: large.
- **Trade-offs**: It keeps calendars out of pricing plugins. But a pricing plugin that can compute
  its own dates (the owner expects aws-public might) could not report them, and prices still need
  a place on the cost response.
- **Rabbit holes**: Product names differ between pricing plugins and catalogs.

### Option C: Both (the issue's option 3) (recommended, chosen)

- **Sketch**: A pricing plugin fills the record on the cost response, dates included when it has
  them. Core asks a lifecycle source for what the plugin left empty. The same record shape is the
  source's answer.
- **Appetite**: large. It is one design spec shipped as one minor version.
- **Trade-offs**: One shape everywhere, and a source can plug in later. It costs a new service, a
  capability, adapters, a mock, conformance, a TypeScript client, and docs, which constitution XIII
  requires in the same change.
- **Rabbit holes**: Matching product names across plugins and catalogs. The design below answers
  this with plugin-supplied hints and a source-side mapping.

### Option D: `metadata` keys only (the issue's option 4)

- **Sketch**: Plugins report phase, dates, and license model as untyped strings.
- **Appetite**: small.
- **Trade-offs**: No spec change, but untyped, and the epic forbids it as a stand-in for planned
  fields (finfocus#2384, aws-public#510). Rejected.
- **Rabbit holes**: Two plugins invent different keys.

## Recommendation

**Option C.** Everything below goes into one design spec for #692, #693, and #694.

| Area | Design |
| --- | --- |
| Support lifecycle | `SupportLifecycle` on `GetProjectedCostResponse` and `EstimateCostResponse`: `product`, `version`, `current_phase`, and repeated windows with optional start and end timestamps and an optional `monthly_cost`. Advisory, never summed into `cost_per_month`. No `source` field. |
| Phase and dates | `SupportPhase`: STANDARD, EXTENDED, END_OF_LIFE. `current_phase` is what the plugin reports as of when it computed the response. Dates are optional timestamps. The spec does not care who supplies them. |
| Validation | Structure only: windows in start order, no overlap, end after start, finite non-negative costs, known phases, no lifecycle on a dry-run response. No clock-dependent check. |
| SDK helper | Go helper, with TypeScript parity, for the phase at a time, the next transition, and time to end of life. It takes `now` and returns unknown rather than zero. An opt-in consistency check warns. |
| Lifecycle source | A price-free service. The request carries the `ResourceDescriptor` plus optional `product` and `version` hints. The response reuses `SupportLifecycle` with `monthly_cost` unset. Coverage is advertised through `supported_resources` (607). An unknown product is a normal answer. |
| Conflict rule | The pricing plugin wins on phase and cost. The source fills missing dates. A disagreement is a warning, never an error or an override. |
| License model | `LicenseModel` enum (UNSPECIFIED, INCLUDED, BRING_YOUR_OWN, NONE) on both cost responses, plus optional `license_product` and `license_edition` hints. |
| Other-license price | Two optional doubles, one per model, on both cost responses. Advisory. `PriceOption` is not reused, because its `model` already means the pricing model. |
| License recommendation | Typed `target_license_model` on `Recommendation`, an SDK helper, a mock, an example, and a structural validator check. Core computes any saving. |
| License entitlements | `GetLicenseEntitlements` on `SupplementalDatasetService`: publisher, product, edition, a metric enum, owned, consumed, available, optional `as_of`, and request filters. No arithmetic check. No `source`. |
| Vulnerability source | A price-free service. Batched descriptor requests with the same hints. Optional `int32` counts by CVSS v3 band (critical, high, medium, low) and an optional `as_of`. Counts only. |
| Scorer input | `SupportLifecycle` at field 9 and a vulnerability summary at field 10 on `ResourceRecommendationInfo`. `ResourceRiskContext` from #694 is dropped. |

## Out of Scope (for the recommended option)

- Choosing, building, or embedding any date or vulnerability source.
- Widening any plugin's data boundary.
- License compliance and ledgers: finfocus reads positions and never computes them.
- CVE identifiers or lists.
- Field numbers and capability values, confirmed against `origin/main` when the spec is written.
- Everything in `problem.md` Non-Goals.

## Assumptions to Validate

- A pricing plugin can name `product` and `version` as hints from the descriptor it already
  receives, without an external call.
- A source plugin can map a descriptor plus hints to its own catalog, and answering "unknown" for
  what it does not cover is acceptable to core.
- `supported_resources` (607) is enough for core to skip a source that does not cover a resource.
- Core can compute savings and show an organization's license position from the two prices and the
  entitlements, and that work belongs to the core repository.
