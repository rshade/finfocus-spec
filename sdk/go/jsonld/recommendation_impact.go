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

package jsonld

import (
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func (s *Serializer) impactDoc(impact *pbc.RecommendationImpact) (map[string]interface{}, error) {
	doc := map[string]interface{}{JSONLDTypeKey: RecommendationImpactType}
	fw := s.newFieldWriter(doc)
	currency := impact.GetCurrency()
	fw.addFiniteCost("estimatedSavings", impact.GetEstimatedSavings(), currency)
	fw.addString("currency", currency)
	fw.addString("projectionPeriod", impact.GetProjectionPeriod())
	fw.addFiniteCost("currentCost", impact.GetCurrentCost(), currency)
	fw.addFiniteCost("projectedCost", impact.GetProjectedCost(), currency)
	fw.addFiniteFloat("savingsPercentage", impact.GetSavingsPercentage())
	fw.addPresentFloat("implementationCost", impact.ImplementationCost != nil, impact.GetImplementationCost())
	fw.addPresentFloat("migrationEffortHours", impact.MigrationEffortHours != nil, impact.GetMigrationEffortHours())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	current, err := s.impactMetrics("currentImpactMetrics", impact.GetCurrentImpactMetrics())
	if err != nil {
		return nil, err
	}
	projected, err := s.impactMetrics("projectedImpactMetrics", impact.GetProjectedImpactMetrics())
	if err != nil {
		return nil, err
	}
	if len(current) > 0 {
		doc["currentImpactMetrics"] = current
	}
	if len(projected) > 0 {
		doc["projectedImpactMetrics"] = projected
	}
	deltas := impactMetricDeltas(impact.GetCurrentImpactMetrics(), impact.GetProjectedImpactMetrics(), s)
	if len(deltas) > 0 {
		doc["impactMetricDeltas"] = deltas
	}
	return doc, nil
}

func (s *Serializer) impactMetrics(field string, metrics []*pbc.ImpactMetric) ([]interface{}, error) {
	if len(metrics) == 0 {
		return nil, nil
	}
	out := make([]interface{}, 0, len(metrics))
	for _, metric := range metrics {
		if metric == nil {
			return nil, &ValidationError{
				Field:      field,
				Message:    "impact metric cannot be nil",
				Suggestion: "omit empty metric entries",
			}
		}
		name := field
		if err := finiteFloat(name, metric.GetValue()); err != nil {
			return nil, err
		}
		if err := s.validateUTF8(name+".unit", metric.GetUnit()); err != nil {
			return nil, err
		}
		item := map[string]interface{}{
			JSONLDTypeKey: quantitativeValueType,
			jsonValueKey:  metric.GetValue(),
		}
		if kind, ok := s.enumString(metric.GetKind().String()); ok {
			item["kind"] = kind
		}
		if metric.GetUnit() != "" || !s.options.OmitEmptyFields {
			item["unitText"] = metric.GetUnit()
		}
		if provenance, ok := s.enumString(metric.GetProvenance().String()); ok {
			item["provenance"] = provenance
		}
		out = append(out, item)
	}
	return out, nil
}

// impactMetricDeltas returns projected minus current for kinds present on both
// lists with the same unit. The first entry of a kind wins. A one-sided kind,
// a unit mismatch, or a non-finite value produces no delta for that kind.
func impactMetricDeltas(current, projected []*pbc.ImpactMetric, s *Serializer) []interface{} {
	byKind := indexProjectedByKind(projected)
	seen := make(map[pbc.MetricKind]struct{}, len(current))
	deltas := make([]interface{}, 0)
	for _, metric := range current {
		if metric == nil {
			continue
		}
		kind := metric.GetKind()
		if _, exists := seen[kind]; exists {
			continue
		}
		seen[kind] = struct{}{}
		other, found := byKind[kind]
		if !found {
			continue
		}
		if item := impactMetricDelta(metric, other, s); item != nil {
			deltas = append(deltas, item)
		}
	}
	return deltas
}

func indexProjectedByKind(projected []*pbc.ImpactMetric) map[pbc.MetricKind]*pbc.ImpactMetric {
	byKind := make(map[pbc.MetricKind]*pbc.ImpactMetric, len(projected))
	for _, metric := range projected {
		if metric == nil {
			continue
		}
		kind := metric.GetKind()
		if _, exists := byKind[kind]; exists {
			continue
		}
		byKind[kind] = metric
	}
	return byKind
}

func impactMetricDelta(current, other *pbc.ImpactMetric, s *Serializer) map[string]interface{} {
	if current.GetUnit() != other.GetUnit() {
		return nil
	}
	currentValue := current.GetValue()
	projectedValue := other.GetValue()
	if finiteFloat("impactMetricDeltas", currentValue) != nil ||
		finiteFloat("impactMetricDeltas", projectedValue) != nil {
		return nil
	}
	delta := projectedValue - currentValue
	if finiteFloat("impactMetricDeltas", delta) != nil {
		return nil
	}
	item := map[string]interface{}{
		JSONLDTypeKey:    quantitativeValueType,
		jsonValueKey:     delta,
		"currentValue":   currentValue,
		"projectedValue": projectedValue,
	}
	if kind, kindOK := s.enumString(current.GetKind().String()); kindOK {
		item["kind"] = kind
	}
	if current.GetUnit() != "" {
		item["unitText"] = current.GetUnit()
	}
	if provenance, currentOK := s.enumString(current.GetProvenance().String()); currentOK {
		item["currentProvenance"] = provenance
	}
	if provenance, projectedOK := s.enumString(other.GetProvenance().String()); projectedOK {
		item["projectedProvenance"] = provenance
	}
	return item
}
