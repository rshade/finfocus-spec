// Package testing provides test utilities for FinFocus plugin development.
// It includes mock plugin implementations, test harnesses, and conformance testing
// utilities for validating plugin behavior against the CostSource gRPC service spec.
package testing

import (
	"math"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// savingsAggregate sums amounts that share at most one non-empty currency.
// An empty currency does not count as a second currency, and its amount is still added.
// Two or more distinct non-empty currencies withhold the sum (amount returns 0).
type savingsAggregate struct {
	sum   float64
	first string
	mixed bool
}

func (a *savingsAggregate) add(amount float64, currency string) {
	a.sum += amount
	if currency == "" {
		return
	}
	if a.first == "" {
		a.first = currency
		return
	}
	if a.first != currency {
		a.mixed = true
	}
}

func (a *savingsAggregate) amount() float64 {
	if a.mixed {
		return 0
	}
	return a.sum
}

// CalculateRecommendationSummary computes aggregated summary statistics for recommendations.
//
// Savings are summed only within a single non-empty currency. An empty currency does not
// count as a second currency, and that amount is still included. When the page, a category,
// or an action contains two or more distinct non-empty currencies, that aggregate is withheld:
// the page total is 0 and Currency is empty, and a mixed bucket stores 0. A total of 0 with
// a non-empty Currency is a real zero. Counts are unaffected. Comparison is exact, so "usd"
// and "USD" differ, and "XXX" is its own currency.
//
// ANOMALY recommendations are counted but are not savings: they appear in no savings total or
// bucket. Their negative estimated_savings add up, as magnitudes, in TotalAnomalyOverspend,
// which follows the page's currency rule.
func CalculateRecommendationSummary(
	recommendations []*pbc.Recommendation,
	projectionPeriod string,
) *pbc.RecommendationSummary {
	summary := &pbc.RecommendationSummary{
		TotalRecommendations: int32(len(recommendations)), //nolint:gosec // length will not exceed int32 max
		ProjectionPeriod:     projectionPeriod,
		CountByCategory:      make(map[string]int32),
		SavingsByCategory:    make(map[string]float64),
		CountByActionType:    make(map[string]int32),
		SavingsByActionType:  make(map[string]float64),
	}

	categories := make(map[string]*savingsAggregate)
	actions := make(map[string]*savingsAggregate)
	var page savingsAggregate
	var overspend float64

	for _, rec := range recommendations {
		catName := rec.GetCategory().String()
		actionName := rec.GetActionType().String()

		summary.CountByCategory[catName]++
		summary.CountByActionType[actionName]++

		impact := rec.GetImpact()
		if impact == nil {
			continue
		}
		amount := impact.GetEstimatedSavings()
		currency := impact.GetCurrency()
		if rec.GetCategory() == pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY {
			page.add(0, currency)
			overspend += math.Max(-amount, 0)
			continue
		}
		addSavings(categories, catName, amount, currency)
		addSavings(actions, actionName, amount, currency)
		page.add(amount, currency)
	}

	for name, bucket := range categories {
		summary.SavingsByCategory[name] = bucket.amount()
	}
	for name, bucket := range actions {
		summary.SavingsByActionType[name] = bucket.amount()
	}
	if page.mixed {
		summary.TotalEstimatedSavings = 0
		summary.Currency = ""
	} else {
		summary.TotalEstimatedSavings = page.sum
		summary.TotalAnomalyOverspend = overspend
		summary.Currency = page.first
	}

	return summary
}

func addSavings(buckets map[string]*savingsAggregate, name string, amount float64, currency string) {
	bucket := buckets[name]
	if bucket == nil {
		bucket = &savingsAggregate{}
		buckets[name] = bucket
	}
	bucket.add(amount, currency)
}
