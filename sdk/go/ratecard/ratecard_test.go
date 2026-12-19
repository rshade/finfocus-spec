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
	"math/big"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

const sampleCard = `version: 1
kind: catalog
name: sample
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gpu-b, plan: reserved, unit: gpu-hour, rate: 999999999999.999999999999999999, region: north-1 }
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 0.10, effective_until: 2027-07-01 }
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 0.30, effective_from: 2027-07-01 }
`

func sampleVocabulary() ratecard.Vocabulary {
	return ratecard.Vocabulary{Units: []string{ratecard.UnitGPUHour}}
}

func parseSample(tb testing.TB) *ratecard.Card {
	tb.Helper()
	card, err := ratecard.Parse([]byte(sampleCard), sampleVocabulary())
	require.NoError(tb, err)
	return card
}

func sampleQuery(on time.Time) ratecard.Query {
	return ratecard.Query{SKU: "gpu-a", Plan: "reserved", Unit: ratecard.UnitGPUHour, On: on}
}

func TestCardFields(t *testing.T) {
	card := parseSample(t)
	require.Equal(t, "sample", card.Name())
	require.Equal(t, "USD", card.Currency())
	require.Equal(t, time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC), card.ReviewDue())

	lines := card.Lines()
	require.Len(t, lines, 3)
	require.Equal(t, []int{7, 8, 9}, []int{lines[0].Number, lines[1].Number, lines[2].Number})
	require.Equal(t, "north-1", lines[0].Region)
	require.True(t, lines[1].EffectiveFrom.IsZero())
	require.Equal(t, time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC), lines[1].EffectiveUntil)

	lines[1].SKU = "changed"
	require.Equal(t, "gpu-a", card.Lines()[1].SKU)
}

func TestParseDoesNotKeepTheCallersData(t *testing.T) {
	data, vocabulary := []byte(sampleCard), sampleVocabulary()
	card, err := ratecard.Parse(data, vocabulary)
	require.NoError(t, err)
	for i := range data {
		data[i] = 'x'
	}
	vocabulary.Units[0] = "changed"
	line, err := card.Lookup(sampleQuery(day(t, "2027-01-01")))
	require.NoError(t, err)
	require.Equal(t, "0.10", line.Rate.String())
}

func TestRateIsExact(t *testing.T) {
	lines := parseSample(t).Lines()
	want, ok := new(big.Rat).SetString("999999999999999999999999999999/1000000000000000000")
	require.True(t, ok)
	require.Zero(t, want.Cmp(lines[0].Rate.Rat()))
	require.Zero(t, big.NewRat(1, 10).Cmp(lines[1].Rate.Rat()))
	require.Nil(t, ratecard.Rate{}.Rat(), "a missing rate must not read as zero")
}

func TestDatesUseTheUTCDay(t *testing.T) {
	card := parseSample(t)
	east := time.FixedZone("east", 10*60*60)
	west := time.FixedZone("west", -10*60*60)

	line, err := card.Lookup(sampleQuery(time.Date(2027, 7, 1, 9, 59, 0, 0, east)))
	require.NoError(t, err)
	require.Equal(t, "0.10", line.Rate.String(), "still 30 June in UTC")
	line, err = card.Lookup(sampleQuery(time.Date(2027, 6, 30, 14, 0, 0, 0, west)))
	require.NoError(t, err)
	require.Equal(t, "0.30", line.Rate.String(), "already 1 July in UTC")

	require.False(t, card.IsStale(time.Date(2027, 7, 1, 9, 59, 0, 0, east)))
	require.True(t, card.IsStale(time.Date(2027, 6, 30, 14, 0, 0, 0, west)))
	require.False(t, card.IsStale(time.Date(2027, 6, 30, 23, 59, 59, 999, time.UTC)))
}

func TestArgumentErrors(t *testing.T) {
	_, err := ratecard.Parse([]byte(sampleCard), ratecard.Vocabulary{})
	require.ErrorIs(t, err, ratecard.ErrInvalidVocabulary)
	require.NotErrorIs(t, err, ratecard.ErrInvalidCard)

	card := parseSample(t)
	for name, change := range map[string]func(*ratecard.Query){
		"SKU":  func(q *ratecard.Query) { q.SKU = "" },
		"plan": func(q *ratecard.Query) { q.Plan = "" },
		"unit": func(q *ratecard.Query) { q.Unit = "" },
		"date": func(q *ratecard.Query) { q.On = time.Time{} },
	} {
		t.Run(name, func(t *testing.T) {
			query := sampleQuery(day(t, "2027-01-01"))
			change(&query)
			_, lookupErr := card.Lookup(query)
			require.ErrorIs(t, lookupErr, ratecard.ErrInvalidQuery)
			require.ErrorContains(t, lookupErr, name)
			require.NotErrorIs(t, lookupErr, ratecard.ErrNoRate)
		})
	}
}

func TestErrorsSayWhatToFix(t *testing.T) {
	card := parseSample(t)
	query := ratecard.Query{
		SKU: "gpu-z", Plan: "spot", Unit: "gpu-hour", Region: "west-1", On: day(t, "2027-01-01"),
	}
	_, err := card.Lookup(query)
	var lookupErr *ratecard.LookupError
	require.ErrorAs(t, err, &lookupErr)
	require.Equal(t, query, lookupErr.Query)
	for _, value := range []string{"gpu-z", "spot", "gpu-hour", "west-1", "2027-01-01"} {
		require.ErrorContains(t, err, value)
	}

	conflict := &ratecard.CardError{Path: "rates[1]", Lines: []int{7, 8}, Reason: "overlap"}
	require.EqualError(t, conflict, "rate card: rates[1] (lines 7 and 8): overlap")
	single := &ratecard.CardError{Path: "name", Lines: []int{3}, Reason: "expected text"}
	require.EqualError(t, single, "rate card: name (line 3): expected text")
	require.EqualError(t, &ratecard.CardError{Reason: "the card is empty"}, "rate card: the card is empty")
}

func TestInvalidYAMLSaysWhereToLook(t *testing.T) {
	_, err := ratecard.Parse([]byte("version: 1\n\tkind: catalog\n"), sampleVocabulary())
	var cardErr *ratecard.CardError
	require.ErrorAs(t, err, &cardErr)
	require.Empty(t, cardErr.Lines, "the library's line is only a hint")
	require.ErrorContains(t, err, "not valid YAML near line 2: ")
}

func TestHiddenCharacterNamesItsLine(t *testing.T) {
	card := strings.Replace(sampleCard, "name: sample", "name: sam\u2028ple", 1)
	for name, lineEnd := range map[string]string{"LF": "\n", "CRLF": "\r\n", "CR": "\r"} {
		t.Run(name, func(t *testing.T) {
			data := []byte("\ufeff" + strings.ReplaceAll(card, "\n", lineEnd))
			_, err := ratecard.Parse(data, sampleVocabulary())
			var cardErr *ratecard.CardError
			require.ErrorAs(t, err, &cardErr)
			require.Equal(t, []int{3}, cardErr.Lines)
			require.ErrorContains(t, err, "hidden character")
		})
	}
}

func TestUnusualFieldNamesStayOnOneShortLine(t *testing.T) {
	for _, name := range []string{strings.Repeat("x", 5000), "a\nrate card: name (line 3): fake"} {
		data := []byte("? " + strconv.Quote(name) + "\n: 1\nversion: 1\nkind: catalog\n")
		_, err := ratecard.Parse(data, sampleVocabulary())
		var cardErr *ratecard.CardError
		require.ErrorAs(t, err, &cardErr)
		require.Equal(t, name, cardErr.Path)
		require.NotContains(t, err.Error(), "\n")
		require.Less(t, len(err.Error()), 200)
	}
}

func TestInvalidUTF8IsRefused(t *testing.T) {
	utf16 := []byte("\xff\xfe")
	for _, char := range []byte(sampleCard) {
		utf16 = append(utf16, char, 0)
	}
	for _, card := range [][]byte{[]byte("name: \xff\n"), utf16} {
		_, err := ratecard.Parse(card, sampleVocabulary())
		require.ErrorIs(t, err, ratecard.ErrInvalidCard)
		require.ErrorContains(t, err, "UTF-8")
	}
}

func TestLookupDoesNotAllocate(t *testing.T) {
	card, query := parseSample(t), sampleQuery(day(t, "2027-08-01"))
	allocations := testing.AllocsPerRun(100, func() {
		if _, err := card.Lookup(query); err != nil {
			t.Error(err)
		}
	})
	require.Zero(t, allocations)
}

func TestConcurrentLookups(t *testing.T) {
	card := parseSample(t)
	query := sampleQuery(day(t, "2027-01-01"))
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if _, err := card.Lookup(query); err != nil {
				t.Error(err)
			}
			_ = card.Lines()
		})
	}
	group.Wait()
}

func TestStandardUnitsReturnsACopy(t *testing.T) {
	units := ratecard.StandardUnits()
	require.Len(t, units, 10)
	units[0] = "changed"
	require.Equal(t, ratecard.UnitInstanceHour, ratecard.StandardUnits()[0])
}
