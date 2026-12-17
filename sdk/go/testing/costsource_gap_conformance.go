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
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// disposableRecommendationID is not an id the plugin returned. History reads it.
	disposableRecommendationID = "conformance-disposable"
	// conformanceSourceType is not a vendor resource type.
	conformanceSourceType = "conformance_instance"
	// carbonEmissionsUnit is the only unit a carbon record may carry.
	carbonEmissionsUnit = "gCO2e"
)

func costSourceGapTests() []ConformanceSuiteTest {
	return []ConformanceSuiteTest{
		{
			Name:        "RPCCorrectness_DryRun",
			Description: "Validates DryRun field-mapping statuses for the sample resource",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc:    withCapability(pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN, testDryRun),
		},
		{
			Name:        "RPCCorrectness_BatchCost",
			Description: "Validates BatchCost returns one result per resource for an estimate",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc:    testBatchCost,
		},
		{
			Name:        "RPCCorrectness_ResolveResourceTypes",
			Description: "Validates ResolveResourceTypes mappings stay inside the requested types",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc:    testResolveResourceTypes,
		},
		{
			Name:        "RPCCorrectness_GetCarbonEmissions",
			Description: "Validates historical carbon records are explicit gCO2e aggregates",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc: withCapability(
				pbc.PluginCapability_PLUGIN_CAPABILITY_HISTORICAL_CARBON, testGetCarbonEmissions,
			),
		},
		{
			Name:        "RPCCorrectness_DismissRecommendation",
			Description: "Validates DismissRecommendation for a disposable recommendation id",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc: withCapability(
				pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS, testDismissRecommendation,
			),
		},
		{
			Name:        "RPCCorrectness_GetRecommendationHistory",
			Description: "Validates GetRecommendationHistory for a disposable recommendation id",
			Category:    CategoryRPCCorrectness,
			MinLevel:    ConformanceLevelStandard,
			TestFunc: withCapability(
				pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY, testGetRecommendationHistory,
			),
		},
	}
}

func gapCallContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
}

func gapResult(method string, start time.Time, err error, details string) TestResult {
	result := TestResult{
		Method: method, Category: CategoryRPCCorrectness, Duration: time.Since(start), Details: details,
	}
	if err != nil {
		result.Error = err
		return result
	}
	result.Success = true
	return result
}

// optionalUnimplemented reports whether err settled the check. Unimplemented passes
// only when the capability is not declared, including a legacy empty list.
func optionalUnimplemented(
	h *TestHarness, err error, capability pbc.PluginCapability, method string, start time.Time,
) (TestResult, bool) {
	if status.Code(err) != codes.Unimplemented {
		return TestResult{}, false
	}
	if h.capabilities.declares(capability) {
		return gapResult(method, start,
			fmt.Errorf("declared %s but %s returned Unimplemented", capability, method),
			"Declared capability returned Unimplemented"), true
	}
	return gapResult(method, start, nil, "Undeclared capability returned Unimplemented"), true
}

func profileErr(h *TestHarness, method string) (TestResult, bool) {
	h.discoverCapabilities()
	if h.capabilities.err == nil {
		return TestResult{}, false
	}
	return TestResult{
		Method: method, Category: CategoryRPCCorrectness, Error: h.capabilities.err,
		Details: detailsCapabilityDiscoveryFailed,
	}, true
}

func testDryRun(h *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := gapCallContext()
	defer cancel()
	resp, err := h.Client().DryRun(ctx, &pbc.DryRunRequest{Resource: h.SampleResource()})
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN, MethodDryRun, start,
		); done {
			return result
		}
		return gapResult(MethodDryRun, start, err, "DryRun failed")
	}
	if vErr := validateDryRunResponse(resp); vErr != nil {
		return gapResult(MethodDryRun, start, vErr, "DryRun response is invalid")
	}
	return gapResult(MethodDryRun, start, nil, "DryRun field mappings are defined")
}

func validateDryRunResponse(resp *pbc.DryRunResponse) error {
	if resp == nil {
		return errors.New("dry run response is nil")
	}
	for i, mapping := range resp.GetFieldMappings() {
		if mapping == nil {
			return fmt.Errorf("field_mappings[%d] is nil", i)
		}
		support := mapping.GetSupportStatus()
		if support < pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_UNSPECIFIED ||
			support > pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_DYNAMIC {
			return fmt.Errorf("field_mappings[%d] support_status %d is undefined", i, support)
		}
	}
	return nil
}

func testBatchCost(h *TestHarness) TestResult {
	start := time.Now()
	if result, done := profileErr(h, MethodBatchCost); done {
		return result
	}
	ctx, cancel := gapCallContext()
	defer cancel()
	resource := h.SampleResource()
	resp, err := h.Client().BatchCost(ctx, &pbc.BatchCostRequest{
		Resources: []*pbc.ResourceDescriptor{resource},
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
	})
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_BATCH_COST, MethodBatchCost, start,
		); done {
			return result
		}
		return gapResult(MethodBatchCost, start, err, "BatchCost failed")
	}
	if vErr := validateBatchCostResponse(resp, 1); vErr != nil {
		return gapResult(MethodBatchCost, start, vErr, "BatchCost response is invalid")
	}
	return gapResult(MethodBatchCost, start, nil, "BatchCost returned one result")
}

func validateBatchCostResponse(resp *pbc.BatchCostResponse, want int) error {
	if resp == nil {
		return errors.New("batch cost response is nil")
	}
	if len(resp.GetResults()) != want {
		return fmt.Errorf("batch cost returned %d results, want %d", len(resp.GetResults()), want)
	}
	for i, result := range resp.GetResults() {
		if result == nil {
			return fmt.Errorf("results[%d] is nil", i)
		}
		if result.GetError() != nil && result.GetError().GetCode() == 0 {
			return fmt.Errorf("results[%d] error code is 0", i)
		}
	}
	return nil
}

func testResolveResourceTypes(h *TestHarness) TestResult {
	start := time.Now()
	if result, done := profileErr(h, MethodResolveResourceTypes); done {
		return result
	}
	ctx, cancel := gapCallContext()
	defer cancel()
	requested := []string{conformanceSourceType}
	resp, err := h.Client().ResolveResourceTypes(ctx, &pbc.ResolveResourceTypesRequest{
		SourceFormat: pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM,
		SourceTypes:  requested,
	})
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES,
			MethodResolveResourceTypes, start,
		); done {
			return result
		}
		return gapResult(MethodResolveResourceTypes, start, err, "ResolveResourceTypes failed")
	}
	if vErr := validateResolveResponse(resp, requested); vErr != nil {
		return gapResult(MethodResolveResourceTypes, start, vErr, "ResolveResourceTypes response is invalid")
	}
	return gapResult(MethodResolveResourceTypes, start, nil, "ResolveResourceTypes mappings are inside the request")
}

func validateResolveResponse(resp *pbc.ResolveResourceTypesResponse, requested []string) error {
	if resp == nil {
		return errors.New("resolve response is nil")
	}
	allowed := make(map[string]struct{}, len(requested))
	for _, sourceType := range requested {
		allowed[sourceType] = struct{}{}
	}
	for key, mapping := range resp.GetMappings() {
		if _, ok := allowed[key]; !ok {
			return fmt.Errorf("mapping key %q was not requested", key)
		}
		if mapping == nil || mapping.GetPulumiToken() == "" {
			return fmt.Errorf("mapping %q needs a pulumi token", key)
		}
	}
	return nil
}

func carbonConformanceRequest() *pbc.GetCarbonEmissionsRequest {
	return &pbc.GetCarbonEmissionsRequest{
		Start: timestamppb.New(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		End:   timestamppb.New(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)),
	}
}

func testGetCarbonEmissions(h *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := gapCallContext()
	defer cancel()
	resp, err := h.Client().GetCarbonEmissions(ctx, carbonConformanceRequest())
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_HISTORICAL_CARBON,
			MethodGetCarbonEmissions, start,
		); done {
			return result
		}
		return gapResult(MethodGetCarbonEmissions, start, err, "GetCarbonEmissions failed")
	}
	if vErr := validateCarbonEmissionsResponse(resp); vErr != nil {
		return gapResult(MethodGetCarbonEmissions, start, vErr, "GetCarbonEmissions response is invalid")
	}
	return gapResult(MethodGetCarbonEmissions, start, nil, "GetCarbonEmissions records are explicit")
}

// validateCarbonEmissionsResponse checks the structural carbon rules. It does not
// enforce the one-month calendar boundary pluginsdk.ValidateGetCarbonEmissionsResponse
// enforces, and it does not require source, account, region, service, model version,
// or retrieved_at. The testing package cannot import pluginsdk.
func validateCarbonEmissionsResponse(resp *pbc.GetCarbonEmissionsResponse) error {
	if resp == nil {
		return errors.New("carbon response is nil")
	}
	for i, record := range resp.GetRecords() {
		if err := validateCarbonRecord(record); err != nil {
			return fmt.Errorf("records[%d]: %w", i, err)
		}
	}
	return nil
}

func validateCarbonRecord(record *pbc.CarbonEmissionRecord) error {
	if record == nil {
		return errors.New("record is nil")
	}
	if strings.TrimSpace(record.GetId()) == "" || strings.TrimSpace(record.GetProvider()) == "" {
		return errors.New("id and provider are required")
	}
	if record.Value == nil {
		return errors.New("value is absent")
	}
	value := record.GetValue()
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return errors.New("value must be finite and nonnegative")
	}
	if record.GetUnit() != carbonEmissionsUnit {
		return errors.New("unit must be gCO2e")
	}
	method := record.GetMethod()
	if method < pbc.CarbonAccountingMethod_CARBON_ACCOUNTING_METHOD_MARKET_BASED ||
		method > pbc.CarbonAccountingMethod_CARBON_ACCOUNTING_METHOD_LOCATION_BASED {
		return errors.New("method is unresolved")
	}
	scope := record.GetScope()
	if scope < pbc.CarbonEmissionsScope_CARBON_EMISSIONS_SCOPE_TOTAL ||
		scope > pbc.CarbonEmissionsScope_CARBON_EMISSIONS_SCOPE_SCOPE_3 {
		return errors.New("scope is unresolved")
	}
	start, end := record.GetStart(), record.GetEnd()
	if start == nil || end == nil || start.CheckValid() != nil || end.CheckValid() != nil ||
		!end.AsTime().After(start.AsTime()) {
		return errors.New("start and end must be set with end after start")
	}
	return nil
}

// dismissProbeID is one high-entropy id for a single dismiss call. Generate it
// once per probe and reuse that value for the echo comparison. A fixed id can
// equal a recommendation the plugin already serves. Run dismiss probes on an
// isolated test plugin: a successful call may record this id, and a pass does
// not show that the plugin's other recommendations are unchanged.
func dismissProbeID() string {
	return rand.Text()
}

func testDismissRecommendation(h *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := gapCallContext()
	defer cancel()
	id := dismissProbeID()
	resp, err := h.Client().DismissRecommendation(ctx, &pbc.DismissRecommendationRequest{
		RecommendationId: id,
	})
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS,
			MethodDismissRecommendation, start,
		); done {
			return result
		}
		if status.Code(err) == codes.NotFound {
			return gapResult(MethodDismissRecommendation, start, nil, "Probe recommendation was not found")
		}
		return gapResult(MethodDismissRecommendation, start, err, "DismissRecommendation failed")
	}
	if resp == nil {
		return gapResult(MethodDismissRecommendation, start, errors.New("dismiss response is nil"),
			"DismissRecommendation response is invalid")
	}
	if resp.GetSuccess() && resp.GetRecommendationId() != id {
		return gapResult(MethodDismissRecommendation, start,
			fmt.Errorf("dismiss echoed %q", resp.GetRecommendationId()),
			"DismissRecommendation did not echo the probe id")
	}
	return gapResult(MethodDismissRecommendation, start, nil, "DismissRecommendation answered for the probe id")
}

func testGetRecommendationHistory(h *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := gapCallContext()
	defer cancel()
	resp, err := h.Client().GetRecommendationHistory(ctx, &pbc.GetRecommendationHistoryRequest{
		RecommendationId: disposableRecommendationID,
	})
	if err != nil {
		if result, done := optionalUnimplemented(
			h, err, pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY,
			MethodGetRecommendationHistory, start,
		); done {
			return result
		}
		if status.Code(err) == codes.NotFound {
			return gapResult(MethodGetRecommendationHistory, start, nil, "Disposable recommendation was not found")
		}
		return gapResult(MethodGetRecommendationHistory, start, err, "GetRecommendationHistory failed")
	}
	if vErr := validateRecommendationHistory(resp); vErr != nil {
		return gapResult(MethodGetRecommendationHistory, start, vErr, "GetRecommendationHistory response is invalid")
	}
	return gapResult(MethodGetRecommendationHistory, start, nil, "Recommendation history events are structural")
}

func validateRecommendationHistory(resp *pbc.GetRecommendationHistoryResponse) error {
	if resp == nil {
		return errors.New("history response is nil")
	}
	for i, event := range resp.GetEvents() {
		if event == nil {
			return fmt.Errorf("events[%d] is nil", i)
		}
		if event.GetTimestamp() != nil && event.GetTimestamp().CheckValid() != nil {
			return fmt.Errorf("events[%d] timestamp is invalid", i)
		}
		if event.GetExpiresAt() != nil && event.GetExpiresAt().CheckValid() != nil {
			return fmt.Errorf("events[%d] expires_at is invalid", i)
		}
	}
	return nil
}
