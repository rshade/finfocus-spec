# License Model

A cost response can say which license arrangement its primary price assumed, and can report the price of
the other arrangement too. A host can then show what switching would cost without recomputing either
price. This page covers the fields, the monthly basis, and the guidance for plugin developers on emitting a
license recommendation.

## Fields

Both `GetProjectedCostResponse` and `EstimateCostResponse` carry the same license fields. Projected cost
uses fields 20 to 25, and estimate cost uses fields 10 to 15.

| Field | Type | Meaning |
| --- | --- | --- |
| `license_model` | `LicenseModel` | The arrangement the primary price assumed: `INCLUDED`, `BRING_YOUR_OWN`, or `NONE`. `UNSPECIFIED` is the default and means the plugin did not say. |
| `license_included_monthly_cost` | optional double | The whole-resource monthly price with the license included. Unset means not priced. |
| `bring_your_own_monthly_cost` | optional double | The whole-resource monthly price with the organization's own license. Unset means not priced. |
| `license_publisher` | string | The publisher hint, at most 128 bytes. |
| `license_product` | string | The product hint, at most 128 bytes. |
| `license_edition` | string | The edition hint, at most 128 bytes. |

The two prices are optional doubles. Presence means the plugin priced that model. A real zero is a real
price and is distinct from unset. Use a non-nil pointer in Go, or a field check in other SDKs, to tell them
apart.

The model and each price are independent. Either price may be set alone, and any model value may be
paired with either. `LICENSE_MODEL_NONE` means the resource carries no license fee, so a price can still be
reported alongside it when the plugin has one.

## Monthly basis

Each price is a whole-resource monthly cost in the response's currency. It is on the same monthly basis and
under the same assumptions as `cost_per_month` or `cost_monthly`, so a host can subtract one price from the
other directly.

The prices are advisory. They are never summed into the primary cost, and they are never compared with it.
`cost_per_month` and `cost_monthly` remain the amount the plugin priced under its own model.

## The saving

Core computes any saving from the two plugin-supplied prices. The plugin does not send a saving field on the
cost response, and the SDK does not compute one. A host that shows "switching saves X" takes X from the
difference between the two prices, and only when both are set.

The saving is conditional. It assumes the organization can use the other arrangement. A price for bring
your own is only worth showing as a saving when the organization holds a license it can apply, and the cost
response does not say whether it does. Hosts must label the saving as conditional, for example "if a license
is available, saves X".

## Guidance for plugin developers

- **Fill both prices when you can price both.** When the plugin knows the included and bring-your-own
  prices, report both alongside the model it priced. A host can then compare them without asking again.
- **Set the model you priced.** The primary price should match the model named in `license_model`. Use
  `LICENSE_MODEL_NONE` for a resource that carries no license fee, not `UNSPECIFIED`.
- **Emit a license recommendation only when you also know the entitlement.** A recommendation that names
  a target model says the organization could use that license. Send one only when the plugin, or a source
  it trusts, knows the organization holds that license. Otherwise report the two prices and leave the
  recommendation out.
- **Never infer the phase or the model from the presence of a price.** A price being set does not mean the
  plugin priced that model, and a missing price does not mean the model is unavailable. Read `license_model`
  for the model and the two prices for the amounts.

### Emitting a license recommendation

A recommendation names its target in `target_license_model`. The target is valid only on a `MODIFY` or
`MIGRATE` action. `UNSPECIFIED` is valid on every action and is the default for every recommendation that
does not name a license.

Use `pluginsdk.NewLicenseRecommendation` to build one. Pass the savings and currency that the plugin
computed, and the SDK does not compute a saving for it. Place the plugin's saving in `impact`. Do not put it
in any license field. `ValidateRecommendation` then checks the target and the rest of the record.

```go
rec := pluginsdk.NewLicenseRecommendation(
    "vm-42-byol", pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, 350, "USD",
)
if err := pluginsdk.ValidateRecommendation(rec); err != nil {
    return nil, err
}
```

Hosts may filter recommendations by `target_license_model`. Savings stay in `impact`, and a host should not
reorder recommendations by the license target.

## License entitlements

`LicenseEntitlementSourceService.GetLicenseEntitlements` reports the licenses an organization owns. A host
asks for them with the `license_publisher`, `license_product`, and `license_edition` hints from a cost
response, so the saving above can be read as "if a license is available". The service is separate from
`SupplementalDatasetService` and is not resource-scoped, so it has no coverage field.

Each entitlement carries a publisher, a product, an optional edition, a metric (unspecified, core, processor,
user, device, or other), `owned`, and optional `consumed` and `available` quantities. Unset `consumed` or
`available` is unknown, not zero. `owned` is finite and non-negative, and so are `consumed` and `available`
when set. The validators do not check that `available` equals `owned` minus `consumed`; a source may reserve
or overallocate. `CheckLicenseEntitlementArithmetic` reports that difference as an opt-in warning.

The unique key of an entitlement is `publisher`, `product`, `edition`, `metric`, and `agreement_id`. An
empty `agreement_id` is one value, so a source that does not split agreements returns one record per key,
and a source that does split them returns one record per agreement. Hosts that want a combined figure sum
the records themselves. Records come back in key order.

Requests take optional case-insensitive `publisher`, `product`, and `edition` filters and an optional
`as_of`; an unset `as_of` means now. Paging follows the supplemental datasets: a page size of 0 means 50, a
size above 1000 clamps to 1000, a negative size is `INVALID_ARGUMENT`, and `total_count` is exact. A page
token is scoped to the filters and the effective page size, so a token issued for one request is rejected by
another with `INVALID_ARGUMENT`. A completed filtered walk is a snapshot as of the request's `as_of`.

A plugin serves the service by implementing `pluginsdk.LicenseEntitlementProvider`. It is registered on gRPC
and Connect, listed in the Connect health checker, and inferred as `PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS`.
A plugin without the provider answers `Unimplemented` on both transports.

Go validators are `ValidateLicenseEntitlement`, `ValidateGetLicenseEntitlementsRequest`,
`ValidateGetLicenseEntitlementsResponse`, and `PaginateLicenseEntitlements`, in `sdk/go/testing` and aliased in
`pluginsdk`. `MockLicenseEntitlementSource` is the reference source, and `RunLicenseEntitlementConformance`
checks a source over an in-memory connection. The TypeScript client is `LicenseEntitlementSourceClient`, with
`getLicenseEntitlements` and a `licenseEntitlements` iterator that follows the page token.

## Validation

`ValidateGetProjectedCostResponse`, `ValidateEstimateCostResponse`, and `ValidateRecommendation` apply these
rules:

- an unknown `license_model` value is rejected;
- a license price that is NaN, infinite, or negative is rejected, and the error names the field;
- a hint over 128 bytes is rejected;
- any license field on a dry-run projected response is rejected, as for price options and lifecycle;
- a known `target_license_model` on an action other than `MODIFY` or `MIGRATE` is rejected, and an unknown
  target is rejected on any action.

Responses that carry none of these fields are valid, and they keep the old behavior. Plugins built before
this change send none of them.

## Examples

Worked examples are in `examples/support-lifecycle/license/`. They cover an AWS RDS license-included and
bring-your-own pair, an Azure Hybrid Benefit pair, and a GCP and a Kubernetes case that show
`LICENSE_MODEL_NONE`. The examples are validated by `sdk/go/pluginsdk/license_examples_test.go`.

The support lifecycle fields are documented in [support-lifecycle.md](./support-lifecycle.md).
