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

package pluginsdk_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestValidateRecommendationSustainability(t *testing.T) {
	rec := &pbc.Recommendation{
		Id:         "rec-sustain",
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_SUSTAINABILITY,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
		Resource:   &pbc.ResourceRecommendationInfo{Id: "res-1", Provider: "custom"},
		Impact:     &pbc.RecommendationImpact{EstimatedSavings: 12, Currency: "USD"},
	}
	require.NoError(t, pluginsdk.ValidateRecommendation(rec))
}
