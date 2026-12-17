package pluginsdk

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// RecommendationHistoryProvider is an optional interface for plugins that maintain
// server-side recommendation lifecycle history. Plugins without this interface
// return Unimplemented, allowing hosts to fall back to local history.
// Implementing this interface serves GetRecommendationHistory and leaves
// PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY unset. Discovery uses
// RecommendationHistorySupport, so existing implementers stay source-compatible.
type RecommendationHistoryProvider interface {
	GetRecommendationHistory(ctx context.Context, req *pbc.GetRecommendationHistoryRequest) (
		*pbc.GetRecommendationHistoryResponse, error)
}

// RecommendationHistorySupport is the optional discovery interface for
// PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY (capability 25). It embeds
// RecommendationHistoryProvider and adds SupportsRecommendationHistory.
// inferCapabilities adds the capability when that method returns true. A false
// result leaves the capability unset and still serves the RPC. WithCapabilities
// replaces this inference. UnimplementedCostSourceServiceServer has
// GetRecommendationHistory and does not implement this interface, so embedding
// it does not advertise history.
type RecommendationHistorySupport interface {
	RecommendationHistoryProvider

	// SupportsRecommendationHistory reports whether capability 25 should be inferred.
	SupportsRecommendationHistory() bool
}

// GetRecommendationHistory retrieves the plugin's lifecycle events for a recommendation.
// It returns Unimplemented when the plugin does not provide server-side history.
func (s *Server) GetRecommendationHistory(
	ctx context.Context,
	req *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	if req.GetRecommendationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "recommendation_id is required")
	}
	provider, ok := s.plugin.(RecommendationHistoryProvider)
	if !ok {
		return nil, recommendationHistoryUnsupported()
	}
	resp, err := provider.GetRecommendationHistory(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute GetRecommendationHistory")
		if useDefault {
			s.logHandlerFallback("GetRecommendationHistory")
			return nil, recommendationHistoryUnsupported()
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).Err(err).Msg("GetRecommendationHistory handler error")
		return nil, clientErr
	}
	if resp == nil {
		s.logger.Error().Msg("GetRecommendationHistory handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}
	return resp, nil
}

func recommendationHistoryUnsupported() error {
	return status.Error(codes.Unimplemented, "plugin does not support GetRecommendationHistory")
}
