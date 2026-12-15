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
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func scoreRequest(ids ...string) *pbc.ScoreRecommendationsRequest {
	req := &pbc.ScoreRecommendationsRequest{}
	for _, id := range ids {
		req.Recommendations = append(req.Recommendations, &pbc.Recommendation{Id: id})
	}
	return req
}

func scoredResult(id string, scores *pbc.RecommendationScores) *pbc.RecommendationScoreResult {
	return &pbc.RecommendationScoreResult{
		RecommendationId: id,
		Result:           &pbc.RecommendationScoreResult_Scores{Scores: scores},
	}
}

func failedResult(id string, code int32) *pbc.RecommendationScoreResult {
	return &pbc.RecommendationScoreResult{
		RecommendationId: id,
		Result:           &pbc.RecommendationScoreResult_Error{Error: &pbc.ResourceError{Code: code, Message: "no"}},
	}
}

func allSignals() []pbc.ScoreSignal {
	return []pbc.ScoreSignal{
		pbc.ScoreSignal_SCORE_SIGNAL_RISK,
		pbc.ScoreSignal_SCORE_SIGNAL_FALSE_POSITIVE,
		pbc.ScoreSignal_SCORE_SIGNAL_WORTH_ACTING,
		pbc.ScoreSignal_SCORE_SIGNAL_PRIORITY,
		pbc.ScoreSignal_SCORE_SIGNAL_INSUFFICIENT_EVIDENCE,
		pbc.ScoreSignal_SCORE_SIGNAL_DUPLICATE_GROUP,
	}
}

func scoreResponse(results ...*pbc.RecommendationScoreResult) *pbc.ScoreRecommendationsResponse {
	return &pbc.ScoreRecommendationsResponse{
		Results:          results,
		MaxBatchSize:     25,
		SupportedSignals: allSignals(),
	}
}

func TestValidateScoreRecommendationsRequest(t *testing.T) {
	tests := []struct {
		name         string
		req          *pbc.ScoreRecommendationsRequest
		maxBatchSize int32
		wantErr      string
	}{
		{name: "valid", req: scoreRequest("a", "b"), maxBatchSize: 2},
		{name: "no limit when max is zero", req: scoreRequest("a", "b", "c")},
		{name: "nil request", req: nil, wantErr: "nil"},
		{name: "empty request", req: scoreRequest(), wantErr: "no recommendations"},
		{name: "over max batch size", req: scoreRequest("a", "b", "c"), maxBatchSize: 2, wantErr: "max_batch_size"},
		{name: "duplicate ids", req: scoreRequest("a", "b", "a"), wantErr: `duplicates recommendations[0]`},
		{name: "empty id", req: scoreRequest("a", ""), wantErr: "empty id"},
		{
			name: "nil entry",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: []*pbc.Recommendation{{Id: "a"}, nil},
			},
			wantErr: "recommendations[1] is nil",
		},
		{
			name: "unspecified signal",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_UNSPECIFIED},
			},
			wantErr: "signals[0]",
		},
		{
			name: "unknown signal",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal(99)},
			},
			wantErr: "signals[0]",
		},
		{
			name: "unknown identifier mode",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				IdentifierMode:  pbc.IdentifierMode(99),
			},
			wantErr: "identifier_mode",
		},
		{
			name: "signal subset and mode",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_RISK},
				IdentifierMode:  pbc.IdentifierMode_IDENTIFIER_MODE_OMITTED,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateScoreRecommendationsRequest(tt.req, tt.maxBatchSize)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, plugintesting.ErrInvalidScoreRequest)
			require.ErrorContains(t, err, tt.wantErr)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})
	}
}

func TestValidateScoreRecommendationsResponse(t *testing.T) {
	full := &pbc.RecommendationScores{
		Risk:                 proto.Float64(0.3),
		FalsePositive:        proto.Float64(0),
		WorthActing:          proto.Float64(1),
		Priority:             proto.Float64(3),
		InsufficientEvidence: proto.Float64(0.5),
		DuplicateGroupId:     "g1",
	}
	partner := &pbc.RecommendationScores{DuplicateGroupId: "g1"}

	tests := []struct {
		name    string
		req     *pbc.ScoreRecommendationsRequest
		resp    *pbc.ScoreRecommendationsResponse
		wantErr string
	}{
		{
			name: "valid full scores at the range edges",
			req:  scoreRequest("a", "b"),
			resp: scoreResponse(scoredResult("a", full), scoredResult("b", partner)),
		},
		{
			name: "valid per-item error beside scores",
			req:  scoreRequest("a", "b"),
			resp: scoreResponse(
				scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(0.1)}),
				failedResult("b", int32(codes.InvalidArgument)),
			),
		},
		{name: "nil response", req: scoreRequest("a"), resp: nil, wantErr: "nil"},
		{
			name:    "too few results",
			req:     scoreRequest("a", "b"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{})),
			wantErr: "1 results for 2 recommendations",
		},
		{
			name: "too many results",
			req:  scoreRequest("a"),
			resp: scoreResponse(
				scoredResult("a", &pbc.RecommendationScores{}), scoredResult("b", &pbc.RecommendationScores{}),
			),
			wantErr: "2 results for 1 recommendations",
		},
		{
			name: "misaligned ids",
			req:  scoreRequest("a", "b"),
			resp: scoreResponse(
				scoredResult("b", &pbc.RecommendationScores{}), scoredResult("a", &pbc.RecommendationScores{}),
			),
			wantErr: `results[0].recommendation_id "b", want "a"`,
		},
		{
			name:    "result oneof unset",
			req:     scoreRequest("a"),
			resp:    scoreResponse(&pbc.RecommendationScoreResult{RecommendationId: "a"}),
			wantErr: "neither scores nor error",
		},
		{
			name:    "nil scores payload",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", nil)),
			wantErr: "neither scores nor error",
		},
		{
			name:    "error code OK",
			req:     scoreRequest("a"),
			resp:    scoreResponse(failedResult("a", int32(codes.OK))),
			wantErr: "code must not be OK",
		},
		{
			name:    "risk above one",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(1.01)})),
			wantErr: "risk",
		},
		{
			name:    "false_positive negative",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{FalsePositive: proto.Float64(-0.01)})),
			wantErr: "false_positive",
		},
		{
			name:    "worth_acting above one",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{WorthActing: proto.Float64(2)})),
			wantErr: "worth_acting",
		},
		{
			name:    "priority above three",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{Priority: proto.Float64(3.5)})),
			wantErr: "priority",
		},
		{
			name: "insufficient_evidence NaN",
			req:  scoreRequest("a"),
			resp: scoreResponse(scoredResult("a",
				&pbc.RecommendationScores{InsufficientEvidence: proto.Float64(math.NaN())})),
			wantErr: "insufficient_evidence",
		},
		{
			name:    "risk infinite",
			req:     scoreRequest("a"),
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(math.Inf(1))})),
			wantErr: "risk",
		},
		{
			name: "max_batch_size zero",
			req:  scoreRequest("a"),
			resp: &pbc.ScoreRecommendationsResponse{
				Results:          []*pbc.RecommendationScoreResult{scoredResult("a", &pbc.RecommendationScores{})},
				SupportedSignals: allSignals(),
			},
			wantErr: "max_batch_size",
		},
		{
			name: "batch larger than max_batch_size",
			req:  scoreRequest("a", "b"),
			resp: &pbc.ScoreRecommendationsResponse{
				Results: []*pbc.RecommendationScoreResult{
					scoredResult("a", &pbc.RecommendationScores{}), scoredResult("b", &pbc.RecommendationScores{}),
				},
				MaxBatchSize:     1,
				SupportedSignals: allSignals(),
			},
			wantErr: "max_batch_size",
		},
		{
			name: "unspecified supported signal",
			req:  scoreRequest("a"),
			resp: &pbc.ScoreRecommendationsResponse{
				Results:          []*pbc.RecommendationScoreResult{scoredResult("a", &pbc.RecommendationScores{})},
				MaxBatchSize:     5,
				SupportedSignals: []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_UNSPECIFIED},
			},
			wantErr: "supported_signals[0]",
		},
		{
			name: "repeated supported signal",
			req:  scoreRequest("a"),
			resp: &pbc.ScoreRecommendationsResponse{
				Results:      []*pbc.RecommendationScoreResult{scoredResult("a", &pbc.RecommendationScores{})},
				MaxBatchSize: 5,
				SupportedSignals: []pbc.ScoreSignal{
					pbc.ScoreSignal_SCORE_SIGNAL_RISK, pbc.ScoreSignal_SCORE_SIGNAL_RISK,
				},
			},
			wantErr: "supported_signals[1]",
		},
		{
			name: "unknown calibration",
			req:  scoreRequest("a"),
			resp: func() *pbc.ScoreRecommendationsResponse {
				r := scoreResponse(scoredResult("a", &pbc.RecommendationScores{}))
				r.Scorer = &pbc.ScorerInfo{Name: "x", Calibration: pbc.ScoreCalibration(9)}
				return r
			}(),
			wantErr: "calibration",
		},
		{
			name: "signal not supported",
			req:  scoreRequest("a"),
			resp: &pbc.ScoreRecommendationsResponse{
				Results: []*pbc.RecommendationScoreResult{
					scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(0.1)}),
				},
				MaxBatchSize:     5,
				SupportedSignals: []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_PRIORITY},
			},
			wantErr: "risk is set but SCORE_SIGNAL_RISK is not supported",
		},
		{
			name: "signal not requested",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_RISK},
			},
			resp:    scoreResponse(scoredResult("a", &pbc.RecommendationScores{Priority: proto.Float64(1)})),
			wantErr: "priority is set but SCORE_SIGNAL_PRIORITY was not requested",
		},
		{
			name: "requested signal not supported",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_RISK},
			},
			resp: &pbc.ScoreRecommendationsResponse{
				Results:          []*pbc.RecommendationScoreResult{scoredResult("a", &pbc.RecommendationScores{})},
				MaxBatchSize:     5,
				SupportedSignals: []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_PRIORITY},
			},
			wantErr: "SCORE_SIGNAL_RISK was requested but is not supported",
		},
		{
			name: "duplicate group set but grouping not requested",
			req: &pbc.ScoreRecommendationsRequest{
				Recommendations: scoreRequest("a", "b").GetRecommendations(),
				Signals:         []pbc.ScoreSignal{pbc.ScoreSignal_SCORE_SIGNAL_RISK},
			},
			resp: scoreResponse(
				scoredResult("a", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
				scoredResult("b", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
			),
			wantErr: "duplicate_group_id is set but SCORE_SIGNAL_DUPLICATE_GROUP was not requested",
		},
		{
			name: "group of one",
			req:  scoreRequest("a", "b"),
			resp: scoreResponse(
				scoredResult("a", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
				scoredResult("b", &pbc.RecommendationScores{DuplicateGroupId: "h"}),
			),
			wantErr: `duplicate_group_id "g" is used by only one recommendation`,
		},
		{
			name: "group of two is valid",
			req:  scoreRequest("a", "b", "c"),
			resp: scoreResponse(
				scoredResult("a", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
				scoredResult("b", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
				scoredResult("c", &pbc.RecommendationScores{}),
			),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateScoreRecommendationsResponse(tt.req, tt.resp)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, plugintesting.ErrInvalidScoreResponse)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestValidateScoreRecommendationsResponseReportsFirstSingletonGroup(t *testing.T) {
	req := scoreRequest("a", "b", "c")
	resp := scoreResponse(
		scoredResult("a", &pbc.RecommendationScores{DuplicateGroupId: "g"}),
		scoredResult("b", &pbc.RecommendationScores{DuplicateGroupId: "h"}),
		scoredResult("c", &pbc.RecommendationScores{DuplicateGroupId: "i"}),
	)
	const want = `duplicate_group_id "g" is used by only one recommendation`
	for range 200 {
		err := plugintesting.ValidateScoreRecommendationsResponse(req, resp)
		require.Error(t, err)
		require.ErrorContains(t, err, want)
	}
}

func omittedRequest(paths ...string) *pbc.ScoreRecommendationsRequest {
	req := scoreRequest("a")
	req.OmittedFields = paths
	return req
}

func TestValidateScoreRecommendationsRequestOmittedFields(t *testing.T) {
	tooMany := make([]string, 65)
	for i := range tooMany {
		tooMany[i] = "metadata"
	}
	manyUnique := []string{
		"id", "category", "action_type", "resource", "action_detail", "impact", "priority", "confidence_score",
		"description", "reasoning", "source", "created_at", "metadata", "primary_reason", "secondary_reasons",
		"resource.id", "resource.name", "resource.provider", "resource.resource_type", "resource.region",
		"resource.sku", "resource.tags", "resource.utilization", "resource.utilization.cpu_percent",
		"resource.utilization.memory_percent", "resource.utilization.storage_percent",
		"resource.utilization.network_in_mbps", "resource.utilization.network_out_mbps",
		"resource.utilization.custom_metrics", "kubernetes.cluster_id", "rightsize", "terminate", "commitment",
		"kubernetes", "modify",
	}
	tests := []struct {
		name    string
		req     *pbc.ScoreRecommendationsRequest
		wantErr string
	}{
		{name: "empty list", req: omittedRequest()},
		{name: "top level field", req: omittedRequest("metadata", "reasoning")},
		{name: "nested field", req: omittedRequest("resource.tags", "resource.utilization.cpu_percent")},
		{name: "whole message", req: omittedRequest("resource")},
		{name: "oneof name", req: omittedRequest("action_detail")},
		{name: "oneof member path", req: omittedRequest("kubernetes.cluster_id")},
		{name: "every real field", req: omittedRequest(manyUnique...)},
		{name: "empty entry", req: omittedRequest("metadata", ""), wantErr: "omitted_fields[1]"},
		{name: "unknown path", req: omittedRequest("not_a_field"), wantErr: "omitted_fields[0]"},
		{name: "unknown nested path", req: omittedRequest("resource.nope"), wantErr: "omitted_fields[0]"},
		{name: "descends through map", req: omittedRequest("metadata.key"), wantErr: "omitted_fields[0]"},
		{name: "descends through scalar", req: omittedRequest("id.x"), wantErr: "omitted_fields[0]"},
		{name: "uppercase segment", req: omittedRequest("Metadata"), wantErr: "omitted_fields[0]"},
		{name: "empty segment", req: omittedRequest("resource..tags"), wantErr: "omitted_fields[0]"},
		{name: "trailing dot", req: omittedRequest("resource."), wantErr: "omitted_fields[0]"},
		{name: "index syntax", req: omittedRequest("reasoning[0]"), wantErr: "omitted_fields[0]"},
		{name: "duplicate", req: omittedRequest("metadata", "resource.tags", "metadata"), wantErr: "omitted_fields[2]"},
		{
			name:    "too long",
			req:     omittedRequest(strings.Repeat("a", 129)),
			wantErr: "omitted_fields[0]",
		},
		{name: "too many", req: omittedRequest(tooMany...), wantErr: "omitted_fields"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateScoreRecommendationsRequest(tt.req, 0)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, plugintesting.ErrInvalidScoreRequest)
			require.ErrorContains(t, err, tt.wantErr)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})
	}
}

func BenchmarkValidateScoreRecommendationsRequest(b *testing.B) {
	req := scoreRequest("a", "b", "c")
	b.ReportAllocs()
	for range b.N {
		_ = plugintesting.ValidateScoreRecommendationsRequest(req, 0)
	}
}

func BenchmarkValidateScoreRecommendationsRequestOmittedFields(b *testing.B) {
	req := omittedRequest("metadata", "resource.tags", "resource.utilization.cpu_percent", "action_detail")
	b.ReportAllocs()
	for range b.N {
		_ = plugintesting.ValidateScoreRecommendationsRequest(req, 0)
	}
}

func TestValidateScoreRecommendationsResponseScorerInfo(t *testing.T) {
	req := scoreRequest("a")
	withScorer := func(scorer *pbc.ScorerInfo) *pbc.ScoreRecommendationsResponse {
		resp := scoreResponse(scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(0.2)}))
		resp.Scorer = scorer
		return resp
	}

	valid := []struct {
		name   string
		scorer *pbc.ScorerInfo
	}{
		{
			name: "three request ids and two models, primary first",
			scorer: &pbc.ScorerInfo{
				Name: "jev", Model: "jev-1.13.0", Models: []string{"jev-1.13.0", "embed-2"},
				ProviderRequestIds: []string{"req-1", "req-2", "req-3"},
			},
		},
		{
			name: "only the deprecated single request id",
			//nolint:staticcheck // SA1019: older scorers set only the deprecated field and must stay valid.
			scorer: &pbc.ScorerInfo{Name: "jev", Model: "jev-1.13.0", ProviderRequestId: "req-1"},
		},
		{name: "primary model without a list", scorer: &pbc.ScorerInfo{Name: "jev", Model: "jev-1.13.0"}},
		{name: "zero cache hint", scorer: &pbc.ScorerInfo{Name: "jev", ValidFor: durationpb.New(0)}},
		{name: "positive cache hint", scorer: &pbc.ScorerInfo{Name: "jev", ValidFor: durationpb.New(time.Hour)}},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, plugintesting.ValidateScoreRecommendationsResponse(req, withScorer(tt.scorer)))
		})
	}

	invalid := []struct {
		name    string
		scorer  *pbc.ScorerInfo
		wantErr string
	}{
		{
			name:    "empty request id",
			scorer:  &pbc.ScorerInfo{ProviderRequestIds: []string{"req-1", ""}},
			wantErr: "scorer.provider_request_ids[1]",
		},
		{
			name:    "empty model",
			scorer:  &pbc.ScorerInfo{Model: "jev-1.13.0", Models: []string{"jev-1.13.0", ""}},
			wantErr: "scorer.models[1]",
		},
		{
			name:    "list without a primary model",
			scorer:  &pbc.ScorerInfo{Models: []string{"jev-1.13.0"}},
			wantErr: "scorer.model",
		},
		{
			name:    "primary model is not the first listed",
			scorer:  &pbc.ScorerInfo{Model: "embed-2", Models: []string{"jev-1.13.0", "embed-2"}},
			wantErr: "scorer.model",
		},
		{
			name:    "negative cache hint",
			scorer:  &pbc.ScorerInfo{ValidFor: durationpb.New(-time.Second)},
			wantErr: "scorer.valid_for",
		},
		{
			name:    "cache hint with a negative nanos",
			scorer:  &pbc.ScorerInfo{ValidFor: &durationpb.Duration{Nanos: -1}},
			wantErr: "scorer.valid_for",
		},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			err := plugintesting.ValidateScoreRecommendationsResponse(req, withScorer(tt.scorer))
			require.ErrorIs(t, err, plugintesting.ErrInvalidScoreResponse)
			assert.Contains(t, err.Error(), tt.wantErr)
			if strings.Contains(tt.wantErr, "valid_for") {
				assert.NotContains(t, err.Error(), "-1")
			}
		})
	}
}

func TestValidateScoreRecommendationsResponseRejectsUnsupportedTypeFlag(t *testing.T) {
	req := scoreRequest("a", "b")
	flagged := failedResult("b", int32(codes.InvalidArgument))
	flagged.GetError().ResourceTypeUnsupported = true
	resp := scoreResponse(scoredResult("a", &pbc.RecommendationScores{Risk: proto.Float64(0.1)}), flagged)

	err := plugintesting.ValidateScoreRecommendationsResponse(req, resp)
	require.ErrorIs(t, err, plugintesting.ErrInvalidScoreResponse)
	assert.Contains(t, err.Error(), "results[1].error.resource_type_unsupported")
}

func TestValidateScoreRecommendationsRequestIgnoresMalformedSourceFields(t *testing.T) {
	malformedLifecycle := &pbc.SupportLifecycle{
		Product: "engine",
		Phases:  []*pbc.SupportPhaseWindow{{Phase: pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED}},
	}
	negativeSummary := &pbc.VulnerabilitySummary{Critical: proto.Int32(-1)}
	require.Error(t, plugintesting.ValidateSupportLifecycle(malformedLifecycle))
	require.Error(t, plugintesting.ValidateVulnerabilitySummary(negativeSummary))

	req := scoreRequest("a")
	req.Recommendations[0].Resource = &pbc.ResourceRecommendationInfo{
		SupportLifecycle: malformedLifecycle,
		Vulnerabilities:  negativeSummary,
	}
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(req, 0),
		"the request validator is envelope-only: one unusable entry is reported per item")
}

func TestValidateScoreRecommendationsRequestWithoutSourceFields(t *testing.T) {
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(scoreRequest("a", "b"), 0))
}

func TestValidateScoreRecommendationsRequestPolicyAttachment(t *testing.T) {
	const ruleID = "rule-secret-id"
	pass, err := plugintesting.PackPolicyEvaluation(&pbc.PolicyEvaluation{
		Outcomes: []*pbc.PolicyRuleOutcome{{
			RuleId: ruleID, Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS,
		}},
	})
	require.NoError(t, err)
	req := scoreRequest("a")
	req.Recommendations[0].Resource = &pbc.ResourceRecommendationInfo{PolicyEvaluation: pass}
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(req, 0))

	fail, err := plugintesting.PackPolicyEvaluation(&pbc.PolicyEvaluation{
		Outcomes: []*pbc.PolicyRuleOutcome{{
			RuleId: ruleID, Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_FAIL,
		}},
	})
	require.NoError(t, err)
	req.Recommendations[0].Resource.PolicyEvaluation = fail
	err = plugintesting.ValidateScoreRecommendationsRequest(req, 0)
	require.ErrorIs(t, err, plugintesting.ErrInvalidScoreRequest)
	assert.Contains(t, err.Error(), "recommendations[0].resource.policy_evaluation")
	assert.NotContains(t, err.Error(), ruleID)

	req.Recommendations[0].Resource.PolicyEvaluation = &anypb.Any{
		TypeUrl: "type.googleapis.com/finfocus.v1.ResourceError", Value: []byte(ruleID),
	}
	err = plugintesting.ValidateScoreRecommendationsRequest(req, 0)
	require.ErrorIs(t, err, plugintesting.ErrInvalidScoreRequest)
	assert.NotContains(t, err.Error(), ruleID)
}

func TestValidateScoreRecommendationsRequestAcceptsSourceFieldPaths(t *testing.T) {
	req := omittedRequest("resource.support_lifecycle", "resource.vulnerabilities", "resource.policy_evaluation")
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(req, 0))
}
