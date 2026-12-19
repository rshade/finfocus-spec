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
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	// ErrInvalidCard matches every CardError.
	ErrInvalidCard = errors.New("invalid rate card")
	// ErrNoRate means that no line in the card covers a query.
	ErrNoRate = errors.New("no rate")
	// ErrRegionRequired means that the rates depend on the region and the query gives none.
	ErrRegionRequired = errors.New("region required")
	// ErrInvalidVocabulary means that a plugin called Parse without any units.
	ErrInvalidVocabulary = errors.New("invalid rate card vocabulary")
	// ErrInvalidQuery means that a query has no SKU, plan, unit or date.
	ErrInvalidQuery = errors.New("invalid rate card query")
)

// CardError is a mistake in a card.
type CardError struct {
	// Path names the field, such as "rates[2].unit". It is empty when the mistake is not in one field.
	Path string
	// Lines holds the line to fix, or both lines when two of them conflict. It is empty when the line is unknown.
	Lines []int
	// Reason says what is wrong and what is expected.
	Reason string
}

// Error gives the path, the lines and the reason.
func (e *CardError) Error() string {
	var text strings.Builder
	text.WriteString("rate card")
	if e.Path != "" {
		text.WriteString(": " + shownPath(e.Path))
	}
	if len(e.Lines) > 0 {
		numbers := make([]string, len(e.Lines))
		for i, line := range e.Lines {
			numbers[i] = strconv.Itoa(line)
		}
		label := "line"
		if len(numbers) > 1 {
			label = "lines"
		}
		fmt.Fprintf(&text, " (%s %s)", label, strings.Join(numbers, " and "))
	}
	text.WriteString(": " + e.Reason)
	return text.String()
}

// shownPath quotes a path that has an unusual field name from the card, so that it cannot flood or split the message.
func shownPath(path string) string {
	unprintable := func(char rune) bool { return !unicode.IsPrint(char) }
	if len(path) > maxShownRunes || strings.ContainsFunc(path, unprintable) {
		return shown(path, false)
	}
	return path
}

// Is matches ErrInvalidCard.
func (e *CardError) Is(target error) bool { return target == ErrInvalidCard }

// LookupError is a query that the card cannot answer. It matches ErrNoRate or ErrRegionRequired.
type LookupError struct {
	Query Query
	cause error
}

// Error names the cause and all five values of the query.
func (e *LookupError) Error() string {
	return fmt.Sprintf("rate card: %v for SKU %q, plan %q, unit %q, region %q on %s",
		e.cause, e.Query.SKU, e.Query.Plan, e.Query.Unit, e.Query.Region, e.Query.On.UTC().Format(time.DateOnly))
}

// Unwrap returns ErrNoRate or ErrRegionRequired.
func (e *LookupError) Unwrap() error { return e.cause }
