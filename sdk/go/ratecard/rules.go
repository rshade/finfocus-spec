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
	"fmt"
	"slices"
	"strings"
	"time"
)

// allowed is a Vocabulary prepared for lookups. A nil set allows any value.
type allowed struct {
	units, plans, skus, regions map[string]struct{}
	unitNames, planNames        string
}

func newAllowed(v Vocabulary) allowed {
	return allowed{
		units: nameSet(v.Units), plans: nameSet(v.Plans), skus: nameSet(v.SKUs), regions: nameSet(v.Regions),
		unitNames: strings.Join(v.Units, ", "), planNames: strings.Join(v.Plans, ", "),
	}
}

func nameSet(names []string) map[string]struct{} {
	if len(names) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	return set
}

// name reads a text field and checks it against the plugin's list. names, when set, is shown in the error.
func (f field) name(set map[string]struct{}, names string) (string, error) {
	text, err := f.text()
	if err != nil {
		return "", err
	}
	if _, ok := set[text]; set != nil && !ok {
		if names != "" {
			names = "; it knows " + names
		}
		return "", f.errorf("the plugin does not know %s%s", shown(text, false), names)
	}
	return text, nil
}

// lineKey is what a query must match before its region and date are considered.
type lineKey struct {
	sku, plan, unit string
}

func (l *Line) key() lineKey { return lineKey{sku: l.SKU, plan: l.Plan, unit: l.Unit} }

// inForce reports whether the line applies on a day given as 00:00 UTC.
func (l *Line) inForce(day time.Time) bool {
	return !day.Before(l.EffectiveFrom) && (l.EffectiveUntil.IsZero() || day.Before(l.EffectiveUntil))
}

// indexLines groups the positions of the lines by key. It refuses a card in which two lines could answer one query:
// that is, where only some lines of a group name a region, or two lines of one region are in force on the same day.
func indexLines(lines []Line) (map[lineKey][]int, error) {
	index := make(map[lineKey][]int)
	var keys []lineKey
	for i := range lines {
		key := lines[i].key()
		group := index[key]
		if len(group) == 0 {
			keys = append(keys, key)
		} else if first := group[0]; (lines[first].Region == "") != (lines[i].Region == "") {
			return nil, conflict(lines, first, i, "."+fieldRegion,
				"lines for one SKU, plan and unit must all name a region, or none of them")
		}
		index[key] = append(group, i)
	}
	for _, key := range keys {
		if err := refuseOverlap(lines, index[key]); err != nil {
			return nil, err
		}
	}
	return index, nil
}

// refuseOverlap sorts the group by region and start date. If any two lines overlap, two neighbors do.
func refuseOverlap(lines []Line, group []int) error {
	slices.SortStableFunc(group, func(a, b int) int {
		if byRegion := strings.Compare(lines[a].Region, lines[b].Region); byRegion != 0 {
			return byRegion
		}
		return lines[a].EffectiveFrom.Compare(lines[b].EffectiveFrom)
	})
	for i := 1; i < len(group); i++ {
		previous, next := group[i-1], group[i]
		if lines[previous].Region == lines[next].Region && lines[previous].inForce(lines[next].EffectiveFrom) {
			return conflict(lines, min(previous, next), max(previous, next), "",
				"two rates for the same SKU, plan, unit and region apply on the same day")
		}
	}
	return nil
}

// conflict reports the later of two lines, given by position, and names the earlier one.
func conflict(lines []Line, earlier, later int, pathSuffix, reason string) error {
	return &CardError{
		Path:   fmt.Sprintf("%s[%d]%s", fieldRates, later, pathSuffix),
		Lines:  []int{lines[earlier].Number, lines[later].Number},
		Reason: fmt.Sprintf("conflicts with %s[%d]: %s", fieldRates, earlier, reason),
	}
}
