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
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// PolicySourceServer is the server surface the policy source harness and conformance
// runner drive. Every pluginsdk.PolicySourceProvider satisfies it.
type PolicySourceServer interface {
	EvaluatePolicies(ctx context.Context, req *pbc.EvaluatePoliciesRequest) (
		*pbc.EvaluatePoliciesResponse, error)
}

type policySourceAdapter struct {
	pbc.UnimplementedPolicySourceServiceServer

	impl PolicySourceServer
}

func (a *policySourceAdapter) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	return a.impl.EvaluatePolicies(ctx, req)
}

// PolicySourceHarness serves a PolicySourceServer as PolicySourceService over an
// in-memory bufconn connection.
type PolicySourceHarness struct {
	bufconnHarness[pbc.PolicySourceServiceClient]
}

// NewPolicySourceHarness creates a harness serving impl as PolicySourceService.
func NewPolicySourceHarness(impl PolicySourceServer) *PolicySourceHarness {
	return &PolicySourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterPolicySourceServiceServer(s, &policySourceAdapter{impl: impl})
	}, pbc.NewPolicySourceServiceClient)}
}

// Client returns the connected PolicySourceService client, or nil before Start.
func (h *PolicySourceHarness) Client() pbc.PolicySourceServiceClient {
	return h.client
}

// RunPolicySourceConformance serves impl over a PolicySourceHarness and checks the
// policy source contract: answers that pass ValidateEvaluatePoliciesResponse for one
// resource and for a full batch, any provider name accepted, and InvalidArgument for
// an empty batch, an oversize batch (with the BATCH_TOO_LARGE reason), and a resource
// with no provider or type. It does not depend on which rules impl has. Result order and "never
// PASS a resource that was not evaluated" cannot be observed without knowing them.
func RunPolicySourceConformance(t *testing.T, impl PolicySourceServer) {
	t.Helper()
	harness := NewPolicySourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	runSourceScenarios(t, policySourceScenarios(harness.Client()))
}

// RunPolicySourceConformanceWithConnContext runs the policy source contract checks over an
// existing gRPC client connection without requiring *testing.T.
// It returns ErrNilConnection when conn is nil and the context error when ctx is
// already done; check failures are recorded in the result.
func RunPolicySourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	scenarios := sourceScenariosToOptional(
		"EvaluatePolicies",
		policySourceScenarios(pbc.NewPolicySourceServiceClient(conn)),
	)
	return runOptionalScenarios(ctx, TestCategory("policy_source"), commitmentScenarioTimeout, scenarios)
}

// RunPolicySourceConformanceWithConn runs the policy source contract checks over an
// existing gRPC client connection.
func RunPolicySourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunPolicySourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func policySourceScenarios(client pbc.PolicySourceServiceClient) []sourceScenario {
	answers := func(ctx context.Context, resources []*pbc.ResourceDescriptor) error {
		req := &pbc.EvaluatePoliciesRequest{Resources: resources}
		resp, err := client.EvaluatePolicies(ctx, req)
		if err != nil {
			return err
		}
		return ValidateEvaluatePoliciesResponse(req, resp)
	}
	rejects := func(ctx context.Context, resources []*pbc.ResourceDescriptor, what string) error {
		_, err := client.EvaluatePolicies(ctx, &pbc.EvaluatePoliciesRequest{Resources: resources})
		return wantInvalidArgument(err, what)
	}

	return []sourceScenario{
		{name: "single_resource", run: func(ctx context.Context) error {
			return answers(ctx, policyConformanceResources(1))
		}},
		{name: "full_batch", run: func(ctx context.Context) error {
			return answers(ctx, policyConformanceResources(MaxSourceBatchSize))
		}},
		{name: "any_provider", run: func(ctx context.Context) error {
			resources := policyConformanceResources(1)
			resources[0].Provider = "conformance-provider"
			return answers(ctx, resources)
		}},
		{name: "empty_batch", run: func(ctx context.Context) error {
			return rejects(ctx, nil, "an empty batch")
		}},
		{name: "batch_cap", run: func(ctx context.Context) error {
			_, err := client.EvaluatePolicies(ctx, &pbc.EvaluatePoliciesRequest{
				Resources: policyConformanceResources(MaxSourceBatchSize + 1),
			})
			return wantSourceBatchCap(err)
		}},
		{name: "missing_provider", run: func(ctx context.Context) error {
			resources := policyConformanceResources(1)
			resources[0].Provider = ""
			return rejects(ctx, resources, "a resource with no provider")
		}},
		{name: "missing_resource_type", run: func(ctx context.Context) error {
			resources := policyConformanceResources(1)
			resources[0].ResourceType = ""
			return rejects(ctx, resources, "a resource with no type")
		}},
	}
}

// policyConformanceResources returns n resources that carry tags and attributes, the
// inputs a policy rule usually reads.
func policyConformanceResources(n int) []*pbc.ResourceDescriptor {
	resources := make([]*pbc.ResourceDescriptor, n)
	for i := range resources {
		resources[i] = &pbc.ResourceDescriptor{
			Provider:     sourceConformanceProvider,
			ResourceType: "compute:instance",
			Tags:         map[string]string{"owner": "conformance"},
			Attributes: &structpb.Struct{Fields: map[string]*structpb.Value{
				"size": structpb.NewStringValue("small"),
			}},
		}
	}
	return resources
}
