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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

func cardWithLines(count int) []byte {
	var text strings.Builder
	text.WriteString("version: 1\nkind: catalog\nname: large\ncurrency: USD\nreview_due: 2027-06-30\nrates:\n")
	for i := range count {
		fmt.Fprintf(&text, "  - { sku: gpu-%d, plan: reserved, unit: gpu-hour, rate: 1.00, region: north-1 }\n", i)
	}
	return []byte(text.String())
}

func BenchmarkParse(b *testing.B) {
	for _, count := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("%d_lines", count), func(b *testing.B) {
			data, vocabulary := cardWithLines(count), sampleVocabulary()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := ratecard.Parse(data, vocabulary); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkLookup(b *testing.B) {
	card, err := ratecard.Parse(cardWithLines(1000), sampleVocabulary())
	require.NoError(b, err)
	query := ratecard.Query{
		SKU: "gpu-999", Plan: "reserved", Unit: ratecard.UnitGPUHour, Region: "north-1", On: day(b, "2027-01-01"),
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err = card.Lookup(query); err != nil {
			b.Fatal(err)
		}
	}
}
