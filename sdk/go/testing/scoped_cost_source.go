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
	"math"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/currency"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidGetScopedCostRequest identifies an invalid scope or window.
	ErrInvalidGetScopedCostRequest = errors.New("invalid scoped cost request")
	// ErrInvalidGetScopedCostResponse identifies a mismatched echo or invalid forecast.
	ErrInvalidGetScopedCostResponse = errors.New("invalid scoped cost response")
	// ErrInvalidScopedCostRow identifies an invalid actual.
	ErrInvalidScopedCostRow = errors.New("invalid scoped cost row")
)

func validCostScope(s *pbc.CostScope) bool {
	if strings.TrimSpace(s.GetProvider()) == "" {
		return false
	}
	found := false
	for _, value := range []string{
		s.GetBillingAccountId(), s.GetSubAccountId(), s.GetServiceName(),
		s.GetRegionId(), s.GetWorkspaceId(), s.GetOrganizationId(),
	} {
		if value != "" {
			if strings.TrimSpace(value) == "" {
				return false
			}
			found = true
		}
	}
	return found
}

func sameCostScope(a, b *pbc.CostScope) bool {
	return a.GetProvider() == b.GetProvider() && a.GetBillingAccountId() == b.GetBillingAccountId() &&
		a.GetSubAccountId() == b.GetSubAccountId() && a.GetServiceName() == b.GetServiceName() &&
		a.GetRegionId() == b.GetRegionId() && a.GetWorkspaceId() == b.GetWorkspaceId() &&
		a.GetOrganizationId() == b.GetOrganizationId()
}

// ValidateGetScopedCostRequest checks provider, dimensions and the half-open window.
func ValidateGetScopedCostRequest(req *pbc.GetScopedCostRequest) error {
	if !validCostScope(req.GetScope()) {
		return newInvalidArgument(ErrInvalidGetScopedCostRequest, "provider and scope dimension required")
	}
	start, end := req.GetStart(), req.GetEnd()
	if !start.IsValid() || !end.IsValid() || !end.AsTime().After(start.AsTime()) {
		return newInvalidArgument(ErrInvalidGetScopedCostRequest, "invalid window")
	}
	return nil
}

func validScopedAmount(v float64) bool { return v >= 0 && !math.IsInf(v, 1) }

// ValidateScopedCostRow checks a standalone upstream actual.
func ValidateScopedCostRow(row *pbc.ScopedCostRow) error {
	if !validCostScope(row.GetScope()) || !validScopedAmount(row.GetBilledCost()) ||
		!currency.IsValid(row.GetBillingCurrency()) {
		return newInvalidArgument(ErrInvalidScopedCostRow, "invalid scope, billed cost or currency")
	}
	if row.GetProvenance() == 0 || !IsValidCostProvenance(row.GetProvenance()) {
		return newInvalidArgument(ErrInvalidScopedCostRow, "expected billed or estimated provenance")
	}
	return ValidateUnitEconomics(row)
}

func validScopedForecast(req *pbc.GetScopedCostRequest, f *pbc.ScopedCostForecast) bool {
	if !f.GetStart().IsValid() || !currency.IsValid(f.GetCurrency()) || strings.TrimSpace(f.GetMethod()) == "" {
		return false
	}
	start := f.GetStart().AsTime()
	if start.Before(req.GetStart().AsTime()) || !start.Before(req.GetEnd().AsTime()) {
		return false
	}
	point := f.GetPoint()
	return validScopedAmount(point) &&
		(f.Lower == nil || (validScopedAmount(f.GetLower()) && f.GetLower() <= point)) &&
		(f.Upper == nil || (validScopedAmount(f.GetUpper()) && f.GetUpper() >= point))
}

func sameScopedTime(a, b *timestamppb.Timestamp) bool {
	return b != nil && a.GetSeconds() == b.GetSeconds() && a.GetNanos() == b.GetNanos()
}

// ValidateGetScopedCostResponse checks the requested scope on every row without calculating totals.
func ValidateGetScopedCostResponse(req *pbc.GetScopedCostRequest, resp *pbc.GetScopedCostResponse) error {
	if err := ValidateGetScopedCostRequest(req); err != nil {
		return err
	}
	if !sameCostScope(req.GetScope(), resp.GetScope()) || !sameScopedTime(req.GetStart(), resp.GetStart()) ||
		!sameScopedTime(req.GetEnd(), resp.GetEnd()) {
		return newInvalidArgument(ErrInvalidGetScopedCostResponse, "scope or window differs from request")
	}
	for i, row := range resp.GetRows() {
		if !sameCostScope(req.GetScope(), row.GetScope()) {
			return newInvalidArgument(ErrInvalidGetScopedCostResponse, "rows[%d] outside scope", i)
		}
		if err := ValidateScopedCostRow(row); err != nil {
			return invalidRecord(ErrInvalidGetScopedCostResponse, "rows", i, err)
		}
	}
	if f := resp.GetForecast(); f != nil && !validScopedForecast(req, f) {
		return newInvalidArgument(ErrInvalidGetScopedCostResponse, "invalid forecast")
	}
	return nil
}

// MockScopedCostSource returns copies of matching rows and an optional fixed forecast for the test window.
type MockScopedCostSource struct {
	Rows     []*pbc.ScopedCostRow
	Forecast *pbc.ScopedCostForecast
}

// GetScopedCost echoes the scope and window even when there are no matching actuals.
func (m *MockScopedCostSource) GetScopedCost(
	_ context.Context,
	req *pbc.GetScopedCostRequest,
) (*pbc.GetScopedCostResponse, error) {
	if err := ValidateGetScopedCostRequest(req); err != nil {
		return nil, err
	}
	resp := &pbc.GetScopedCostResponse{
		Scope:    proto.CloneOf(req.GetScope()),
		Start:    proto.CloneOf(req.GetStart()),
		End:      proto.CloneOf(req.GetEnd()),
		Forecast: proto.CloneOf(m.Forecast),
	}
	for _, row := range m.Rows {
		if sameCostScope(req.GetScope(), row.GetScope()) {
			resp.Rows = append(resp.Rows, proto.CloneOf(row))
		}
	}
	return resp, nil
}
