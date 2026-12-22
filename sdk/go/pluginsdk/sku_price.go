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
	"context"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// SkuPriceProvider enables GetSkuPrices independently of invoice data.
type SkuPriceProvider interface {
	GetSkuPrices(context.Context, *pbc.GetSkuPricesRequest) (*pbc.GetSkuPricesResponse, error)
}

var (
	// ErrInvalidSkuPrice identifies malformed catalog rows.
	ErrInvalidSkuPrice = plugintesting.ErrInvalidSkuPrice
	// ErrInvalidGetSkuPricesRequest identifies invalid queries.
	ErrInvalidGetSkuPricesRequest = plugintesting.ErrInvalidGetSkuPricesRequest
	// ErrInvalidGetSkuPricesResponse identifies invalid pages.
	ErrInvalidGetSkuPricesResponse = plugintesting.ErrInvalidGetSkuPricesResponse
)

// ValidateSkuPrice checks a single catalog row.
func ValidateSkuPrice(row *pbc.SkuPrice) error { return plugintesting.ValidateSkuPrice(row) }

// ValidateGetSkuPricesRequest checks the window and page size.
func ValidateGetSkuPricesRequest(req *pbc.GetSkuPricesRequest) error {
	return plugintesting.ValidateGetSkuPricesRequest(req)
}

// ValidateGetSkuPricesResponse checks the page against its request.
func ValidateGetSkuPricesResponse(req *pbc.GetSkuPricesRequest, resp *pbc.GetSkuPricesResponse) error {
	return plugintesting.ValidateGetSkuPricesResponse(req, resp)
}

// PaginateSkuPrices pages filtered catalog rows with query-scoped tokens.
func PaginateSkuPrices(rows []*pbc.SkuPrice, req *pbc.GetSkuPricesRequest) ([]*pbc.SkuPrice, string, int32, error) {
	return plugintesting.PaginateSkuPrices(rows, req)
}
