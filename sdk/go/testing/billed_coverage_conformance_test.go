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
	"strings"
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

const (
	billedCoverageCheckName = "RPCCorrectness_GetActualCostBilledCoverage"
	repeatedToken           = "again"
)

func coveredMock() *plugintesting.MockPlugin {
	mock := plugintesting.NewMockPlugin()
	mock.ActualCostBilledCoverage = true
	return mock
}

func TestMockPluginBilledCoverage(t *testing.T) {
	mock := coveredMock()
	req := &pbc.GetActualCostRequest{
		ResourceId: "custom-1",
		Start:      timestamppb.New(coverageDay(1).AsTime().Add(-time.Hour)),
		End:        timestamppb.New(coverageDay(11).AsTime().Add(time.Hour)),
	}

	whole, err := mock.GetActualCost(t.Context(), req)
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateActualCostResponse(whole))
	require.Len(t, whole.GetResults(), 10, "one result per whole UTC day in the window")
	assert.Equal(t, coverageDay(1).AsTime(), whole.GetBilledCoverage().GetStart().AsTime())
	assert.Equal(t, coverageDay(11).AsTime(), whole.GetBilledCoverage().GetEnd().AsTime())
	days, err := plugintesting.KeepableBilledDays([]*pbc.GetActualCostResponse{whole})
	require.NoError(t, err)
	assert.NotEmpty(t, days)
	assert.Less(t, len(days), 10, "the newest days have not settled")

	var pages []*pbc.GetActualCostResponse
	req.PageSize = 3
	for {
		page, pageErr := mock.GetActualCost(t.Context(), req)
		require.NoError(t, pageErr)
		pages = append(pages, page)
		if req.PageToken = page.GetNextPageToken(); req.GetPageToken() == "" {
			break
		}
	}
	require.Len(t, pages, 4)
	require.NoError(t, plugintesting.ValidateBilledCoveragePages(pages))

	batch, err := mock.BatchCost(t.Context(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Resources: []*pbc.ResourceDescriptor{plugintesting.DefaultSampleResource()},
		Start:     req.GetStart(), End: req.GetEnd(),
	})
	require.NoError(t, err)
	got := batch.GetResults()[0].GetCostData().GetActualCost().GetBilledCoverage()
	assert.True(t, proto.Equal(whole.GetBilledCoverage(), got), "batch coverage %v", got)
}

func TestMockPluginBilledCoverageNeedsAWholeDay(t *testing.T) {
	resp, err := coveredMock().GetActualCost(t.Context(), &pbc.GetActualCostRequest{
		ResourceId: "custom-1",
		Start:      timestamppb.New(coverageDay(1).AsTime().Add(time.Hour)),
		End:        timestamppb.New(coverageDay(2).AsTime().Add(time.Hour)),
	})
	require.NoError(t, err)
	assert.Nil(t, resp.GetBilledCoverage(), "a window without a whole UTC day covers no day")
}

func TestMockPluginBilledCoverageSkipsWindowsBeyondDuration(t *testing.T) {
	resp, err := coveredMock().GetActualCost(t.Context(), &pbc.GetActualCostRequest{
		ResourceId: "custom-1",
		Start:      timestamppb.New(time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC)),
		End:        timestamppb.New(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	})
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateActualCostResponse(resp))
	assert.Nil(t, resp.GetBilledCoverage())
}

// coverageCheckPlugin wraps the covered mock and lets a case change or refuse a page.
type coverageCheckPlugin struct {
	*plugintesting.MockPlugin

	change func(call int, resp *pbc.GetActualCostResponse) error
	calls  int
}

func (p *coverageCheckPlugin) GetActualCost(
	ctx context.Context,
	req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	if req.GetPageToken() == repeatedToken {
		req.PageToken = ""
	}
	resp, err := p.MockPlugin.GetActualCost(ctx, req)
	if err != nil {
		return nil, err
	}
	p.calls++
	if p.change != nil {
		if changeErr := p.change(p.calls, resp); changeErr != nil {
			return nil, changeErr
		}
	}
	return resp, nil
}

// onPage changes only the page that call number want returns.
func onPage(want int, change func(*pbc.GetActualCostResponse)) func(int, *pbc.GetActualCostResponse) error {
	return func(call int, resp *pbc.GetActualCostResponse) error {
		if call == want {
			change(resp)
		}
		return nil
	}
}

func billedCoverageCheck(t *testing.T) plugintesting.ConformanceSuiteTest {
	t.Helper()
	for _, candidate := range plugintesting.RPCCorrectnessTests() {
		if candidate.Name == billedCoverageCheckName {
			return candidate
		}
	}
	t.Fatalf("%s is not registered", billedCoverageCheckName)
	return plugintesting.ConformanceSuiteTest{}
}

func TestRPCCorrectness_GetActualCostBilledCoverage(t *testing.T) {
	check := billedCoverageCheck(t)
	assert.Equal(t, plugintesting.ConformanceLevelStandard, check.MinLevel)

	onCall := func(want int, code codes.Code) func(int, *pbc.GetActualCostResponse) error {
		return func(call int, _ *pbc.GetActualCostResponse) error {
			if call == want {
				return status.Error(code, "refused")
			}
			return nil
		}
	}
	cases := []struct {
		name      string
		change    func(int, *pbc.GetActualCostResponse) error
		uncovered bool
		wantSkip  bool
		wantErr   error
		wantCode  codes.Code
		wantCalls int
	}{
		{name: "compliant", wantCalls: 2},
		{name: "sets no coverage", uncovered: true, wantSkip: true},
		{name: "sets no coverage and fails later", uncovered: true, change: onCall(2, codes.Internal), wantSkip: true},
		{name: "sets no coverage and repeats a token", uncovered: true,
			change: func(_ int, resp *pbc.GetActualCostResponse) error {
				resp.NextPageToken = repeatedToken
				return nil
			}, wantSkip: true, wantCalls: 2},
		{
			name: "sets coverage only after the first page",
			change: onPage(1, func(resp *pbc.GetActualCostResponse) {
				resp.BilledCoverage = nil
			}),
			wantErr:   plugintesting.ErrBilledCoveragePages,
			wantCalls: 2,
		},
		{
			name: "breaks a rule before the backend goes away",
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				if call == 2 {
					return status.Error(codes.Unavailable, "refused")
				}
				resp.Results[0].Provenance = estimatedCost
				return nil
			},
			wantErr: plugintesting.ErrEstimatedSettledDay,
		},
		{name: "restarts because the bills changed", change: onCall(2, codes.Aborted), wantSkip: true},
		{name: "omits a settled day", change: func(call int, resp *pbc.GetActualCostResponse) error {
			if call == 1 {
				resp.Results = resp.GetResults()[1:]
			}
			resp.TotalCount--
			return nil
		}, wantErr: plugintesting.ErrMissingBilledDay},
		{name: "counts more results than it returns", change: func(_ int, resp *pbc.GetActualCostResponse) error {
			resp.TotalCount++
			return nil
		}, wantErr: plugintesting.ErrBilledCoveragePages},
		{name: "changes coverage between pages", change: onPage(2, func(resp *pbc.GetActualCostResponse) {
			resp.BilledCoverage.SettledBefore = resp.GetBilledCoverage().GetStart()
		}), wantErr: plugintesting.ErrBilledCoveragePages},
		{name: "estimates a settled day", change: onPage(1, func(resp *pbc.GetActualCostResponse) {
			resp.Results[0].Provenance = estimatedCost
		}), wantErr: plugintesting.ErrEstimatedSettledDay},
		{name: "repeats a page token", change: func(_ int, resp *pbc.GetActualCostResponse) error {
			resp.NextPageToken = repeatedToken
			return nil
		}, wantErr: plugintesting.ErrBilledCoveragePages, wantCalls: 2},
		{name: "refuses the window", change: onCall(1, codes.InvalidArgument), wantSkip: true, wantCalls: 1},
		{name: "has no data", change: onCall(1, codes.NotFound), wantSkip: true, wantCalls: 1},
		{name: "backend goes away between pages", change: onCall(2, codes.Unavailable), wantSkip: true},
		{name: "fails between pages", change: onCall(2, codes.Internal), wantCode: codes.Internal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plugin := &coverageCheckPlugin{MockPlugin: coveredMock(), change: tc.change}
			plugin.ActualCostBilledCoverage = !tc.uncovered
			harness := plugintesting.NewTestHarness(plugin)
			harness.Start(t)
			defer harness.Stop()

			result := check.TestFunc(harness)
			assert.Equal(t, plugintesting.MethodGetActualCost, result.Method)
			assert.Equal(t, tc.wantErr == nil && tc.wantCode == codes.OK, result.Success,
				"error: %v, details: %s", result.Error, result.Details)
			assert.Equal(t, tc.wantSkip, strings.HasPrefix(result.Details, "skipped: "), result.Details)
			if tc.wantErr != nil {
				require.ErrorIs(t, result.Error, tc.wantErr)
			}
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(result.Error))
			}
			if tc.wantCalls != 0 {
				assert.Equal(t, tc.wantCalls, plugin.calls)
			}
		})
	}
}
