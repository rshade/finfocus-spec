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
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestValidateGetUnitMetricsRequest(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	cases := []struct {
		name string
		req  *pbc.GetUnitMetricsRequest
		ok   bool
	}{
		{"valid minimal", &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(start), End: timestamppb.New(end),
		}, true},
		{"valid with selector and metrics", &pbc.GetUnitMetricsRequest{
			Scope:    "prod",
			Start:    timestamppb.New(start),
			End:      timestamppb.New(end),
			Selector: map[string]string{"service": "api"},
			Metrics:  []string{"requests", "active_users"},
		}, true},
		{"nil request", nil, false},
		{"missing start", &pbc.GetUnitMetricsRequest{End: timestamppb.New(end)}, false},
		{"missing end", &pbc.GetUnitMetricsRequest{Start: timestamppb.New(start)}, false},
		{"zero-width window", &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(start), End: timestamppb.New(start),
		}, false},
		{"inverted window", &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(end), End: timestamppb.New(start),
		}, false},
		{"empty selector key", &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(start), End: timestamppb.New(end),
			Selector: map[string]string{"": "v"},
		}, false},
		{"blank metric", &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(start), End: timestamppb.New(end),
			Metrics: []string{"  "},
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateGetUnitMetricsRequest(tc.req)
			if tc.ok {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidGetUnitMetricsRequest)
		})
	}
}

func TestValidateUnitMetricRow(t *testing.T) {
	cases := []struct {
		name string
		row  *pbc.UnitMetricRow
		ok   bool
	}{
		{"valid", &pbc.UnitMetricRow{
			Subject: map[string]string{"service": "api"},
			Metric:  "requests",
			Amount:  1234,
			Unit:    "requests",
		}, true},
		{"valid zero global", &pbc.UnitMetricRow{Metric: "active_users", Amount: 0, Unit: "users"}, true},
		{"nil row", nil, false},
		{"empty subject key", &pbc.UnitMetricRow{
			Subject: map[string]string{"": "x"}, Metric: "requests", Amount: 1, Unit: "requests",
		}, false},
		{"blank metric", &pbc.UnitMetricRow{Metric: " ", Amount: 1, Unit: "requests"}, false},
		{"blank unit", &pbc.UnitMetricRow{Metric: "requests", Amount: 1, Unit: ""}, false},
		{"negative amount", &pbc.UnitMetricRow{Metric: "requests", Amount: -1, Unit: "requests"}, false},
		{"NaN amount", &pbc.UnitMetricRow{Metric: "requests", Amount: math.NaN(), Unit: "requests"}, false},
		{"Inf amount", &pbc.UnitMetricRow{Metric: "requests", Amount: math.Inf(1), Unit: "requests"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateUnitMetricRow(tc.row)
			if tc.ok {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidUnitMetricRow)
		})
	}
}

func TestUnitMetricSourceConformance(t *testing.T) {
	plugintesting.RunUnitMetricSourceConformance(t, &plugintesting.MockUnitMetricSource{
		Rows: []*pbc.UnitMetricRow{
			{
				Subject: map[string]string{"service": "api"},
				Metric:  "requests",
				Amount:  500,
				Unit:    "requests",
			},
		},
	})
}

func BenchmarkValidateUnitMetricRow(b *testing.B) {
	row := &pbc.UnitMetricRow{
		Subject: map[string]string{"service": "api"},
		Metric:  "requests",
		Amount:  1234,
		Unit:    "requests",
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateUnitMetricRow(row); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateGetUnitMetricsRequest(b *testing.B) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	req := &pbc.GetUnitMetricsRequest{
		Scope:    "prod",
		Start:    timestamppb.New(start),
		End:      timestamppb.New(start.Add(time.Hour)),
		Selector: map[string]string{"service": "api"},
		Metrics:  []string{"requests"},
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateGetUnitMetricsRequest(req); err != nil {
			b.Fatal(err)
		}
	}
}

type badMetricSource struct {
	pbc.UnimplementedUnitMetricSourceServiceServer

	extra bool
}

func (s *badMetricSource) GetUnitMetrics(
	ctx context.Context,
	req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	resp, err := new(plugintesting.MockUnitMetricSource).GetUnitMetrics(ctx, req)
	if err == nil && len(resp.GetWarnings()) > 0 {
		if s.extra {
			resp.Rows = []*pbc.UnitMetricRow{{Metric: "requests", Unit: "requests"}}
		} else {
			resp.Warnings = []string{" "}
		}
	}
	return resp, err
}

func TestUnitMetricUnknownRequiresWarningAndNoRows(t *testing.T) {
	for _, extra := range []bool{false, true} {
		conn := dialTestBufconn(
			t,
			func(s *grpc.Server) { pbc.RegisterUnitMetricSourceServiceServer(s, &badMetricSource{extra: extra}) },
		)
		res, err := plugintesting.RunUnitMetricSourceConformanceWithConnContext(t.Context(), conn)
		require.NoError(t, err)
		require.Equal(t, 1, res.Summary.Failed)
	}
}

func TestUnitMetricFiltersAndCopies(t *testing.T) {
	row := &pbc.UnitMetricRow{Metric: "requests", Unit: "requests", Subject: map[string]string{"team": "ops"}}
	mock := &plugintesting.MockUnitMetricSource{
		Rows: []*pbc.UnitMetricRow{
			row,
			{Metric: "users", Unit: "users", Subject: row.GetSubject()},
			{Metric: "requests", Unit: "requests"},
		},
	}
	req := &pbc.GetUnitMetricsRequest{
		Start:    &timestamppb.Timestamp{},
		End:      &timestamppb.Timestamp{Seconds: 1},
		Selector: row.GetSubject(),
		Metrics:  []string{"requests", "unknown"},
	}
	resp, err := mock.GetUnitMetrics(t.Context(), req)
	require.NoError(t, err)
	require.Len(t, resp.GetRows(), 1)
	require.Len(t, resp.GetWarnings(), 1)
	resp.GetRows()[0].Subject["team"] = "edited"
	require.Equal(t, "ops", row.GetSubject()["team"])
}
