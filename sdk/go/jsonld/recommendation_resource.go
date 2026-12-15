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

func (s *Serializer) resourceDoc(res *pbc.ResourceRecommendationInfo) (map[string]interface{}, error) {
	doc := map[string]interface{}{JSONLDTypeKey: ResourceRecommendationType}
	fw := s.newFieldWriter(doc)
	fw.addString("id", res.GetId())
	fw.addString("name", res.GetName())
	fw.addString("provider", res.GetProvider())
	fw.addString("resourceType", res.GetResourceType())
	fw.addString("region", res.GetRegion())
	fw.addString("sku", res.GetSku())
	fw.addPersonalMap("tags", res.GetTags())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	if u := res.GetUtilization(); u != nil {
		utilization, err := s.utilizationDoc(u)
		if err != nil {
			return nil, err
		}
		if len(utilization) > 0 {
			doc["utilization"] = utilization
		}
	}
	if life := res.GetSupportLifecycle(); life != nil {
		lifecycle, err := s.supportLifecycleDoc(life)
		if err != nil {
			return nil, err
		}
		doc["supportLifecycle"] = lifecycle
	}
	if summary := res.GetVulnerabilities(); summary != nil {
		if vulns := s.vulnerabilityDoc(summary); len(vulns) > 0 {
			doc["vulnerabilities"] = vulns
		}
	}
	return doc, nil
}

func (s *Serializer) utilizationDoc(u *pbc.ResourceUtilization) (map[string]interface{}, error) {
	doc := map[string]interface{}{}
	fw := s.newFieldWriter(doc)
	fw.addFiniteFloat("cpuPercent", u.GetCpuPercent())
	fw.addFiniteFloat("memoryPercent", u.GetMemoryPercent())
	fw.addFiniteFloat("storagePercent", u.GetStoragePercent())
	fw.addFiniteFloat("networkInMbps", u.GetNetworkInMbps())
	fw.addFiniteFloat("networkOutMbps", u.GetNetworkOutMbps())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	for name, value := range u.GetCustomMetrics() {
		if err := finiteFloat("utilization.customMetrics."+name, value); err != nil {
			return nil, err
		}
	}
	if len(u.GetCustomMetrics()) > 0 {
		metrics := make(map[string]interface{}, len(u.GetCustomMetrics()))
		for name, value := range u.GetCustomMetrics() {
			if err := s.validateUTF8("utilization.customMetrics.<key>", name); err != nil {
				return nil, err
			}
			metrics[name] = value
		}
		doc["customMetrics"] = metrics
	}
	return doc, nil
}

func (s *Serializer) supportLifecycleDoc(life *pbc.SupportLifecycle) (map[string]interface{}, error) {
	doc := map[string]interface{}{JSONLDTypeKey: SupportLifecycleType}
	fw := s.newFieldWriter(doc)
	fw.addString("product", life.GetProduct())
	fw.addString("version", life.GetVersion())
	fw.addEnum("currentPhase", life.GetCurrentPhase().String())
	fw.addTimestamp("asOf", life.GetAsOf())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	if len(life.GetPhases()) == 0 {
		return doc, nil
	}
	phases := make([]interface{}, 0, len(life.GetPhases()))
	for _, phase := range life.GetPhases() {
		item, err := s.supportPhaseDoc(phase)
		if err != nil {
			return nil, err
		}
		phases = append(phases, item)
	}
	doc["phases"] = phases
	return doc, nil
}

func (s *Serializer) supportPhaseDoc(phase *pbc.SupportPhaseWindow) (map[string]interface{}, error) {
	if phase == nil {
		return nil, &ValidationError{
			Field:      "supportLifecycle.phases",
			Message:    "phase window cannot be nil",
			Suggestion: "omit empty phase entries",
		}
	}
	doc := map[string]interface{}{}
	fw := s.newFieldWriter(doc)
	fw.addEnum("phase", phase.GetPhase().String())
	fw.addTimestamp("start", phase.GetStart())
	fw.addTimestamp("end", phase.GetEnd())
	fw.addPresentFloat("monthlyCost", phase.MonthlyCost != nil, phase.GetMonthlyCost())
	if err := fw.Err(); err != nil {
		return nil, err
	}
	if len(doc) == 0 {
		return nil, &ValidationError{
			Field:      "supportLifecycle.phases",
			Message:    "phase window is empty",
			Suggestion: "set a phase, a date, or a monthly cost",
		}
	}
	return doc, nil
}

func (s *Serializer) vulnerabilityDoc(summary *pbc.VulnerabilitySummary) map[string]interface{} {
	doc := map[string]interface{}{}
	//nolint:protogetter // Optional counts need the pointer to tell unset from zero.
	counts := []struct {
		name  string
		value *int32
	}{
		{"critical", summary.Critical},
		{"high", summary.High},
		{"medium", summary.Medium},
		{"low", summary.Low},
	}
	for _, count := range counts {
		if count.value != nil {
			doc[count.name] = *count.value
		}
	}
	if summary.GetAsOf() != nil {
		doc["asOf"] = s.timestampString(summary.GetAsOf())
	}
	return doc
}
