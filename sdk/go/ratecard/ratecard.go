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

// Package ratecard reads a rate card, which is a price list that a user writes, and looks up one exact rate in it.
//
// Parse checks the card strictly: a mistake it can detect stops the load with the field and line to fix. Lookup
// matches exactly and returns one rate or an error. It never falls back to another line and never reports a missing
// rate as zero.
//
// The package does no arithmetic. The plugin multiplies quantities, converts units and decides how long a month is.
// See docs/rate-card.md for the format and for what a plugin must do with a card.
package ratecard

import (
	"fmt"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	// Version is the card format version that Parse reads.
	Version = 1
	// Kind is the card kind that Parse reads.
	Kind = "catalog"
	// MaxCardBytes is the size of the largest card that Parse reads.
	MaxCardBytes = 1 << 20
)

const (
	fieldVersion        = "version"
	fieldKind           = "kind"
	fieldName           = "name"
	fieldCurrency       = "currency"
	fieldReviewDue      = "review_due"
	fieldRates          = "rates"
	fieldSKU            = "sku"
	fieldPlan           = "plan"
	fieldUnit           = "unit"
	fieldRate           = "rate"
	fieldRegion         = "region"
	fieldEffectiveFrom  = "effective_from"
	fieldEffectiveUntil = "effective_until"
)

// Vocabulary lists the names a plugin understands. Parse refuses a card that uses any other name.
//
// Units is required. An empty Plans, SKUs or Regions allows any value, for plugins whose users invent those names.
type Vocabulary struct {
	Units   []string
	Plans   []string
	SKUs    []string
	Regions []string
}

// Line is one rate line of a card.
type Line struct {
	SKU    string
	Plan   string
	Unit   string
	Region string
	Rate   Rate
	// EffectiveFrom is the first day the rate applies. It is zero when the card gives none.
	EffectiveFrom time.Time
	// EffectiveUntil is the first day the rate no longer applies. It is zero when the card gives none.
	EffectiveUntil time.Time
	// Number is where the line starts in the card, counted from 1.
	Number int
}

// Card is a rate card that passed every check in Parse. It cannot change and is safe for concurrent use.
type Card struct {
	name      string
	currency  string
	reviewDue time.Time
	lines     []Line
	index     map[lineKey][]int
}

// Parse reads a card and checks it against the format and the plugin's vocabulary.
//
// An error about the card is a *CardError for the first mistake found, and matches ErrInvalidCard.
func Parse(card []byte, vocabulary Vocabulary) (*Card, error) {
	if len(vocabulary.Units) == 0 {
		return nil, fmt.Errorf("%w: it lists no units", ErrInvalidVocabulary)
	}
	root, err := decode(card)
	if err != nil {
		return nil, err
	}
	if root.Kind != yaml.MappingNode {
		return nil, &CardError{Lines: []int{root.Line}, Reason: "the card is not a mapping of fields"}
	}
	if err = checkHeader(root); err != nil {
		return nil, err
	}
	fields, err := readFields(root, "", []string{
		fieldVersion, fieldKind, fieldName, fieldCurrency, fieldReviewDue, fieldRates,
	}, nil)
	if err != nil {
		return nil, err
	}

	parsed := &Card{}
	if parsed.name, err = fields[fieldName].text(); err != nil {
		return nil, err
	}
	if parsed.currency, err = fields[fieldCurrency].currency(); err != nil {
		return nil, err
	}
	if parsed.reviewDue, err = fields[fieldReviewDue].date(); err != nil {
		return nil, err
	}
	if parsed.lines, err = readLines(fields[fieldRates], newAllowed(vocabulary)); err != nil {
		return nil, err
	}
	if parsed.index, err = indexLines(parsed.lines); err != nil {
		return nil, err
	}
	return parsed, nil
}

// Name returns the card's name, for explanations shown to the user.
func (c *Card) Name() string { return c.name }

// Currency returns the ISO 4217 code that applies to every rate.
func (c *Card) Currency() string { return c.currency }

// ReviewDue returns the day the rates should be reviewed by, at 00:00 UTC.
func (c *Card) ReviewDue() time.Time { return c.reviewDue }

// Lines returns a copy of the rate lines in card order.
func (c *Card) Lines() []Line { return append([]Line(nil), c.lines...) }

// checkHeader checks the version and kind before anything else, so that a card in another format gets an error that
// says so and not one about a field this format does not know.
func checkHeader(root *yaml.Node) error {
	for i := 0; i < len(root.Content); i += 2 {
		found := field{path: root.Content[i].Value, line: root.Content[i].Line, value: root.Content[i+1]}
		switch found.path {
		case fieldVersion:
			text, isQuoted, err := found.scalar("version 1")
			if err != nil {
				return err
			}
			if isQuoted || text != strconv.Itoa(Version) {
				return found.errorf("this parser reads version %d, got %s", Version, shown(text, isQuoted))
			}
		case fieldKind:
			kind, err := found.text()
			if err != nil {
				return err
			}
			if kind != Kind {
				return found.errorf("this parser reads %s cards, got %s", Kind, shown(kind, false))
			}
		}
	}
	return nil
}

func readLines(rates field, names allowed) ([]Line, error) {
	if rates.value.Kind != yaml.SequenceNode || len(rates.value.Content) == 0 {
		return nil, rates.errorf("expected a list with at least one rate line")
	}
	lines := make([]Line, 0, len(rates.value.Content))
	for i, node := range rates.value.Content {
		line, err := readLine(node, fmt.Sprintf("%s[%d]", fieldRates, i), names)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func readLine(node *yaml.Node, path string, names allowed) (Line, error) {
	if node.Kind != yaml.MappingNode {
		return Line{}, field{path: path, line: node.Line}.errorf("expected a rate line with sku, plan, unit and rate")
	}
	fields, err := readFields(node, path,
		[]string{fieldSKU, fieldPlan, fieldUnit, fieldRate},
		[]string{fieldRegion, fieldEffectiveFrom, fieldEffectiveUntil})
	if err != nil {
		return Line{}, err
	}
	line := Line{Number: node.Line}
	if line.SKU, err = fields[fieldSKU].name(names.skus, ""); err != nil {
		return Line{}, err
	}
	if line.Plan, err = fields[fieldPlan].name(names.plans, names.planNames); err != nil {
		return Line{}, err
	}
	if line.Unit, err = fields[fieldUnit].name(names.units, names.unitNames); err != nil {
		return Line{}, err
	}
	if line.Rate, err = fields[fieldRate].rate(); err != nil {
		return Line{}, err
	}
	if err = readOptional(&line, fields, names); err != nil {
		return Line{}, err
	}
	return line, nil
}

func readOptional(line *Line, fields map[string]field, names allowed) error {
	var err error
	if region, ok := fields[fieldRegion]; ok {
		if line.Region, err = region.name(names.regions, ""); err != nil {
			return err
		}
	}
	if from, ok := fields[fieldEffectiveFrom]; ok {
		if line.EffectiveFrom, err = from.date(); err != nil {
			return err
		}
	}
	if until, ok := fields[fieldEffectiveUntil]; ok {
		if line.EffectiveUntil, err = until.date(); err != nil {
			return err
		}
		if !line.EffectiveUntil.After(line.EffectiveFrom) {
			return until.errorf("%s must be after %s", fieldEffectiveUntil, fieldEffectiveFrom)
		}
	}
	return nil
}
