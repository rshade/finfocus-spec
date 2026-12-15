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
	"context"
	"fmt"
	"os"
	"slices"
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

//nolint:gochecknoglobals // Expected scenario names, in suite order.
var scorerScenarioNames = []string{
	"single_recommendation",
	"mixed_batch",
	"reversed_order",
	"signal_subset",
	"unsupported_signal",
	"unspecified_signal",
	"identifier_modes",
	"empty_request",
	"duplicate_ids",
	"oversize_batch",
	"session_echo",
	"session_across_batches",
	"session_isolation",
	"omitted_fields_accepted",
	"omitted_fields_rejected",
	"unscorable_item",
	"lifecycle_and_vulnerabilities",
	"policy_context_accepted",
	"policy_context_rejected",
}

// scoreFunc adapts a function to plugintesting.ScoreServer.
type scoreFunc func(
	ctx context.Context, req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error)

func (f scoreFunc) ScoreRecommendations(
	ctx context.Context, req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
	return f(ctx, req)
}

// scorePostProcess wraps the mock scorer and rewrites its successful responses.
func scorePostProcess(mutate func(resp *pbc.ScoreRecommendationsResponse)) scoreFunc {
	ref := plugintesting.NewMockRecommendationScorer()
	return func(ctx context.Context, req *pbc.ScoreRecommendationsRequest) (*pbc.ScoreRecommendationsResponse, error) {
		resp, err := ref.ScoreRecommendations(ctx, req)
		if err == nil {
			mutate(resp)
		}
		return resp, err
	}
}

func runScorerScenarios(t *testing.T, impl plugintesting.ScoreServer) map[string]error {
	t.Helper()
	harness := plugintesting.NewScorerHarness(impl)
	harness.Start(t)
	defer harness.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return plugintesting.RunScorerScenariosForTest(ctx, harness.Client())
}

func TestScorerConformance_Reference(t *testing.T) {
	plugintesting.RunScorerConformance(t, plugintesting.NewMockRecommendationScorer())
}

func TestScorerConformance_ScenarioNames(t *testing.T) {
	results := runScorerScenarios(t, plugintesting.NewMockRecommendationScorer())

	names := make([]string, 0, len(results))
	for name, err := range results {
		names = append(names, name)
		require.NoError(t, err, name)
	}
	sort.Strings(names)
	want := slices.Clone(scorerScenarioNames)
	sort.Strings(want)
	assert.Equal(t, want, names)
}

func TestScorerConformance_SubsetScorerPasses(t *testing.T) {
	subset := plugintesting.NewMockRecommendationScorer(
		plugintesting.WithScorerSignals(pbc.ScoreSignal_SCORE_SIGNAL_RISK, pbc.ScoreSignal_SCORE_SIGNAL_PRIORITY),
		plugintesting.WithScorerMaxBatchSize(2),
	)
	for name, err := range runScorerScenarios(t, subset) {
		require.NoError(t, err, name)
	}
}

type brokenScorer struct {
	name  string
	impl  plugintesting.ScoreServer
	fails []string
}

func brokenScorers() []brokenScorer {
	firstScores := func(resp *pbc.ScoreRecommendationsResponse) *pbc.RecommendationScores {
		for _, result := range resp.GetResults() {
			if result.GetScores() != nil {
				return result.GetScores()
			}
		}
		return &pbc.RecommendationScores{}
	}
	return []brokenScorer{
		{
			name: "empty provider request id",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.Scorer.ProviderRequestIds = []string{"req-1", ""}
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "primary model not first in models",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.Scorer.Model = "embed-2"
				resp.Scorer.Models = []string{"jev-1.13.0", "embed-2"}
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "per-item error sets resource_type_unsupported",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				for _, result := range resp.GetResults() {
					if result.GetError() != nil {
						result.GetError().ResourceTypeUnsupported = true
					}
				}
			}),
			fails: []string{"unscorable_item"},
		},
		{
			name:  "session ids change per call",
			impl:  &driftingSessionScorer{},
			fails: []string{"session_across_batches"},
		},
		{
			name: "session echo differs",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.SessionId = "other"
			}),
			fails: []string{"session_echo"},
		},
		{
			name: "session ignored in group ids",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				for _, result := range resp.GetResults() {
					if scores := result.GetScores(); scores.GetDuplicateGroupId() != "" {
						scores.DuplicateGroupId = "same-in-every-session"
					}
				}
			}),
			fails: []string{"session_isolation"},
		},
		{
			name: "misaligned results",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				slices.Reverse(resp.GetResults())
			}),
			fails: []string{"mixed_batch"},
		},
		{
			name: "wrong echoed id",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.Results[0].RecommendationId += "-x"
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "dropped result",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.Results = resp.GetResults()[:len(resp.GetResults())-1]
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "risk out of range",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				firstScores(resp).Risk = proto.Float64(1.5)
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "priority out of range",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				firstScores(resp).Priority = proto.Float64(4)
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "error with code OK",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				resp.Results[0] = &pbc.RecommendationScoreResult{
					RecommendationId: resp.GetResults()[0].GetRecommendationId(),
					Result: &pbc.RecommendationScoreResult_Error{
						Error: &pbc.ResourceError{Code: int32(codes.OK)},
					},
				}
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "singleton duplicate group",
			impl: scorePostProcess(func(resp *pbc.ScoreRecommendationsResponse) {
				firstScores(resp).DuplicateGroupId = "lonely"
			}),
			fails: []string{"single_recommendation"},
		},
		{
			name: "accepts bad requests and ignores the signal filter",
			impl: laxScorer{},
			fails: []string{
				"signal_subset", "empty_request", "duplicate_ids", "oversize_batch", "unspecified_signal",
				"omitted_fields_rejected", "policy_context_rejected",
			},
		},
		{
			name: "rejects every request with omitted_fields",
			impl: scoreFunc(func(
				ctx context.Context, req *pbc.ScoreRecommendationsRequest,
			) (*pbc.ScoreRecommendationsResponse, error) {
				if len(req.GetOmittedFields()) > 0 {
					return nil, status.Error(codes.InvalidArgument, "omitted_fields unsupported")
				}
				return plugintesting.NewMockRecommendationScorer().ScoreRecommendations(ctx, req)
			}),
			fails: []string{"omitted_fields_accepted"},
		},
	}
}

// driftingSessionScorer honors sessions but numbers its group ids per call, so
// the same group has a different id in every batch.
type driftingSessionScorer struct {
	calls atomic.Int32
}

func (d *driftingSessionScorer) ScoreRecommendations(
	ctx context.Context, req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
	resp, err := plugintesting.NewMockRecommendationScorer().ScoreRecommendations(ctx, req)
	if err != nil {
		return nil, err
	}
	call := d.calls.Add(1)
	for _, result := range resp.GetResults() {
		if scores := result.GetScores(); scores.GetDuplicateGroupId() != "" {
			scores.DuplicateGroupId = fmt.Sprintf("%s-call-%d", scores.GetDuplicateGroupId(), call)
		}
	}
	return resp, nil
}

// laxScorer validates nothing: it answers every recommendation with a risk
// score and always supports all signals with a batch limit of 25.
type laxScorer struct{}

func (laxScorer) ScoreRecommendations(
	_ context.Context, req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
	resp := &pbc.ScoreRecommendationsResponse{MaxBatchSize: 25, SupportedSignals: allSignals()}
	for _, rec := range req.GetRecommendations() {
		resp.Results = append(resp.Results, scoredResult(rec.GetId(), &pbc.RecommendationScores{
			Risk: proto.Float64(0.1),
		}))
	}
	return resp, nil
}

func TestScorerConformance_RejectsBrokenScorers(t *testing.T) {
	for _, tt := range brokenScorers() {
		t.Run(tt.name, func(t *testing.T) {
			results := runScorerScenarios(t, tt.impl)
			for _, scenario := range tt.fails {
				require.Contains(t, results, scenario)
				require.Error(t, results[scenario], "%s should fail %s", tt.name, scenario)
			}
		})
	}
}

func TestScorerHarness(t *testing.T) {
	harness := plugintesting.NewScorerHarness(plugintesting.NewMockRecommendationScorer())
	harness.Start(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := harness.Client().ScoreRecommendations(ctx, scoreRequest("a"))
	require.NoError(t, err)
	assert.Len(t, resp.GetResults(), 1)

	harness.Stop()
	harness.Stop()
}

func TestScorerConformance_UnscorableItemRespectsBatchLimit(t *testing.T) {
	limitOne := plugintesting.NewMockRecommendationScorer(plugintesting.WithScorerMaxBatchSize(1))
	var sizes []int
	recording := scoreFunc(func(
		ctx context.Context, req *pbc.ScoreRecommendationsRequest,
	) (*pbc.ScoreRecommendationsResponse, error) {
		sizes = append(sizes, len(req.GetRecommendations()))
		return limitOne.ScoreRecommendations(ctx, req)
	})
	results := runScorerScenarios(t, recording)
	require.NoError(t, results["unscorable_item"], "a limit-1 scorer that handles the item passes")
	assert.Equal(t, 1, sizes[len(sizes)-1], "the unscorable item is sent alone")

	wide := plugintesting.NewMockRecommendationScorer(plugintesting.WithScorerMaxBatchSize(25))
	tooLarge := scoreFunc(func(
		ctx context.Context, req *pbc.ScoreRecommendationsRequest,
	) (*pbc.ScoreRecommendationsResponse, error) {
		if len(req.GetRecommendations()) > 1 {
			return limitOne.ScoreRecommendations(ctx, req)
		}
		return wide.ScoreRecommendations(ctx, req)
	})
	err := runScorerScenarios(t, tooLarge)["unscorable_item"]
	require.Error(t, err, "BATCH_TOO_LARGE alone must not pass")
	assert.Contains(t, err.Error(), plugintesting.BatchTooLargeReason)
}

const scoreCacheKeyDoc = "../../../docs/recommendation-scoring.md"

// scorerSourceFixture is a request whose resource info carries a lifecycle and a
// vulnerability summary, both stamped with the same as_of time.
func scorerSourceFixture(asOf string) *pbc.ScoreRecommendationsRequest {
	at := timestamppb.New(sourceTime(asOf))
	req := scoreRequest("a")
	req.Recommendations[0].Resource = &pbc.ResourceRecommendationInfo{
		SupportLifecycle: &pbc.SupportLifecycle{
			Product: "engine", CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, AsOf: at,
		},
		Vulnerabilities: &pbc.VulnerabilitySummary{Critical: proto.Int32(0), AsOf: at},
	}
	return req
}

func TestScoreCacheKeyIgnoresSourceAsOf(t *testing.T) {
	earlier := scorerSourceFixture("2026-11-01T00:00:00Z")
	later := scorerSourceFixture("2026-12-01T00:00:00Z")
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(earlier, 0))
	require.NoError(t, plugintesting.ValidateScoreRecommendationsRequest(later, 0))

	doc, err := os.ReadFile(scoreCacheKeyDoc)
	require.NoError(t, err)
	assert.Contains(t, string(doc), "the `as_of` times of `resource.support_lifecycle` and `resource.vulnerabilities`",
		"the documented cache key must exclude both as-of times")
}
