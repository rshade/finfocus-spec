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
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MockLicenseEntitlementSource is the reference producer for
// LicenseEntitlementSourceService.GetLicenseEntitlements. It serves a fixed set of
// entitlements in key order, filtered by the request's publisher, product, and
// edition, and paged. It passes RunLicenseEntitlementConformance. It is safe for
// concurrent use.
//
// It is a separate type rather than a MockPlugin method, so MockPlugin's inferred
// capabilities and served services do not change. The as_of time is validated and
// otherwise ignored: the mock keeps no history.
type MockLicenseEntitlementSource struct {
	entitlements []*pbc.LicenseEntitlement
}

// NewMockLicenseEntitlementSource returns a source serving deep copies of
// entitlements, sorted by their unique key. It returns an error, and no source, if
// any entitlement fails ValidateLicenseEntitlement or two share a key, so the
// source never serves data that fails the SDK's own validators.
func NewMockLicenseEntitlementSource(
	entitlements []*pbc.LicenseEntitlement,
) (*MockLicenseEntitlementSource, error) {
	seen := make(map[licenseEntitlementKey]int, len(entitlements))
	copies := make([]*pbc.LicenseEntitlement, 0, len(entitlements))
	for i, e := range entitlements {
		if err := ValidateLicenseEntitlement(e); err != nil {
			return nil, fmt.Errorf("entitlements[%d]: %w", i, err)
		}
		key := licenseEntitlementIdentity(e)
		if first, dup := seen[key]; dup {
			return nil, fmt.Errorf("entitlements[%d]: duplicates the key of entitlements[%d]", i, first)
		}
		seen[key] = i
		copies = append(copies, proto.CloneOf(e))
	}
	slices.SortFunc(copies, compareLicenseEntitlements)
	return &MockLicenseEntitlementSource{entitlements: copies}, nil
}

// GetLicenseEntitlements validates req with ValidateGetLicenseEntitlementsRequest,
// keeps the entitlements that match its filters, and returns the requested page
// (PaginateLicenseEntitlements) with the matching total. Returned records are
// copies. Invalid requests and tokens issued for other filters or page sizes fail
// with codes.InvalidArgument.
func (m *MockLicenseEntitlementSource) GetLicenseEntitlements(
	_ context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	if err := ValidateGetLicenseEntitlementsRequest(req); err != nil {
		return nil, err
	}
	matching := make([]*pbc.LicenseEntitlement, 0, len(m.entitlements))
	for _, e := range m.entitlements {
		if LicenseEntitlementMatchesFilter(e, req) {
			matching = append(matching, e)
		}
	}
	page, next, total, err := PaginateLicenseEntitlements(matching, req)
	if err != nil {
		return nil, err
	}
	out := make([]*pbc.LicenseEntitlement, len(page))
	for i, e := range page {
		out[i] = proto.CloneOf(e)
	}
	return &pbc.GetLicenseEntitlementsResponse{Entitlements: out, NextPageToken: next, TotalCount: total}, nil
}
