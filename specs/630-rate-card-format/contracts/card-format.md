# Contract: Rate Card Format, Version 1

Every parser follows these rules, in any language. They use the characters in the card, not the types a YAML library
gives them.

## Document

1. A card is UTF-8 text of at most 1 MiB (1,048,576 bytes) holding one YAML document. JSON is accepted as YAML.
2. The card doesn't contain U+0085, U+2028 or U+2029, which YAML libraries read as line breaks and editors hide. It also
   doesn't contain U+FEFF, the byte order mark, except as its first character.
   One could change quoted text or turn part of a comment into a rate line.
3. Anchors, aliases, explicit tags and more than one document are errors. A merge key (`<<`) is an unknown field.
4. `version` and `kind` are checked first. A parser reports a wrong one before any other mistake in the card's fields.
5. An unknown field or a repeated key is an error at every level.

## Values

| Type | Rule |
| --- | --- |
| Version | Unquoted `1` |
| Rate | Unquoted, and matches `^(0\|[1-9][0-9]{0,11})(\.[0-9]{1,18})?$` with ASCII digits |
| Date | Unquoted or quoted `YYYY-MM-DD` with ASCII digits, a real day, year 0001 to 9999 |
| Text | Not empty; no leading or trailing Unicode whitespace; no control characters (U+0000 to U+001F, U+007F to U+009F) |
| Unquoted text | Also starts with an ASCII letter, and isn't `y`, `n`, `yes`, `no`, `on`, `off`, `true`, `false` or `null` in any case |
| Currency | Text that is an active ISO 4217 code in capitals |

No value may be a YAML block (`|` or `>`). Text is compared exactly, including case.

## Lines in a card

1. `rates` has at least one line.
2. `unit` is in the plugin's list. `plan`, `sku` and `region` are too, when the plugin gives a list for them.
3. `effective_until` is after `effective_from`, and is never `0001-01-01`, because no earlier day exists.
4. For one SKU, plan and unit, either every line names a region or none does.
5. For one SKU, plan, unit and region, no two lines are in force on the same day.

A line is in force from 00:00 UTC on `effective_from` until 00:00 UTC on `effective_until`.

## Error locations

Paths use field names and zero-based positions, such as `rates[2].unit`. Lines count from 1. When a card has several
mistakes, a parser may report any of them first, except that rule 4 under [Document](#document) puts `version` and
`kind` before other fields.

| Mistake | Path | Lines |
| --- | --- | --- |
| Wrong value, including an empty one, or unknown field | The field | Its key |
| `rates` is empty or isn't a list | `rates` | Its key |
| Repeated key | The field | The second key |
| Missing field | The missing field | Where its mapping starts |
| `effective_until` breaks rule 3 for lines | `rates[i].effective_until` | Its key |
| A rate line that isn't a mapping | `rates[i]` | The value |
| Region mix | `rates[i].region`, where `i` is the first line that differs from the first one | Both lines, ascending |
| Overlap | `rates[i]`, the later of the two in the card | Both lines, ascending |
| Anchor, alias or tag | Empty | Where it is |
| Too large, empty, not UTF-8, hidden character, invalid YAML, second document, not a mapping | Empty | Not part of the contract |

An alias without an anchor, and a tag with an undefined prefix, count as invalid YAML. A rate line's number is where
its mapping starts: its first key, or the `{`.

## Lookup

See the result table in [data-model.md](../data-model.md#query-and-result). A lookup never returns a rate from a line
that doesn't match, and never returns zero for a missing rate.

## Allowed differences

YAML libraries disagree on a few rare spellings. No parser may read a different value because of them, and the shared
cases don't use them.

- A parser may refuse the JSON escapes `\/` and surrogate pairs, `%YAML` directives, tabs between YAML tokens, and
  inside `{ }`, unquoted text that ends in a colon or contains `?`.
- A parser may ignore a bare `!` with no tag name.
- A parser may refuse values nested more than 100 levels deep before it checks any field, with any path and lines. A
  valid card needs three.
- Parsers may disagree on a currency code that ISO 4217 added or withdrew recently, because each has its own copy of the
  list. The shared cases use only long-standing codes. The list for the SDK parsers is `sdk/go/currency`.
