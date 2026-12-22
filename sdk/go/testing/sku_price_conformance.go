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
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// SkuPriceServer serves a price list independently of other datasets.
type SkuPriceServer interface {
	GetSkuPrices(context.Context, *pbc.GetSkuPricesRequest) (*pbc.GetSkuPricesResponse, error)
}
type skuAdapter struct {
	pbc.UnimplementedSupplementalDatasetServiceServer

	impl SkuPriceServer
}

func (a *skuAdapter) GetSkuPrices(
	ctx context.Context,
	req *pbc.GetSkuPricesRequest,
) (*pbc.GetSkuPricesResponse, error) {
	return a.impl.GetSkuPrices(ctx, req)
}

// RunSkuPriceConformance checks stable order, scoped windows and invalid requests.
func RunSkuPriceConformance(t *testing.T, impl SkuPriceServer) {
	t.Helper()
	h := newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterSupplementalDatasetServiceServer(s, &skuAdapter{impl: impl})
	}, pbc.NewSupplementalDatasetServiceClient)
	h.Start(t)
	defer h.Stop()
	runDatasetScenarios(t, func(ctx context.Context, name string) error { return runSkuScenario(ctx, h.client, name) })
}

// RunSkuPriceConformanceWithConnContext checks a live catalog.
func RunSkuPriceConformanceWithConnContext(
	ctx context.Context,
	conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	client := pbc.NewSupplementalDatasetServiceClient(conn)
	var scenarios []optionalScenario
	for _, name := range invoiceDatasetScenarioNames() {
		scenarios = append(
			scenarios,
			optionalScenario{
				name:   name,
				method: "GetSkuPrices",
				run:    func(c context.Context) error { return runSkuScenario(c, client, name) },
			},
		)
	}
	return runOptionalScenarios(ctx, TestCategory("sku_prices"), commitmentScenarioTimeout, scenarios)
}

// RunSkuPriceConformanceWithConn reports live catalog failures to t.
func RunSkuPriceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	result, err := RunSkuPriceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, result, err)
}

func runSkuScenario(ctx context.Context, client pbc.SupplementalDatasetServiceClient, name string) error {
	req := &pbc.GetSkuPricesRequest{PageSize: MaxPageSize}
	switch name {
	case nameFullWalk:
		_, err := walkSkuPrices(ctx, client, req)
		return err
	case nameStableOrder:
		first, err := walkSkuPrices(ctx, client, req)
		if err != nil {
			return err
		}
		second, err := walkSkuPrices(ctx, client, req)
		if err != nil {
			return err
		}
		if !slices.Equal(first, second) {
			return errors.New("SKU price order changed")
		}
	case nameWindowFilter:
		for _, w := range conformanceWindows() {
			req.Start, req.End = timestamppb.New(w[0]), timestamppb.New(w[1])
			if _, err := walkSkuPrices(ctx, client, req); err != nil {
				return err
			}
		}
	default:
		return rejectSkuPriceRequest(ctx, client, name)
	}
	return nil
}

func walkSkuPrices(
	ctx context.Context,
	client pbc.SupplementalDatasetServiceClient,
	req *pbc.GetSkuPricesRequest,
) ([]string, error) {
	walk := keyedWalk{seen: make(map[string]int)}
	req.PageToken = ""
	for page := range maxCommitmentWalkPages {
		resp, err := client.GetSkuPrices(ctx, req)
		if err != nil {
			return nil, err
		}
		if err = ValidateGetSkuPricesResponse(req, resp); err != nil {
			return nil, err
		}
		keys := make([]string, len(resp.GetSkuPrices()))
		for i, row := range resp.GetSkuPrices() {
			keys[i] = fmt.Sprintf("%q/%q/%q", row.GetPartition(), row.GetServiceProviderName(), row.GetSkuPriceId())
		}
		req.PageToken = resp.GetNextPageToken()
		if err = walk.add(page, resp.GetTotalCount(), keys, req.GetPageToken()); err != nil {
			return nil, err
		}
		if req.GetPageToken() == "" {
			if len(walk.keys) != int(walk.total) {
				return nil, fmt.Errorf("expected %d SKU prices, got %d", walk.total, len(walk.keys))
			}
			return walk.keys, nil
		}
	}
	return nil, fmt.Errorf("exceeded %d pages", maxCommitmentWalkPages)
}
func rejectSkuPriceRequest(ctx context.Context, client pbc.SupplementalDatasetServiceClient, name string) error {
	start := conformanceWindowStart()
	var req *pbc.GetSkuPricesRequest
	switch name {
	case nameWindowOneBound:
		req = &pbc.GetSkuPricesRequest{Start: timestamppb.New(start)}
	case nameWindowInverted:
		req = &pbc.GetSkuPricesRequest{
			Start: timestamppb.New(start),
			End:   timestamppb.New(start.Add(-24 * time.Hour)),
		}
	case nameNegativePageSize:
		req = &pbc.GetSkuPricesRequest{PageSize: -1}
	default:
		req = &pbc.GetSkuPricesRequest{PageToken: malformedPageToken}
	}
	_, err := client.GetSkuPrices(ctx, req)
	return wantInvalidArgument(err, name)
}
