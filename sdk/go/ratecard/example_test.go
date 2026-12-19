// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ratecard_test

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

const contract = `version: 1
kind: catalog
name: example-contract
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 1.10 }
`

func Example() {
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
}

func ExampleParse_mistake() {
	_, err := ratecard.Parse([]byte(contract), ratecard.Vocabulary{Units: []string{ratecard.UnitInstanceHour}})
	var mistake *ratecard.CardError
	if errors.As(err, &mistake) {
		fmt.Println(mistake.Path, mistake.Lines)
		fmt.Println(err)
	}
	// Output:
	// rates[0].unit [7]
	// rate card: rates[0].unit (line 7): the plugin does not know "gpu-hour"; it knows instance-hour
}
