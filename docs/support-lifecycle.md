# Support Lifecycle

`SupportLifecycle` tells a host when the price of a resource will change because its software is
leaving one support phase for another. A cost response carries it in `support_lifecycle` on
`GetProjectedCostResponse` (field 19) and `EstimateCostResponse` (field 9). It is advisory: it is
never summed into, or compared with, `cost_per_month`, `cost_monthly`, `cost_breakdown`,
`price_options`, or `region_prices`.

Pricing plugins that do not set the field stay valid, and their responses decode unchanged.

## Fields

| Field | Meaning |
| --- | --- |
| `product` | Catalog slug of the product the plugin priced, using `a-z`, `0-9`, `.`, `_`, and `-`, at most 128 bytes. Optional. |
| `version` | The provider's version string, verbatim, at most 128 bytes. Optional. |
| `current_phase` | The phase as of when the plugin computed the response. Not recomputed from the clock. |
| `phases` | Up to 16 `SupportPhaseWindow` entries in chronological list order. |
| `as_of` | When the phase data was last checked. Only well-formedness is checked. |

A window has a `phase` (`STANDARD`, `EXTENDED`, or `END_OF_LIFE`; `UNSPECIFIED` is not allowed in a
window), an optional inclusive `start`, an optional exclusive `end`, and an optional `monthly_cost`.
`monthly_cost` is the whole-resource monthly cost in that phase, in the response's currency and on
the response's monthly basis. Unset means unknown, and zero is a real price.

A lifecycle must carry a product, a current phase, or at least one window. A product and version
alone are a valid hint for a source (see below).

## Validation

`ValidateGetProjectedCostResponse` and `ValidateEstimateCostResponse` call the same rule. It rejects:

- a nil window, or a window whose phase is unspecified or unknown;
- a `monthly_cost` that is NaN, infinite, or negative;
- an `end` that is not after its `start`;
- dates that contradict list order: a `start` before an earlier `start`, an `end` after a later
  `start`, or an `end` before an earlier `start`;
- more than 16 windows, or a product or version over 128 bytes;
- a malformed `as_of`;
- a `support_lifecycle` on a dry-run projected response.

Errors wrap `ErrInvalidSupportLifecycle` and name the field, for example
`support_lifecycle.phases[0].end`. The rule reads no clock.

## Windows and dates

Windows are listed in chronological order, and any dates present must agree with that order. A
window may have no dates at all, as when a plugin knows the phases and prices but not the calendar.

Unset dates have one rule for each side:

- An unset `start` means the window is open at the beginning.
- An unset `end` on the **last** window is open-ended.
- An unset `end` on an **earlier** window runs to the next window's `start` when that is set.
  Otherwise the end is unknown, and the window does not settle any time.
- A window with neither date settles no time.

Unset never means unbounded in both directions. A reader that cannot settle a time reports unknown,
never zero.

### The two AWS extended tiers

Two windows may both be `EXTENDED`. They are told apart by list order and, when present, by their
dates. The lifecycle has no tier label. `examples/support-lifecycle/aws-eks-extended.json` lists
the first extended tier, then the second, then end of life.

## Readers

The Go SDK (`pluginsdk`) and the TypeScript client (`@rshade/finfocus-client`) provide the same
readers. Each takes the time as an argument and never reads the clock.

| Go | TypeScript | Answers |
| --- | --- | --- |
| `SupportPhaseAt(l, t)` | `supportPhaseAt(l, at)` | The phase of the one window whose dates contain `t`. Unknown when no window, or more than one, contains `t`. |
| `NextSupportTransition(l, t)` | `nextSupportTransition(l, at)` | The first window, in list order, that starts after `t`, with its start and monthly cost. |
| `TimeToEndOfLife(l, t)` | `timeToEndOfLife(l, at)` | Time until the first `END_OF_LIFE` window starts. Zero once that start has passed. Unknown when that window has no start. |
| `SupportPhaseMismatch(l, t)` | `supportPhaseMismatch(l, at)` | The reported phase, the phase the dates imply, and whether they differ. |
| `CheckSupportLifecycleConsistency(l, t)` | not provided | Advisory warnings built on the mismatch reader. |

Go returns a `(value, ok)` pair and TypeScript returns `undefined` for unknown. A reader never
returns zero to mean unknown.

A phase value that the SDK does not define reads as `UNSPECIFIED`, with one warning per value.

## Past support end

When the dates imply a phase later than the reported one (the order is `STANDARD`, `EXTENDED`,
`END_OF_LIFE`), the host should show a "past support end" flag. The mismatch never changes the
response: the plugin's phase and prices stand, and validation still passes.

An `UNSPECIFIED` reported phase is not a mismatch. The host derives the calendar phase from the
dates in that case.

## Never summed

The lifecycle is advisory. A host shows the price change from the windows' `monthly_cost` values
and never adds them to the primary cost. A saving is a host calculation from two plugin-supplied
prices, and core, not the SDK, makes it.

## Lifecycle source

`SupportLifecycleSourceService.GetSupportLifecycles` answers a price-free batch. Each item is a
`ProductLookup`: a resource descriptor plus optional `product` and `version` hints. The pricing plugin
reports the hints from `SupportLifecycle.product` and `version`. The source maps the descriptor and the
hints to its own catalog. Core never maps provider products itself.

- A batch holds 1 to 100 items. An empty batch, a larger batch, or an invalid item is `INVALID_ARGUMENT`.
  The oversize error carries the `BATCH_TOO_LARGE` reason in the lifecycle source domain, and
  `pluginsdk.IsBatchTooLarge` recognizes it.
- Results align one to one with the items, in order. A result holds a lifecycle, a per-item
  `ResourceError`, or neither. Neither means the product is unknown, which is a normal answer and not an
  error. A failed lookup is a per-item error, never an empty result.
- A source answer carries dates only. `current_phase` is unspecified and every window's `monthly_cost` is
  unset. `ValidateSourceSupportLifecycle` rejects a set phase or a set cost, including a zero cost.
- A per-item error has a non-OK code and never sets `resource_type_unsupported`.

A plugin that implements `SupportLifecycleSourceProvider` gets the service from `Serve` in gRPC and Connect
mode. The service is listed in the Connect health checker and infers `PLUGIN_CAPABILITY_LIFECYCLE_SOURCE`.
A source-only plugin should set `PluginInfo.Capabilities` explicitly, because inference also adds the four
pricing capabilities. `Serve` logs a warning otherwise.

Coverage is advertised in `GetPluginInfoResponse.supported_lifecycle`, set with
`pluginsdk.WithSupportedLifecycle`. Resource-type entries follow `supported_resources`, but the
providers subset rule does not apply, because a source may cover keys the plugin does not price.
`billing_modes` and `regions` must be empty. A host skips the source only when the map has a key for
the resource's provider and no entry matches the resource type (`pluginsdk.AdvertisesLifecycle`). A
missing map or a missing key means the host consults the source. Sources are never asked through
`Supports`.

Hosts call `pluginsdk.ValidateGetSupportLifecyclesResponse(req, resp)` on every answer. The TypeScript
client is `SupportLifecycleSourceClient` with `getSupportLifecycles`. The reference source is
`plugintesting.MockSupportLifecycleSource`, and `plugintesting.RunSupportLifecycleSourceConformance` checks
any source.

## Merging a source answer

Core chooses which records to join. Go callers use `merged, warns := pluginsdk.MergeSupportLifecycle(plugin, source)`.
TypeScript callers use `const { lifecycle, warns } = mergeSupportLifecycle(plugin, source)`.
Both helpers return an independent copy. A missing plugin starts with an empty record.
Check `warns` for skipped dates or a rejected merge. The following rules apply.

1. Match windows by phase and occurrence. The first `EXTENDED` window of the plugin pairs with the first
   `EXTENDED` window of the source, the second with the second, and so on.
2. A matched window keeps the plugin's phase and `monthly_cost`. It takes any `start` or `end` it lacks from
   the source. The plugin wins a conflict, and a disagreement never changes the plugin's phase or price.
3. A plugin window with no match is unchanged.
4. A source window with no match, for example an `END_OF_LIFE` window the plugin does not list, is appended
   with its `monthly_cost` unset.
5. A plugin with no windows takes the source's windows, with no costs.
6. When a phase has windows on both sides in different numbers, no dates merge for that phase and the host
   warns. Two `EXTENDED` plugin windows against one source window is such a case.
7. A merge that would break the ordering rule is not applied, and the host warns.
8. After the merge, when the dates imply a phase later than the plugin's reported phase, the host shows the
   past support end flag.

The shared fixture `sdk/go/testing/testdata/support_lifecycle_merge_cases.json` replays these rules in Go
(`sdk/go/pluginsdk/support_lifecycle_merge_test.go`) and TypeScript
(`sdk/typescript/packages/client/test/support-lifecycle-merge.test.ts`).
`examples/support-lifecycle/merge-example.md` works one case through.

## Examples

The provider examples under `examples/support-lifecycle/` are protojson responses for AWS (EKS), Azure
(AKS Long Term Support), GCP (GKE), and Kubernetes. Their prices and dates are illustrative. A Go test
loads each file, validates it, and checks that the reported phase agrees with its dates at `as_of`.

The merge walkthrough is in `examples/support-lifecycle/merge-example.md`.
