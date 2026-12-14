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

package pluginsdk //nolint:dupl // Each generated service needs its own adapters; method names differ.

import (
	"context"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

var (
	// ErrInvalidPolicyEvaluation is wrapped by ValidatePolicyEvaluation failures.
	ErrInvalidPolicyEvaluation = plugintesting.ErrInvalidPolicyEvaluation
	// ErrInvalidEvaluatePoliciesRequest is wrapped by an invalid policy source request.
	ErrInvalidEvaluatePoliciesRequest = plugintesting.ErrInvalidEvaluatePoliciesRequest
	// ErrInvalidEvaluatePoliciesResponse is wrapped by a misaligned or malformed policy source response.
	// A bad evaluation wraps ErrInvalidPolicyEvaluation instead.
	ErrInvalidEvaluatePoliciesResponse = plugintesting.ErrInvalidEvaluatePoliciesResponse
)

// ValidatePolicyEvaluation is identical to the sdk/go/testing function of the same
// name. Rule IDs must be non-empty and unique, and a FAIL needs a severity.
func ValidatePolicyEvaluation(e *pbc.PolicyEvaluation) error {
	return plugintesting.ValidatePolicyEvaluation(e)
}

// ValidateEvaluatePoliciesRequest is identical to the sdk/go/testing function of the
// same name. Sources call it first and return its error directly: it carries
// codes.InvalidArgument, and an oversize batch also carries the BATCH_TOO_LARGE reason.
// Serve does not call it.
func ValidateEvaluatePoliciesRequest(req *pbc.EvaluatePoliciesRequest) error {
	return plugintesting.ValidateEvaluatePoliciesRequest(req)
}

// ValidateEvaluatePoliciesResponse is identical to the sdk/go/testing function of the
// same name. Hosts call it on every answer before using it.
func ValidateEvaluatePoliciesResponse(
	req *pbc.EvaluatePoliciesRequest,
	resp *pbc.EvaluatePoliciesResponse,
) error {
	return plugintesting.ValidateEvaluatePoliciesResponse(req, resp)
}

// policySourceGRPCServer adapts a PolicySourceProvider to the generated gRPC server
// interface, so plugins need not embed the Unimplemented server.
type policySourceGRPCServer struct {
	pbc.UnimplementedPolicySourceServiceServer

	provider PolicySourceProvider
}

func (s *policySourceGRPCServer) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	return s.provider.EvaluatePolicies(ctx, req)
}

// policySourceConnectHandler adapts a PolicySourceProvider to the generated Connect
// handler interface, preserving gRPC status codes via toConnectError.
type policySourceConnectHandler struct {
	provider PolicySourceProvider
}

func (h *policySourceConnectHandler) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	resp, err := h.provider.EvaluatePolicies(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}
