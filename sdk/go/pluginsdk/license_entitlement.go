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

	"connectrpc.com/connect"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

var (
	// ErrInvalidLicenseEntitlement is wrapped by every ValidateLicenseEntitlement failure.
	ErrInvalidLicenseEntitlement = plugintesting.ErrInvalidLicenseEntitlement
	// ErrInvalidGetLicenseEntitlementsRequest is wrapped by every invalid entitlements request
	// and by a page token that does not match the request's filters and page size.
	ErrInvalidGetLicenseEntitlementsRequest = plugintesting.ErrInvalidGetLicenseEntitlementsRequest
	// ErrInvalidGetLicenseEntitlementsResponse is wrapped by every invalid entitlements response.
	ErrInvalidGetLicenseEntitlementsResponse = plugintesting.ErrInvalidGetLicenseEntitlementsResponse
)

// ValidateLicenseEntitlement is identical to the sdk/go/testing function of the same
// name. It checks one record: the required publisher and product, the known metric,
// and finite, non-negative quantities.
func ValidateLicenseEntitlement(e *pbc.LicenseEntitlement) error {
	return plugintesting.ValidateLicenseEntitlement(e)
}

// ValidateGetLicenseEntitlementsRequest is identical to the sdk/go/testing function
// of the same name. Providers call it first and return its error directly.
func ValidateGetLicenseEntitlementsRequest(req *pbc.GetLicenseEntitlementsRequest) error {
	return plugintesting.ValidateGetLicenseEntitlementsRequest(req)
}

// ValidateGetLicenseEntitlementsResponse is identical to the sdk/go/testing function
// of the same name. Hosts call it on every page before using it.
func ValidateGetLicenseEntitlementsResponse(
	req *pbc.GetLicenseEntitlementsRequest, resp *pbc.GetLicenseEntitlementsResponse,
) error {
	return plugintesting.ValidateGetLicenseEntitlementsResponse(req, resp)
}

// PaginateLicenseEntitlements is identical to the sdk/go/testing function of the same
// name. Providers pass it an already filtered, stably ordered list.
func PaginateLicenseEntitlements(
	list []*pbc.LicenseEntitlement, req *pbc.GetLicenseEntitlementsRequest,
) ([]*pbc.LicenseEntitlement, string, int32, error) {
	return plugintesting.PaginateLicenseEntitlements(list, req)
}

// CheckLicenseEntitlementArithmetic is identical to the sdk/go/testing function of
// the same name. It is an opt-in warning, never a validation failure.
func CheckLicenseEntitlementArithmetic(e *pbc.LicenseEntitlement) []string {
	return plugintesting.CheckLicenseEntitlementArithmetic(e)
}

// licenseEntitlementGRPCServer adapts a LicenseEntitlementProvider to the generated
// gRPC server interface, so plugins need not embed the Unimplemented server.
type licenseEntitlementGRPCServer struct {
	pbc.UnimplementedLicenseEntitlementSourceServiceServer

	provider LicenseEntitlementProvider
}

func (s *licenseEntitlementGRPCServer) GetLicenseEntitlements(
	ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	return s.provider.GetLicenseEntitlements(ctx, req)
}

// licenseEntitlementConnectHandler adapts a LicenseEntitlementProvider to the
// generated Connect handler interface, preserving gRPC status codes via toConnectError.
type licenseEntitlementConnectHandler struct {
	provider LicenseEntitlementProvider
}

func (h *licenseEntitlementConnectHandler) GetLicenseEntitlements(
	ctx context.Context, req *connect.Request[pbc.GetLicenseEntitlementsRequest],
) (*connect.Response[pbc.GetLicenseEntitlementsResponse], error) {
	resp, err := h.provider.GetLicenseEntitlements(ctx, req.Msg)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(resp), nil
}
