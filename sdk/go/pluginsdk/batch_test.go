//nolint:testpackage // Tests need access to unexported server tuning fields.
package pluginsdk

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/internal/testutil"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestValidateBatchCostRequestActualRequiresTimeRange(t *testing.T) {
	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
		},
	}

	result, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	assert.Contains(t, err.Error(), "start and end are required")
	assert.Nil(t, result.EarlyResponse, "EarlyResponse must be nil when error is returned")
}

func TestValidateBatchCostRequestActualStartBeforeEnd(t *testing.T) {
	now := time.Now()
	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Start:     timestamppb.New(now),
		End:       timestamppb.New(now),
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
		},
	}

	result, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	assert.Contains(t, err.Error(), "start must be before end")
	assert.Nil(t, result.EarlyResponse, "EarlyResponse must be nil when error is returned")
}

func TestValidateBatchCostRequestEmptyResourcesReturnsEarlyResponse(t *testing.T) {
	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{},
	}
	result, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
	require.NoError(t, err)
	require.NotNil(t, result.EarlyResponse)
	assert.Empty(t, result.EarlyResponse.GetResults())
	assert.Equal(t, int32(DefaultMaxBatchSize), result.EarlyResponse.GetMaxBatchSize())
}

func TestValidateBatchCostRequestNonActualIgnoresTimeRange(t *testing.T) {
	tests := []struct {
		name      string
		queryType pbc.CostQueryType
	}{
		{
			name:      "estimate ignores time range",
			queryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		},
		{
			name:      "projected ignores time range",
			queryType: pbc.CostQueryType_COST_QUERY_TYPE_PROJECTED,
		},
		{
			name:      "unspecified defaults and ignores time range",
			queryType: pbc.CostQueryType_COST_QUERY_TYPE_UNSPECIFIED,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &pbc.BatchCostRequest{
				QueryType: tc.queryType,
				Resources: []*pbc.ResourceDescriptor{
					{Provider: "aws", ResourceType: "ec2"},
				},
			}
			result, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
			require.NoError(t, err)
			assert.Nil(t, result.EarlyResponse)
		})
	}
}

func TestNewResourceError(t *testing.T) {
	err := NewResourceError(codes.NotFound, "resource missing", false)
	assert.Equal(t, int32(codes.NotFound), err.GetCode())
	assert.Equal(t, "resource missing", err.GetMessage())
	assert.False(t, err.GetResourceTypeUnsupported())
}

func TestResourceErrorUnsupported(t *testing.T) {
	err := resourceErrorUnsupported("ec2")
	assert.Equal(t, int32(codes.Unimplemented), err.GetCode())
	assert.Contains(t, err.GetMessage(), "ec2")
	assert.True(t, err.GetResourceTypeUnsupported())
}

func TestResourceErrorFromGRPCError(t *testing.T) {
	err := status.Error(codes.Unavailable, "temporary outage")
	resourceErr := resourceErrorFromGRPCError(err)
	assert.Equal(t, int32(codes.Unavailable), resourceErr.GetCode())
	assert.Equal(t, "temporary outage", resourceErr.GetMessage())
}

func BenchmarkIsValidCostQueryType_ZeroAllocs(b *testing.B) {
	b.ReportAllocs()
	queryType := pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL

	b.ResetTimer()
	for range b.N {
		if !IsValidCostQueryType(queryType) {
			b.Fatal("expected ACTUAL to be valid")
		}
	}
}

func BenchmarkValidateResourceDescriptor_ZeroAllocs(b *testing.B) {
	resource := &pbc.ResourceDescriptor{
		Provider:     "aws",
		ResourceType: "ec2",
		Id:           "i-1234567890abcdef0",
		Arn:          "arn:aws:ec2:us-east-1:123456789012:instance/i-1234567890abcdef0",
		Sku:          "t3.micro",
		Region:       "us-east-1",
		Tags: map[string]string{
			"env":     "production",
			"team":    "platform",
			"service": "api",
		},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := ValidateResourceDescriptor(resource); err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

func TestServerBatchCostEnforcesDefaultMaxBatchSize(t *testing.T) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)

	resources := make([]*pbc.ResourceDescriptor, DefaultMaxBatchSize+1)
	for i := range resources {
		resources[i] = &pbc.ResourceDescriptor{
			Provider:     "aws",
			ResourceType: "ec2",
		}
	}

	_, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: resources,
	})
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestServerBatchCostCustomMaxBatchSize(t *testing.T) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)
	server.maxBatchSize = 200

	buildResources := func(count int) []*pbc.ResourceDescriptor {
		resources := make([]*pbc.ResourceDescriptor, count)
		for i := range resources {
			resources[i] = &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
			}
		}
		return resources
	}

	resp, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: buildResources(150),
	})
	require.NoError(t, err)
	assert.Len(t, resp.GetResults(), 150)
	assert.Equal(t, int32(200), resp.GetMaxBatchSize())

	resp, err = server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: buildResources(200),
	})
	require.NoError(t, err)
	assert.Len(t, resp.GetResults(), 200)

	_, err = server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: buildResources(201),
	})
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestServerBatchCostFallbackWorkerPool(t *testing.T) {
	makeRequest := func() *pbc.BatchCostRequest {
		return &pbc.BatchCostRequest{
			QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
			Resources: []*pbc.ResourceDescriptor{
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "aws", ResourceType: "ec2"},
			},
		}
	}

	sequentialPlugin := &batchServerTestPlugin{
		estimateDelay: 20 * time.Millisecond,
	}
	sequentialServer := NewServer(sequentialPlugin)
	sequentialServer.batchWorkers = 1
	_, err := sequentialServer.BatchCost(context.Background(), makeRequest())
	require.NoError(t, err)
	assert.Equal(t, int64(1), sequentialPlugin.maxConcurrent.Load())

	concurrentPlugin := &batchServerTestPlugin{
		estimateDelay: 20 * time.Millisecond,
	}
	concurrentServer := NewServer(concurrentPlugin)
	concurrentServer.batchWorkers = 10
	_, err = concurrentServer.BatchCost(context.Background(), makeRequest())
	require.NoError(t, err)
	assert.Greater(t, concurrentPlugin.maxConcurrent.Load(), int64(1))
}

func TestServerBatchCostCustomHandlerPreferred(t *testing.T) {
	plugin := &customBatchServerPlugin{}
	server := NewServer(plugin)

	resp, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 1)
	assert.Equal(t, int64(1), plugin.batchCalls.Load())
	assert.Equal(t, int64(0), plugin.estimateCalls.Load())
}

func TestServerBatchCostStructuredLogging(t *testing.T) {
	var logBuffer bytes.Buffer
	logger := zerolog.New(&logBuffer).With().Timestamp().Logger()

	plugin := &batchServerTestPlugin{}
	server := NewServerWithOptions(plugin, nil, &logger, nil)

	_, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2", Id: "resource-success"},
			{Provider: "aws", ResourceType: "unsupported-ec2", Id: "resource-error"},
		},
	})
	require.NoError(t, err)

	logOutput := logBuffer.String()
	assert.Contains(t, logOutput, "BatchCost request received")
	assert.Contains(t, logOutput, "\"resource_count\":2")
	assert.Contains(t, logOutput, "\"query_type\":\"COST_QUERY_TYPE_ESTIMATE\"")
	assert.Contains(t, logOutput, "\"dry_run\":false")
	assert.Contains(t, logOutput, "BatchCost resource failed")
	assert.Contains(t, logOutput, "\"error_code\":5")
	assert.Contains(t, logOutput, "\"resource_id\":\"resource-error\"")
	assert.Contains(t, logOutput, "BatchCost completed")
	assert.Contains(t, logOutput, "\"result_count\":2")
	assert.Contains(t, logOutput, "\"error_count\":1")
	assert.Contains(t, logOutput, "\"duration_ms\":")
}

func TestBatchCostFallbackDoesNotMutateRequest(t *testing.T) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)

	originalQueryType := pbc.CostQueryType_COST_QUERY_TYPE_UNSPECIFIED
	req := &pbc.BatchCostRequest{
		QueryType: originalQueryType,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
		},
	}

	_, err := server.BatchCost(context.Background(), req)
	require.NoError(t, err)

	// The fallback path normalizes query_type into a local variable;
	// it must not write the normalized value back into the original request.
	assert.Equal(t, originalQueryType, req.GetQueryType(),
		"BatchCost fallback must not mutate the original request's QueryType")
}

func TestBatchCostCustomHandlerNormalizesQueryType(t *testing.T) {
	var capturedQueryType pbc.CostQueryType
	handlerCalled := false
	plugin := &queryCapturingBatchPlugin{
		onBatchCost: func(req *pbc.BatchCostRequest) {
			handlerCalled = true
			capturedQueryType = req.GetQueryType()
		},
	}
	server := NewServer(plugin)

	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_UNSPECIFIED,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
		},
	}

	_, err := server.BatchCost(context.Background(), req)
	require.NoError(t, err)

	// Verify the custom handler actually ran (guards against false-pass
	// when capturedQueryType defaults to UNSPECIFIED).
	assert.True(t, handlerCalled,
		"BatchCostHandler callback must be invoked by the custom handler path")

	// Custom BatchCostHandler must receive the normalized QueryType,
	// consistent with the fallback path which also normalizes
	// UNSPECIFIED → ESTIMATE via NormalizeCostQueryType.
	assert.Equal(t, pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE, capturedQueryType,
		"BatchCostHandler must receive the normalized QueryType (ESTIMATE)")

	// The caller's request object is mutated in-place (safe because gRPC
	// delivers a fresh message per call in production).
	assert.Equal(t, pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE, req.GetQueryType(),
		"BatchCost custom handler path normalizes QueryType in-place")
}

type batchServerTestPlugin struct {
	estimateDelay  time.Duration
	currentRunning atomic.Int64
	maxConcurrent  atomic.Int64
}

func (p *batchServerTestPlugin) Name() string {
	return "batch-server-test"
}

func (p *batchServerTestPlugin) GetProjectedCost(
	_ context.Context,
	_ *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	return &pbc.GetProjectedCostResponse{
		UnitPrice:    0.1,
		Currency:     "USD",
		CostPerMonth: 73,
	}, nil
}

func (p *batchServerTestPlugin) GetActualCost(
	_ context.Context,
	req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	if req.GetStart() == nil || req.GetEnd() == nil {
		return nil, status.Error(codes.InvalidArgument, "start and end are required")
	}
	return &pbc.GetActualCostResponse{
		Results: []*pbc.ActualCostResult{
			{Cost: 1, UsageAmount: 1, UsageUnit: "hour", Source: "test"},
		},
	}, nil
}

func (p *batchServerTestPlugin) GetPricingSpec(
	_ context.Context,
	_ *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return &pbc.GetPricingSpecResponse{}, nil
}

func (p *batchServerTestPlugin) EstimateCost(
	_ context.Context,
	req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	current := p.currentRunning.Add(1)
	testutil.UpdateAtomicMaxInt64(&p.maxConcurrent, current)
	defer p.currentRunning.Add(-1)

	if p.estimateDelay > 0 {
		time.Sleep(p.estimateDelay)
	}

	if strings.Contains(req.GetResourceType(), "unsupported") {
		return nil, status.Error(codes.NotFound, "resource type unsupported")
	}

	return &pbc.EstimateCostResponse{
		Currency:    "USD",
		CostMonthly: 10,
	}, nil
}

type customBatchServerPlugin struct {
	batchServerTestPlugin

	batchCalls    atomic.Int64
	estimateCalls atomic.Int64
}

func (p *customBatchServerPlugin) EstimateCost(
	_ context.Context,
	_ *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	p.estimateCalls.Add(1)
	return &pbc.EstimateCostResponse{
		Currency:    "USD",
		CostMonthly: 1,
	}, nil
}

func (p *customBatchServerPlugin) BatchCost(
	_ context.Context,
	req *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	p.batchCalls.Add(1)
	results := make([]*pbc.ResourceCostResult, len(req.GetResources()))
	for i, resource := range req.GetResources() {
		results[i] = &pbc.ResourceCostResult{
			Resource: resource,
			Result: &pbc.ResourceCostResult_CostData{
				CostData: &pbc.CostData{
					Data: &pbc.CostData_Estimate{
						Estimate: &pbc.EstimateCostResponse{
							Currency:    "USD",
							CostMonthly: 88,
						},
					},
				},
			},
		}
	}
	return &pbc.BatchCostResponse{
		Results:      results,
		MaxBatchSize: DefaultMaxBatchSize,
	}, nil
}

// queryCapturingBatchPlugin implements BatchCostHandler and captures the request
// for assertion in tests.
type queryCapturingBatchPlugin struct {
	batchServerTestPlugin

	onBatchCost func(req *pbc.BatchCostRequest)
}

func (p *queryCapturingBatchPlugin) BatchCost(
	_ context.Context,
	req *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	if p.onBatchCost != nil {
		p.onBatchCost(req)
	}
	results := make([]*pbc.ResourceCostResult, len(req.GetResources()))
	for i, resource := range req.GetResources() {
		results[i] = &pbc.ResourceCostResult{
			Resource: resource,
			Result: &pbc.ResourceCostResult_CostData{
				CostData: &pbc.CostData{
					Data: &pbc.CostData_Estimate{
						Estimate: &pbc.EstimateCostResponse{
							Currency:    "USD",
							CostMonthly: 1,
						},
					},
				},
			},
		}
	}
	return &pbc.BatchCostResponse{
		Results:      results,
		MaxBatchSize: DefaultMaxBatchSize,
	}, nil
}

// benchmarkStaticBatchPlugin implements BatchCostHandler and returns a pre-built
// response, isolating benchmark measurements to Server.BatchCost dispatch overhead
// rather than per-iteration response construction.
type benchmarkStaticBatchPlugin struct {
	batchServerTestPlugin

	response *pbc.BatchCostResponse
}

func (p *benchmarkStaticBatchPlugin) BatchCost(
	_ context.Context,
	_ *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	return p.response, nil
}

func TestBatchCostFallbackCancelledBeforeLaunch(t *testing.T) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately before any goroutines launch

	resp, err := server.BatchCost(ctx, &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
			{Provider: "aws", ResourceType: "s3"},
			{Provider: "gcp", ResourceType: "compute"},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 3, "result count must equal resource count")

	// With a pre-cancelled context, Go's select is non-deterministic (both sem
	// and ctx.Done() are ready), so some resources may be processed while others
	// get cancellation errors. The key invariant: all results are non-nil, no
	// panics, and no data races (verified by -race flag).
	expectedProviders := []string{"aws", "aws", "gcp"}
	for i, result := range resp.GetResults() {
		require.NotNil(t, result, "resource %d must have a non-nil result", i)
		require.NotNil(t, result.GetResource(), "resource %d must echo back the descriptor", i)

		// Verify result-to-resource index correspondence.
		assert.Equal(t, expectedProviders[i], result.GetResource().GetProvider(),
			"resource %d provider must match input ordering", i)

		// Each result must be valid: either cost data or a cancellation error.
		hasData := result.GetCostData() != nil
		isCancelled := result.GetError() != nil &&
			result.GetError().GetCode() == int32(codes.Canceled)
		assert.True(t, hasData || isCancelled,
			"resource %d must have cost data or cancellation error, got neither", i)
	}
}

func TestBatchCostFallbackCancelledMidBatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var callCount atomic.Int64
	plugin := &cancellingBatchPlugin{
		cancelAfter: 2,
		cancel:      cancel,
		callCount:   &callCount,
	}
	server := NewServer(plugin)
	server.batchWorkers = 1 // sequential to control cancellation point

	resp, err := server.BatchCost(ctx, &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
			{Provider: "aws", ResourceType: "s3"},
			{Provider: "aws", ResourceType: "rds"},
			{Provider: "aws", ResourceType: "lambda"},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 4, "result count must always equal resource count")

	// First resources were processed; remaining should have cancellation errors.
	// With workers=1, cancellation after 2 calls means resources 2+ get errors.
	cancelledCount := 0
	for _, result := range resp.GetResults() {
		if result.GetError() != nil && result.GetError().GetCode() == int32(codes.Canceled) {
			cancelledCount++
		}
	}
	assert.Positive(t, cancelledCount, "at least one resource must have cancellation error")
	assert.LessOrEqual(t, callCount.Load(), int64(3),
		"no goroutines should launch for remaining resources after cancellation")
}

func TestBatchCostFallbackCancelledMidBatchConcurrent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var callCount atomic.Int64
	plugin := &cancellingBatchPlugin{
		cancelAfter: 5,
		cancel:      cancel,
		callCount:   &callCount,
	}
	server := NewServer(plugin)
	// Use default workers (10) so multiple goroutines are in flight at cancellation.

	const numResources = 25
	resources := make([]*pbc.ResourceDescriptor, numResources)
	for i := range resources {
		resources[i] = &pbc.ResourceDescriptor{
			Provider: "aws", ResourceType: fmt.Sprintf("type-%d", i),
		}
	}

	resp, err := server.BatchCost(ctx, &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: resources,
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), numResources, "result count must always equal resource count")

	cancelledCount := 0
	for i, result := range resp.GetResults() {
		require.NotNil(t, result, "resource %d must have a non-nil result", i)
		if result.GetError() != nil && result.GetError().GetCode() == int32(codes.Canceled) {
			cancelledCount++
		}
	}
	assert.Positive(t, cancelledCount, "at least one resource must have cancellation error with concurrent workers")
}

func TestBatchCostFallbackPluginPanic(t *testing.T) {
	plugin := &panickingBatchPlugin{}
	server := NewServer(plugin)

	resp, err := server.BatchCost(context.Background(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2"},
			{Provider: "aws", ResourceType: "panic-trigger"},
			{Provider: "aws", ResourceType: "s3"},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 3, "result count must equal resource count")

	// The panicking resource should get an Internal error, not crash the process.
	for i, result := range resp.GetResults() {
		require.NotNil(t, result, "resource %d must have a non-nil result", i)
		if result.GetResource().GetResourceType() == "panic-trigger" {
			require.NotNil(t, result.GetError(), "panicking resource must have an error")
			assert.Equal(t, int32(codes.Internal), result.GetError().GetCode())
			assert.Contains(t, result.GetError().GetMessage(), "plugin panic")
		} else {
			assert.NotNil(t, result.GetCostData(), "non-panicking resource %d must have cost data", i)
		}
	}
}

// panickingBatchPlugin panics when processing "panic-trigger" resource type.
type panickingBatchPlugin struct {
	batchServerTestPlugin
}

func (p *panickingBatchPlugin) EstimateCost(
	_ context.Context,
	req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	if req.GetResourceType() == "panic-trigger" {
		panic("simulated plugin crash")
	}
	return &pbc.EstimateCostResponse{
		Currency:    "USD",
		CostMonthly: 10,
	}, nil
}

// cancellingBatchPlugin cancels the context after a specified number of EstimateCost calls.
type cancellingBatchPlugin struct {
	batchServerTestPlugin

	cancelAfter int64
	cancel      context.CancelFunc
	callCount   *atomic.Int64
}

func (p *cancellingBatchPlugin) EstimateCost(
	ctx context.Context,
	req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	count := p.callCount.Add(1)
	// Use >= defensively: if multiple goroutines increment past the threshold
	// concurrently, all of them should still trigger cancellation.
	if count >= p.cancelAfter {
		p.cancel()
	}
	return p.batchServerTestPlugin.EstimateCost(ctx, req)
}

// TestValidateResourceDescriptor tests field-level validation for ResourceDescriptor.
func TestValidateResourceDescriptor(t *testing.T) {
	tests := []struct {
		name        string
		resource    *pbc.ResourceDescriptor
		expectError bool
		errorText   string
	}{
		{
			name:        "nil resource is rejected",
			resource:    nil,
			expectError: true,
			errorText:   "resource descriptor must not be nil",
		},
		{
			name: "valid resource with all fields",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "t3.micro",
				Region:       "us-east-1",
				Id:           "test-id",
				Arn:          "arn:aws:ec2:us-east-1:123456789012:instance/i-1234567890abcdef0",
				Tags:         map[string]string{"env": "prod"},
			},
			expectError: false,
		},
		{
			name: "provider exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     strings.Repeat("a", MaxProviderLength+1),
				ResourceType: "ec2",
			},
			expectError: true,
			errorText:   "provider length",
		},
		{
			name: "resource_type exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: strings.Repeat("a", MaxResourceTypeLength+1),
			},
			expectError: true,
			errorText:   "resource_type length",
		},
		{
			name: "id exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Id:           strings.Repeat("a", MaxIDLength+1),
			},
			expectError: true,
			errorText:   "id length",
		},
		{
			name: "arn exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Arn:          strings.Repeat("a", MaxARNLength+1),
			},
			expectError: true,
			errorText:   "arn length",
		},
		{
			name: "sku exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          strings.Repeat("a", MaxSKULength+1),
			},
			expectError: true,
			errorText:   "sku length",
		},
		{
			name: "region exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Region:       strings.Repeat("a", MaxRegionLength+1),
			},
			expectError: true,
			errorText:   "region length",
		},
		{
			name: "too many tags",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags:         generateTags(MaxTagsPerResource + 1),
			},
			expectError: true,
			errorText:   "tag count",
		},
		{
			name: "tag key exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags: map[string]string{
					strings.Repeat("k", MaxTagKeyLength+1): "value",
				},
			},
			expectError: true,
			errorText:   "tag key",
		},
		{
			name: "tag value exceeds max length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags: map[string]string{
					"mykey": strings.Repeat("v", MaxTagValueLength+1),
				},
			},
			expectError: true,
			errorText:   `tag value for key "mykey": length`,
		},
		{
			name: "max valid provider length",
			resource: &pbc.ResourceDescriptor{
				Provider:     strings.Repeat("a", MaxProviderLength),
				ResourceType: "ec2",
			},
			expectError: false,
		},
		{
			name: "max valid resource_type length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: strings.Repeat("a", MaxResourceTypeLength),
			},
			expectError: false,
		},
		{
			name: "max valid tags",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags:         generateTags(MaxTagsPerResource),
			},
			expectError: false,
		},
		{
			name: "max valid id length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Id:           strings.Repeat("a", MaxIDLength),
			},
			expectError: false,
		},
		{
			name: "max valid arn length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Arn:          strings.Repeat("a", MaxARNLength),
			},
			expectError: false,
		},
		{
			name: "max valid sku length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          strings.Repeat("a", MaxSKULength),
			},
			expectError: false,
		},
		{
			name: "max valid region length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Region:       strings.Repeat("a", MaxRegionLength),
			},
			expectError: false,
		},
		{
			name: "max valid tag key length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags: map[string]string{
					strings.Repeat("k", MaxTagKeyLength): "value",
				},
			},
			expectError: false,
		},
		{
			name: "max valid tag value length",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags: map[string]string{
					"mykey": strings.Repeat("v", MaxTagValueLength),
				},
			},
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateResourceDescriptor(tc.resource)
			if tc.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorText)
				assert.Equal(t, codes.InvalidArgument, status.Code(err))
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidateBatchCostRequestResourceDescriptorValidation tests that
// ValidateBatchCostRequest calls ValidateResourceDescriptor for each resource.
func TestValidateBatchCostRequestResourceDescriptorValidation(t *testing.T) {
	tests := []struct {
		name        string
		resources   []*pbc.ResourceDescriptor
		expectError bool
		errorText   string
	}{
		{
			name: "valid resources pass validation",
			resources: []*pbc.ResourceDescriptor{
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "azure", ResourceType: "vm"},
			},
			expectError: false,
		},
		{
			name: "first resource invalid",
			resources: []*pbc.ResourceDescriptor{
				{Provider: strings.Repeat("a", MaxProviderLength+1), ResourceType: "ec2"},
				{Provider: "azure", ResourceType: "vm"},
			},
			expectError: true,
			errorText:   "resource at index 0",
		},
		{
			name: "second resource invalid",
			resources: []*pbc.ResourceDescriptor{
				{Provider: "aws", ResourceType: "ec2"},
				{Provider: "azure", ResourceType: strings.Repeat("a", MaxResourceTypeLength+1)},
			},
			expectError: true,
			errorText:   "resource at index 1",
		},
		{
			name: "resource with too many tags",
			resources: []*pbc.ResourceDescriptor{
				{
					Provider:     "aws",
					ResourceType: "ec2",
					Tags:         generateTags(MaxTagsPerResource + 1),
				},
			},
			expectError: true,
			errorText:   "resource at index 0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &pbc.BatchCostRequest{
				QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
				Resources: tc.resources,
			}
			result, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
			if tc.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorText)
				assert.Equal(t, codes.InvalidArgument, status.Code(err))
				assert.Nil(t, result.EarlyResponse, "EarlyResponse must be nil when error is returned")
				// Verify clean error wrapping: the status message (desc) should not
				// contain a nested "rpc error: code =" from an inner gRPC status.
				s, ok := status.FromError(err)
				require.True(t, ok, "expected gRPC status error")
				assert.NotContains(t, s.Message(), "rpc error: code =",
					"nested gRPC error should be unwrapped before wrapping")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// generateTags creates a map with the specified number of tags.
func generateTags(count int) map[string]string {
	tags := make(map[string]string, count)
	for i := range count {
		tags[fmt.Sprintf("key%d", i)] = fmt.Sprintf("value%d", i)
	}
	return tags
}

// BenchmarkServerBatchCost_CustomHandler_NoClone measures the allocation and
// latency of the BatchCostHandler custom path (no proto.Clone).
// Uses a static pre-built response to isolate dispatch overhead from
// per-iteration response construction.
func BenchmarkServerBatchCost_CustomHandler_NoClone(b *testing.B) {
	staticResp := &pbc.BatchCostResponse{
		Results: []*pbc.ResourceCostResult{
			{
				Resource: &pbc.ResourceDescriptor{
					Provider: "aws", ResourceType: "ec2", Region: "us-east-1",
				},
				Result: &pbc.ResourceCostResult_CostData{
					CostData: &pbc.CostData{
						Data: &pbc.CostData_Estimate{
							Estimate: &pbc.EstimateCostResponse{
								Currency:    "USD",
								CostMonthly: 1,
							},
						},
					},
				},
			},
		},
		MaxBatchSize: DefaultMaxBatchSize,
	}

	plugin := &benchmarkStaticBatchPlugin{response: staticResp}
	server := NewServer(plugin)

	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: []*pbc.ResourceDescriptor{
			{Provider: "aws", ResourceType: "ec2", Region: "us-east-1"},
		},
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		resp, err := server.BatchCost(context.Background(), req)
		if err != nil {
			b.Fatalf("BatchCost returned error: %v", err)
		}
		if resp == nil {
			b.Fatal("BatchCost returned nil response")
		}
	}
}

func TestResolveBatchWorkers(t *testing.T) {
	tests := []struct {
		name       string
		configured int
		expected   int
	}{
		{"zero returns default", 0, DefaultBatchWorkers},
		{"negative returns default", -1, DefaultBatchWorkers},
		{"minimum boundary", MinBatchWorkers, MinBatchWorkers},
		{"mid-range passthrough", 25, 25},
		{"maximum boundary", MaxBatchWorkers, MaxBatchWorkers},
		{"above maximum is capped", MaxBatchWorkers + 1, MaxBatchWorkers},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveBatchWorkers(tt.configured)
			assert.Equal(t, tt.expected, got)
		})
	}
}

// BenchmarkServerBatchCost_CancelledContext measures the overhead of the
// cancellation fast-path where no goroutines are launched.
func BenchmarkServerBatchCost_CancelledContext(b *testing.B) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)

	resources := make([]*pbc.ResourceDescriptor, 100)
	for i := range resources {
		resources[i] = &pbc.ResourceDescriptor{
			Provider: "aws", ResourceType: "ec2", Region: "us-east-1",
		}
	}

	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: resources,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancelled

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		resp, err := server.BatchCost(ctx, req)
		if err != nil {
			b.Fatalf("BatchCost returned error: %v", err)
		}
		if len(resp.GetResults()) != 100 {
			b.Fatalf("expected 100 results, got %d", len(resp.GetResults()))
		}
	}
}

// BenchmarkServerBatchCost_Fallback_1000Resources measures memory and throughput
// at MaxBatchSize (1000 resources) to validate the bounded-goroutine approach.
func BenchmarkServerBatchCost_Fallback_1000Resources(b *testing.B) {
	plugin := &batchServerTestPlugin{}
	server := NewServer(plugin)
	server.maxBatchSize = int32(MaxBatchSize)

	resources := make([]*pbc.ResourceDescriptor, MaxBatchSize)
	for i := range resources {
		resources[i] = &pbc.ResourceDescriptor{
			Provider: "aws", ResourceType: "ec2", Region: "us-east-1",
		}
	}

	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
		Resources: resources,
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		resp, err := server.BatchCost(context.Background(), req)
		if err != nil {
			b.Fatalf("BatchCost returned error: %v", err)
		}
		if len(resp.GetResults()) != MaxBatchSize {
			b.Fatalf("expected %d results, got %d", MaxBatchSize, len(resp.GetResults()))
		}
	}
}

// attributesOfSize returns a one-key Struct whose proto.Size is exactly n.
func attributesOfSize(t testing.TB, n int) *structpb.Struct {
	t.Helper()
	for pad := max(0, n-16); pad <= n; pad++ {
		attrs := &structpb.Struct{Fields: map[string]*structpb.Value{
			"p": structpb.NewStringValue(strings.Repeat("x", pad)),
		}}
		if proto.Size(attrs) == n {
			return attrs
		}
	}
	t.Fatalf("no single-key Struct encodes to exactly %d bytes", n)
	return nil
}

// TestDescriptorLimitValues pins the published limits so a change is deliberate.
func TestDescriptorLimitValues(t *testing.T) {
	assert.Equal(t, 65536, MaxAttributesBytes)
	assert.Equal(t, 2048, MaxTagValueLength)
	assert.Equal(t, 128, MaxTagKeyLength)
	assert.Equal(t, 256, MaxTagsPerResource)
}

// TestValidateResourceDescriptorAttributesAndTagBounds covers the attributes size
// bound and the tag value bound at and just past each limit.
func TestValidateResourceDescriptorAttributesAndTagBounds(t *testing.T) {
	base := func() *pbc.ResourceDescriptor {
		return &pbc.ResourceDescriptor{Provider: "kubernetes", ResourceType: "kubernetes:apps/v1:Deployment"}
	}
	withAttrs := func(a *structpb.Struct) *pbc.ResourceDescriptor {
		r := base()
		r.Attributes = a
		return r
	}
	withTagValue := func(n int) *pbc.ResourceDescriptor {
		r := base()
		r.Tags = map[string]string{"policy": strings.Repeat("v", n)}
		return r
	}

	tests := []struct {
		name      string
		resource  *pbc.ResourceDescriptor
		errorText []string
	}{
		{name: "nil attributes", resource: base()},
		{name: "empty attributes", resource: withAttrs(&structpb.Struct{})},
		{name: "attributes at limit", resource: withAttrs(attributesOfSize(t, 65536))},
		{
			name:      "attributes one byte over limit",
			resource:  withAttrs(attributesOfSize(t, 65537)),
			errorText: []string{"attributes", "65537", "65536"},
		},
		{name: "tag value at limit", resource: withTagValue(2048)},
		{
			name:      "tag value one byte over limit",
			resource:  withTagValue(2049),
			errorText: []string{"tag value", "2049", "2048"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateResourceDescriptor(tc.resource)
			if tc.errorText == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
			for _, want := range tc.errorText {
				assert.Contains(t, err.Error(), want)
			}
		})
	}
}

// actualRequestCapture is one GetActualCost call made by the batch fallback.
type actualRequestCapture struct {
	req      *pbc.GetActualCostRequest
	resource *pbc.ResourceDescriptor
}

// actualDescriptorFallbackPlugin has no BatchCost handler. It records each
// actual-cost request, then changes that request.
type actualDescriptorFallbackPlugin struct {
	batchServerTestPlugin

	mu   sync.Mutex
	seen []actualRequestCapture
}

func (p *actualDescriptorFallbackPlugin) GetActualCost(
	_ context.Context,
	req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	//nolint:forcetypeassert // Type assertion guaranteed by proto.Clone contract.
	snap := proto.Clone(req).(*pbc.GetActualCostRequest)
	resource := req.GetResource()
	p.mu.Lock()
	p.seen = append(p.seen, actualRequestCapture{req: snap, resource: resource})
	p.mu.Unlock()
	if resource != nil {
		resource.Provider = "mutated"
		if tags := resource.GetTags(); tags != nil {
			tags["env"] = "changed"
		}
		if attrs := resource.GetAttributes(); attrs != nil {
			attrs.Fields["pulumi:cloudId"] = structpb.NewStringValue("changed")
			attrs.Fields["spec"].GetStructValue().GetFields()["replicas"] = structpb.NewNumberValue(9)
		}
		if lineage := resource.GetLineage(); lineage != nil {
			lineage.Id = "changed"
		}
	}
	if tags := req.GetTags(); tags != nil {
		tags["env"] = "changed"
	}
	return &pbc.GetActualCostResponse{
		Results: []*pbc.ActualCostResult{{Cost: 1, Source: "test"}},
	}, nil
}

func fallbackActualResource(resourceType, id, arn, cloudID string) *pbc.ResourceDescriptor {
	return &pbc.ResourceDescriptor{
		Provider:     "custom",
		ResourceType: resourceType,
		Sku:          "small",
		Region:       "lab-1",
		Id:           id,
		Arn:          arn,
		Tags:         map[string]string{"env": "prod", "name": cloudID},
		Lineage:      &pbc.LineageNode{Id: cloudID},
		Attributes: &structpb.Struct{Fields: map[string]*structpb.Value{
			"pulumi:cloudId": structpb.NewStringValue(cloudID),
			"spec": structpb.NewStructValue(&structpb.Struct{Fields: map[string]*structpb.Value{
				"replicas": structpb.NewNumberValue(2),
			}}),
		}},
	}
}

// TestBatchCostFallbackActualPassesResourceDescriptor checks that a plugin
// without BatchCost receives each item's descriptor, including attributes, and
// that changing the request leaves the batch and the other item alone.
// resource_id, tags, and arn stay set from the item.
func TestBatchCostFallbackActualPassesResourceDescriptor(t *testing.T) {
	plugin := &actualDescriptorFallbackPlugin{}
	server := NewServer(plugin)
	server.batchWorkers = 1

	resources := []*pbc.ResourceDescriptor{
		fallbackActualResource("vm", "vm-1", "arn:vm-1", "i-vm"),
		fallbackActualResource("disk", "", "arn:disk-1", "vol-1"),
	}
	want := make([]*pbc.ResourceDescriptor, len(resources))
	for i, resource := range resources {
		//nolint:forcetypeassert // Type assertion guaranteed by proto.Clone contract.
		want[i] = proto.Clone(resource).(*pbc.ResourceDescriptor)
	}
	req := &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Resources: resources,
		Start:     timestamppb.New(time.Unix(1, 0).UTC()),
		End:       timestamppb.New(time.Unix(2, 0).UTC()),
	}

	resp, err := server.BatchCost(context.Background(), req)
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), len(resources))
	require.Len(t, plugin.seen, len(resources))

	byID := make(map[string]actualRequestCapture, len(plugin.seen))
	for _, call := range plugin.seen {
		byID[call.req.GetResourceId()] = call
	}
	for i, resource := range want {
		id := defaultActualResourceID(resource)
		call, ok := byID[id]
		require.Truef(t, ok, "no GetActualCost call for %s", id)
		assertActualFallbackItem(t, call, resources[i], resource, resp.GetResults()[i].GetResource())
	}
}

func assertActualFallbackItem(
	t *testing.T,
	call actualRequestCapture,
	live, want, echoed *pbc.ResourceDescriptor,
) {
	t.Helper()
	id := defaultActualResourceID(want)
	if call.req.GetResourceId() != id {
		t.Fatalf("resource_id = %q, want %q", call.req.GetResourceId(), id)
	}
	if call.req.GetArn() != want.GetArn() {
		t.Fatalf("arn = %q, want %q", call.req.GetArn(), want.GetArn())
	}
	if !maps.Equal(call.req.GetTags(), want.GetTags()) {
		t.Fatalf("tags = %v, want %v", call.req.GetTags(), want.GetTags())
	}
	if call.req.GetResource() == nil {
		t.Fatalf("GetActualCostRequest.resource is unset for %s", id)
	}
	if !proto.Equal(call.req.GetResource(), want) {
		t.Fatalf("GetActualCostRequest.resource for %s = %v, want %v", id, call.req.GetResource(), want)
	}
	if call.resource == live {
		t.Fatalf("GetActualCost for %s received the batch descriptor, want a copy", id)
	}
	if call.resource.GetAttributes() == live.GetAttributes() {
		t.Fatalf("GetActualCost for %s shares attributes with the batch request", id)
	}
	if !proto.Equal(live, want) {
		t.Fatalf("batch resource %s changed after the handler mutated its request: %v", id, live)
	}
	if !proto.Equal(echoed, want) {
		t.Fatalf("result resource %s = %v, want %v", id, echoed, want)
	}
}

// TestValidateBatchCostRequestRejectsOversizeAttributes checks the bound applies to
// each resource of a BatchCost request.
func TestValidateBatchCostRequestRejectsOversizeAttributes(t *testing.T) {
	req := &pbc.BatchCostRequest{Resources: []*pbc.ResourceDescriptor{
		{Provider: "aws", ResourceType: "ec2", Attributes: attributesOfSize(t, 1024)},
		{Provider: "aws", ResourceType: "ec2", Attributes: attributesOfSize(t, MaxAttributesBytes+1)},
	}}
	_, err := ValidateBatchCostRequest(req, DefaultMaxBatchSize)
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	assert.Contains(t, err.Error(), "attributes")
}

// BenchmarkValidateResourceDescriptor_WithAttributes measures the attributes size check.
func BenchmarkValidateResourceDescriptor_WithAttributes(b *testing.B) {
	resource := &pbc.ResourceDescriptor{
		Provider:     "kubernetes",
		ResourceType: "kubernetes:apps/v1:Deployment",
		Attributes:   attributesOfSize(b, 4096),
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := ValidateResourceDescriptor(resource); err != nil {
			b.Fatal(err)
		}
	}
}
