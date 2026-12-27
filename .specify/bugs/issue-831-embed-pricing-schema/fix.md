# Bug Fix: Go validates PricingSpec documents against a stale schema copy

- **Slug**: issue-831-embed-pricing-schema
- **Fixed**: 2026-12-27
- **Assessment**: ./assessment.md
- **Status**: applied

## Summary

`pricing.ValidatePricingSpec` now compiles `schemas/pricing_spec.schema.json` itself, embedded by a new `schemas` Go
package. The string copy in `validate.go` is gone, so Go and ajv read the same file.

## Changes

| File | Change | Notes |
|------|--------|-------|
| `schemas/schemas.go` | added | Embeds the schema; `PricingSpec()` returns it as a string |
| `sdk/go/pricing/validate.go` | modified | Compiles `schemas.PricingSpec()`; `schemaJSON` removed |
| `sdk/go/pricing/validate_test.go` | added test | Every published example; fixtures renamed |
| `sdk/go/pricing/validate_invalid_test.go` | added test | `min_units` and `max_units` rejection; fixtures renamed |
| `sdk/go/pricing/resource_tags_test.go` | modified | Fixtures renamed |
| `CLAUDE.md`, `schemas/CLAUDE.md`, `sdk/go/CLAUDE.md`, `sdk/go/pricing/CLAUDE.md` | modified | Drift notes removed |

## Tests Added or Updated

- `TestValidatePricingSpec_PublishedExamples`: accepts every JSON file in `examples/specs/`, and fails if it finds none.
- `TestValidatePricingSpec_InvalidPricingTiers/pricing_tiers_using_min_units_instead_of_min_quantity`: rejects the old
  field name.
- `TestValidatePricingSpec_InvalidPricingTiers/pricing_tiers_using_max_units_instead_of_max_quantity`: rejects an unknown
  tier field on an otherwise valid tier. Added after review.
- Tier fixtures use `min_quantity` and `max_quantity`.

## Local Verification

- Tests first: before the fix, the four examples in the issue, the `min_units` row, and the three renamed valid
  fixtures failed.
- After the fix, `go test ./sdk/go/pricing/` passes.

## Deviations from Assessment

None.

## Follow-ups

- `ValidatePricingSpec` compiles the schema on every call. This predates the fix.
- Date `format` is not enforced, so `"effective_date": "not-a-date"` passes. This also predates the fix.
