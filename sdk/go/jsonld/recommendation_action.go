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

func (s *Serializer) actionDoc(record *pbc.Recommendation) (map[string]interface{}, error) {
	switch detail := record.GetActionDetail().(type) {
	case *pbc.Recommendation_Rightsize:
		if detail == nil {
			return nil, nilRecordError("provide a valid RightsizeAction")
		}
		return s.rightsizeDoc(detail.Rightsize)
	case *pbc.Recommendation_Terminate:
		if detail == nil {
			return nil, nilRecordError("provide a valid TerminateAction")
		}
		return s.terminateDoc(detail.Terminate)
	case *pbc.Recommendation_Commitment:
		if detail == nil {
			return nil, nilRecordError("provide a valid CommitmentAction")
		}
		return s.commitmentDoc(detail.Commitment)
	case *pbc.Recommendation_Kubernetes:
		if detail == nil {
			return nil, nilRecordError("provide a valid KubernetesAction")
		}
		return s.kubernetesDoc(detail.Kubernetes)
	case *pbc.Recommendation_Modify:
		if detail == nil {
			return nil, nilRecordError("provide a valid ModifyAction")
		}
		return s.modifyDoc(detail.Modify)
	case *pbc.Recommendation_Anomaly:
		if detail == nil {
			return nil, nilRecordError("provide a valid AnomalyAction")
		}
		return s.anomalyDoc(detail.Anomaly)
	default:
		return nil, &ValidationError{
			Field:      "action",
			Message:    "unsupported action detail",
			Suggestion: "upgrade the JSON-LD serializer",
		}
	}
}

func (s *Serializer) rightsizeDoc(action *pbc.RightsizeAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid RightsizeAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: RightsizeActionType}
	fw := s.newFieldWriter(doc)
	fw.addString("currentSku", action.GetCurrentSku())
	fw.addString("recommendedSku", action.GetRecommendedSku())
	fw.addString("currentInstanceType", action.GetCurrentInstanceType())
	fw.addString("recommendedInstanceType", action.GetRecommendedInstanceType())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	utilization, err := s.utilizationDoc(action.GetProjectedUtilization())
	if err != nil {
		return nil, err
	}
	if utilization != nil {
		doc["projectedUtilization"] = utilization
	}
	return doc, nil
}

func (s *Serializer) terminateDoc(action *pbc.TerminateAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid TerminateAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: TerminateActionType}
	fw := s.newFieldWriter(doc)
	fw.addPersonalString("terminationReason", action.GetTerminationReason())
	fw.addFloat("idleDays", float64(action.GetIdleDays()))
	return doc, fw.Err()
}

func (s *Serializer) commitmentDoc(action *pbc.CommitmentAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid CommitmentAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: CommitmentActionType}
	fw := s.newFieldWriter(doc)
	fw.addString("commitmentType", action.GetCommitmentType())
	fw.addString("term", action.GetTerm())
	fw.addString("paymentOption", action.GetPaymentOption())
	fw.addFiniteFloat("recommendedQuantity", action.GetRecommendedQuantity())
	fw.addString("scope", action.GetScope())
	return doc, fw.Err()
}

func (s *Serializer) kubernetesDoc(action *pbc.KubernetesAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid KubernetesAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: KubernetesActionType}
	fw := s.newFieldWriter(doc)
	fw.addString("clusterId", action.GetClusterId())
	fw.addString("namespace", action.GetNamespace())
	fw.addString("controllerKind", action.GetControllerKind())
	fw.addString("controllerName", action.GetControllerName())
	fw.addString("containerName", action.GetContainerName())
	fw.addString("algorithm", action.GetAlgorithm())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	if err := s.addKubeResources(doc, "currentRequests", action.GetCurrentRequests()); err != nil {
		return nil, err
	}
	if err := s.addKubeResources(doc, "recommendedRequests", action.GetRecommendedRequests()); err != nil {
		return nil, err
	}
	if err := s.addKubeResources(doc, "currentLimits", action.GetCurrentLimits()); err != nil {
		return nil, err
	}
	if err := s.addKubeResources(doc, "recommendedLimits", action.GetRecommendedLimits()); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Serializer) addKubeResources(doc map[string]interface{}, name string, res *pbc.KubernetesResources) error {
	if res == nil {
		return nil
	}
	nested := map[string]interface{}{}
	fw := s.newFieldWriter(nested)
	fw.addString("cpu", res.GetCpu())
	fw.addString("memory", res.GetMemory())
	if err := fw.Err(); err != nil {
		return err
	}
	if len(nested) > 0 {
		doc[name] = nested
	}
	return nil
}

func (s *Serializer) modifyDoc(action *pbc.ModifyAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid ModifyAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: ModifyActionType}
	fw := s.newFieldWriter(doc)
	fw.addString("modificationType", action.GetModificationType())
	fw.addPersonalMap("currentConfig", action.GetCurrentConfig())
	fw.addPersonalMap("recommendedConfig", action.GetRecommendedConfig())
	return doc, fw.Err()
}

func (s *Serializer) anomalyDoc(action *pbc.AnomalyAction) (map[string]interface{}, error) {
	if action == nil {
		return nil, nilRecordError("provide a valid AnomalyAction")
	}
	doc := map[string]interface{}{JSONLDTypeKey: AnomalyActionType}
	fw := s.newFieldWriter(doc)
	fw.addTimestamp("windowStart", action.GetWindowStart())
	fw.addTimestamp("windowEnd", action.GetWindowEnd())
	fw.addTimestamp("detectedAt", action.GetDetectedAt())
	fw.addPresentFloat("expectedCost", action.ExpectedCost != nil, action.GetExpectedCost())
	fw.addPresentFloat("observedCost", action.ObservedCost != nil, action.GetObservedCost())
	fw.addPresentFloat("deviation", action.Deviation != nil, action.GetDeviation())
	fw.addString("deviationUnit", action.GetDeviationUnit())
	fw.addString("detectionMethod", action.GetDetectionMethod())
	fw.addString("anomalyType", action.GetAnomalyType())
	fw.addString("metric", action.GetMetric())
	fw.addPersonalMap("dimensions", action.GetDimensions())
	return doc, fw.Err()
}
