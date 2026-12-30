# Quickstart: Verify Split Charges

Prerequisites: `npm ci`, `npm --prefix sdk/typescript ci`, and the tools in `mise.toml`.

```bash
make generate && git diff --stat
go test ./sdk/go/testing/ -run 'SplitCharge|KeepableBilledDays|BilledCoverage'
go test ./sdk/go/pluginsdk/ -run 'SplitCharge|KeepableBilledDays|ValidateActualCostResponse|Batch'
python -m pytest sdk/python/tests -k split_charge
npm --prefix sdk/typescript run build
npm --prefix sdk/typescript/packages/client test
go test -run '^$' -bench 'ValidateActualCostResponse|SplitCharge' -benchmem ./sdk/go/pluginsdk/
```

`go test -run` passes when nothing matches, so look for "no tests to run".

The example: a database has $12 of usage on each day from December 1 to 10 and one $100 fee for the ten days, with
billed coverage and every day settled.

| Fee returned as | Validates | Total | Split check | Days to keep |
| --- | --- | --- | --- | --- |
| Ten $10 shares | yes | $220 | passes | ten days of $22 |
| $55, then nine $5 shares | yes | $220 | passes | $67, then nine days of $17 |
| One unsplit result | yes | $220 | passes (no shares) | error naming the result and December 1 to 11 |
| Ten $11 shares | yes | $230 | fails: more than the charge | error naming the charge |

Also expected:

- A charge from 08:00 UTC on December 1 accepts a share dated December 1 at midnight, and rejects one dated November 30.
- Five $10 shares pass the split check and fail the complete check.
- The conformance check passes the mock with split charges, skips the default mock, and fails a plugin whose shares
  depend on the window.
- The validation benchmark reports the same allocs/op as `main`.

Compare the proto with `main` as `CLAUDE.md` describes: extract `origin/main` and run `buf breaking` against it.
