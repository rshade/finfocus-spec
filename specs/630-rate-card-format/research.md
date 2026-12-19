# Research: Shared Rate Card Format

The design choices (one table of final rates, no protobuf message) are in the
[approved design](../../docs/superpowers/specs/2026-12-18-rate-card-format-design.md). This file covers what the plan
still had to settle. Probes ran on 2026-12-18 with `yaml.v3` v3.0.1 and PyYAML 6.0.5.

## R1 Read YAML nodes, not decoded values

- **Decision**: Decode into `yaml.Node` and apply the rules to each value's text and quoting style.
- **Rationale**: Decoding into Go values reads `010` as 8 and shortens `0.1234567890123456789`. Nodes keep the text.
  Nodes don't report duplicate keys, so the package checks for them.
- **Alternatives considered**: Decoding into a struct (loses text). A custom parser (no need).

## R2 Define text without YAML types

- **Decision**: Rules look at the characters and the quotes. Unquoted text starts with a letter and isn't a YAML 1.1
  word such as `no`.
- **Rationale**: `yaml.v3` reads an unquoted `no` as text, while PyYAML reads it as false. A rule based on library types
  would differ by language.
- **Consequence**: The standard unit is `thousand-requests`, because `1000-requests` would need quotes.

## R3 Errors are part of the contract

- **Decision**: A case compares the error's path and lines. A wrong value reports the line of its key, and a missing
  field reports the line where its mapping starts.
- **Rationale**: Both libraries gave the same line for every key, mapping, anchor, alias and tag in 30 snippets,
  including flow mappings over several lines, CRLF and comments.
- **Limits**: Lines aren't compared for syntax errors or a second document, where libraries report different places.

## R4 Where parsers may differ

- **Decision**: The contract allows differences for the JSON escapes `\/` and surrogate pairs, and for `%YAML`
  directives. Cases leave these out. R10 found a few more.
- **Rationale**: `yaml.v3` refuses `%YAML 1.2` and PyYAML accepts it. Either way no value changes.

## R5 Gaps closed while planning

- **Control characters** in text are refused. `"x\0y"` loads in both libraries, and the languages disagree on which
  control characters count as whitespace.
- **YAML blocks** (`|`, `>`) are refused for every value. They add line breaks that are hard to see.
- **Year `0000`** is refused. Go accepts it and Python can't represent it.

## R6 Exact rates without a new dependency

- **Decision**: `Rate` holds the text. `String()` returns it and `Rat()` returns a `*big.Rat`.
- **Rationale**: `math/big` is exact and in the standard library. A plugin that uses a decimal library can read the text.
- **Alternatives considered**: A `float64` accessor (breaks FR-018, and `Rat().Float64()` is there for the last step). A
  third-party decimal type (a new dependency in the public API).

## R7 Dates are UTC days

- **Decision**: The API takes `time.Time` and uses its UTC date. A zero time is an argument error.
- **Rationale**: Matches the rest of the SDK. Without the check, a forgotten date would be 1 January 0001 and would
  match every line with no start date.

## R8 Load time and size

- **Decision**: Refuse more than 1 MiB before decoding. No separate depth limit.
- **Rationale**: Measured decode times: 1,000 lines 4 ms, 1 MiB of nested brackets 4 ms, a 1 MiB list of short values
  127 ms. The size limit is enough.

## R9 The schema is for editors

- **Decision**: The schema lists fields, types, required fields, and the fixed version and kind. Standard units are
  `examples`, not an `enum`, because plugins may accept others.
- **Rationale**: A test compares the schema's fields with the parser's, so they can't drift. The schema can't express
  overlap, region mix, quoting or lines.

## R10 Result of the second parser

An agent that saw only `contracts/`, `data-model.md` and `cases.json` wrote a parser in Python with PyYAML 6.0.5. It
gave the expected result for all 163 cases on its first run. Eleven cases were added later, for rules that changed or
lacked a case.

Both parsers then read 160,000 randomly changed cards. They never loaded the same card with different contents. Where
one loaded a card that the other refused, the cause was one of these, now in the contract:

- PyYAML refuses tabs between tokens, and unquoted text that ends in a colon inside `{ }`. Go reads the same text.
- Go's YAML library refuses the JSON escape `\/`, as R4 expected.
- Go's YAML library drops a bare `!` before the parser can see it. The value stays the same.
- The Go parser uses the zero time for "no date", which is `0001-01-01`. That day is now never a valid `effective_until`.

The contract now also says where errors in `rates` are reported, that parsers may report several mistakes in any order,
and where a rate line starts.

## R11 Changes from the code review

- **Hidden line breaks.** YAML libraries end a line at U+0085, U+2028 and U+2029, and editors hide them. One could fold
  quoted text into another SKU, or turn the end of a comment into a rate line. The comparison in R10 missed this because
  both libraries do it. A card that contains one is now refused.
- **Lines of invalid YAML.** `yaml.v3` often gives a line that is one too low, so `CardError.Lines` is empty and the
  message says "near line N".
- **Not changed.** `sdk/go/currency` has withdrawn codes such as `HRK` and lacks `ZWG` and `XCG`. It predates this
  feature, and other packages use it. The contract allows parsers to differ on such codes.

## R12 The Python SDK's parser

- **Decision**: `finfocus.ratecard` is written in Python on PyYAML, and runs the shared cases from this repository. It
  doesn't call the Go rules executable, as the SDK's other shared rules do.
- **Rationale**: A card is read when a plugin starts, and looked up while it serves. A native module needs no helper
  process, and gives a Python developer a `Decimal`, real exceptions and typed fields. The risk is that the two parsers
  drift, and the shared cases are there to stop that.
- **Cost**: `PyYAML>=6.0.2,<7` is a new dependency of the Python SDK. It has wheels for every platform the SDK supports.
- **How it reads YAML**: From parser events, which keep the text as written. The shared cases run on both of PyYAML's
  scanners, libyaml and pure Python, because an installation may have either.
- **Nesting**: The pure Python scanner took about 20 seconds to refuse 20,000 nested lists, so the parser stops at 1,000
  levels. libyaml has its own limit near that. The contract lets a parser refuse anything deeper than 100 levels.
- **Result**: Go and Python read 100,000 randomly changed cards and never loaded the same card with different contents.
  One new difference is in the contract: Go's library refuses unquoted text that contains `?` inside `{ }`.
- **Speed**: 1,000 lines load in about 16 ms with libyaml, and in about 117 ms with the pure Python scanner. SC-006 is
  met with libyaml, which PyYAML's wheels include.
- **Byte order mark.** A review found that libyaml skips U+FEFF at the start of a later line, while Go and the pure Python
  scanner refuse the card. U+FEFF is now refused everywhere but at the start of the card.
