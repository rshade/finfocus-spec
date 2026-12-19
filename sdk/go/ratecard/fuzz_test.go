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
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

func FuzzParse(f *testing.F) {
	for _, tc := range loadCases(f) {
		if tc.PadToBytes == 0 {
			f.Add([]byte(tc.Card))
		}
	}
	rate := regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,18})?$`)
	vocabulary := ratecard.Vocabulary{Units: append(ratecard.StandardUnits(), "credit")}
	f.Fuzz(func(t *testing.T, data []byte) {
		card, err := ratecard.Parse(data, vocabulary)
		if err != nil {
			var cardErr *ratecard.CardError
			require.ErrorAs(t, err, &cardErr)
			require.NotEmpty(t, cardErr.Reason)
			return
		}
		lines := card.Lines()
		require.NotEmpty(t, lines)
		for _, line := range lines {
			require.Regexp(t, rate, line.Rate.String())
			on := line.EffectiveFrom
			if on.IsZero() {
				if on = line.EffectiveUntil.AddDate(0, 0, -1); line.EffectiveUntil.IsZero() {
					on = card.ReviewDue()
				}
			}
			if on.IsZero() {
				continue
			}
			found, lookupErr := card.Lookup(ratecard.Query{
				SKU: line.SKU, Plan: line.Plan, Unit: line.Unit, Region: line.Region, On: on,
			})
			require.NoError(t, lookupErr)
			require.Equal(t, line, found, "another line answers for line %d", line.Number)
		}
	})
}
