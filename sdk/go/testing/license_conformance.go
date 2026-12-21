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

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// LicenseEntitlementSourceServer is satisfied by any type with a
// GetLicenseEntitlements method, including pluginsdk.LicenseEntitlementProvider
// plugins and MockLicenseEntitlementSource.
type LicenseEntitlementSourceServer interface {
	GetLicenseEntitlements(ctx context.Context, req *pbc.GetLicenseEntitlementsRequest) (
		*pbc.GetLicenseEntitlementsResponse, error)
}

const (
	licenseConformanceNoProduct = "conformance-no-such-product"
	licenseConformancePageSize  = 2
)

type licenseEntitlementSourceAdapter struct {
	pbc.UnimplementedLicenseEntitlementSourceServiceServer

	impl LicenseEntitlementSourceServer
}

func (a *licenseEntitlementSourceAdapter) GetLicenseEntitlements(
	ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	return a.impl.GetLicenseEntitlements(ctx, req)
}

// LicenseEntitlementSourceHarness serves a LicenseEntitlementSourceServer as
// LicenseEntitlementSourceService over an in-memory bufconn.
type LicenseEntitlementSourceHarness struct {
	bufconnHarness[pbc.LicenseEntitlementSourceServiceClient]
}

// NewLicenseEntitlementSourceHarness creates a harness serving impl as
// LicenseEntitlementSourceService.
func NewLicenseEntitlementSourceHarness(impl LicenseEntitlementSourceServer) *LicenseEntitlementSourceHarness {
	return &LicenseEntitlementSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterLicenseEntitlementSourceServiceServer(s, &licenseEntitlementSourceAdapter{impl: impl})
	}, pbc.NewLicenseEntitlementSourceServiceClient)}
}

// Client returns the LicenseEntitlementSourceService client; call Start first.
func (h *LicenseEntitlementSourceHarness) Client() pbc.LicenseEntitlementSourceServiceClient {
	return h.client
}

// RunLicenseEntitlementConformance serves impl over a LicenseEntitlementSourceHarness
// and runs the source scenarios as subtests. The scenarios check the source's
// answers, not its data: a full walk returns each key once with an exact total,
// page size does not change the order, a product filter narrows the walk to exactly
// the matching records, a filter that matches nothing is an empty page, a negative
// page size and a malformed token are InvalidArgument, and a token issued for one
// filter is rejected under another. They pass for a source that holds no records.
func RunLicenseEntitlementConformance(t *testing.T, impl LicenseEntitlementSourceServer) {
	t.Helper()
	harness := NewLicenseEntitlementSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()

	runLicenseEntitlementScenariosWithClient(t, harness.Client())
}

// RunLicenseEntitlementConformanceWithConnContext runs the license entitlement contract
// scenarios over an existing gRPC client connection without requiring *testing.T.
// It returns ErrNilConnection when conn is nil and the context error when ctx is
// already done; check failures are recorded in the result.
func RunLicenseEntitlementConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	client := pbc.NewLicenseEntitlementSourceServiceClient(conn)
	scenarios := licenseEntitlementScenarios(client)
	return runOptionalScenarios(ctx, TestCategory("license_entitlement"), commitmentScenarioTimeout, scenarios)
}

// RunLicenseEntitlementConformanceWithConn runs the license entitlement contract
// scenarios over an existing gRPC client connection.
func RunLicenseEntitlementConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunLicenseEntitlementConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func licenseEntitlementScenarios(client pbc.LicenseEntitlementSourceServiceClient) []optionalScenario {
	const method = "GetLicenseEntitlements"
	return []optionalScenario{
		{nameFullWalk, method, func(ctx context.Context) error {
			return runLicenseFullWalk(ctx, client)
		}},
		{nameStableOrder, method, func(ctx context.Context) error {
			return runLicenseStableOrder(ctx, client)
		}},
		{"filter_narrows", method, func(ctx context.Context) error {
			return runLicenseFilterNarrows(ctx, client)
		}},
		{"empty_filter_result", method, func(ctx context.Context) error {
			return runLicenseEmptyResult(ctx, client)
		}},
		{nameNegativePageSize, method, func(ctx context.Context) error {
			return runLicenseNegativePageSize(ctx, client)
		}},
		{nameMalformedPage, method, func(ctx context.Context) error {
			return runLicenseMalformedToken(ctx, client)
		}},
		{"token_other_filter", method, func(ctx context.Context) error {
			return runLicenseTokenOtherFilter(ctx, client)
		}},
	}
}

func runLicenseEntitlementScenariosWithClient(
	t *testing.T, client pbc.LicenseEntitlementSourceServiceClient,
) {
	t.Helper()
	for _, sc := range licenseEntitlementScenarios(client) {
		t.Run(sc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), commitmentScenarioTimeout)
			defer cancel()
			if err := sc.run(ctx); err != nil {
				t.Error(err)
			}
		})
	}
}

// walkLicenseEntitlements pages through every entitlement matching filter and
// returns the key walk and the records in the order served. It validates every page
// against the request that produced it.
func walkLicenseEntitlements(
	ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient,
	filter *pbc.GetLicenseEntitlementsRequest,
) (keyedWalk, []*pbc.LicenseEntitlement, error) {
	walk := keyedWalk{seen: make(map[string]int)}
	var records []*pbc.LicenseEntitlement
	req := proto.CloneOf(filter)
	for page := range maxCommitmentWalkPages {
		resp, err := client.GetLicenseEntitlements(ctx, req)
		if err != nil {
			return walk, records, fmt.Errorf("page %d: %w", page, err)
		}
		if err = ValidateGetLicenseEntitlementsResponse(req, resp); err != nil {
			return walk, records, fmt.Errorf("page %d: %w", page, err)
		}
		keys := make([]string, len(resp.GetEntitlements()))
		for i, e := range resp.GetEntitlements() {
			keys[i] = licenseEntitlementKeyText(e)
		}
		records = append(records, resp.GetEntitlements()...)
		if err = walk.add(page, resp.GetTotalCount(), keys, resp.GetNextPageToken()); err != nil {
			return walk, records, err
		}
		if resp.GetNextPageToken() == "" {
			return walk, records, nil
		}
		req.PageToken = resp.GetNextPageToken()
	}
	return walk, records, fmt.Errorf("walk did not end within %d pages", maxCommitmentWalkPages)
}

func licenseEntitlementKeyText(e *pbc.LicenseEntitlement) string {
	return fmt.Sprintf("%q/%q/%q/%d/%q",
		e.GetPublisher(), e.GetProduct(), e.GetEdition(), e.GetMetric(), e.GetAgreementId())
}

func runLicenseFullWalk(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	walk, _, err := walkLicenseEntitlements(
		ctx,
		client,
		&pbc.GetLicenseEntitlementsRequest{PageSize: licenseConformancePageSize},
	)
	if err != nil {
		return err
	}
	if len(walk.keys) != int(walk.total) {
		return fmt.Errorf("the walk returned %d entitlements but total_count is %d", len(walk.keys), walk.total)
	}
	return nil
}

func runLicenseStableOrder(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	small, _, err := walkLicenseEntitlements(ctx, client, &pbc.GetLicenseEntitlementsRequest{PageSize: 1})
	if err != nil {
		return err
	}
	large, _, err := walkLicenseEntitlements(
		ctx,
		client,
		&pbc.GetLicenseEntitlementsRequest{PageSize: licenseConformancePageSize},
	)
	if err != nil {
		return err
	}
	if !slices.Equal(small.keys, large.keys) {
		return errors.New("page size changed the order of the walk")
	}
	return nil
}

func runLicenseFilterNarrows(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	_, all, err := walkLicenseEntitlements(ctx, client, &pbc.GetLicenseEntitlementsRequest{})
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return nil
	}
	product := all[0].GetProduct()
	expected := 0
	for _, e := range all {
		if LicenseEntitlementMatchesFilter(e, &pbc.GetLicenseEntitlementsRequest{Product: product}) {
			expected++
		}
	}
	filtered, _, err := walkLicenseEntitlements(ctx, client,
		&pbc.GetLicenseEntitlementsRequest{Product: product, PageSize: 1})
	if err != nil {
		return err
	}
	if len(filtered.keys) != expected || int(filtered.total) != expected {
		return fmt.Errorf("product %q filter returned %d entitlements with total_count %d; want %d",
			product, len(filtered.keys), filtered.total, expected)
	}
	return nil
}

func runLicenseEmptyResult(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	resp, err := client.GetLicenseEntitlements(ctx, &pbc.GetLicenseEntitlementsRequest{
		Product: licenseConformanceNoProduct,
	})
	if err != nil {
		return fmt.Errorf("a filter that matches nothing failed the call: %w", err)
	}
	if len(resp.GetEntitlements()) != 0 || resp.GetTotalCount() != 0 {
		return fmt.Errorf("a filter that matches nothing returned %d entitlements with total_count %d",
			len(resp.GetEntitlements()), resp.GetTotalCount())
	}
	return nil
}

func runLicenseNegativePageSize(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	_, err := client.GetLicenseEntitlements(ctx, &pbc.GetLicenseEntitlementsRequest{PageSize: -1})
	return wantInvalidArgument(err, "a negative page_size")
}

func runLicenseMalformedToken(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	_, err := client.GetLicenseEntitlements(ctx, &pbc.GetLicenseEntitlementsRequest{PageToken: malformedPageToken})
	return wantInvalidArgument(err, "a malformed page_token")
}

func runLicenseTokenOtherFilter(ctx context.Context, client pbc.LicenseEntitlementSourceServiceClient) error {
	first, err := client.GetLicenseEntitlements(ctx, &pbc.GetLicenseEntitlementsRequest{PageSize: 1})
	if err != nil {
		return err
	}
	if first.GetNextPageToken() == "" {
		return nil
	}
	req := &pbc.GetLicenseEntitlementsRequest{
		Product: licenseConformanceNoProduct, PageSize: 1, PageToken: first.GetNextPageToken(),
	}
	_, err = client.GetLicenseEntitlements(ctx, req)
	return wantInvalidArgument(err, "a page_token issued for another filter")
}
