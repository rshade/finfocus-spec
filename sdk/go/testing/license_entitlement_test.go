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

package testing //nolint:testpackage // Uses the unexported paging constants and helpers.

import (
	"fmt"
	"math"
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
)

func entitlement(publisher, product, edition string, metric pbc.LicenseMetric) *pbc.LicenseEntitlement {
	return &pbc.LicenseEntitlement{
		Publisher: publisher, Product: product, Edition: edition, Metric: metric, Owned: 10,
	}
}

func float(v float64) *float64 { return &v }

func TestValidateLicenseEntitlement(t *testing.T) {
	valid := entitlement("acme", "db", "enterprise", pbc.LicenseMetric_LICENSE_METRIC_CORE)
	valid.Consumed = float(4)
	valid.Available = float(6)
	tests := []struct {
		name    string
		mutate  func(e *pbc.LicenseEntitlement)
		wantErr string
	}{
		{name: "valid", mutate: func(*pbc.LicenseEntitlement) {}},
		{name: "unset consumed and available are unknown", mutate: func(e *pbc.LicenseEntitlement) {
			e.Consumed, e.Available = nil, nil
		}},
		{name: "zero consumed is present", mutate: func(e *pbc.LicenseEntitlement) { e.Consumed = float(0) }},
		{
			name:    "publisher required",
			mutate:  func(e *pbc.LicenseEntitlement) { e.Publisher = "" },
			wantErr: "publisher",
		},
		{name: "product required", mutate: func(e *pbc.LicenseEntitlement) { e.Product = "" }, wantErr: "product"},
		{name: "unknown metric", mutate: func(e *pbc.LicenseEntitlement) {
			e.Metric = pbc.LicenseMetric(99)
		}, wantErr: "metric"},
		{name: "negative owned", mutate: func(e *pbc.LicenseEntitlement) { e.Owned = -1 }, wantErr: "owned"},
		{name: "infinite owned", mutate: func(e *pbc.LicenseEntitlement) { e.Owned = math.Inf(1) }, wantErr: "owned"},
		{name: "NaN consumed", mutate: func(e *pbc.LicenseEntitlement) { e.Consumed = float(math.NaN()) },
			wantErr: "consumed"},
		{name: "negative available", mutate: func(e *pbc.LicenseEntitlement) { e.Available = float(-0.5) },
			wantErr: "available"},
		{name: "agreement id over 128 bytes", mutate: func(e *pbc.LicenseEntitlement) {
			e.AgreementId = strings.Repeat("a", 129)
		}, wantErr: "agreement_id"},
		{name: "product over 128 bytes", mutate: func(e *pbc.LicenseEntitlement) {
			e.Product = strings.Repeat("p", 129)
		}, wantErr: "product"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := proto.CloneOf(valid)
			tc.mutate(e)
			err := ValidateLicenseEntitlement(e)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrInvalidLicenseEntitlement)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
	require.ErrorIs(t, ValidateLicenseEntitlement(nil), ErrInvalidLicenseEntitlement)
}

func TestValidateGetLicenseEntitlementsRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     *pbc.GetLicenseEntitlementsRequest
		wantErr string
	}{
		{name: "nil request", req: nil, wantErr: "request is nil"},
		{name: "empty request is valid", req: &pbc.GetLicenseEntitlementsRequest{}},
		{name: "zero page size is valid", req: &pbc.GetLicenseEntitlementsRequest{PageSize: 0}},
		{name: "page size above the maximum clamps", req: &pbc.GetLicenseEntitlementsRequest{PageSize: 5000}},
		{name: "negative page size", req: &pbc.GetLicenseEntitlementsRequest{PageSize: -1}, wantErr: "page_size"},
		{name: "publisher over 128 bytes", req: &pbc.GetLicenseEntitlementsRequest{
			Publisher: strings.Repeat("x", 129)}, wantErr: "publisher"},
		{name: "edition over 128 bytes", req: &pbc.GetLicenseEntitlementsRequest{
			Edition: strings.Repeat("x", 129)}, wantErr: "edition"},
		{name: "valid as_of", req: &pbc.GetLicenseEntitlementsRequest{
			AsOf: timestamppb.Now()}},
		{name: "malformed as_of", req: &pbc.GetLicenseEntitlementsRequest{
			AsOf: &timestamppb.Timestamp{Seconds: 1, Nanos: 2_000_000_000}}, wantErr: "as_of"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateGetLicenseEntitlementsRequest(tc.req)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestValidateGetLicenseEntitlementsResponse(t *testing.T) {
	req := &pbc.GetLicenseEntitlementsRequest{Product: "db", PageSize: 10}
	ok := entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_USER)
	other := entitlement("acme", "web", "", pbc.LicenseMetric_LICENSE_METRIC_USER)
	dupOfOK := entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_USER)
	tests := []struct {
		name    string
		resp    *pbc.GetLicenseEntitlementsResponse
		wantErr string
	}{
		{name: "valid page", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: []*pbc.LicenseEntitlement{ok}, TotalCount: 1}},
		{name: "nil response", resp: nil, wantErr: "response is nil"},
		{name: "record outside the product filter", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: []*pbc.LicenseEntitlement{other}, TotalCount: 1}, wantErr: "does not match"},
		{name: "duplicate key", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: []*pbc.LicenseEntitlement{ok, dupOfOK}, TotalCount: 2}, wantErr: "duplicates"},
		{name: "page over page size", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: make([]*pbc.LicenseEntitlement, 11), TotalCount: 11}, wantErr: "page size"},
		{name: "total below page length", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: []*pbc.LicenseEntitlement{ok}, TotalCount: 0}, wantErr: "total_count"},
		{name: "negative quantity", resp: &pbc.GetLicenseEntitlementsResponse{
			Entitlements: []*pbc.LicenseEntitlement{{Publisher: "acme", Product: "db", Owned: -2}}, TotalCount: 1},
			wantErr: "owned"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateGetLicenseEntitlementsResponse(req, tc.resp)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsResponse)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestValidateGetLicenseEntitlementsResponseAllocations(t *testing.T) {
	req := &pbc.GetLicenseEntitlementsRequest{PageSize: 1000}
	build := func(n int) []*pbc.LicenseEntitlement {
		list := make([]*pbc.LicenseEntitlement, n)
		for i := range list {
			list[i] = entitlement("acme", fmt.Sprintf("product-%d", i), "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		}
		return list
	}
	for _, n := range []int{64, 65} {
		resp := &pbc.GetLicenseEntitlementsResponse{Entitlements: build(n), TotalCount: int32(n)}
		allocs := testing.AllocsPerRun(20, func() {
			if err := ValidateGetLicenseEntitlementsResponse(req, resp); err != nil {
				t.Fatal(err)
			}
		})
		if n <= pairwiseDuplicateLimit {
			assert.Zero(t, allocs, "a page of %d records must not allocate", n)
		}
	}
}

func TestCheckLicenseEntitlementArithmetic(t *testing.T) {
	e := entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
	e.Owned = 10.5
	e.Consumed = float(0.1)
	e.Available = float(10.4)
	assert.Empty(t, CheckLicenseEntitlementArithmetic(e), "floating-point noise must not warn")

	e.Available = float(3)
	warnings := CheckLicenseEntitlementArithmetic(e)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "available")

	e.Consumed = nil
	assert.Empty(t, CheckLicenseEntitlementArithmetic(e), "an unknown consumed quantity cannot be checked")
	assert.Empty(t, CheckLicenseEntitlementArithmetic(nil))
	require.NoError(t, ValidateLicenseEntitlement(e), "arithmetic is not a validation rule")
}

func TestPaginateLicenseEntitlements(t *testing.T) {
	list := make([]*pbc.LicenseEntitlement, 3)
	for i := range list {
		list[i] = entitlement("acme", fmt.Sprintf("p%d", i), "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
	}
	t.Run("page size zero means the default", func(t *testing.T) {
		page, next, total, err := PaginateLicenseEntitlements(list, &pbc.GetLicenseEntitlementsRequest{})
		require.NoError(t, err)
		assert.Len(t, page, 3)
		assert.Empty(t, next)
		assert.Equal(t, int32(3), total)
	})
	t.Run("tokens walk every record with an exact total", func(t *testing.T) {
		var got []string
		token := ""
		for range 5 {
			page, next, total, err := PaginateLicenseEntitlements(list, &pbc.GetLicenseEntitlementsRequest{
				PageSize: 2, PageToken: token,
			})
			require.NoError(t, err)
			assert.Equal(t, int32(3), total)
			for _, e := range page {
				got = append(got, e.GetProduct())
			}
			if next == "" {
				break
			}
			token = next
		}
		assert.Equal(t, []string{"p0", "p1", "p2"}, got)
	})
	t.Run("a token is scoped to the filters and page size", func(t *testing.T) {
		req := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, Product: "db"}
		_, next, _, err := PaginateLicenseEntitlements(list, req)
		require.NoError(t, err)
		require.NotEmpty(t, next)

		replay := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, Product: "web", PageToken: next}
		_, _, _, err = PaginateLicenseEntitlements(list, replay)
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)

		resized := &pbc.GetLicenseEntitlementsRequest{PageSize: 2, Product: "db", PageToken: next}
		_, _, _, err = PaginateLicenseEntitlements(list, resized)
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
	})
	t.Run("a token survives a changed as_of", func(t *testing.T) {
		first := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, AsOf: timestamppb.New(time.Unix(1_700_000_000, 0))}
		_, next, _, err := PaginateLicenseEntitlements(list, first)
		require.NoError(t, err)
		require.NotEmpty(t, next)

		later := &pbc.GetLicenseEntitlementsRequest{
			PageSize: 1, PageToken: next, AsOf: timestamppb.New(time.Unix(1_800_000_000, 0)),
		}
		_, _, _, err = PaginateLicenseEntitlements(list, later)
		require.NoError(t, err)
	})
	t.Run("a token is bound to the effective page size, not the raw one", func(t *testing.T) {
		long := make([]*pbc.LicenseEntitlement, 60)
		for i := range long {
			long[i] = entitlement("acme", fmt.Sprintf("p%02d", i), "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		}
		_, next, _, err := PaginateLicenseEntitlements(long, &pbc.GetLicenseEntitlementsRequest{PageSize: 0})
		require.NoError(t, err)
		require.NotEmpty(t, next, "page size 0 means 50, so 60 records leave a second page")

		_, _, _, err = PaginateLicenseEntitlements(long,
			&pbc.GetLicenseEntitlementsRequest{PageSize: 50, PageToken: next})
		require.NoError(t, err, "0 and 50 are the same effective size")
		_, _, _, err = PaginateLicenseEntitlements(long,
			&pbc.GetLicenseEntitlementsRequest{PageSize: 49, PageToken: next})
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
	})
	t.Run("a token cannot be confused by splitting fields differently", func(t *testing.T) {
		split := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, Publisher: "a", Product: "bc"}
		_, next, _, err := PaginateLicenseEntitlements(list, split)
		require.NoError(t, err)
		other := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, Publisher: "ab", Product: "c", PageToken: next}
		_, _, _, err = PaginateLicenseEntitlements(list, other)
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
	})
	t.Run("a malformed token and a negative page size are rejected", func(t *testing.T) {
		_, _, _, err := PaginateLicenseEntitlements(list, &pbc.GetLicenseEntitlementsRequest{
			PageToken: malformedPageToken,
		})
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
		_, _, _, err = PaginateLicenseEntitlements(list, &pbc.GetLicenseEntitlementsRequest{PageSize: -1})
		require.ErrorIs(t, err, ErrInvalidGetLicenseEntitlementsRequest)
	})
}

func TestLicenseEntitlementMatchesFilter(t *testing.T) {
	e := entitlement("acme", "db", "enterprise", pbc.LicenseMetric_LICENSE_METRIC_CORE)
	assert.True(t, LicenseEntitlementMatchesFilter(e, &pbc.GetLicenseEntitlementsRequest{}))
	assert.True(t, LicenseEntitlementMatchesFilter(e, &pbc.GetLicenseEntitlementsRequest{Product: "db"}))
	assert.True(t, LicenseEntitlementMatchesFilter(e,
		&pbc.GetLicenseEntitlementsRequest{Publisher: "ACME", Product: "DB", Edition: "Enterprise"}),
		"filters match case-insensitively")
	assert.False(t, LicenseEntitlementMatchesFilter(e, &pbc.GetLicenseEntitlementsRequest{Product: "d"}))
	assert.False(t, LicenseEntitlementMatchesFilter(e, &pbc.GetLicenseEntitlementsRequest{Edition: "standard"}))
	assert.False(t, LicenseEntitlementMatchesFilter(nil, &pbc.GetLicenseEntitlementsRequest{}))
}

func TestNewMockLicenseEntitlementSource(t *testing.T) {
	t.Run("rejects an invalid record", func(t *testing.T) {
		_, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{{Publisher: "acme"}})
		require.ErrorIs(t, err, ErrInvalidLicenseEntitlement)
	})
	t.Run("rejects a duplicate key", func(t *testing.T) {
		_, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{
			entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE),
			entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE),
		})
		require.Error(t, err)
	})
	t.Run("the same product under two agreements is not a duplicate", func(t *testing.T) {
		first := entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		second := entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		second.AgreementId = "agr-2"
		_, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{first, second})
		require.NoError(t, err)
	})
	t.Run("serves a stable order, filtered and paged", func(t *testing.T) {
		src, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{
			entitlement("zeta", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE),
			entitlement("acme", "web", "", pbc.LicenseMetric_LICENSE_METRIC_USER),
			entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE),
		})
		require.NoError(t, err)
		req := &pbc.GetLicenseEntitlementsRequest{PageSize: 1}
		resp, err := src.GetLicenseEntitlements(t.Context(), req)
		require.NoError(t, err)
		require.NoError(t, ValidateGetLicenseEntitlementsResponse(req, resp))
		assert.Equal(t, "acme", resp.GetEntitlements()[0].GetPublisher())
		assert.Equal(t, "db", resp.GetEntitlements()[0].GetProduct())
		assert.Equal(t, int32(3), resp.GetTotalCount())
		assert.NotEmpty(t, resp.GetNextPageToken())

		filtered, err := src.GetLicenseEntitlements(t.Context(), &pbc.GetLicenseEntitlementsRequest{Product: "web"})
		require.NoError(t, err)
		assert.Len(t, filtered.GetEntitlements(), 1)
		assert.Equal(t, int32(1), filtered.GetTotalCount())
	})
	t.Run("an invalid request is InvalidArgument", func(t *testing.T) {
		src, err := NewMockLicenseEntitlementSource(nil)
		require.NoError(t, err)
		_, err = src.GetLicenseEntitlements(t.Context(), &pbc.GetLicenseEntitlementsRequest{PageSize: -1})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestRunLicenseEntitlementConformance(t *testing.T) {
	t.Run("populated source", func(t *testing.T) {
		src, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{
			entitlement("acme", "db", "", pbc.LicenseMetric_LICENSE_METRIC_CORE),
			entitlement("acme", "db", "enterprise", pbc.LicenseMetric_LICENSE_METRIC_CORE),
			entitlement("acme", "web", "", pbc.LicenseMetric_LICENSE_METRIC_USER),
		})
		require.NoError(t, err)
		RunLicenseEntitlementConformance(t, src)
	})
	t.Run("products that differ only in case", func(t *testing.T) {
		upper := entitlement("acme", "SQL", "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		lower := entitlement("acme", "sql", "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
		lower.AgreementId = "agr-2"
		src, err := NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{upper, lower})
		require.NoError(t, err)
		RunLicenseEntitlementConformance(t, src)
	})
	t.Run("empty source", func(t *testing.T) {
		src, err := NewMockLicenseEntitlementSource(nil)
		require.NoError(t, err)
		RunLicenseEntitlementConformance(t, src)
	})
}

func BenchmarkValidateGetLicenseEntitlementsResponse(b *testing.B) {
	req := &pbc.GetLicenseEntitlementsRequest{PageSize: 1000}
	list := make([]*pbc.LicenseEntitlement, 64)
	for i := range list {
		list[i] = entitlement("acme", fmt.Sprintf("product-%d", i), "", pbc.LicenseMetric_LICENSE_METRIC_CORE)
	}
	resp := &pbc.GetLicenseEntitlementsResponse{Entitlements: list, TotalCount: int32(len(list))}
	if err := ValidateGetLicenseEntitlementsResponse(req, resp); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := ValidateGetLicenseEntitlementsResponse(req, resp); err != nil {
			b.Fatal(err)
		}
	}
}
