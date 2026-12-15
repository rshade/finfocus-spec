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

package testing_test

import (
	"testing"

	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func BenchmarkMapTerraformPlanActions(b *testing.B) {
	actions := []string{"delete", "create"}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = pt.MapTerraformPlanActions(actions)
	}
}

func BenchmarkValidPlanSourceID(b *testing.B) {
	id := `module.child["a"].aws_instance.web[0]`
	b.ReportAllocs()
	for b.Loop() {
		_ = pt.ValidPlanSourceID(pt.PlanFormatTerraformPlan, id)
	}
}
