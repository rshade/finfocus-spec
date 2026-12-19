# Quickstart: Checking the Rate Card Format

Run these from the repository root after implementation.

## 1 The reference parser follows every case

```bash
go test -count=1 ./sdk/go/ratecard/
```

Expected: pass. This covers SC-001, SC-003, SC-004 and SC-007, the schema drift test, the rule coverage test, and the
check that a lookup makes no allocations.

## 2 No input crashes the parser

```bash
go test -run '^$' -fuzz FuzzParse -fuzztime 60s ./sdk/go/ratecard/
```

Expected: no failures.

## 3 Speed

```bash
go test -run '^$' -bench . -benchmem ./sdk/go/ratecard/
```

Expected: a 1,000-line card loads in under 100 ms (SC-006), and a lookup shows `0 allocs/op`.

## 4 A second parser agrees

Run `sdk/go/ratecard/testdata/cases.json` through a separately written parser in another language, following
[contracts/card-format.md](contracts/card-format.md) and [contracts/cases-format.md](contracts/cases-format.md).

Expected: the same result for every case (SC-002). Record the language, YAML library and case count in the PR.

## 5 The Python SDK's parser

With the Python SDK's wheel and `pytest` installed, as [its README](../../sdk/python/README.md) describes:

```bash
python -m pytest sdk/python/tests/test_ratecard.py
```

Expected: pass. This runs the same cases as step 1 on each PyYAML scanner that is installed (FR-027).

## 6 Schema and the rest of the repository

```bash
npm run validate
make test
make lint
```

Expected: all pass.

## 7 Write a card by hand

Follow `docs/rate-card.md` to change one example. Then mistype a unit, and check that the error names `rates[i].unit`
and the right line.
