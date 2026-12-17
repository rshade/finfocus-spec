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

// SerializeRecommendation converts one recommendation to JSON-LD.
//
// Money fields are Schema.org MonetaryAmount values in the impact currency.
// A negative estimatedSavings is kept: on an anomaly it is an overspend, not a
// savings figure, and this method does not rewrite it.
//
// currentImpactMetrics and projectedImpactMetrics are QuantitativeValue lists.
// impactMetricDeltas holds projected minus current for a kind that appears on
// both lists with the same unit. A kind on only one list has no delta. The
// missing side is not treated as zero, and the delta is not added to any cost.
//
// description, reasoning, metadata, resource tags, anomaly dimensions,
// modify-action config values, and termination reasons are hashed unless
// WithRawPersonalFields is set.
// The @id uses the recommendation id when it is set, and otherwise hashes
// category, action type, resource id, and source. Personal text is not part of
// the id.
func (s *Serializer) SerializeRecommendation(record *pbc.Recommendation) ([]byte, error) {
	if record == nil {
		return nil, nilRecordError("provide a valid Recommendation")
	}
	resourceID := ""
	if record.GetResource() != nil {
		resourceID = record.GetResource().GetId()
	}
	id, err := s.documentID(
		recommendationDocumentPrefix,
		record.GetId(),
		record.GetCategory().String(),
		record.GetActionType().String(),
		resourceID,
		record.GetSource(),
	)
	if err != nil {
		return nil, err
	}
	doc := map[string]interface{}{
		jsonContextKey: s.context.Build(),
		JSONLDTypeKey:  RecommendationType,
		JSONLDIDKey:    id,
	}
	if fieldsErr := s.serializeRecommendationFields(doc, record); fieldsErr != nil {
		return nil, fieldsErr
	}
	return s.marshalDoc(doc)
}

func (s *Serializer) serializeRecommendationFields(doc map[string]interface{}, record *pbc.Recommendation) error {
	fw := s.newFieldWriter(doc)
	fw.addEnum("category", record.GetCategory().String())
	fw.addEnum("actionType", record.GetActionType().String())
	fw.addEnum("priority", record.GetPriority().String())
	fw.addEnum("primaryReason", record.GetPrimaryReason().String())
	fw.addEnum("pricingCategory", record.GetPricingCategory().String())
	fw.addEnum("targetLicenseModel", record.GetTargetLicenseModel().String())
	fw.addPresentFloat("confidenceScore", record.ConfidenceScore != nil, record.GetConfidenceScore())
	fw.addFiniteFloat("spotInterruptionRiskScore", record.GetSpotInterruptionRiskScore())
	fw.addPersonalString("description", record.GetDescription())
	fw.addString("source", record.GetSource())
	fw.addTimestamp("createdAt", record.GetCreatedAt())
	fw.addPersonalMap("metadata", record.GetMetadata())
	if err := fw.Err(); err != nil {
		return err
	}
	if err := s.addRecommendationLists(doc, record); err != nil {
		return err
	}
	if record.GetResource() != nil {
		resource, resourceErr := s.resourceDoc(record.GetResource())
		if resourceErr != nil {
			return resourceErr
		}
		doc["resource"] = resource
	}
	if record.GetActionDetail() != nil {
		action, actionErr := s.actionDoc(record)
		if actionErr != nil {
			return actionErr
		}
		doc["action"] = action
	}
	if record.GetImpact() != nil {
		impact, impactErr := s.impactDoc(record.GetImpact())
		if impactErr != nil {
			return impactErr
		}
		doc["impact"] = impact
	}
	return nil
}

func (s *Serializer) addRecommendationLists(doc map[string]interface{}, record *pbc.Recommendation) error {
	reasons := s.enumList(record.GetSecondaryReasons())
	if len(reasons) > 0 {
		doc["secondaryReasons"] = reasons
	}
	reasoning, err := s.personalStringList("reasoning", record.GetReasoning())
	if err != nil {
		return err
	}
	if len(reasoning) > 0 {
		doc["reasoning"] = reasoning
	}
	return nil
}

func (s *Serializer) enumList(values []pbc.RecommendationReason) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		text, ok := s.enumString(value.String())
		if ok {
			out = append(out, text)
		}
	}
	return out
}
