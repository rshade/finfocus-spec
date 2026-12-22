# CLAUDE.md - Rate Card Package

## Rate Card Pattern (630-rate-card-format)

- `sdk/go/ratecard` reads a price list that a user writes. One `catalog` kind: final rates, exact match, no fallback.
  Nothing in it takes a quantity or calculates a price; plugins do that (owner decision, Constitution III). A card never
  crosses gRPC, so there is no proto message.
- `testdata/cases.json` is the contract for parsers in every language. Change a rule in
  `specs/630-rate-card-format/contracts/card-format.md` and the cases first, then in Go. A refused card holds one mistake.
  `TestSharedCasesCoverEveryRule` fails when a requirement has no case.
- `Parse` reads `yaml.Node` text, never decoded values: decoding reads `010` as 8 and shortens long decimals, and nodes
  don't report repeated keys, so `readFields` does. `version` and `kind` are checked before any other field.
- Raw U+0085, U+2028 and U+2029, and U+FEFF after the first character, are refused before decoding. Both YAML
  libraries end a line there, so a hidden one can change a quoted SKU or turn part of a comment into a rate line, and
  comparing the two parsers can't show it.
- `yaml.v3` often reports invalid YAML one line too low, so that `CardError` has no `Lines` and says "near line N".
- Conflicts are tracked by position in `rates`, not by line number: a JSON card can have every rate on one line.
- `schemas/rate_card.schema.json` is for editors only. `schema_test.go` checks that it and the parser agree on fields.
- `sdk/python/src/finfocus/ratecard.py` is a native parser, not a Go rules bridge call: no helper process, no gRPC
  import. A rule change needs the contract, the cases, Go and Python together. `test_ratecard.py` runs the same cases
  on PyYAML's libyaml and pure Python scanners; break a rule in both languages to prove that a shared case covers it.
- PyYAML's pure Python scanner is quadratic on nesting (20 s for 20,000 lists), hence `_MAX_DEPTH`.
- ISO codes for Python live once, in `finfocus/_currencies.py`; `test_currency_list_matches_go` compares them with Go.
- Cases, examples and docs use invented SKUs and regions, and example rates are `1.00`. Vendor cards belong in the
  vendor's plugin.
