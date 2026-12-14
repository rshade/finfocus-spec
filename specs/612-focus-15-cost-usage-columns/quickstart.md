# Quickstart: Validate FOCUS 1.5 Columns and Gap Decisions

Run every command from the repository root.

## Prerequisites

```bash
npm ci
make generate            # regenerates Go and TypeScript bindings
(cd sdk/typescript && npm ci)
```

## Scenarios

| # | Scenario | Command | Expected |
| --- | --- | --- | --- |
| 1 | Wire fields 69-72 exist with the right types | `go test ./sdk/go/... -run 'Focus15FieldNumbers'` | pass |
| 2 | Field-name parity (dry run, mock, descriptor) | `go test ./sdk/go/testing/ -run 'TestFocus14_FieldNamesMatchProto\|TestFocus14_MockDryRunFieldParity'` | pass |
| 3 | V1 to V10 rules and unchanged records | `go test ./sdk/go/pluginsdk/ -run 'Focus15'` | pass |
| 4 | Consumption currency | `go test ./sdk/go/... -run 'PricingCurrency\|ISO4217'` | `Credits` and `ZZZ` pass, `usd` fails |
| 5 | Strict duration, base unchanged | `go test ./sdk/go/testing/ -run 'DurationType'` | per data-model table |
| 6 | JSON-LD hash default and raw opt-in | `go test ./sdk/go/jsonld/ -run 'RequesterDetails'` | no raw value by default |
| 7 | TypeScript setters | `cd sdk/typescript/packages/client && npx vitest run focus-record` | pass |
| 8 | No allocation regression | `go test -run '^$' -bench 'BenchmarkValidateFocusRecord' -benchmem ./sdk/go/pluginsdk/` | 0 allocs/op on records without the columns |
| 9 | Wire compatibility | `buf breaking` against `git archive origin/main proto buf.yaml` | pass |

See [data-model.md](data-model.md) for the rule tables and [contracts/focus15-contract.md](contracts/focus15-contract.md)
for the API.

## Benchmark A/B

Build test binaries for this branch and a detached `origin/main` worktree, then alternate runs and
compare medians (see CLAUDE.md, ITAM Benchmark Guard Pattern).
