# Feature Specification: Shared Rate Card Format

**Feature Branch**: `630-rate-card-format`

**Created**: 2026-12-18

**Status**: Complete

**Input**: User description: "Shared rate card format for v0.8.5, from the owner-approved design in
`docs/superpowers/specs/2026-12-18-rate-card-format-design.md`"

## User Scenarios & Testing *(mandatory)*

A rate card is a price list that a user writes. Some plugins cannot get a price any other way: a provider may report
usage without money, negotiated rates are not published, and the owner of self-hosted hardware sets their own rates.

### User Story 1 - Load a card and get the one right rate (Priority: P1)

A plugin author gives the shared parser the text of a user's card and the names the plugin understands. They then ask
for the rate of a SKU, plan, unit, region and date, and get that rate exactly as the user wrote it.

**Why this priority**: Without a loaded card and an exact rate, a plugin cannot price anything from a card.

**Independent Test**: Load a card with several SKUs, regions and a dated rate change. Look up each line and compare
each rate with the card's text.

**Acceptance Scenarios**:

1. **Given** a valid card, **When** the plugin looks up a SKU, plan, unit, region and date that one line covers,
   **Then** it gets that line's rate with every digit unchanged.
2. **Given** a rate that ends on 1 July and another that starts that day, **When** the plugin looks up 30 June and
   1 July, **Then** it gets the first rate and then the second.
3. **Given** lines that name no region, **When** the plugin looks up any region, **Then** it gets that one rate.
4. **Given** a lookup that no line covers, **When** the plugin asks, **Then** it gets a "no rate" error naming the SKU,
   plan, unit, region and date, and never zero or another line's rate.
5. **Given** lines that name regions, **When** the plugin does not know the resource's region, **Then** the lookup is
   an error.

---

### User Story 2 - A mistake in a card stops, and says where (Priority: P1)

A user makes a mistake in a card: a mistyped unit, a key written twice, two rates for the same day, or a number that
YAML would read as something else. The card does not load, and the error names the field and line to fix.

**Why this priority**: A card can gate a deployment. A mistake that quietly lowers a price is worse than no price.

**Independent Test**: Load a set of cards that each hold one mistake. Every one is refused, with an error that names
the right field and line.

**Acceptance Scenarios**:

1. **Given** a card with one mistake that the rules can detect, **When** it is loaded, **Then** it is refused with an
   error naming the field path and line.
2. **Given** lines for one SKU, plan and unit where only some name a region, **When** the card is loaded, **Then** it is
   refused and the error names both lines.
3. **Given** two lines for the same SKU, plan, unit and region that are in force on the same day, **When** the card is
   loaded, **Then** it is refused and the error names both lines.
4. **Given** a card of another kind or a newer version, **When** it is loaded, **Then** the error names the kind or
   version it found, even if the card has other fields this format does not know.

---

### User Story 3 - A parser in another language follows the same rules (Priority: P2)

The author of a plugin in another language writes or adapts a loader and runs the shared test cases against it. When
every case passes, the same card gives the same result in both plugins.

**Why this priority**: Plugins are written in Go and in Python, and the SDK supports both. The shared cases are what
makes this one format instead of two.

**Independent Test**: Run the published cases through a second, independently written parser in another language and
compare every result.

**Acceptance Scenarios**:

1. **Given** the published cases, **When** a parser in any language reads them, **Then** each case gives it the card's
   exact text, the plugin's names and the expected result, with no knowledge of the reference parser needed.
2. **Given** text that YAML libraries read differently, such as an unquoted `no`, **When** two conforming parsers load
   it, **Then** both refuse it.

---

### User Story 4 - Write a card from the documentation (Priority: P3)

A user who has never seen a rate card copies an example, fills in their own rates, and loads it. Their editor suggests
field names. A plugin author reads the same page to learn what their plugin must do with a card.

**Why this priority**: The format works without it, but users write cards by hand.

**Independent Test**: Follow the page to write a card for a GPU cloud and one for self-hosted VMs, then load both.

**Acceptance Scenarios**:

1. **Given** the published examples, **When** they are loaded, **Then** each one is valid.
2. **Given** an editor that uses the published schema, **When** the user writes a card, **Then** it suggests field names
   and marks unknown ones.
3. **Given** the page, **When** a plugin author reads it, **Then** it says that the plugin does all the arithmetic, and
   how to report the card's name, staleness and anything the price leaves out.

### Edge Cases

- A rate of `0` is a real price. A missing or empty rate is an error.
- `010`, `0_10`, `1_50`, `0x10`, `1:30`, `4e-2`, `+1`, `-0`, `.5`, `1.`, `.inf` and a quoted number are errors.
- A date such as `2027-1-1`, `2027-02-30`, or a date with a time is an error.
- Text with leading or trailing spaces, empty text, and unquoted `null`, `no` or `00123` are errors.
- An anchor, alias, merge key, explicit tag, second document, empty list of rates, or file over 1 MiB is an error.
- An end date on or before the start date is an error.
- A name that the user invents, such as a host or tier, cannot be checked when the card loads. If it is mistyped, the
  lookup finds no rate.
- A lookup before every start date, or after a contract ends, finds no rate.
- A card on its review date is not stale. It is stale from the next day, in UTC, and its rates still apply.
- No parser can catch a wrong but valid number, such as `0.04` typed for `0.40`. The documentation says so.

## Requirements *(mandatory)*

### Functional Requirements

#### The card

- **FR-001**: A card MUST have a version (`1`), a kind (`catalog`), a name, one ISO 4217 currency, a review date, and at
  least one rate line.
- **FR-002**: A rate line MUST have a SKU, a plan, a unit and a rate. It MAY have a region, a start date (inclusive) and
  an end date (exclusive). Dates begin at 00:00 UTC.
- **FR-003**: The format MUST NOT name any provider or have provider-specific fields.
- **FR-004**: The format MUST define standard unit names: `instance-hour`, `gpu-hour`, `vcpu-hour`, `gib-hour`,
  `gib-month`, `gb-month`, `gib`, `ip-hour`, `ip-month` and `thousand-requests`. A plugin MAY accept other units
  without a change to the format.

#### Loading

- **FR-005**: The parser MUST check the version and kind before any other field.
- **FR-006**: The parser MUST refuse a unit that the plugin does not list. It MUST also refuse a plan, SKU or region
  that the plugin does not list, when the plugin gives a list for that field.
- **FR-007**: A rate MUST be a plain, unquoted, non-negative decimal with no leading zeros, at most 12 digits before the
  point and at most 18 after it.
- **FR-008**: A date MUST be a real calendar day from year 0001 to 9999, written `YYYY-MM-DD`, quoted or not.
- **FR-009**: Text MUST NOT be empty, have leading or trailing whitespace, contain control characters, or be a YAML
  block (`|` or `>`). Unquoted text MUST start with a letter and MUST
  NOT be `y`, `n`, `yes`, `no`, `on`, `off`, `true`, `false` or `null` in any case. Comparison is exact, including case.
- **FR-010**: The parser MUST refuse unknown fields, duplicate keys, anchors, aliases, merge keys, explicit tags, more
  than one document, hidden characters (U+0085, U+2028, U+2029, and U+FEFF after the start of the card), and a card over
  1 MiB.
- **FR-011**: For one SKU, plan and unit, the parser MUST refuse a card where some lines name a region and others do not.
- **FR-012**: The parser MUST refuse a card where two lines for the same SKU, plan, unit and region are in force on the
  same day.
- **FR-013**: Every load error about a field or a rate line MUST give its path and line. The errors for FR-011 and
  FR-012 MUST give both lines. An error about the whole file, such as invalid YAML, has no path, and its line is only a
  hint. A plugin MUST be able to read the path and lines without parsing the message.
- **FR-014**: A card written as JSON MUST load under the same rules. A parser MAY refuse the JSON escapes `\/` and
  surrogate pairs and the other rare spellings listed in the format contract, but MUST NOT change a value because of
  them.

#### Lookup

- **FR-015**: A lookup MUST take a SKU, plan, unit, region and date. It MUST return the one line that covers them, or an
  error that a plugin can tell apart from other errors and that names all five values.
- **FR-016**: Lines that name no region MUST apply to every region.
- **FR-017**: When the lines for a SKU, plan and unit name regions, a lookup without a region MUST be an error.
- **FR-018**: Rates MUST keep every digit the user wrote and MUST NOT pass through floating point.
- **FR-019**: The parser MUST say whether the card is past its review date on a date that the caller gives. It MUST NOT
  read a clock.
- **FR-020**: The shared code MUST NOT take a quantity, convert a unit or currency, or calculate a price.

#### Shared cases, schema and documentation

- **FR-027**: The Go SDK and the Python SDK MUST each ship a parser and lookup that pass every shared case. The Python
  one MUST keep every digit of a rate, and MUST NOT need gRPC or a helper process.
- **FR-021**: The shared cases MUST be the contract for parsers in every language. Each case MUST hold the card as raw
  text, the plugin's lists, and the expected error path and lines or lookup result.
- **FR-022**: Every rule in FR-001 to FR-002 and FR-005 to FR-019 MUST have at least one case that a parser without the
  rule would fail. Cases MUST NOT cover input where the
  contract lets parsers differ, such as the escapes in FR-014.
- **FR-023**: A schema for editors MUST describe the fields. The documentation MUST say that the schema does not replace
  the parser.
- **FR-024**: The documentation MUST tell plugin authors to:
  - do all arithmetic in the plugin, including unit conversion, with the protocol's month of 730 hours
  - report no price when any part the plugin claims to price has no rate
  - never retry a failed lookup with a different key
  - split usage at a UTC date where a rate changes, or decline it
  - report actual cost calculated from a card as estimated
  - show the card's name and staleness, and say what the price leaves out
- **FR-025**: The documentation MUST explain how a card differs from the existing `PricingSpec` document, and how a
  plugin that uses a card answers a request for one.
- **FR-026**: Examples and cases MUST use invented SKUs and regions. There MUST be one example for a GPU cloud and one
  for self-hosted VMs, with fake rates of `1.00`.

### Key Entities

- **Rate card**: The user's price list: version, kind, name, currency, review date and rate lines.
- **Rate line**: One final rate for a SKU, plan and unit, with an optional region and dates.
- **Plugin vocabulary**: The units a plugin accepts and, where it knows them, its plans, SKUs and regions.
- **Lookup**: A SKU, plan, unit, region and date, answered by one rate line or an error.
- **Shared case**: A card's raw text, a vocabulary, and the result every parser must give.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the shared cases give the expected result in the reference parser.
- **SC-002**: A second parser, written separately in another language, agrees with the reference parser on 100% of the
  shared cases.
- **SC-003**: 100% of shared cases that hold a detectable mistake are refused. None gives a rate.
- **SC-004**: 100% of rates read from cards match the card's text digit for digit.
- **SC-005**: One format holds a usage-billed GPU cloud, a cloud with regional prices, and self-hosted VMs, with no
  provider-specific field.
- **SC-006**: A card with 1,000 lines loads in under 100 milliseconds on a developer machine.
- **SC-007**: Both published examples load without changes.

## Assumptions

- The owner approved the design on 2026-12-18. The spec is the source of truth, and plugins do the calculations. One
  final rate times a quantity is not the "complex pricing logic" that Constitution III excludes.
- The reference parser is part of the Go SDK, and the Python SDK has an equal one. The owner decided on 2026-12-19 that
  Python support belongs in this feature. There is no TypeScript parser, because the TypeScript SDK is for hosts and a
  card is read only by a plugin.
- The self-hosted VM plugin moves to this format in its own repository. It can use the Python SDK's parser, or keep its
  own loader and test it with the shared cases.
- A card never crosses the plugin protocol, so there is no protobuf, RPC, capability or manifest change.
- Out of scope: fetching a card, merging cards, live spot prices, volume tiers, discounts and multipliers.
- The second parser in SC-002 was throwaway code, written from the contract alone to test the contract. The Python
  SDK's parser is separate from it.
