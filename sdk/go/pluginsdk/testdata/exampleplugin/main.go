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

// Command exampleplugin is a standalone compiled FinFocus plugin binary built
// with pluginsdk.Run for black-box conformance certification tests.
package main

import (
	"context"
	"os"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	exampleUnitPrice   = 0.10
	exampleMonthlyCost = 72.0
)

type examplePlugin struct{}

func (*examplePlugin) Name() string { return "example-binary-plugin" }

func (*examplePlugin) Supports(
	_ context.Context, _ *pbc.SupportsRequest,
) (*pbc.SupportsResponse, error) {
	return &pbc.SupportsResponse{Supported: true}, nil
}

func (*examplePlugin) GetProjectedCost(
	_ context.Context, _ *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	return &pbc.GetProjectedCostResponse{
		UnitPrice:    exampleUnitPrice,
		Currency:     "USD",
		CostPerMonth: exampleMonthlyCost,
	}, nil
}

func (*examplePlugin) GetActualCost(
	_ context.Context, req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	if req.GetStart() != nil && req.GetEnd() != nil && !req.GetEnd().AsTime().After(req.GetStart().AsTime()) {
		return nil, status.Error(codes.InvalidArgument, "end must be after start")
	}
	return &pbc.GetActualCostResponse{
		Results:      []*pbc.ActualCostResult{},
		FallbackHint: pbc.FallbackHint_FALLBACK_HINT_RECOMMENDED,
	}, nil
}

func (*examplePlugin) GetPricingSpec(
	_ context.Context, req *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return &pbc.GetPricingSpecResponse{
		Spec: &pbc.PricingSpec{
			Provider:     req.GetResource().GetProvider(),
			ResourceType: req.GetResource().GetResourceType(),
			BillingMode:  "per_hour",
			RatePerUnit:  exampleUnitPrice,
			Currency:     "USD",
			Unit:         "hour",
		},
	}, nil
}

func (*examplePlugin) EstimateCost(
	_ context.Context, _ *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	return &pbc.EstimateCostResponse{
		Currency:    "USD",
		CostMonthly: exampleMonthlyCost,
	}, nil
}

func main() {
	info := pluginsdk.NewPluginInfo("example-binary-plugin", "v1.0.0",
		pluginsdk.WithProviders("custom"),
	)

	os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
		Plugin:     &examplePlugin{},
		PluginInfo: info,
	}))
}
