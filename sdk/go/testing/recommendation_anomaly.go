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

package testing

import (
	"errors"
	"fmt"
	"math"

	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// placeholderResourceID is the id of the placeholder resource on recommendation fixtures.
const placeholderResourceID = "resource-1"

// MaxAnomalyTextLength is the longest value, in bytes, of AnomalyAction.deviation_unit,
// detection_method, anomaly_type, and metric.
const MaxAnomalyTextLength = 128

var (
	// ErrAnomalyWindowStartRequired reports an AnomalyAction with no, or a malformed, window_start.
	ErrAnomalyWindowStartRequired = errors.New("anomaly.window_start is required and must be well formed")
	// ErrAnomalyWindowOrder reports a malformed window_end, or one not after window_start.
	ErrAnomalyWindowOrder = errors.New("anomaly.window_end must be well formed and after window_start")
	// ErrAnomalyInvalidValue reports a malformed detected_at, a negative or non-finite expected_cost or
	// observed_cost, or a non-finite deviation.
	ErrAnomalyInvalidValue = errors.New("anomaly has an invalid value")
	// ErrAnomalyScopeRequired reports an AnomalyAction with neither a recommendation resource nor a
	// dimensions entry.
	ErrAnomalyScopeRequired = errors.New("anomaly needs a resource or at least one dimensions entry")
	// ErrAnomalyCategory reports an AnomalyAction on a category other than ANOMALY.
	ErrAnomalyCategory = errors.New("anomaly requires category RECOMMENDATION_CATEGORY_ANOMALY")
	// ErrAnomalyFieldTooLong reports a text field longer than MaxAnomalyTextLength bytes.
	ErrAnomalyFieldTooLong = errors.New("anomaly text field is too long")
)

// ValidateRecommendationAnomaly validates the AnomalyAction arm of a Recommendation. hasResource says
// whether the recommendation carries a resource. The rule is structural: it reads no clock and computes
// no deviation, drift, or difference, and it does not compare any value with RecommendationImpact. The
// dimensions entry limits are applied by the caller, which owns the metadata map rule. The valid path
// does not allocate.
func ValidateRecommendationAnomaly(
	category pbc.RecommendationCategory, anomaly *pbc.AnomalyAction, hasResource bool,
) error {
	if category != pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY {
		return fmt.Errorf("%w: got %s", ErrAnomalyCategory, category.String())
	}
	if err := validateAnomalyWindow(anomaly); err != nil {
		return err
	}
	if err := validateAnomalyValues(anomaly); err != nil {
		return err
	}
	if err := validateAnomalyText(anomaly); err != nil {
		return err
	}
	if !hasResource && len(anomaly.GetDimensions()) == 0 {
		return ErrAnomalyScopeRequired
	}
	return nil
}

func validateAnomalyWindow(anomaly *pbc.AnomalyAction) error {
	start := anomaly.GetWindowStart()
	if start == nil || start.CheckValid() != nil {
		return ErrAnomalyWindowStartRequired
	}
	if end := anomaly.GetWindowEnd(); end != nil {
		if end.CheckValid() != nil {
			return fmt.Errorf("%w: window_end is malformed", ErrAnomalyWindowOrder)
		}
		if end.GetSeconds() < start.GetSeconds() ||
			(end.GetSeconds() == start.GetSeconds() && end.GetNanos() <= start.GetNanos()) {
			return fmt.Errorf("%w: window_end is not after window_start", ErrAnomalyWindowOrder)
		}
	}
	if detected := anomaly.GetDetectedAt(); detected != nil && detected.CheckValid() != nil {
		return fmt.Errorf("%w: anomaly.detected_at is malformed", ErrAnomalyInvalidValue)
	}
	return nil
}

func validateAnomalyValues(anomaly *pbc.AnomalyAction) error {
	if anomaly.ExpectedCost != nil && !finiteNonNegative(anomaly.GetExpectedCost()) {
		return fmt.Errorf("%w: anomaly.expected_cost must be finite and not negative, got %v",
			ErrAnomalyInvalidValue, anomaly.GetExpectedCost())
	}
	if anomaly.ObservedCost != nil && !finiteNonNegative(anomaly.GetObservedCost()) {
		return fmt.Errorf("%w: anomaly.observed_cost must be finite and not negative, got %v",
			ErrAnomalyInvalidValue, anomaly.GetObservedCost())
	}
	if anomaly.Deviation != nil &&
		(math.IsNaN(anomaly.GetDeviation()) || math.IsInf(anomaly.GetDeviation(), 0)) {
		return fmt.Errorf("%w: anomaly.deviation must be finite, got %v",
			ErrAnomalyInvalidValue, anomaly.GetDeviation())
	}
	return nil
}

func finiteNonNegative(v float64) bool {
	return v >= 0 && !math.IsInf(v, 0)
}

func validateAnomalyText(anomaly *pbc.AnomalyAction) error {
	switch {
	case len(anomaly.GetDeviationUnit()) > MaxAnomalyTextLength:
		return fmt.Errorf("%w: anomaly.deviation_unit is %d bytes, max %d",
			ErrAnomalyFieldTooLong, len(anomaly.GetDeviationUnit()), MaxAnomalyTextLength)
	case len(anomaly.GetDetectionMethod()) > MaxAnomalyTextLength:
		return fmt.Errorf("%w: anomaly.detection_method is %d bytes, max %d",
			ErrAnomalyFieldTooLong, len(anomaly.GetDetectionMethod()), MaxAnomalyTextLength)
	case len(anomaly.GetAnomalyType()) > MaxAnomalyTextLength:
		return fmt.Errorf("%w: anomaly.anomaly_type is %d bytes, max %d",
			ErrAnomalyFieldTooLong, len(anomaly.GetAnomalyType()), MaxAnomalyTextLength)
	case len(anomaly.GetMetric()) > MaxAnomalyTextLength:
		return fmt.Errorf("%w: anomaly.metric is %d bytes, max %d",
			ErrAnomalyFieldTooLong, len(anomaly.GetMetric()), MaxAnomalyTextLength)
	}
	return nil
}

// NewAnomalyRecommendation returns a valid INVESTIGATE recommendation of category ANOMALY that carries
// an AnomalyAction with the given window start. The currency belongs to the plugin. The resource is a
// placeholder fixture (id "resource-1"): set Resource to the resource the anomaly concerns, or clear it
// and set dimensions on the arm for a dimension-scoped anomaly. Set the other arm fields on
// GetAnomaly() before returning the recommendation.
func NewAnomalyRecommendation(id string, windowStart *timestamppb.Timestamp, currency string) *pbc.Recommendation {
	return &pbc.Recommendation{
		Id:         id,
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE,
		Resource: &pbc.ResourceRecommendationInfo{
			Id:       placeholderResourceID,
			Provider: mockParseProvider,
		},
		ActionDetail: &pbc.Recommendation_Anomaly{
			Anomaly: &pbc.AnomalyAction{WindowStart: windowStart},
		},
		Impact:   &pbc.RecommendationImpact{Currency: currency},
		Priority: pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_MEDIUM,
	}
}
