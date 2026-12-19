# Contract: Shared Cases

File: `sdk/go/ratecard/testdata/cases.json`. A parser in any language conforms when it gives the expected result for
every case.

```json
{
  "format_version": 1,
  "cases": [
    {
      "name": "rate with a leading zero",
      "rules": ["FR-007"],
      "vocabulary": { "units": ["gpu-hour"] },
      "card": "version: 1\nkind: catalog\n...",
      "error": { "path": "rates[0].rate", "lines": [7] }
    },
    {
      "name": "rate changes on a date",
      "rules": ["FR-002", "FR-015"],
      "vocabulary": { "units": ["gpu-hour"], "plans": ["reserved"] },
      "card": "version: 1\nkind: catalog\n...",
      "lookups": [
        { "sku": "gpu-a", "plan": "reserved", "unit": "gpu-hour", "region": "", "on": "2027-07-01", "rate": "1.80", "line": 8 },
        { "sku": "gpu-b", "plan": "reserved", "unit": "gpu-hour", "region": "", "on": "2027-07-01", "error": "no_rate" }
      ],
      "stale": [{ "on": "2027-06-30", "stale": false }]
    }
  ]
}
```

| Field | Meaning |
| --- | --- |
| `name` | Unique |
| `rules` | The spec requirements the case covers |
| `vocabulary` | The plugin's lists. An absent list allows any value |
| `card` | The card's exact text |
| `pad_to_bytes` | Optional. Add `#` to the end of `card` until it has this many bytes. Used for the size limit |
| `error` | The card is refused. `lines` is absent where the contract doesn't fix them |
| `lookups` | The card loads. Each has a `rate` and the number of the rate line, or an `error`: `no_rate` or `region_required` |
| `stale` | Optional. Whether the card is stale on a date, which it is from the day after `review_due` |

Every case has either `error` or `lookups`. A refused card holds one mistake, so a parser without that rule would load
it. Rates are strings, so reading the file can't change them.
