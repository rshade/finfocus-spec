// Package pluginsdk provides a development SDK for FinFocus plugins.
package pluginsdk

import (
	"context"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

// ConnectHandler adapts a Server to the pbcconnect.CostSourceServiceHandler interface.
// This enables the plugin to be served via connect-go, supporting gRPC, gRPC-Web,
// and Connect protocols simultaneously.
// Errors carrying a gRPC status keep their code and message over every protocol.
type ConnectHandler struct {
	pbcconnect.UnimplementedCostSourceServiceHandler

	server *Server
}

// NewConnectHandler creates a new ConnectHandler that wraps the given Server.
// Panics if server is nil to fail fast on misconfiguration.
func NewConnectHandler(server *Server) *ConnectHandler {
	if server == nil {
		panic("NewConnectHandler: server cannot be nil")
	}
	return &ConnectHandler{server: server}
}

// Name implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) Name(
	ctx context.Context,
	req *pbc.NameRequest,
) (*pbc.NameResponse, error) {
	resp, err := h.server.Name(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// Supports implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) Supports(
	ctx context.Context,
	req *pbc.SupportsRequest,
) (*pbc.SupportsResponse, error) {
	resp, err := h.server.Supports(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetActualCost implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetActualCost(
	ctx context.Context,
	req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	resp, err := h.server.GetActualCost(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetProjectedCost implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetProjectedCost(
	ctx context.Context,
	req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	resp, err := h.server.GetProjectedCost(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetPricingSpec implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetPricingSpec(
	ctx context.Context,
	req *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	resp, err := h.server.GetPricingSpec(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// EstimateCost implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) EstimateCost(
	ctx context.Context,
	req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	resp, err := h.server.EstimateCost(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetRecommendations implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetRecommendations(
	ctx context.Context,
	req *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	resp, err := h.server.GetRecommendations(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// DismissRecommendation implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) DismissRecommendation(
	ctx context.Context,
	req *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	resp, err := h.server.DismissRecommendation(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetRecommendationHistory implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetRecommendationHistory(
	ctx context.Context,
	req *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	resp, err := h.server.GetRecommendationHistory(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetBudgets implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetBudgets(
	ctx context.Context,
	req *pbc.GetBudgetsRequest,
) (*pbc.GetBudgetsResponse, error) {
	resp, err := h.server.GetBudgets(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetPluginInfo implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetPluginInfo(
	ctx context.Context,
	req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	resp, err := h.server.GetPluginInfo(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// BatchCost implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) BatchCost(
	ctx context.Context,
	req *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	resp, err := h.server.BatchCost(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// DryRun implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) DryRun(
	ctx context.Context,
	req *pbc.DryRunRequest,
) (*pbc.DryRunResponse, error) {
	resp, err := h.server.DryRun(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// ResolveResourceTypes implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) ResolveResourceTypes(
	ctx context.Context,
	req *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	resp, err := h.server.ResolveResourceTypes(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}

// GetCarbonEmissions implements pbcconnect.CostSourceServiceHandler.
func (h *ConnectHandler) GetCarbonEmissions(
	ctx context.Context,
	req *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	resp, err := h.server.GetCarbonEmissions(ctx, req)
	if err != nil {
		return nil, toConnectError(err)
	}
	return resp, nil
}
