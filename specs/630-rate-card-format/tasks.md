# Tasks: Shared Rate Card Format

**Input**: Design documents from `specs/630-rate-card-format/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md),
[contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: Required. Each test task comes before the code it covers, and must fail first for the reason it names.

**Format**: `[ID] [P?] [Story] Description`. `[P]` means the task can run in parallel: it uses different files and
depends on no unfinished task. Every new Go file starts with the Apache 2.0 header used in `sdk/go/pluginsdk/policy.go`.

## Phase 1: Setup

- [X] T001 Confirm `go test ./sdk/go/...` and `npm run validate` pass on the branch before any change, and record any
  existing failure in the PR notes
- [X] T002 Create `sdk/go/ratecard/ratecard.go` with the package comment: what a card is, that the plugin does all
  arithmetic, and a link to `docs/rate-card.md`

---

## Phase 2: Foundational

**Purpose**: Exported symbols that compile, so each story's tests fail on behavior and not on missing names.

- [X] T003 [P] Declare `CardError`, `LookupError`, `ErrInvalidCard`, `ErrNoRate`, `ErrRegionRequired`,
  `ErrInvalidVocabulary` and `ErrInvalidQuery` in `sdk/go/ratecard/errors.go`, as in `contracts/go-api.md`. `CardError`
  text gives the path, the lines and the reason. `LookupError` text names the SKU, plan, unit, region and date
- [X] T004 [P] Declare the ten standard unit constants and `StandardUnits()` (returns a copy) in
  `sdk/go/ratecard/units.go`: `instance-hour`, `gpu-hour`, `vcpu-hour`, `gib-hour`, `gib-month`, `gb-month`, `gib`,
  `ip-hour`, `ip-month`, `thousand-requests`
- [X] T005 Declare `Version`, `Kind`, `MaxCardBytes`, `Vocabulary`, `Card` and its methods, `Query`, `Line` and `Rate`
  in `sdk/go/ratecard/ratecard.go`, `lookup.go` and `scalar.go`, as in `contracts/go-api.md`. `Parse` and `Lookup`
  return a "not implemented" error
- [X] T006 Write the case runner in `sdk/go/ratecard/cases_test.go` for `contracts/cases-format.md`: refuse unknown
  fields and duplicate names in `cases.json`, apply `pad_to_bytes`, and compare the path, lines (when present), rate
  text, line number, lookup error and staleness. Add a valid base card as the first case in
  `sdk/go/ratecard/testdata/cases.json` and confirm it fails with "not implemented"

**Checkpoint**: The package compiles and one case fails.

---

## Phase 3: User Story 1 - Load a card and get the one right rate (P1)

**Goal**: A valid card loads, and a lookup returns one exact rate or a clear error.

**Independent Test**: Every case with `lookups` passes.

### Tests for User Story 1

- [X] T007 [US1] Add loading cases to `sdk/go/ratecard/testdata/cases.json`: a GPU cloud card, a card with regions and a
  self-hosted VM card, all with invented names; block and flow style; comments; CRLF; a byte order mark; the same card
  as JSON; quoted `"no"` and `"00123"` as text; quoted and unquoted dates; a non-standard unit such as `credit` that the
  vocabulary lists; a user-invented plan with no plan list; rates `0`, 12 digits before the point and 18 after it; and
  `pad_to_bytes` of 1048576
- [X] T008 [US1] Add lookup cases to `sdk/go/ratecard/testdata/cases.json` for every row of the result table in
  `data-model.md`: the day before, on and after a rate change; before the first start date; on and after an end date; a
  gap between two lines; lines without a region looked up with and without one; a region with no line; an unknown SKU,
  plan and unit; a difference in case only; and `stale` on the review date (false) and the day after (true)
- [X] T009 [P] [US1] Write Go-only tests in `sdk/go/ratecard/ratecard_test.go`: `Lines` returns a copy in card order;
  `Rate.Rat()` is exact for 12 and 18 digits; a `time.Time` in another time zone uses its UTC date; `errors.Is` and
  `errors.As` work for each error; empty `Units` gives `ErrInvalidVocabulary`; an empty SKU, plan or unit, or a zero
  `On`, gives `ErrInvalidQuery`; a successful `Lookup` makes 0 allocations; concurrent lookups pass under `-race`

### Implementation for User Story 1

- [X] T010 [US1] Decode the card into `yaml.Node` and read its fields in `sdk/go/ratecard/decode.go`. Keep each value's
  text and its key's line. Return `ErrInvalidCard` for text that isn't YAML or a mapping
- [X] T011 [US1] Read valid rates, text and dates from node text, never from decoded values, in
  `sdk/go/ratecard/scalar.go`. Implement `Rate.String` and `Rate.Rat`
- [X] T012 [US1] Implement `Parse` in `sdk/go/ratecard/ratecard.go` and `Lookup` and `IsStale` in
  `sdk/go/ratecard/lookup.go`. Index the lines by SKU, plan and unit. Return `ErrRegionRequired` when those lines name
  regions and the query has none

**Checkpoint**: All `lookups` cases pass. Don't release yet: lookups are only safe once Phase 4 refuses bad cards.

---

## Phase 4: User Story 2 - A mistake in a card stops, and says where (P1)

**Goal**: Every detectable mistake is refused, with its path and lines.

**Independent Test**: Every case with `error` passes.

### Tests for User Story 2

Each card holds one mistake and would load without the rule it tests.

- [X] T013 [US2] Add value cases to `sdk/go/ratecard/testdata/cases.json`. Rates: `010`, `0_10`, `1_50`, `0o10`,
  `0b10`, `0x10`, `1:30`, `4e-2`, `+1.00`, `-1`, `-0`, `.5`, `1.`, `00.10`, `.inf`, `.nan`, `true`, `~`, `null`, empty,
  quoted `"1.00"`, 13 digits before the point, 19 after it, and a block. Dates: `2027-1-1`, `2027-02-30`, a date with a
  time, and year `0000`. Text: empty, leading and trailing spaces, a trailing no-break space, a control character, a
  block, and unquoted `no`, `Off`, `y`, `true`, `~`, `00123` and `1:30`. Currency: `usd`, `US` and `ZZZ`
- [X] T014 [US2] Add structure cases to `sdk/go/ratecard/testdata/cases.json`: each required field missing; an unknown
  field at the top and in a rate line; a repeated key at each level and in JSON; empty `rates`; `rates` and a rate line
  of the wrong type; an anchor, alias, inline merge key and explicit tag; a second document; an empty card; a card that
  isn't a mapping; invalid YAML; and `pad_to_bytes` of 1048577. Version `2`, quoted `"1"`, and another kind that also
  has fields this format doesn't know: the error is on `version` or `kind`
- [X] T015 [US2] Add rule cases to `sdk/go/ratecard/testdata/cases.json`: a unit not in the list, and a plan, SKU and
  region not in a given list; a mix of lines with and without a region, in both orders; two open-ended lines; a line
  that starts before another ends; lines out of date order that overlap; and an end date equal to and before the start.
  Overlap and region-mix cases expect both lines
- [X] T016 [US2] Add a coverage test to `sdk/go/ratecard/cases_test.go`: every requirement in FR-001, FR-002 and FR-005
  to FR-019 is named in `rules` by at least one case, and each rule that refuses cards is named by an `error` case
- [X] T017 [P] [US2] Add `FuzzParse` to `sdk/go/ratecard/fuzz_test.go`, seeded from `cases.json`: no panic; every error
  is a `CardError`; every rate in a loaded card matches the rate pattern; and no two loaded lines can answer one query

### Implementation for User Story 2

- [X] T018 [US2] In `sdk/go/ratecard/decode.go`, refuse cards over 1 MiB before decoding, text that isn't UTF-8, more
  than one document, anchors, aliases, tags and blocks. Check `version` and `kind` first, then unknown, repeated and
  missing fields
- [X] T019 [US2] In `sdk/go/ratecard/scalar.go`, apply the value rules in `contracts/card-format.md` exactly: rate
  `^(0|[1-9][0-9]{0,11})(\.[0-9]{1,18})?$` unquoted; date `YYYY-MM-DD`, year 0001 to 9999; text not empty, no leading or
  trailing Unicode whitespace, no control characters; unquoted text starts with an ASCII letter and isn't `y`, `n`,
  `yes`, `no`, `on`, `off`, `true`, `false` or `null` in any case. Check the currency with `currency.IsValid`
- [X] T020 [US2] In `sdk/go/ratecard/rules.go`, check the vocabulary, the date order, the region mix and the overlaps.
  Report both lines in ascending order, and the same pair on every run
- [X] T021 [US2] Run `go test -race -count=1 ./sdk/go/ratecard/` and then
  `go test -run '^$' -fuzz FuzzParse -fuzztime 60s ./sdk/go/ratecard/`. Add a case to
  `sdk/go/ratecard/testdata/cases.json` for each failure the fuzz test finds

**Checkpoint**: All cases pass. User Stories 1 and 2 are complete together.

---

## Phase 5: User Story 3 - A parser in another language follows the same rules (P2)

**Goal**: Prove that the contract and cases are enough to write a second parser.

**Independent Test**: A separately written parser passes every case.

- [X] T022 [US3] Outside the repository, write a throwaway Python parser with PyYAML from
  `specs/630-rate-card-format/contracts/card-format.md` and `contracts/cases-format.md` only, without reading the Go
  code. Run every case in `sdk/go/ratecard/testdata/cases.json` through it
- [X] T023 [US3] Settle each disagreement in the contract first, then in `sdk/go/ratecard/testdata/cases.json` and the
  Go code. Record the final case count and the PyYAML version in `specs/630-rate-card-format/research.md`
- [X] T024 [US3] Write `sdk/go/ratecard/README.md`: how to load a card and look up a rate in Go, and how a parser in
  another language uses the shared cases. Keep its Go code the same as a compiled example in
  `sdk/go/ratecard/example_test.go`

**Checkpoint**: Two parsers agree on 100% of the cases.

---

## Phase 6: User Story 4 - Write a card from the documentation (P3)

**Goal**: A user can write a valid card from the docs and an example.

**Independent Test**: Both examples load, and editing one by following the page gives a valid card.

### Tests for User Story 4

- [X] T025 [US4] Write `sdk/go/ratecard/schema_test.go`: the schema's field names, required fields, version and kind
  equal the parser's; every case that loads is valid against the schema; a card with an unknown field isn't; and both
  files in `examples/rate-cards/` load and are valid

### Implementation for User Story 4

- [X] T026 [P] [US4] Write `schemas/rate_card.schema.json` (draft 2020-12, like `plugin_manifest.schema.json`) with a
  description for each field and the standard units as `examples`, not an `enum`
- [X] T027 [P] [US4] Write `examples/rate-cards/gpu-cloud.yaml` and `examples/rate-cards/self-hosted-vm.yaml` with
  invented SKUs and regions, every rate `1.00`, a comment that the rates are fake, and the editor schema line. Add
  `examples/rate-cards/README.md`
- [X] T028 [P] [US4] Write `docs/rate-card.md` with two parts. For users: the fields, the units, a rate that changes on
  a date, regions, common errors, editor setup, and that no parser can catch a wrong but valid number. For plugin
  authors: each point of FR-024, choosing a vocabulary, where to show the name and staleness (`billing_detail` for a
  projected cost, `source` for an actual cost, a log for `EstimateCost`), and how a card differs from `PricingSpec` and
  how to answer `GetPricingSpec` (FR-025)
- [X] T029 [US4] Add a script for the new schema to `package.json` and include it in `npm run validate`
- [X] T030 [P] [US4] Link the new pages from `README.md`, `docs/README.md` and `examples/README.md`

**Checkpoint**: All four stories work.

---

## Phase 7: Polish

- [X] T031 [P] Write `sdk/go/ratecard/benchmark_test.go`: load 10, 100 and 1,000 lines, and look up in 1,000 lines.
  Confirm a 1,000-line card loads in under 100 ms (SC-006) and a lookup makes 0 allocations
- [X] T032 [P] Add the package to the structure lists in `CLAUDE.md`, `AGENTS.md`, `GEMINI.md` and `sdk/go/CLAUDE.md`,
  with a short pattern note. Edit by hand; don't run `update-agent-context.sh`
- [X] T033 Add the three rules found while planning (control characters, blocks, year `0000`) to section 5.3 of
  `docs/superpowers/specs/2026-12-18-rate-card-format-design.md`, and link it to the spec as the current source
- [X] T034 Run `make test`, `make lint` and `npm run validate`, and every step in
  `specs/630-rate-card-format/quickstart.md`
- [X] T035 Review the whole branch with the `local-cli-review` skill. Reproduce each finding before fixing it
- [X] T036 Set the status in `specs/630-rate-card-format/spec.md` to Complete and write `PR_MESSAGE.md` with the
  second-parser result and the changes the VM plugin has to make. Don't edit `CHANGELOG.md`

---

## Phase 8: Python SDK parser (FR-027)

Added on 2026-12-19, when the owner decided that Python support belongs in this feature.

- [X] T037 [US3] Write `sdk/python/tests/test_ratecard.py` first: every shared case on both PyYAML scanners, then the
  Python-only behavior, such as time zones, `Decimal`, exceptions and wrong arguments
- [X] T038 [US3] Write `sdk/python/src/finfocus/ratecard.py`, share the currency list through
  `sdk/python/src/finfocus/_currencies.py`, and add PyYAML to `sdk/python/pyproject.toml`
- [X] T039 [US3] Compare it with the Go parser on randomly changed cards, and break each rule in turn. Add a shared case
  for any rule that no case covers, and record new differences in `contracts/card-format.md`
- [X] T040 [US4] Document it in `sdk/python/README.md`, with an example that a test runs, and in `docs/rate-card.md`

---

## Dependencies & Execution Order

- **Setup (T001 to T002)**, then **Foundational (T003 to T006)**, which blocks every story.
- **User Story 1 (T007 to T012)** comes before **User Story 2 (T013 to T021)**. They share `decode.go`, `scalar.go` and
  `cases.json`, and must be released together.
- **User Story 3 (T022 to T024)** needs the finished cases from User Stories 1 and 2.
- **User Story 4 (T025 to T030)** needs `Parse` from User Story 2. T028 is best written after T023, when the rules are
  final.
- **Polish (T031 to T036)** comes last. T031 can start after T021.
- **Python SDK parser (T037 to T040)** needs the finished cases.

## Parallel Opportunities

- T003 and T004 use separate files.
- T009 can be written beside T007 and T008, and T017 beside T013 to T015.
- T026, T027 and T028 use separate files. Only one task at a time edits `cases.json`.

```text
After T025:
  T026 schemas/rate_card.schema.json
  T027 examples/rate-cards/
  T028 docs/rate-card.md
```

## Implementation Strategy

The smallest useful release is User Stories 1 and 2 together: a lookup on a card that was not checked could return a
wrong rate. User Story 3 comes next, because it can still change the rules. The schema, examples and docs follow, when
the rules are final. Everything goes in one PR, with no change to existing packages.
