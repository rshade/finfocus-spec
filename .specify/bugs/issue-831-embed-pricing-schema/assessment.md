# Bug Assessment: Go validates PricingSpec documents against a stale schema copy

- **Slug**: issue-831-embed-pricing-schema
- **Created**: 2026-12-27
- **Source**: <https://github.com/rshade/finfocus-spec/issues/831> (host: github.com, allowlisted)
- **Verdict**: valid
- **Severity**: medium

## Report (summarized)

"fix(pricing): validate PricingSpec documents against the published schema". `pricing.ValidatePricingSpec` uses a
hand-maintained string copy of `schemas/pricing_spec.schema.json`. The copy is behind, so Go and ajv disagree about
which documents are valid.

## Symptom

Go rejects 4 of the 9 JSON files in `examples/specs/`, and accepts tiers with `min_units`, which the published schema
rejects. Both validators should give the same answer.

## Reproduction

1. On `f020cbc8`, call `pricing.ValidatePricingSpec` on every `examples/specs/*.json` file.
2. It rejects `aws-ec2-t3-micro` (`assumptions`, `unit`), `aws-lambda-not-implemented` and `aws-s3-tiered-pricing`
   (`billing_mode`), and `gcp-storage-standard` (`min_units` missing).
3. `make validate-npm` accepts all nine.

## Suspected Code Paths

- `sdk/go/pricing/validate.go`: the `schemaJSON` constant is the stale copy; `getCompiledSchema` compiles it.
- `schemas/pricing_spec.schema.json`: the published schema, titled v0.2.0. The copy is titled v0.1.0.

## Root Cause Hypothesis

The schema was updated without its copy, and no test compares the two. Confidence: high. A normalized diff shows the
copy lacks `tiered`, `not_implemented`, `unit`, `assumptions`, and the tier `description`, and names the tier bounds
`min_units` and `max_units` instead of `min_quantity` and `max_quantity`. The tier `description` is not in the issue.

## Proposed Remediation

**Preferred**: add a `schemas` Go package beside the JSON file that embeds it with `go:embed`, and compile that content
in `validate.go`. Delete `schemaJSON`. `go:embed` cannot reference a parent directory, so the package has to live there.

**Alternatives**:

- Keep the copy and add a comparison test. Every schema change would still need two edits.

**Files likely to change**:

- `schemas/schemas.go` (new)
- `sdk/go/pricing/validate.go`
- `sdk/go/pricing/validate_test.go`, `validate_invalid_test.go`, `resource_tags_test.go`
- `CLAUDE.md`, `schemas/CLAUDE.md`, `sdk/go/CLAUDE.md`, `sdk/go/pricing/CLAUDE.md`

**Tests to add or update**:

- `ValidatePricingSpec` accepts every JSON file in `examples/specs/`.
- `ValidatePricingSpec` rejects a tier that uses `min_units`.
- Existing tier fixtures move to `min_quantity` and `max_quantity`, so the negative rows still fail for their own reason.

## Risks & Considerations

- Documents that use `min_units` or `max_units` pass Go validation today and will fail. The published schema already
  rejects them. Call this out in the release notes.
- The `schemas` package is a new public import path. It cannot be `internal`, because `sdk/go/pricing` imports it.

## Open Questions

None.
