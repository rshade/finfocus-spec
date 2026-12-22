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

func BenchmarkValidateSkuPrice(b *testing.B) {
	row := skuRow("a")
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateSkuPrice(row); err != nil {
			b.Fatal(err)
		}
	}
}
