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

package pluginsdk

import (
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

var (
	// ErrAnomalyWindowStartRequired reports an AnomalyAction with no, or a malformed, window_start.
	ErrAnomalyWindowStartRequired = plugintesting.ErrAnomalyWindowStartRequired
	// ErrAnomalyWindowOrder reports a malformed window_end, or one not after window_start.
	ErrAnomalyWindowOrder = plugintesting.ErrAnomalyWindowOrder
	// ErrAnomalyInvalidValue reports a malformed detected_at, a negative or non-finite cost, or a
	// non-finite deviation.
	ErrAnomalyInvalidValue = plugintesting.ErrAnomalyInvalidValue
	// ErrAnomalyScopeRequired reports an AnomalyAction with neither a resource nor a dimensions entry.
	ErrAnomalyScopeRequired = plugintesting.ErrAnomalyScopeRequired
	// ErrAnomalyCategory reports an AnomalyAction on a category other than ANOMALY.
	ErrAnomalyCategory = plugintesting.ErrAnomalyCategory
	// ErrAnomalyFieldTooLong reports an AnomalyAction text field over 128 bytes.
	ErrAnomalyFieldTooLong = plugintesting.ErrAnomalyFieldTooLong
)

// NewAnomalyRecommendation builds a valid INVESTIGATE recommendation of category ANOMALY that carries an
// AnomalyAction with the given window start. The resource is a placeholder fixture (id "resource-1"): set
// rec.Resource to the resource the anomaly concerns, or clear it and fill the arm's dimensions for a
// dimension-scoped anomaly. Set the other arm fields on rec.GetAnomaly() before returning it.
func NewAnomalyRecommendation(id string, windowStart *timestamppb.Timestamp, currency string) *pbc.Recommendation {
	return plugintesting.NewAnomalyRecommendation(id, windowStart, currency)
}

// validateRecommendationAnomaly applies the anomaly rule and the dimensions limits to a recommendation. It
// is kept out of ValidateRecommendation so recommendations without the arm never pay for the wrap.
func validateRecommendationAnomaly(rec *pbc.Recommendation) error {
	anomaly := rec.GetAnomaly()
	if anomaly == nil {
		return nil
	}
	if err := plugintesting.ValidateRecommendationAnomaly(
		rec.GetCategory(), anomaly, rec.GetResource() != nil,
	); err != nil {
		return fmt.Errorf("recommendation %q: %w", rec.GetId(), err)
	}
	if err := validateMetadataMap(anomaly.GetDimensions()); err != nil {
		return fmt.Errorf("recommendation %q: anomaly.dimensions: %w", rec.GetId(), err)
	}
	return nil
}
