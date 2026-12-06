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
	"cmp"
	"errors"
	"fmt"
	"math"
	"strings"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// licenseArithmeticTolerance is the relative slack CheckLicenseEntitlementArithmetic
// allows for floating-point rounding before it reports a mismatch.
const licenseArithmeticTolerance = 1e-9

var (
	// ErrInvalidLicenseEntitlement is wrapped by every ValidateLicenseEntitlement failure.
	ErrInvalidLicenseEntitlement = errors.New("invalid license entitlement")
	// ErrInvalidGetLicenseEntitlementsRequest is wrapped by every
	// ValidateGetLicenseEntitlementsRequest and PaginateLicenseEntitlements failure.
	ErrInvalidGetLicenseEntitlementsRequest = errors.New("invalid get license entitlements request")
	// ErrInvalidGetLicenseEntitlementsResponse is wrapped by every
	// ValidateGetLicenseEntitlementsResponse failure.
	ErrInvalidGetLicenseEntitlementsResponse = errors.New("invalid get license entitlements response")
)

// ValidateLicenseEntitlement returns nil if e is a well-formed entitlement. The
// publisher and product are required; edition and agreement_id are optional. Each
// text field is at most maxLicenseHintBytes bytes. The metric must be a known
// value, and UNSPECIFIED is allowed. owned must be finite and non-negative, and
// consumed and available, when set, must be finite and non-negative. Unset
// consumed and available are unknown, not zero. The arithmetic between the
// quantities is not checked; see CheckLicenseEntitlementArithmetic.
//
// Failures wrap ErrInvalidLicenseEntitlement and carry codes.InvalidArgument. A
// valid entitlement allocates nothing.
func ValidateLicenseEntitlement(e *pbc.LicenseEntitlement) error {
	if err := licenseEntitlementProblem(e); err != nil {
		return newInvalidArgument(ErrInvalidLicenseEntitlement, "%v", err)
	}
	return nil
}

func licenseEntitlementProblem(e *pbc.LicenseEntitlement) error {
	if e == nil {
		return errors.New("entitlement is nil")
	}
	if e.GetPublisher() == "" {
		return errors.New("publisher is required")
	}
	if e.GetProduct() == "" {
		return errors.New("product is required")
	}
	if err := licenseTextProblem("publisher", e.GetPublisher()); err != nil {
		return err
	}
	if err := licenseTextProblem("product", e.GetProduct()); err != nil {
		return err
	}
	if err := licenseTextProblem("edition", e.GetEdition()); err != nil {
		return err
	}
	if err := licenseTextProblem("agreement_id", e.GetAgreementId()); err != nil {
		return err
	}
	if !isKnownLicenseMetric(e.GetMetric()) {
		return fmt.Errorf("metric must be a known license metric, got %d", int32(e.GetMetric()))
	}
	if err := quantityProblem("owned", e.GetOwned()); err != nil {
		return err
	}
	if e.Consumed != nil {
		if err := quantityProblem("consumed", e.GetConsumed()); err != nil {
			return err
		}
	}
	if e.Available != nil {
		return quantityProblem("available", e.GetAvailable())
	}
	return nil
}

func licenseTextProblem(name, value string) error {
	if len(value) > maxLicenseHintBytes {
		return fmt.Errorf("%s must be at most %d bytes, got %d", name, maxLicenseHintBytes, len(value))
	}
	return nil
}

func quantityProblem(name string, v float64) error {
	if !isFinite(v) {
		return fmt.Errorf("%s must be finite", name)
	}
	if v < 0 {
		return fmt.Errorf("%s must be non-negative", name)
	}
	return nil
}

func isKnownLicenseMetric(m pbc.LicenseMetric) bool {
	switch m {
	case pbc.LicenseMetric_LICENSE_METRIC_UNSPECIFIED,
		pbc.LicenseMetric_LICENSE_METRIC_CORE,
		pbc.LicenseMetric_LICENSE_METRIC_PROCESSOR,
		pbc.LicenseMetric_LICENSE_METRIC_USER,
		pbc.LicenseMetric_LICENSE_METRIC_DEVICE,
		pbc.LicenseMetric_LICENSE_METRIC_OTHER:
		return true
	default:
		return false
	}
}

// ValidateGetLicenseEntitlementsRequest returns nil if req is a well-formed
// request. A nil request is invalid. A negative page_size is invalid; 0 means the
// default and values above MaxPageSize are clamped. The publisher, product, and
// edition filters are each at most maxLicenseHintBytes bytes. An as_of that is set
// must be a valid timestamp; an unset as_of means now and is not read here. The
// page token is checked by PaginateLicenseEntitlements.
//
// Failures wrap ErrInvalidGetLicenseEntitlementsRequest and carry
// codes.InvalidArgument. A valid request allocates nothing.
func ValidateGetLicenseEntitlementsRequest(req *pbc.GetLicenseEntitlementsRequest) error {
	if req == nil {
		return validateDatasetRequest(ErrInvalidGetLicenseEntitlementsRequest, true, nil, nil, 0)
	}
	if err := validateDatasetRequest(
		ErrInvalidGetLicenseEntitlementsRequest, false, nil, nil, req.GetPageSize(),
	); err != nil {
		return err
	}
	filters := [...]struct {
		name, value string
	}{
		{"publisher", req.GetPublisher()},
		{"product", req.GetProduct()},
		{"edition", req.GetEdition()},
	}
	for _, f := range filters {
		if len(f.value) > maxLicenseHintBytes {
			return newInvalidArgument(ErrInvalidGetLicenseEntitlementsRequest,
				"%s filter must be at most %d bytes, got %d", f.name, maxLicenseHintBytes, len(f.value))
		}
	}
	if asOf := req.GetAsOf(); asOf != nil {
		if err := asOf.CheckValid(); err != nil {
			return newInvalidArgument(ErrInvalidGetLicenseEntitlementsRequest, "as_of: %v", err)
		}
	}
	return nil
}

// LicenseEntitlementMatchesFilter reports whether e satisfies the publisher,
// product, and edition filters of req. An empty filter matches any value, and
// filters compare case-insensitively (strings.EqualFold). A nil entitlement never matches.
// It does not allocate.
func LicenseEntitlementMatchesFilter(e *pbc.LicenseEntitlement, req *pbc.GetLicenseEntitlementsRequest) bool {
	if e == nil {
		return false
	}
	return matchesFilter(req.GetPublisher(), e.GetPublisher()) &&
		matchesFilter(req.GetProduct(), e.GetProduct()) &&
		matchesFilter(req.GetEdition(), e.GetEdition())
}

func matchesFilter(filter, value string) bool {
	return filter == "" || strings.EqualFold(filter, value)
}

// PaginateLicenseEntitlements returns one page of an already filtered, stably
// ordered list, the token for the next page (empty on the last page), and the
// total count. The page size and token rules match PaginateContractCommitments,
// except that the token is scoped: it names the request's publisher, product,
// edition, and effective page size, and a token issued for other values is
// rejected. An unset as_of does not enter the scope, so a walk survives the clock
// moving between pages.
//
// Failures wrap ErrInvalidGetLicenseEntitlementsRequest and carry
// codes.InvalidArgument.
func PaginateLicenseEntitlements(
	list []*pbc.LicenseEntitlement, req *pbc.GetLicenseEntitlementsRequest,
) ([]*pbc.LicenseEntitlement, string, int32, error) {
	return paginateScopedRecords(list, req.GetPageSize(), req.GetPageToken(), licenseEntitlementScope(req),
		ErrInvalidGetLicenseEntitlementsRequest)
}

// licenseEntitlementScope names the request values a page token is bound to. %q
// quotes each filter, so no two requests share a scope by splitting fields
// differently.
func licenseEntitlementScope(req *pbc.GetLicenseEntitlementsRequest) string {
	return fmt.Sprintf("%d %q %q %q",
		effectiveDatasetPageSize(req.GetPageSize()), req.GetPublisher(), req.GetProduct(), req.GetEdition())
}

// ValidateGetLicenseEntitlementsResponse returns nil if resp is a valid answer to
// req. Each entitlement passes ValidateLicenseEntitlement and matches the
// request's filters (LicenseEntitlementMatchesFilter). The page holds no more
// records than the effective page size. The key (publisher, product, edition,
// metric, agreement_id) is unique within the page, and total_count is not
// negative and not less than the page length. A nil req is treated as an empty
// request. Arithmetic between quantities is not checked.
//
// Failures wrap ErrInvalidGetLicenseEntitlementsResponse, name the offending
// entitlements[i], and carry codes.InvalidArgument. A valid page of up to 64
// records allocates nothing; larger pages use one map for the duplicate check.
func ValidateGetLicenseEntitlementsResponse(
	req *pbc.GetLicenseEntitlementsRequest, resp *pbc.GetLicenseEntitlementsResponse,
) error {
	var list []*pbc.LicenseEntitlement
	var total int32
	if resp != nil {
		list = resp.GetEntitlements()
		total = resp.GetTotalCount()
	}
	return validatePagedResponse(resp == nil, len(list), req.GetPageSize(), "entitlements",
		ErrInvalidGetLicenseEntitlementsResponse, total,
		func(i int) error { return validateResponseEntitlement(i, list[i], req) },
		func() error { return checkDuplicateLicenseEntitlements(list) },
	)
}

func validateResponseEntitlement(i int, e *pbc.LicenseEntitlement, req *pbc.GetLicenseEntitlementsRequest) error {
	if e == nil {
		return newInvalidArgument(ErrInvalidGetLicenseEntitlementsResponse, "entitlements[%d]: record is nil", i)
	}
	if err := ValidateLicenseEntitlement(e); err != nil {
		return invalidRecord(ErrInvalidGetLicenseEntitlementsResponse, "entitlements", i, err)
	}
	if !LicenseEntitlementMatchesFilter(e, req) {
		return newInvalidArgument(ErrInvalidGetLicenseEntitlementsResponse,
			"entitlements[%d]: record (publisher %q, product %q, edition %q) does not match the requested filters",
			i, e.GetPublisher(), e.GetProduct(), e.GetEdition())
	}
	return nil
}

// licenseEntitlementKey is the unique key of a license entitlement.
type licenseEntitlementKey struct {
	publisher   string
	product     string
	edition     string
	metric      pbc.LicenseMetric
	agreementID string
}

func licenseEntitlementIdentity(e *pbc.LicenseEntitlement) licenseEntitlementKey {
	return licenseEntitlementKey{
		publisher:   e.GetPublisher(),
		product:     e.GetProduct(),
		edition:     e.GetEdition(),
		metric:      e.GetMetric(),
		agreementID: e.GetAgreementId(),
	}
}

func checkDuplicateLicenseEntitlements(list []*pbc.LicenseEntitlement) error {
	if i, first, dup := findDuplicate(list, licenseEntitlementIdentity); dup {
		return newInvalidArgument(
			ErrInvalidGetLicenseEntitlementsResponse,
			"entitlements[%d]: duplicates the publisher, product, edition, metric, and agreement_id of entitlements[%d]",
			i,
			first,
		)
	}
	return nil
}

// compareLicenseEntitlements orders entitlements by their unique key, which is the
// order a source serves them in.
func compareLicenseEntitlements(a, b *pbc.LicenseEntitlement) int {
	return cmp.Or(
		cmp.Compare(a.GetPublisher(), b.GetPublisher()),
		cmp.Compare(a.GetProduct(), b.GetProduct()),
		cmp.Compare(a.GetEdition(), b.GetEdition()),
		cmp.Compare(a.GetMetric(), b.GetMetric()),
		cmp.Compare(a.GetAgreementId(), b.GetAgreementId()),
	)
}

// CheckLicenseEntitlementArithmetic returns a warning when both consumed and
// available are set and available differs from owned minus consumed beyond a
// floating-point tolerance. It is opt-in: a source may reserve or overallocate, so
// the validators never call it. A nil entitlement, or one with either quantity
// unset, returns nil.
func CheckLicenseEntitlementArithmetic(e *pbc.LicenseEntitlement) []string {
	if e == nil || e.Consumed == nil || e.Available == nil {
		return nil
	}
	expected := e.GetOwned() - e.GetConsumed()
	slack := licenseArithmeticTolerance * math.Max(1, math.Abs(e.GetOwned()))
	if math.Abs(e.GetAvailable()-expected) <= slack {
		return nil
	}
	return []string{fmt.Sprintf(
		"available %g differs from owned %g minus consumed %g (%g)",
		e.GetAvailable(), e.GetOwned(), e.GetConsumed(), expected,
	)}
}
