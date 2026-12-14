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

package finfocus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/reflect/protoreflect"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestRecommendationImpactMetricFieldNumbers(t *testing.T) {
	fields := (&pbc.RecommendationImpact{}).ProtoReflect().Descriptor().Fields()
	metric := (&pbc.ImpactMetric{}).ProtoReflect().Descriptor().FullName()

	for name, number := range map[protoreflect.Name]protoreflect.FieldNumber{
		"current_impact_metrics":   9,
		"projected_impact_metrics": 10,
	} {
		field := fields.ByName(name)
		require.NotNil(t, field, "%s is missing from RecommendationImpact", name)
		assert.Equal(t, number, field.Number(), name)
		assert.True(t, field.IsList(), "%s must be repeated", name)
		assert.Equal(t, protoreflect.MessageKind, field.Kind(), name)
		assert.Equal(t, metric, field.Message().FullName(), name)
	}
}
