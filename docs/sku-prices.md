# SKU price catalogs

A catalog plugin can publish prices through `SupplementalDatasetService.GetSkuPrices`
without serving invoices or commitments. Check `PLUGIN_CAPABILITY_SKU_PRICES` (28)
before calling. An absent provider returns Unimplemented.

## Reading a catalog

For example, request `{"partition":"custom-public","pageSize":50}` and follow
`nextPageToken` until empty. Keep the partition, window and page size unchanged.
Omit the partition for all lists. A zero size selects 50 and sizes above 1000 select
1000. Negative sizes and tokens from a different query return InvalidArgument.

Supply both start and end or neither. Records overlap the half-open window when their
effective start precedes the requested end and their effective end follows the requested
start. An omitted effective bound is open. Replace the previous snapshot for the
same query after the entire walk succeeds.

A row might contain the following published price.

```json
{
  "partition": "custom-public",
  "serviceProviderName": "custom",
  "skuId": "compute-small",
  "skuPriceId": "public-small-hour",
  "unitPrice": "0.000000000000000001",
  "unitPriceType": "List",
  "pricingCurrency": "USD",
  "pricingUnit": "hour"
}
```

Rows are unique by partition, service provider, SKU price ID, contract ID, effective
start, pricing currency and unit price type. One SKU price ID can therefore match several
rows. To find the price for a cost row, match all of these:

- the service provider, SKU price ID and partition
- the effective period that contains the charge period start
- the contract ID from the charge's applied contract, or no contract for a list price
- the pricing currency
- one unit price type, such as `List`

Keep the decimal string intact. Eligibility and details are opaque JSON object strings.
The SDK does not interpret eligibility, apply discounts or compute charges.
The wire model covers a subset of the
[FOCUS SKU Price columns](https://github.com/FinOps-Open-Cost-and-Usage-Spec/FOCUS_Spec/tree/v1.5/specification/datasets/sku_price).

## Implementing a plugin

Implement `pluginsdk.SkuPriceProvider` and call `ValidateGetSkuPricesRequest`.
Filter records first, then call `PaginateSkuPrices` with the original request.
Use `ValidateGetSkuPricesResponse` to check each page and
`RunSkuPriceConformance` to check order and key uniqueness across pages.
Go clients expose `SupplementalDataset().IterateSkuPrices`. TypeScript clients
expose `SupplementalDatasetClient.skuPrices`. Python clients expose `get_sku_prices`.
