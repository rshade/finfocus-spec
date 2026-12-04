# Concept: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Created**: 2026-12-04
- **Recommended option**: Option C (staged): a typed record on the cost responses now, with dates
  held back, and a lifecycle-source service only when a second date source exists

## Options

### Option A: Fields on the cost responses only (the issue's option 1)

- **Sketch**: Projected and estimate responses carry a typed support-lifecycle record: the
  current phase, each phase's monthly cost, each phase's start and end dates, the product and
  version, and where the data came from. Pricing plugins fill all of it. Hosts read it next to
  `cost_per_month`, the same way they read `price_options` and `region_prices`.
- **Appetite**: medium. It is one proto message and two response fields with Go and TS validators,
  mock, and conformance, the size of #647 (26 files).
- **Trade-offs**: It wins on following the advisory side-list pattern (X), costing far less SDK
  work than a service (XIII), and matching #694's assumption that hosts read the phase from cost
  responses. It sacrifices the dates: no pricing plugin has a support calendar, and each would need
  its owner to widen a data boundary (aws-public "Data Source of Truth", azure-public Hard No 4).
  Shipped as-is, the date fields would be empty in practice and would fail the no-one-off rule.
- **Rabbit holes**:
  - Validating `current_phase` against "now" needs dates.
  - Plugins might start to infer the phase from price-list presence, which aws-public#510
    explicitly forbids.

### Option B: A lifecycle-source service only (the issue's option 2)

- **Sketch**: A new price-free service, modeled on `UsageSourceService`, returns support phases and
  dates by product and version from a catalog. Core joins those dates with the phase prices that
  pricing plugins report. Pricing plugins never carry dates.
- **Appetite**: large. A service is about 8 times the SDK work of a response field (#508: 112
  files and 11.6k lines), plus a capability, mock, conformance, TS client, and a core join.
- **Trade-offs**: It wins on keeping calendars out of pricing plugins entirely, and it is an
  established pattern (the sixth optional service after usage, allocator, supplemental, scorer, and
  parse). It sacrifices a lot:
  - It has zero implementers today. flexera#42 has no verdict, and no endoflife.date plugin is
    filed.
  - It still needs somewhere on the cost response for phase prices, so it does not remove option
    A's record. It only adds to it.
- **Rabbit holes**:
  - Product names must match between pricing plugins and catalogs (endoflife.date names versus AWS
    engine names).
  - A plugin's tagged phase can conflict with a catalog date.
  - The join could drag provider-specific product mapping into core, which finfocus `CONTEXT.md:33`
    forbids.

### Option C: Staged. The record now without dates, and the service only on a trigger (recommended)

- **Sketch**:
  - **Ship now**, on both cost responses, a typed record of what plugins price today: the current
    support phase, the monthly cost of each phase the plugin can price, the product and version,
    and the source.
  - **Hold the phase start and end dates by comment**, the way 585 held field 10 and 557 held 17
    and 7. They ship when two date sources exist. That can be two pricing plugins with embedded
    calendars (aws-public#512, azure-public#120), or one plugin plus one lifecycle source.
  - **Add a lifecycle-source service (option B) only when** a catalog source is confirmed. That
    means flexera#42 returns "go", or an endoflife.date-backed plugin is filed. The service then
    fills the same record's dates through a core join, keyed on the product and version the pricing
    plugin reported.
  - **Flag the license model** with a typed enum on the same two cost responses.
- **Appetite**: medium for the first stage (Option A's size, minus the date rules). The service is
  a separate, later large appetite, and it is not committed.
- **Trade-offs**:
  - **Wins**: every field that ships has two fillers (phase and phase prices from aws-public and
    azure-public; license model from aws-public and azure-public). #692 can start without waiting
    on flexera#42. #2387 ("how much will it jump") and #694 are unblocked.
  - **Sacrifices**: #2389 (lifetime cost to end of support) and #2390 (commitment outlasts
    support) need dates and stay blocked. The date-dependent validator check in #692 waits with the
    dates.
- **Rabbit holes**:
  - **Joinable identity is a hard requirement.** `product` and `version` must be a form a catalog
    can look up, filled by the pricing plugin, which owns provider knowledge. Core passes them to a
    later source unchanged and never maps engine names itself. If the first stage leaves them
    free-form, the later join forces provider logic into core.
  - **Phase conflict.** When a declared tag and a catalog date disagree, someone has to win. This
    is decided when the dates ship, not now. Record it as the dates trigger's first question.
  - **Price of the other license model.** #693 proposes two new optional doubles for "what the
    other model would cost". That is an alternative retail price, which is what `PriceOption` is
    for. Reuse it before adding fields. Watch that `PriceOption.model` already means the pricing
    model (Consumption, Reservation), so a license dimension may need its own field there instead
    of overloading `model`.

### Option D: `metadata` keys only (the issue's option 4)

- **Sketch**: Plugins report phase, dates, and license model as untyped `metadata` strings.
- **Appetite**: small.
- **Trade-offs**: It wins by needing no spec change. It loses on type safety, and it is forbidden
  as a stand-in for a planned field (finfocus#2384 "No workarounds for missing spec fields",
  aws-public#510 "Use only the pinned finfocus-spec version"). Rejected.
- **Rabbit holes**: Two plugins invent different keys, and a later typed field needs a migration.

## Recommendation

**Option C.** It is the only option where every admitted field has two fillers today, which is
the success metric in `problem.md` and constitution II. It follows the advisory side-list pattern
for the record (X) and keeps the service, the established pattern for price-free sources, for when
it has implementers. That avoids about 8 times the SDK work (XIII) for a contract nobody serves
yet. It unblocks #692 without waiting on flexera#42. It names the exact trigger for each deferred
piece, so a later answer from flexera#42 changes one stage rather than reopening the decision. It
stays inside constitution III, because plugins supply the phase, the prices, and later the dates,
and hosts compare them with the clock.

**License model:** a typed enum on both cost responses, which aws-public and azure-public both
fill. **License entitlements:** parked. Only Flexera (flexera#43, no verdict) is a candidate
source, so #693's own "Split if needed" clause applies.

## Out of Scope (for the recommended option)

- Phase start and end dates in the first stage (held by comment until two date sources exist).
- The lifecycle-source service (until flexera#42 is "go" or an endoflife.date plugin is filed).
- The license entitlements RPC (until a second source of license position exists).
- New optional doubles for the other license model's price (reuse `PriceOption` first, in #693).
- Choosing, building, or embedding any date source, and widening any plugin's data boundary.
- Field numbers: use the next free tags at implementation time. As of 2026-12-04 those are 19 on
  `GetProjectedCostResponse` and 9 on `EstimateCostResponse`, but other proto work may land first.
- Everything in `problem.md` Non-Goals.

## Assumptions to Validate

- aws-public and azure-public will each fill the phase, the phase prices, and the license model on
  the cost response once the field exists (aws-public#512, azure-public#120, aws-public#511,
  azure-public#119 point that way).
- A pricing plugin can name `product` and `version` in a catalog-lookup form without an external
  call (for example engine `PostgreSQL` and major version `13`).
- Holding dates by comment, rather than with `reserved`, leaves room to add them later without a
  `buf breaking` exception (the 557 and 585 precedent).
- #694 can read the support phase from the cost response without dates in the first stage. Its
  `standard_support_end` field would then follow the same dates trigger.
