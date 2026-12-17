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

package mapping_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk/mapping"
)

func TestInferenceAttributes(t *testing.T) {
	attrs, err := structpb.NewStruct(map[string]any{
		"gen_ai.request.model": "demo", "gen_ai.system": "local", "gpu_type": "H100", "gpu_count": 0.5,
	})
	require.NoError(t, err)
	got := mapping.ExtractInferenceAttributes(attrs)
	require.Equal(t, "demo", got.Model)
	require.Equal(t, "local", got.System)
	require.Equal(t, "H100", got.GPUType)
	require.True(t, got.HasGPUCount)
	require.InDelta(t, 0.5, got.GPUCount, 1e-12)
	require.False(t, mapping.ExtractInferenceAttributes(nil).HasGPUCount)
	for _, v := range []any{"1", -1, math.NaN(), math.Inf(1), nil, 0} {
		attrs, err = structpb.NewStruct(map[string]any{"gpu_count": v})
		require.NoError(t, err)
		require.Equal(t, v == 0, mapping.ExtractInferenceAttributes(attrs).HasGPUCount)
	}
}
