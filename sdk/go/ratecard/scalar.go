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

package ratecard

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/rshade/finfocus-spec/sdk/go/currency"
)

const (
	quoted = yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle
	block  = yaml.LiteralStyle | yaml.FoldedStyle

	// maxShownRunes keeps a huge value from flooding an error message.
	maxShownRunes = 60
)

var ratePattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,18})?$`)

// Rate is an exact, non-negative decimal, kept as the user wrote it.
type Rate struct {
	text string
}

// String returns the rate exactly as it is written in the card.
func (r Rate) String() string { return r.text }

// Rat returns the exact value. It returns nil for a Rate that did not come from a card, so that a missing rate cannot
// pass for zero.
func (r Rate) Rat() *big.Rat {
	value, ok := new(big.Rat).SetString(r.text)
	if !ok {
		return nil
	}
	return value
}

// scalar returns a value's text and whether it is quoted.
func (f field) scalar(expected string) (string, bool, error) {
	if f.value.Kind != yaml.ScalarNode {
		return "", false, f.errorf("expected %s, got a list or mapping", expected)
	}
	if f.value.Style&block != 0 {
		return "", false, f.errorf("expected %s on one line, got a YAML block (| or >)", expected)
	}
	return f.value.Value, f.value.Style&quoted != 0, nil
}

func (f field) rate() (Rate, error) {
	const expected = "an unquoted decimal such as 0.04"
	text, isQuoted, err := f.scalar(expected)
	if err != nil {
		return Rate{}, err
	}
	if isQuoted || !ratePattern.MatchString(text) {
		return Rate{}, f.errorf("expected %s, with at most 12 digits before the point and 18 after it, got %s",
			expected, shown(text, isQuoted))
	}
	return Rate{text: text}, nil
}

func (f field) date() (time.Time, error) {
	const expected = "a date such as 2027-06-30"
	text, isQuoted, err := f.scalar(expected)
	if err != nil {
		return time.Time{}, err
	}
	day, err := time.Parse(time.DateOnly, text)
	if err != nil || day.Year() < 1 {
		return time.Time{}, f.errorf("expected %s, got %s", expected, shown(text, isQuoted))
	}
	return day, nil
}

func (f field) text() (string, error) {
	text, isQuoted, err := f.scalar("text")
	switch {
	case err != nil:
		return "", err
	case text == "":
		return "", f.errorf("expected text, got nothing")
	case strings.TrimSpace(text) != text:
		return "", f.errorf("text cannot start or end with a space: %s", shown(text, true))
	case strings.ContainsFunc(text, unicode.IsControl):
		return "", f.errorf("text cannot contain control characters: %s", shown(text, true))
	case !isQuoted && needsQuotes(text):
		return "", f.errorf("put quotes around %s to use it as text", shown(text, false))
	}
	return text, nil
}

func (f field) currency() (string, error) {
	code, err := f.text()
	if err != nil {
		return "", err
	}
	if !currency.IsValid(code) {
		return "", f.errorf("expected an ISO 4217 code such as USD, got %s", shown(code, false))
	}
	return code, nil
}

// needsQuotes reports whether some YAML library could read unquoted text as a number, date, boolean or null.
func needsQuotes(text string) bool {
	first := text[0]
	if (first < 'a' || first > 'z') && (first < 'A' || first > 'Z') {
		return true
	}
	switch strings.ToLower(text) {
	case "y", "n", "yes", "no", "on", "off", "true", "false", "null":
		return true
	}
	return false
}

// shown formats a value for an error message.
func shown(text string, isQuoted bool) string {
	if text == "" && !isQuoted {
		return "nothing"
	}
	if runes := []rune(text); len(runes) > maxShownRunes {
		text = string(runes[:maxShownRunes]) + "..."
	}
	if isQuoted {
		return "the text " + strconv.Quote(text)
	}
	return strconv.Quote(text)
}
