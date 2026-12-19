# Contract: Go API

Package `ratecard`, import path `github.com/rshade/finfocus-spec/sdk/go/ratecard`.

```go
const (
    Version      = 1
    Kind         = "catalog"
    MaxCardBytes = 1 << 20
)

// Standard unit names: UnitInstanceHour, UnitGPUHour, UnitVCPUHour, UnitGiBHour, UnitGiBMonth,
// UnitGBMonth, UnitGiB, UnitIPHour, UnitIPMonth, UnitThousandRequests.
func StandardUnits() []string

type Vocabulary struct {
    Units   []string // required
    Plans   []string // empty allows any
    SKUs    []string // empty allows any
    Regions []string // empty allows any
}

func Parse(card []byte, vocabulary Vocabulary) (*Card, error)

func (c *Card) Name() string
func (c *Card) Currency() string
func (c *Card) ReviewDue() time.Time
func (c *Card) Lines() []Line
func (c *Card) IsStale(on time.Time) bool
func (c *Card) Lookup(q Query) (Line, error)

type Query struct {
    SKU, Plan, Unit, Region string
    On                      time.Time
}

type Line struct {
    SKU, Plan, Unit, Region string
    Rate                    Rate
    EffectiveFrom           time.Time // zero when absent
    EffectiveUntil          time.Time // zero when absent
    Number                  int       // where the line starts in the card
}

type Rate struct{ /* unexported */ }
func (r Rate) String() string
func (r Rate) Rat() *big.Rat

type CardError struct {
    Path   string
    Lines  []int
    Reason string
}

type LookupError struct {
    Query Query
    // unexported cause
}

var (
    ErrInvalidCard       error // errors.Is for every CardError
    ErrNoRate            error // errors.Is for a LookupError
    ErrRegionRequired    error // errors.Is for a LookupError
    ErrInvalidVocabulary error // Units is empty
    ErrInvalidQuery      error // SKU, Plan, Unit or On is missing
)
```

## Guarantees

- A `Card` can't be changed after `Parse` and is safe for concurrent use. `Lines` returns a copy, in card order.
- `Parse` reports the first mistake it finds. `Lines` is empty for invalid YAML, because the library's line is often one
  too low. The message gives it as a hint.
- A successful `Lookup` makes no allocations.
- Times are converted to UTC, and only the date is used.
- The package reads no clock, file or network, logs nothing, and has no function that takes a quantity.
