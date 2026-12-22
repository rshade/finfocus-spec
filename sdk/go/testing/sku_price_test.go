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
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func skuRow(id string) *pbc.SkuPrice {
	return &pbc.SkuPrice{
		Partition:           "custom",
		ServiceProviderName: "custom",
		SkuId:               "vm",
		SkuPriceId:          id,
		PricingCurrency:     "USD",
		PricingUnit:         "hour",
		UnitPrice:           "0.00000000000001",
		UnitPriceType:       "List",
	}
}

func TestSkuPrices(t *testing.T) {
	a, b := skuRow("a"), skuRow("b")
	mock := &plugintesting.MockSkuPriceSource{Prices: []*pbc.SkuPrice{a, b}}
	plugintesting.RunSkuPriceConformance(t, mock)
	req := &pbc.GetSkuPricesRequest{PageSize: 1, Partition: "custom"}
	first, err := mock.GetSkuPrices(t.Context(), req)
	require.NoError(t, err)
	require.EqualValues(t, 2, first.GetTotalCount())
	require.NotEmpty(t, first.GetNextPageToken())
	req.PageToken = first.GetNextPageToken()
	second, err := mock.GetSkuPrices(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, "b", second.GetSkuPrices()[0].GetSkuPriceId())
	req.Partition = "other"
	_, err = mock.GetSkuPrices(t.Context(), req)
	require.Error(t, err)
	require.Error(t, plugintesting.ValidateGetSkuPricesResponse(req, first))
	a.SkuPriceEffectiveEnd = &timestamppb.Timestamp{Seconds: 1}
	req = &pbc.GetSkuPricesRequest{Start: &timestamppb.Timestamp{Seconds: 1}, End: &timestamppb.Timestamp{Seconds: 2}}
	page, err := mock.GetSkuPrices(t.Context(), req)
	require.NoError(t, err)
	require.Len(t, page.GetSkuPrices(), 1)
	for _, bad := range []string{"", "-1", "NaN", "1e9"} {
		b.UnitPrice = bad
		require.Error(t, plugintesting.ValidateSkuPrice(b))
	}
	b.UnitPrice = "0"
	b.SkuPriceEligibility = "[]"
	require.Error(t, plugintesting.ValidateSkuPrice(b))
}

// TestSkuPriceRowKey covers the columns FOCUS 1.5 uses to tell price rows apart. The contract, period, and
// currency cases mirror its standard_and_negotiated, effectivity, and multi_currency example files.
func TestSkuPriceRowKey(t *testing.T) {
	start := &timestamppb.Timestamp{Seconds: 1767225600}
	tests := map[string]func(base, other *pbc.SkuPrice){
		"contract and price type": func(_, other *pbc.SkuPrice) {
			other.ContractId, other.UnitPriceType = "contract-1", "Contracted"
		},
		"effective period": func(base, other *pbc.SkuPrice) {
			base.SkuPriceEffectiveStart = &timestamppb.Timestamp{Seconds: 1751328000}
			base.SkuPriceEffectiveEnd = start
			other.SkuPriceEffectiveStart = start
		},
		"effective start nanos": func(base, other *pbc.SkuPrice) {
			base.SkuPriceEffectiveStart = start
			other.SkuPriceEffectiveStart = &timestamppb.Timestamp{Seconds: start.GetSeconds(), Nanos: 1}
		},
		"open start and epoch": func(_, other *pbc.SkuPrice) {
			other.SkuPriceEffectiveStart = &timestamppb.Timestamp{}
		},
		"currency":     func(_, other *pbc.SkuPrice) { other.PricingCurrency = "EUR" },
		"contract":     func(_, other *pbc.SkuPrice) { other.ContractId = "contract-1" },
		"price type":   func(_, other *pbc.SkuPrice) { other.UnitPriceType = "Base" },
		"partition":    func(_, other *pbc.SkuPrice) { other.Partition = "custom-2" },
		"provider":     func(_, other *pbc.SkuPrice) { other.ServiceProviderName = "custom-2" },
		"SKU price ID": func(_, other *pbc.SkuPrice) { other.SkuPriceId = "b" },
	}
	for name, vary := range tests {
		t.Run(name, func(t *testing.T) {
			base, other := skuRow("a"), skuRow("a")
			vary(base, other)
			rows := []*pbc.SkuPrice{base, other}
			require.NoError(t, plugintesting.ValidateGetSkuPricesResponse(
				&pbc.GetSkuPricesRequest{}, &pbc.GetSkuPricesResponse{SkuPrices: rows, TotalCount: 2}))
			plugintesting.RunSkuPriceConformance(t, &plugintesting.MockSkuPriceSource{Prices: rows})
		})
	}
}

func TestSkuPriceDuplicateRowRejected(t *testing.T) {
	base, other := skuRow("a"), skuRow("a")
	for _, row := range []*pbc.SkuPrice{base, other} {
		row.ContractId = "contract-1"
		row.SkuPriceEffectiveStart = &timestamppb.Timestamp{Seconds: 1767225600}
	}
	other.UnitPrice, other.SkuPriceDescription = "2", "a different price does not make a new row"
	err := plugintesting.ValidateGetSkuPricesResponse(
		&pbc.GetSkuPricesRequest{},
		&pbc.GetSkuPricesResponse{SkuPrices: []*pbc.SkuPrice{base, other}, TotalCount: 2},
	)
	require.ErrorIs(t, err, plugintesting.ErrInvalidGetSkuPricesResponse)
	require.ErrorContains(t, err, "duplicate price key at 1 and 0")
}

func BenchmarkValidateSkuPrice(b *testing.B) {
	row := skuRow("a")
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateSkuPrice(row); err != nil {
			b.Fatal(err)
		}
	}
}
