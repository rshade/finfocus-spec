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
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidSkuPrice identifies malformed catalog records.
	ErrInvalidSkuPrice = errors.New("invalid SKU price")
	// ErrInvalidGetSkuPricesRequest identifies a malformed query or token.
	ErrInvalidGetSkuPricesRequest = errors.New("invalid SKU price request")
	// ErrInvalidGetSkuPricesResponse identifies invalid result pages.
	ErrInvalidGetSkuPricesResponse = errors.New("invalid SKU price response")
)

// ValidateGetSkuPricesRequest checks paired window bounds and page size.
func ValidateGetSkuPricesRequest(req *pbc.GetSkuPricesRequest) error {
	return validateDatasetRequest(
		ErrInvalidGetSkuPricesRequest,
		req == nil,
		req.GetStart(),
		req.GetEnd(),
		req.GetPageSize(),
	)
}

// ValidateSkuPrice preserves exact decimal values and ignores preview JSON keys.
func ValidateSkuPrice(row *pbc.SkuPrice) error {
	for _, v := range []string{
		row.GetServiceProviderName(), row.GetSkuId(), row.GetSkuPriceId(), row.GetPricingUnit(), row.GetUnitPriceType(),
	} {
		if strings.TrimSpace(v) == "" {
			return newInvalidArgument(ErrInvalidSkuPrice, "missing provider, SKU, price ID, pricing unit or price type")
		}
	}
	if !IsValidPricingCurrency(row.GetPricingCurrency()) {
		return newInvalidArgument(ErrInvalidSkuPrice, "invalid pricing_currency")
	}
	price := row.GetUnitPrice()
	if !isDecimalString(price) || strings.HasPrefix(price, "-") {
		return newInvalidArgument(ErrInvalidSkuPrice, "invalid unit_price")
	}
	for _, v := range []string{row.GetSkuPriceEligibility(), row.GetSkuPriceDetails()} {
		if v != "" && !isJSONObject(v) {
			return newInvalidArgument(ErrInvalidSkuPrice, "expected a JSON object")
		}
	}
	start, end := row.GetSkuPriceEffectiveStart(), row.GetSkuPriceEffectiveEnd()
	if (start != nil && !start.IsValid()) || (end != nil && !end.IsValid()) ||
		(start != nil && end != nil && !start.AsTime().Before(end.AsTime())) {
		return newInvalidArgument(ErrInvalidSkuPrice, "invalid effective period")
	}
	return nil
}

// skuPriceKey holds the partition and the FOCUS 1.5 columns that make a price row unique.
// hasStart keeps an open effective start apart from the Unix epoch.
type skuPriceKey struct {
	partition, provider, priceID, contractID, currency, priceType string

	hasStart     bool
	startSeconds int64
	startNanos   int32
}

func skuPriceKeyOf(row *pbc.SkuPrice) skuPriceKey {
	start := row.GetSkuPriceEffectiveStart()
	return skuPriceKey{
		partition:    row.GetPartition(),
		provider:     row.GetServiceProviderName(),
		priceID:      row.GetSkuPriceId(),
		contractID:   row.GetContractId(),
		currency:     row.GetPricingCurrency(),
		priceType:    row.GetUnitPriceType(),
		hasStart:     start != nil,
		startSeconds: start.GetSeconds(),
		startNanos:   start.GetNanos(),
	}
}

func skuMatches(req *pbc.GetSkuPricesRequest, row *pbc.SkuPrice) bool {
	if req.GetPartition() != "" && row.GetPartition() != req.GetPartition() {
		return false
	}
	start, end := row.GetSkuPriceEffectiveStart(), row.GetSkuPriceEffectiveEnd()
	return req.GetStart() == nil ||
		((start == nil || start.AsTime().Before(req.GetEnd().AsTime())) &&
			(end == nil || end.AsTime().After(req.GetStart().AsTime())))
}

// ValidateGetSkuPricesResponse checks page bounds, unique keys and scope.
func ValidateGetSkuPricesResponse(req *pbc.GetSkuPricesRequest, resp *pbc.GetSkuPricesResponse) error {
	if err := ValidateGetSkuPricesRequest(req); err != nil {
		return err
	}
	rows := resp.GetSkuPrices()
	return validatePagedResponse(
		resp == nil,
		len(rows),
		req.GetPageSize(),
		"sku_prices",
		ErrInvalidGetSkuPricesResponse,
		resp.GetTotalCount(),
		func(i int) error {
			if err := ValidateSkuPrice(rows[i]); err != nil {
				return invalidRecord(ErrInvalidGetSkuPricesResponse, "sku_prices", i, err)
			}
			if !skuMatches(req, rows[i]) {
				return newInvalidArgument(ErrInvalidGetSkuPricesResponse, "sku_prices[%d] outside request scope", i)
			}
			return nil
		},
		func() error {
			if i, j, dup := findDuplicate(rows, skuPriceKeyOf); dup {
				return newInvalidArgument(ErrInvalidGetSkuPricesResponse, "duplicate price key at %d and %d", i, j)
			}
			return nil
		},
	)
}

// PaginateSkuPrices pages already filtered rows and binds tokens to this query.
func PaginateSkuPrices(rows []*pbc.SkuPrice, req *pbc.GetSkuPricesRequest) ([]*pbc.SkuPrice, string, int32, error) {
	if err := ValidateGetSkuPricesRequest(req); err != nil {
		return nil, "", 0, err
	}
	scope := fmt.Sprintf(
		"sku:%q/%d/%s/%s",
		req.GetPartition(),
		req.GetPageSize(),
		req.GetStart().AsTime().Format(time.RFC3339Nano),
		req.GetEnd().AsTime().Format(time.RFC3339Nano),
	)
	return paginateScopedRecords(rows, req.GetPageSize(), req.GetPageToken(), scope, ErrInvalidGetSkuPricesRequest)
}

// MockSkuPriceSource serves a stable ordered catalog.
type MockSkuPriceSource struct{ Prices []*pbc.SkuPrice }

// GetSkuPrices filters before paging and returns independent records.
func (m *MockSkuPriceSource) GetSkuPrices(
	_ context.Context,
	req *pbc.GetSkuPricesRequest,
) (*pbc.GetSkuPricesResponse, error) {
	if err := ValidateGetSkuPricesRequest(req); err != nil {
		return nil, err
	}
	var rows []*pbc.SkuPrice
	for _, row := range m.Prices {
		if skuMatches(req, row) {
			rows = append(rows, row)
		}
	}
	page, next, total, err := PaginateSkuPrices(rows, req)
	if err != nil {
		return nil, err
	}
	for i, row := range page {
		page[i] = proto.CloneOf(row)
	}
	return &pbc.GetSkuPricesResponse{SkuPrices: page, NextPageToken: next, TotalCount: total}, nil
}
