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

// MaxSourceBatchSize is the most items one lifecycle or vulnerability source batch
// may carry. It aliases plugintesting.MaxSourceBatchSize.
const MaxSourceBatchSize = plugintesting.MaxSourceBatchSize

var (
	// ErrInvalidProductLookup is wrapped by ValidateProductLookup failures.
	ErrInvalidProductLookup = plugintesting.ErrInvalidProductLookup
	// ErrInvalidGetSupportLifecyclesRequest is wrapped by an empty or oversize source request.
	ErrInvalidGetSupportLifecyclesRequest = plugintesting.ErrInvalidGetSupportLifecyclesRequest
	// ErrInvalidGetSupportLifecyclesResponse is wrapped by a source response that does not align with its items.
	ErrInvalidGetSupportLifecyclesResponse = plugintesting.ErrInvalidGetSupportLifecyclesResponse
	// ErrInvalidSourceSupportLifecycle is wrapped when a source answer carries a phase or a price.
	ErrInvalidSourceSupportLifecycle = plugintesting.ErrInvalidSourceSupportLifecycle
	// ErrInvalidSupportedLifecycle is wrapped by every supported_lifecycle validation failure.
	ErrInvalidSupportedLifecycle = plugintesting.ErrInvalidSupportedLifecycle
	// ErrInvalidSupportedVulnerabilities is wrapped by every supported_vulnerabilities validation failure.
	ErrInvalidSupportedVulnerabilities = plugintesting.ErrInvalidSupportedVulnerabilities
)

// ValidateProductLookup is identical to the sdk/go/testing function of the same
// name. It checks one batch item: a resource descriptor and optional product and
// version hints.
func ValidateProductLookup(item *pbc.ProductLookup) error {
	return plugintesting.ValidateProductLookup(item)
}

// ValidateGetSupportLifecyclesRequest is identical to the sdk/go/testing function of
// the same name. Sources call it first and return its error directly: it carries
// codes.InvalidArgument, and an oversize batch also carries the BATCH_TOO_LARGE reason.
func ValidateGetSupportLifecyclesRequest(req *pbc.GetSupportLifecyclesRequest) error {
	return plugintesting.ValidateGetSupportLifecyclesRequest(req)
}

// ValidateGetSupportLifecyclesResponse is identical to the sdk/go/testing function of
// the same name. Hosts call it on every answer before merging it.
func ValidateGetSupportLifecyclesResponse(
	req *pbc.GetSupportLifecyclesRequest, resp *pbc.GetSupportLifecyclesResponse,
) error {
	return plugintesting.ValidateGetSupportLifecyclesResponse(req, resp)
}

// ValidateSourceSupportLifecycle is identical to the sdk/go/testing function of the
// same name. A source answer must carry no current phase and no monthly cost.
func ValidateSourceSupportLifecycle(l *pbc.SupportLifecycle) error {
	return plugintesting.ValidateSourceSupportLifecycle(l)
}

// supportLifecycleGRPCServer adapts a SupportLifecycleSourceProvider to the generated
// gRPC server interface, so plugins need not embed the Unimplemented server.
type supportLifecycleGRPCServer struct {
	pbc.UnimplementedSupportLifecycleSourceServiceServer

	provider SupportLifecycleSourceProvider
}

func (s *supportLifecycleGRPCServer) GetSupportLifecycles(
	ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	return s.provider.GetSupportLifecycles(ctx, req)
}

// supportLifecycleConnectHandler adapts a SupportLifecycleSourceProvider to the
// generated Connect handler interface, preserving gRPC status codes via toConnectError.
type supportLifecycleConnectHandler struct {
	provider SupportLifecycleSourceProvider
}

func (h *supportLifecycleConnectHandler) GetSupportLifecycles(
	ctx context.Context, req *connect.Request[pbc.GetSupportLifecyclesRequest],
) (*connect.Response[pbc.GetSupportLifecyclesResponse], error) {
	resp, err := h.provider.GetSupportLifecycles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(resp), nil
}
