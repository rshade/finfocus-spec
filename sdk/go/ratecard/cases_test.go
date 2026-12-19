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
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

// The shared cases are the contract for parsers in every language. Their shape is described in
// specs/630-rate-card-format/contracts/cases-format.md.
type caseFile struct {
	FormatVersion int          `json:"format_version"`
	Cases         []sharedCase `json:"cases"`
}

type sharedCase struct {
	Name       string         `json:"name"`
	Rules      []string       `json:"rules"`
	Vocabulary caseVocabulary `json:"vocabulary"`
	Card       string         `json:"card"`
	PadToBytes int            `json:"pad_to_bytes"`
	Error      *caseError     `json:"error"`
	Lookups    []caseLookup   `json:"lookups"`
	Stale      []caseStale    `json:"stale"`
}

type caseVocabulary struct {
	Units   []string `json:"units"`
	Plans   []string `json:"plans"`
	SKUs    []string `json:"skus"`
	Regions []string `json:"regions"`
}

type caseError struct {
	Path  string `json:"path"`
	Lines []int  `json:"lines"`
}

type caseLookup struct {
	SKU    string `json:"sku"`
	Plan   string `json:"plan"`
	Unit   string `json:"unit"`
	Region string `json:"region"`
	On     string `json:"on"`
	Rate   string `json:"rate"`
	Line   int    `json:"line"`
	Error  string `json:"error"`
}

type caseStale struct {
	On    string `json:"on"`
	Stale bool   `json:"stale"`
}

func loadCases(tb testing.TB) []sharedCase {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "cases.json"))
	require.NoError(tb, err)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var file caseFile
	require.NoError(tb, decoder.Decode(&file))
	require.Equal(tb, 1, file.FormatVersion)

	seen := map[string]bool{}
	for _, tc := range file.Cases {
		require.NotEmpty(tb, tc.Name)
		require.False(tb, seen[tc.Name], "duplicate case name %q", tc.Name)
		seen[tc.Name] = true
		require.NotEmpty(tb, tc.Rules, tc.Name)
		require.NotEqual(tb, tc.Error == nil, len(tc.Lookups) == 0, "%s: give either error or lookups", tc.Name)
	}
	return file.Cases
}

func (tc sharedCase) text() []byte {
	return []byte(tc.Card + strings.Repeat("#", max(0, tc.PadToBytes-len(tc.Card))))
}

func (tc sharedCase) vocabulary() ratecard.Vocabulary {
	return ratecard.Vocabulary{
		Units: tc.Vocabulary.Units, Plans: tc.Vocabulary.Plans,
		SKUs: tc.Vocabulary.SKUs, Regions: tc.Vocabulary.Regions,
	}
}

func day(tb testing.TB, text string) time.Time {
	tb.Helper()
	parsed, err := time.Parse(time.DateOnly, text)
	require.NoError(tb, err)
	return parsed
}

func TestSharedCases(t *testing.T) {
	for _, tc := range loadCases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			card, err := ratecard.Parse(tc.text(), tc.vocabulary())
			if tc.Error != nil {
				checkRefused(t, tc, card, err)
				return
			}
			require.NoError(t, err)
			for _, want := range tc.Lookups {
				checkLookup(t, card, want)
			}
			for _, want := range tc.Stale {
				require.Equal(t, want.Stale, card.IsStale(day(t, want.On)), "stale on %s", want.On)
			}
		})
	}
}

func checkRefused(t *testing.T, tc sharedCase, card *ratecard.Card, err error) {
	t.Helper()
	require.Nil(t, card)
	require.ErrorIs(t, err, ratecard.ErrInvalidCard)
	var cardErr *ratecard.CardError
	require.ErrorAs(t, err, &cardErr)
	require.Equal(t, tc.Error.Path, cardErr.Path, cardErr)
	require.NotEmpty(t, cardErr.Reason)
	if len(tc.Error.Lines) > 0 {
		require.Equal(t, tc.Error.Lines, cardErr.Lines, cardErr)
	}
}

func checkLookup(t *testing.T, card *ratecard.Card, want caseLookup) {
	t.Helper()
	label := fmt.Sprintf("%+v", want)
	query := ratecard.Query{
		SKU: want.SKU, Plan: want.Plan, Unit: want.Unit, Region: want.Region, On: day(t, want.On),
	}
	line, err := card.Lookup(query)
	if want.Error != "" {
		var lookupErr *ratecard.LookupError
		require.ErrorAs(t, err, &lookupErr, label)
		require.Equal(t, query, lookupErr.Query, label)
	}
	switch want.Error {
	case "":
		require.NoError(t, err, label)
		require.Equal(t, want.Rate, line.Rate.String(), label)
		require.Equal(t, want.Line, line.Number, label)
	case "no_rate":
		require.ErrorIs(t, err, ratecard.ErrNoRate, label)
		require.Empty(t, line, label)
	case "region_required":
		require.ErrorIs(t, err, ratecard.ErrRegionRequired, label)
		require.Empty(t, line, label)
	default:
		require.Fail(t, "unknown lookup error", label)
	}
}

func TestSharedCasesCoverEveryRule(t *testing.T) {
	covered, refused := map[string]bool{}, map[string]bool{}
	for _, tc := range loadCases(t) {
		for _, rule := range tc.Rules {
			covered[rule] = true
			refused[rule] = refused[rule] || tc.Error != nil
		}
	}
	for _, number := range []int{1, 2, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19} {
		rule := fmt.Sprintf("FR-%03d", number)
		require.True(t, covered[rule], "no case covers %s", rule)
		if number <= 13 {
			require.True(t, refused[rule], "no refused card covers %s", rule)
		}
	}
}
