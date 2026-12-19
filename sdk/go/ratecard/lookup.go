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
	"time"
)

// Query asks for the rate of one SKU, plan and unit, in one region, on one day.
type Query struct {
	SKU  string
	Plan string
	Unit string
	// Region is empty when the plugin does not know the resource's region.
	Region string
	// On is converted to UTC, and only its date is used. Check that a protobuf timestamp is set before you convert it:
	// AsTime turns an unset one into 1970-01-01, which an open-ended rate line covers.
	On time.Time
}

// Lookup returns the one line that covers the query.
//
// It returns a *LookupError matching ErrNoRate when no line covers the query, or ErrRegionRequired when the rates
// depend on a region that the query does not give. A query without a SKU, plan, unit or date is ErrInvalidQuery.
func (c *Card) Lookup(q Query) (Line, error) {
	if err := q.validate(); err != nil {
		return Line{}, err
	}
	group := c.index[lineKey{sku: q.SKU, plan: q.Plan, unit: q.Unit}]
	regional := len(group) > 0 && c.lines[group[0]].Region != ""
	if regional && q.Region == "" {
		return Line{}, &LookupError{Query: q, cause: ErrRegionRequired}
	}
	day := utcDay(q.On)
	for _, position := range group {
		if line := &c.lines[position]; (!regional || line.Region == q.Region) && line.inForce(day) {
			return *line, nil
		}
	}
	return Line{}, &LookupError{Query: q, cause: ErrNoRate}
}

// IsStale reports whether the card is past its review date on the given day, in UTC. Its rates still apply.
// A zero time is never stale.
func (c *Card) IsStale(on time.Time) bool { return utcDay(on).After(c.reviewDue) }

func (q Query) validate() error {
	var missing string
	switch {
	case q.SKU == "":
		missing = "SKU"
	case q.Plan == "":
		missing = "plan"
	case q.Unit == "":
		missing = "unit"
	case q.On.IsZero():
		missing = "date"
	default:
		return nil
	}
	return fmt.Errorf("%w: it has no %s", ErrInvalidQuery, missing)
}

func utcDay(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
