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

package mapping

import (
	"math"

	"google.golang.org/protobuf/types/known/structpb"
)

// Literal top-level keys in ResourceDescriptor.attributes.
const (
	KeyGenAIRequestModel = "gen_ai.request.model"
	KeyGenAISystem       = "gen_ai.system"
	KeyGPUType           = "gpu_type"
	KeyGPUCount          = "gpu_count"
)

// InferenceAttributes holds optional inference metadata. HasGPUCount distinguishes
// a reported zero from a missing or invalid count.
type InferenceAttributes struct {
	Model       string
	System      string
	GPUType     string
	GPUCount    float64
	HasGPUCount bool
}

// ExtractInferenceAttributes reads literal keys without interpreting dots as
// paths. Missing or mistyped values are ignored. Fractional shares are valid.
func ExtractInferenceAttributes(attrs *structpb.Struct) InferenceAttributes {
	fields := attrs.GetFields()
	result := InferenceAttributes{
		Model:   fields[KeyGenAIRequestModel].GetStringValue(),
		System:  fields[KeyGenAISystem].GetStringValue(),
		GPUType: fields[KeyGPUType].GetStringValue(),
	}
	if n, ok := fields[KeyGPUCount].GetKind().(*structpb.Value_NumberValue); ok && n != nil && n.NumberValue >= 0 &&
		!math.IsInf(n.NumberValue, 0) {
		result.GPUCount = n.NumberValue
		result.HasGPUCount = true
	}
	return result
}
