# Bug Verification: Go validates PricingSpec documents against a stale schema copy

- **Slug**: issue-831-embed-pricing-schema
- **Tested**: 2026-12-27
- **Assessment**: ./assessment.md
- **Fix**: ./fix.md
- **Result**: verified

## Summary

The bug no longer reproduces. Go accepts all nine JSON files in `examples/specs/` and rejects `min_units` and
`max_units`, as ajv does. No regressions were found.

## Checks Performed

| Check | Command / Action | Result | Notes |
|-------|------------------|--------|-------|
| Reproduction (post-fix) | `TestValidatePricingSpec_PublishedExamples` | pass | 9 of 9; 5 of 9 before the fix |
| New / updated tests | `go test ./sdk/go/pricing/` | pass | |
| Mutation | Allow unknown tier fields in the schema | pass | Only the `max_units` row fails, as intended |
| Outside consumer | Import the package from a separate module | pass | The embedded file resolves |
| Regression suite | `make test`, integration, and conformance tests | pass | |
| Generated code | `make generate`, `make buf-lint`, `buf breaking` | pass | No diff, no breaks |
| Lint | `make lint-go`, `make lint-markdown`, `make lint-yaml` | pass | |
| Schemas and examples | `make validate-npm` | pass | |

## Residual Risks

- Documents that use `min_units` or `max_units` passed Go validation before and now fail. The published schema already
  rejected them.

## Recommendation

Close the bug when the pull request merges.
