# FOCUS SKU prices implementation

Extend SupplementalDatasetService with optional GetSkuPrices and capability 28.
Use a decimal string for exact prices. Keep preview eligibility and detail JSON opaque.
A separate service would duplicate dataset paging and discovery.

Follow spike #723. Use validateDatasetRequest and paginateScopedRecords to bind
tokens to the partition, effective window and page size. Avoid interpreting tiers or AI keys.

Use additive protobuf changes and generated Go, TypeScript and Python bindings.
Keep provider detection optional and share validator behavior with conformance.
Check compatibility against main and measure allocations on valid records.
