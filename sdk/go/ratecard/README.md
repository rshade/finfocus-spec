# ratecard

Reads a [rate card](../../../docs/rate-card.md), which is a price list that a user writes, and looks up one exact rate
in it. The package takes no quantities and calculates no prices: your plugin does that.

## Load a card and look up a rate

This is the package's tested [example](example_test.go). `contract` holds the card's text.

```go
card, err := ratecard.Parse([]byte(contract), ratecard.Vocabulary{
    Units: []string{ratecard.UnitGPUHour},
    Plans: []string{"on-demand", "reserved"},
})
if err != nil {
    fmt.Println(err) // names the field and the line to fix
    return
}

on := time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)
line, err := card.Lookup(ratecard.Query{
    SKU: "gpu-a", Plan: "reserved", Unit: ratecard.UnitGPUHour, On: on,
})
if errors.Is(err, ratecard.ErrNoRate) || errors.Is(err, ratecard.ErrRegionRequired) {
    fmt.Println("no price:", err) // never report zero, and never try another key
    return
}
if err != nil {
    fmt.Println(err)
    return
}

// The plugin does the arithmetic. A full month is 730 hours in the protocol.
monthly := new(big.Rat).Mul(line.Rate.Rat(), big.NewRat(730, 1))
fmt.Printf("%s %s a month from %s, stale: %t\n",
    monthly.FloatString(2), card.Currency(), card.Name(), card.IsStale(on))
// Output: 803.00 USD a month from example-contract, stale: false
```

Read [what your plugin must do](../../../docs/rate-card.md#what-your-plugin-must-do) before you report a price.

## Errors

| Error | Meaning |
| --- | --- |
| `*CardError`, `ErrInvalidCard` | The card has a mistake. `Path` and `Lines` say where |
| `*LookupError`, `ErrNoRate` | No line covers the query. Report no price |
| `*LookupError`, `ErrRegionRequired` | The rates differ by region, and the query has none. Report no price |
| `ErrInvalidVocabulary`, `ErrInvalidQuery` | A bug in the plugin: no units, or a query without a SKU, plan, unit or date |

## Behavior

- A `Card` can't change after `Parse`, so you can use it from several goroutines.
- `Parse` reports the first mistake it finds.
- `Rate` keeps every digit. `Rat` gives the exact value, and `String` gives the text in the card. Convert to a float
  only when you fill in a response.
- Dates are UTC days. A time in another zone is converted first.
- Check that a protobuf timestamp is set before you call `AsTime`. An unset one becomes 1970-01-01, and a rate line with
  no start date covers that day.
- The package reads no clock, file or network, and logs nothing.

## Write a parser in another language

[testdata/cases.json](testdata/cases.json) is the contract for every parser, in any language. A parser conforms when it
gives the expected result for every case. The Python SDK already has one:
[finfocus.ratecard](../../python/README.md#read-a-rate-card).

1. Follow the [card format](../../../specs/630-rate-card-format/contracts/card-format.md). Read the text of each YAML
   value, not the type your library gives it: YAML libraries disagree on values such as `010` and `no`.
2. Copy `cases.json` from a release of this repository, and note which one.
3. Run every case, as described in the
   [case format](../../../specs/630-rate-card-format/contracts/cases-format.md). Compare the error path and lines, not
   the message.
