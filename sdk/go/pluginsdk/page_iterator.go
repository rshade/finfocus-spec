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
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ErrRepeatedPageToken is returned when a walk sees a next_page_token it already followed.
// The page that repeated the token is not yielded.
var ErrRepeatedPageToken = errors.New("pagination safety: repeated page token")

var errNilPageResponse = errors.New("page RPC returned a nil response")

// PageFetchFunc loads one page. pageToken is the opaque token to send, including empty for the first page
// when the caller did not resume. nextToken is copied verbatim from the response and is not parsed.
type PageFetchFunc[T any] func(ctx context.Context, pageToken string) (items []T, nextToken string, err error)

// RecordIterator yields the items of an opaque page walk one at a time.
// Next returns false at the end of the walk or after the first error.
// Record is valid only after Next returns true. Err is valid after Next returns false.
// A RecordIterator is not safe for concurrent use.
type RecordIterator[T any] struct {
	ctx     context.Context
	fetch   PageFetchFunc[T]
	token   string
	started bool
	current []T
	index   int
	seen    map[string]struct{}
	done    bool
	err     error
}

// NewRecordIterator walks pages produced by fetch.
// initialToken is sent on the first fetch, including when it is empty.
// A nil ctx or a nil fetch fails on the first Next.
func NewRecordIterator[T any](ctx context.Context, initialToken string, fetch PageFetchFunc[T]) *RecordIterator[T] {
	it := &RecordIterator[T]{ctx: ctx, token: initialToken, fetch: fetch, index: -1}
	if ctx == nil {
		it.fail(errors.New("iterator context is nil"))
	}
	return it
}

// Next advances to the next item. It returns false when the walk is finished or has failed.
// A nil iterator returns false.
func (it *RecordIterator[T]) Next() bool {
	if it == nil {
		return false
	}
	if it.halted() {
		it.invalidate()
		return false
	}
	if it.advance() {
		return true
	}
	if it.fetchUntilItem() {
		return true
	}
	it.invalidate()
	return false
}

func (it *RecordIterator[T]) invalidate() {
	it.index = len(it.current)
}

// Record returns the current item. It returns the zero value when Next has not returned true.
func (it *RecordIterator[T]) Record() T {
	var zero T
	if it == nil || it.index < 0 || it.index >= len(it.current) {
		return zero
	}
	return it.current[it.index]
}

// Err returns the first error from the walk.
func (it *RecordIterator[T]) Err() error {
	if it == nil {
		return errors.New("iterator is nil")
	}
	return it.err
}

func (it *RecordIterator[T]) halted() bool {
	if it.done || it.err != nil {
		return true
	}
	if it.ctx == nil {
		it.fail(errors.New("iterator context is nil"))
		return true
	}
	if err := it.ctx.Err(); err != nil {
		it.fail(err)
		return true
	}
	return false
}

func (it *RecordIterator[T]) advance() bool {
	next := it.index + 1
	if next < len(it.current) {
		it.index = next
		return true
	}
	return false
}

func (it *RecordIterator[T]) fetchUntilItem() bool {
	if it.fetch == nil {
		it.fail(errors.New("iterator has no fetch function"))
		return false
	}
	if it.started && it.token == "" {
		it.done = true
		return false
	}
	for range maxEmptyPages {
		if it.takePage() {
			return true
		}
		if it.done || it.err != nil {
			return false
		}
	}
	it.fail(emptyPageError())
	return false
}

func (it *RecordIterator[T]) takePage() bool {
	if err := it.ctx.Err(); err != nil {
		it.fail(err)
		return false
	}
	items, next, err := it.fetch(it.ctx, it.token)
	if err != nil {
		it.fail(err)
		return false
	}
	if err = it.ctx.Err(); err != nil {
		it.fail(err)
		return false
	}
	if err = it.noteToken(next); err != nil {
		it.fail(err)
		return false
	}
	it.token = next
	it.started = true
	if len(items) == 0 {
		if next == "" {
			it.done = true
		}
		return false
	}
	it.current = items
	it.index = 0
	return true
}

func (it *RecordIterator[T]) noteToken(next string) error {
	if next == "" {
		return nil
	}
	if _, ok := it.seen[next]; ok {
		return ErrRepeatedPageToken
	}
	if it.seen == nil {
		it.seen = make(map[string]struct{}, 1)
	}
	it.seen[next] = struct{}{}
	return nil
}

func (it *RecordIterator[T]) fail(err error) {
	it.err = err
	it.done = true
}

func emptyPageError() error {
	return fmt.Errorf(
		"pagination safety: exceeded %d consecutive empty pages with continuation tokens",
		maxEmptyPages,
	)
}

func failedRecordIterator[T any](ctx context.Context, err error) *RecordIterator[T] {
	return &RecordIterator[T]{ctx: ctx, done: true, err: err, index: -1}
}

func applyDefaultPageSize(size int32) int32 {
	if size == 0 {
		return DefaultPageSize
	}
	return size
}

// IterateRecommendations walks every page of GetRecommendations.
// The request is cloned and is not modified. Page size is sent as the caller set it.
// Page tokens are copied verbatim. A repeated token or ten consecutive empty tokened pages stops the walk.
func (c *Client) IterateRecommendations(
	ctx context.Context, req *pbc.GetRecommendationsRequest,
) *RecordIterator[*pbc.Recommendation] {
	if req == nil {
		return failedRecordIterator[*pbc.Recommendation](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.Recommendation, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetRecommendations(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetRecommendations(), resp.GetNextPageToken(), nil
	})
}

// IterateCarbonEmissions walks every page of GetCarbonEmissions.
// The request is cloned and is not modified. Page size is sent as the caller set it.
// Page tokens are copied verbatim. A repeated token or ten consecutive empty tokened pages stops the walk.
func (c *Client) IterateCarbonEmissions(
	ctx context.Context, req *pbc.GetCarbonEmissionsRequest,
) *RecordIterator[*pbc.CarbonEmissionRecord] {
	if req == nil {
		return failedRecordIterator[*pbc.CarbonEmissionRecord](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.CarbonEmissionRecord, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetCarbonEmissions(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetRecords(), resp.GetNextPageToken(), nil
	})
}

// IterateContractCommitments walks every page of GetContractCommitments.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Page tokens are copied verbatim.
func (c *SupplementalDatasetClient) IterateContractCommitments(
	ctx context.Context, req *pbc.GetContractCommitmentsRequest,
) *RecordIterator[*pbc.ContractCommitment] {
	if req == nil {
		return failedRecordIterator[*pbc.ContractCommitment](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.ContractCommitment, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetContractCommitments(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetCommitments(), resp.GetNextPageToken(), nil
	})
}

// IterateBillingPeriods walks every page of GetBillingPeriods.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Page tokens are copied verbatim.
func (c *SupplementalDatasetClient) IterateBillingPeriods(
	ctx context.Context, req *pbc.GetBillingPeriodsRequest,
) *RecordIterator[*pbc.BillingPeriod] {
	if req == nil {
		return failedRecordIterator[*pbc.BillingPeriod](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.BillingPeriod, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetBillingPeriods(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetBillingPeriods(), resp.GetNextPageToken(), nil
	})
}

// IterateInvoiceDetails walks every page of GetInvoiceDetails.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Page tokens are copied verbatim.
func (c *SupplementalDatasetClient) IterateInvoiceDetails(
	ctx context.Context, req *pbc.GetInvoiceDetailsRequest,
) *RecordIterator[*pbc.InvoiceDetail] {
	if req == nil {
		return failedRecordIterator[*pbc.InvoiceDetail](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.InvoiceDetail, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetInvoiceDetails(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetInvoiceDetails(), resp.GetNextPageToken(), nil
	})
}

// IterateSkuPrices walks every page of GetSkuPrices.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Page tokens are copied verbatim.
func (c *SupplementalDatasetClient) IterateSkuPrices(
	ctx context.Context, req *pbc.GetSkuPricesRequest,
) *RecordIterator[*pbc.SkuPrice] {
	if req == nil {
		return failedRecordIterator[*pbc.SkuPrice](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.SkuPrice, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetSkuPrices(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetSkuPrices(), resp.GetNextPageToken(), nil
	})
}

// IterateEntitlements walks every page of GetLicenseEntitlements.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Page tokens are copied verbatim.
func (c *LicenseEntitlementSourceClient) IterateEntitlements(
	ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
) *RecordIterator[*pbc.LicenseEntitlement] {
	if req == nil {
		return failedRecordIterator[*pbc.LicenseEntitlement](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetPageToken(), func(ctx context.Context, token string) (
		[]*pbc.LicenseEntitlement, string, error,
	) {
		cloned.PageToken = token
		resp, err := c.GetLicenseEntitlements(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetEntitlements(), resp.GetNextPageToken(), nil
	})
}

// IterateCostEvents walks every available page of ListCostEvents.
// The request is cloned and is not modified. A zero page size is sent as DefaultPageSize.
// A negative page size is sent unchanged. Cursors are copied verbatim.
// A repeated cursor or ten consecutive empty cursor-bearing pages stops the walk.
func (c *CostEventSourceClient) IterateCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) *RecordIterator[*pbc.CostEvent] {
	if req == nil {
		return failedRecordIterator[*pbc.CostEvent](ctx, errNilClientRequest)
	}
	cloned := proto.CloneOf(req)
	cloned.PageSize = applyDefaultPageSize(cloned.GetPageSize())
	return NewRecordIterator(ctx, cloned.GetCursor(), func(ctx context.Context, cursor string) (
		[]*pbc.CostEvent, string, error,
	) {
		cloned.Cursor = cursor
		resp, err := c.ListCostEvents(ctx, cloned)
		if err != nil {
			return nil, "", err
		}
		if resp == nil {
			return nil, "", errNilPageResponse
		}
		return resp.GetEvents(), resp.GetNextCursor(), nil
	})
}
