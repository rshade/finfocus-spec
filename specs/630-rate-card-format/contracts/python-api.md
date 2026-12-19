# Contract: Python API

Module `finfocus.ratecard` in the Python SDK. It follows [card-format.md](card-format.md) and mirrors
[go-api.md](go-api.md), with Python's own types and exceptions.

```python
def parse(card: str | bytes, *, units: Collection[str], plans: Collection[str] = (),
          skus: Collection[str] = (), regions: Collection[str] = ()) -> Card: ...

class Card:                    # cannot change
    name: str
    currency: str
    review_due: date
    lines: tuple[Line, ...]
    def lookup(self, *, sku: str, plan: str, unit: str, on: date, region: str | None = None) -> Line: ...
    def is_stale(self, on: date) -> bool: ...

class Line:                    # frozen dataclass
    sku: str
    plan: str
    unit: str
    rate: Decimal
    region: str | None
    effective_from: date | None
    effective_until: date | None
    number: int
```

| Exception | Meaning |
| --- | --- |
| `CardError` (`ValueError`) | The card has a mistake. `path`, `lines` and `reason` describe it |
| `NoRateError` (`RateLookupError`, `LookupError`) | No line covers the lookup |
| `RegionRequiredError` (`RateLookupError`, `LookupError`) | The rates differ by region, and the lookup has none |
| `ValueError`, `TypeError` | A bug in the plugin: no units, a list given as one string, a lookup without a SKU, plan or unit, or a datetime without a time zone |

The module also has `VERSION`, `KIND`, `MAX_CARD_BYTES`, `STANDARD_UNITS` and one `UNIT_` constant for each standard
unit. `on` is a date, or a datetime with a time zone, which is converted to its UTC day.
