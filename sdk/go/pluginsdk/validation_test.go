package pluginsdk_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestValidateProjectedCostRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     *pbc.GetProjectedCostRequest
		wantErr error
	}{
		{
			name:    "nil request returns error",
			req:     nil,
			wantErr: pluginsdk.ErrProjectedCostRequestNil,
		},
		{
			name:    "nil resource returns error",
			req:     &pbc.GetProjectedCostRequest{Resource: nil},
			wantErr: pluginsdk.ErrProjectedCostResourceNil,
		},
		{
			name:    "unset resource field returns error",
			req:     &pbc.GetProjectedCostRequest{}, // Resource field not set at all
			wantErr: pluginsdk.ErrProjectedCostResourceNil,
		},
		{
			name: "empty provider returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostProviderEmpty,
		},
		{
			name: "empty resource_type returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostResourceTypeEmpty,
		},
		{
			name: "empty sku returns error with mapping guidance",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "",
					Region:       "us-east-1",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostSkuEmpty,
		},
		{
			name: "empty region returns error with mapping guidance",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostRegionEmpty,
		},
		{
			name: "valid request returns nil",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: nil,
		},
		{
			name: "utilization too high returns error",
			req: &pbc.GetProjectedCostRequest{
				UtilizationPercentage: 1.1,
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
		{
			name: "utilization too low returns error",
			req: &pbc.GetProjectedCostRequest{
				UtilizationPercentage: -0.1,
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
		{
			name: "resource utilization override too high returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:              "aws",
					ResourceType:          "ec2",
					Sku:                   "t3.micro",
					Region:                "us-east-1",
					UtilizationPercentage: proto.Float64(1.1),
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.ValidateProjectedCostRequest(tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateProjectedCostRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateProjectedCostRequest_ErrorMessages(t *testing.T) {
	t.Run("sku error contains mapping guidance", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "",
				Region:       "us-east-1",
			},
		}
		err := pluginsdk.ValidateProjectedCostRequest(req)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		errMsg := err.Error()
		if !strings.Contains(errMsg, "mapping helpers") {
			t.Errorf("error message should contain mapping guidance, got: %s", errMsg)
		}
	})

	t.Run("region error contains mapping guidance", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "t3.micro",
				Region:       "",
			},
		}
		err := pluginsdk.ValidateProjectedCostRequest(req)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		errMsg := err.Error()
		if !strings.Contains(errMsg, "mapping helpers") {
			t.Errorf("error message should contain mapping guidance, got: %s", errMsg)
		}
	})
}

func TestValidateActualCostRequest(t *testing.T) {
	now := time.Now()
	startTime := timestamppb.New(now.Add(-time.Hour))
	endTime := timestamppb.New(now)

	tests := []struct {
		name    string
		req     *pbc.GetActualCostRequest
		wantErr error
	}{
		{
			name:    "nil request returns error",
			req:     nil,
			wantErr: pluginsdk.ErrActualCostRequestNil,
		},
		{
			name: "empty resource_id returns error",
			req: &pbc.GetActualCostRequest{
				ResourceId: "",
				Start:      startTime,
				End:        endTime,
			},
			wantErr: pluginsdk.ErrActualCostResourceIDEmpty,
		},
		{
			name: "nil start_time returns error",
			req: &pbc.GetActualCostRequest{
				ResourceId: "i-abc123",
				Start:      nil,
				End:        endTime,
			},
			wantErr: pluginsdk.ErrActualCostStartTimeNil,
		},
		{
			name: "nil end_time returns error",
			req: &pbc.GetActualCostRequest{
				ResourceId: "i-abc123",
				Start:      startTime,
				End:        nil,
			},
			wantErr: pluginsdk.ErrActualCostEndTimeNil,
		},
		{
			name: "end_time before start_time returns error",
			req: &pbc.GetActualCostRequest{
				ResourceId: "i-abc123",
				Start:      endTime,   // later time
				End:        startTime, // earlier time
			},
			wantErr: pluginsdk.ErrActualCostTimeRangeInvalid,
		},
		{
			name: "end_time equal to start_time returns error",
			req: &pbc.GetActualCostRequest{
				ResourceId: "i-abc123",
				Start:      startTime,
				End:        startTime, // same time
			},
			wantErr: pluginsdk.ErrActualCostTimeRangeInvalid,
		},
		{
			name: "valid request returns nil",
			req: &pbc.GetActualCostRequest{
				ResourceId: "i-abc123",
				Start:      startTime,
				End:        endTime,
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.ValidateActualCostRequest(tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateActualCostRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateSupportsResponse(t *testing.T) {
	tests := []struct {
		name    string
		res     *pbc.SupportsResponse
		wantErr error
	}{
		{
			name:    "nil response returns error",
			res:     nil,
			wantErr: pluginsdk.ErrSupportsResponseNil,
		},
		{
			name: "valid response with metrics returns nil",
			res: &pbc.SupportsResponse{
				Supported: true,
				SupportedMetrics: []pbc.MetricKind{
					pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT,
				},
			},
			wantErr: nil,
		},
		{
			name: "METRIC_KIND_UNSPECIFIED returns error",
			res: &pbc.SupportsResponse{
				Supported: true,
				SupportedMetrics: []pbc.MetricKind{
					pbc.MetricKind_METRIC_KIND_UNSPECIFIED,
				},
			},
			wantErr: pluginsdk.ErrMetricKindInvalid,
		},
		{
			name: "invalid metric kind returns error",
			res: &pbc.SupportsResponse{
				Supported: true,
				SupportedMetrics: []pbc.MetricKind{
					999,
				},
			},
			wantErr: pluginsdk.ErrMetricKindInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.ValidateSupportsResponse(tt.res)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateSupportsResponse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateActualCostRequest_TimeRangeEdgeCases(t *testing.T) {
	t.Run("one nanosecond difference is valid", func(t *testing.T) {
		now := time.Now()
		req := &pbc.GetActualCostRequest{
			ResourceId: "i-abc123",
			Start:      timestamppb.New(now),
			End:        timestamppb.New(now.Add(time.Nanosecond)),
		}
		err := pluginsdk.ValidateActualCostRequest(req)
		if err != nil {
			t.Errorf("expected nil error for 1ns difference, got: %v", err)
		}
	})

	t.Run("one nanosecond difference (end before start) returns error", func(t *testing.T) {
		now := time.Now()
		req := &pbc.GetActualCostRequest{
			ResourceId: "i-abc123",
			Start:      timestamppb.New(now),
			End:        timestamppb.New(now.Add(-time.Nanosecond)), // End time is 1ns before Start time
		}
		err := pluginsdk.ValidateActualCostRequest(req)
		if !errors.Is(err, pluginsdk.ErrActualCostTimeRangeInvalid) {
			t.Errorf("expected ErrActualCostTimeRangeInvalid for 1ns end before start, got: %v", err)
		}
	})

	t.Run("large time range is valid", func(t *testing.T) {
		now := time.Now()
		req := &pbc.GetActualCostRequest{
			ResourceId: "i-abc123",
			Start:      timestamppb.New(now.Add(-365 * 24 * time.Hour)), // 1 year ago
			End:        timestamppb.New(now),
		}
		err := pluginsdk.ValidateActualCostRequest(req)
		if err != nil {
			t.Errorf("expected nil error for large time range, got: %v", err)
		}
	})
}

// Benchmarks for validation functions.
func BenchmarkValidateProjectedCostRequest_Valid(b *testing.B) {
	req := &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "aws",
			ResourceType: "ec2",
			Sku:          "t3.micro",
			Region:       "us-east-1",
		},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateProjectedCostRequest(req)
	}
}

func BenchmarkValidateProjectedCostRequest_Invalid_EmptyProvider(b *testing.B) {
	req := &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "",
			ResourceType: "ec2",
			Sku:          "t3.micro",
			Region:       "us-east-1",
		},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateProjectedCostRequest(req)
	}
}

func BenchmarkValidateActualCostRequest_Valid(b *testing.B) {
	now := time.Now()
	req := &pbc.GetActualCostRequest{
		ResourceId: "i-abc123",
		Start:      timestamppb.New(now.Add(-time.Hour)),
		End:        timestamppb.New(now),
	}
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateActualCostRequest(req)
	}
}

func BenchmarkValidateActualCostRequest_Invalid_EmptyResourceID(b *testing.B) {
	now := time.Now()
	req := &pbc.GetActualCostRequest{
		ResourceId: "",
		Start:      timestamppb.New(now.Add(-time.Hour)),
		End:        timestamppb.New(now),
	}
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateActualCostRequest(req)
	}
}

// BenchmarkIsValidMetricKind validates the zero-allocation claim for metric kind validation.
// This benchmark verifies that the validMetricKinds package-level slice optimization
// achieves the documented performance: ~5-12 ns/op with 0 allocs/op.
func BenchmarkIsValidMetricKind(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.IsValidMetricKind(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT)
	}
}

// BenchmarkIsValidMetricKind_Invalid benchmarks validation of invalid metric kinds.
func BenchmarkIsValidMetricKind_Invalid(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.IsValidMetricKind(pbc.MetricKind_METRIC_KIND_UNSPECIFIED)
	}
}

// BenchmarkIsUtilizationValid validates the zero-allocation claim for utilization validation.
func BenchmarkIsUtilizationValid(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.IsUtilizationValid(0.75)
	}
}

// BenchmarkIsUtilizationValid_Invalid benchmarks validation of invalid utilization values.
func BenchmarkIsUtilizationValid_Invalid(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.IsUtilizationValid(1.5)
	}
}

func TestValidateProjectedCostRequestLenient(t *testing.T) {
	tests := []struct {
		name    string
		req     *pbc.GetProjectedCostRequest
		wantErr error
	}{
		{
			name:    "nil request returns error",
			req:     nil,
			wantErr: pluginsdk.ErrProjectedCostRequestNil,
		},
		{
			name:    "nil resource returns error",
			req:     &pbc.GetProjectedCostRequest{Resource: nil},
			wantErr: pluginsdk.ErrProjectedCostResourceNil,
		},
		{
			name:    "unset resource field returns error",
			req:     &pbc.GetProjectedCostRequest{},
			wantErr: pluginsdk.ErrProjectedCostResourceNil,
		},
		{
			name: "empty provider returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "",
					ResourceType: "ec2",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostProviderEmpty,
		},
		{
			name: "empty resource_type returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "",
				},
			},
			wantErr: pluginsdk.ErrProjectedCostResourceTypeEmpty,
		},
		{
			name: "empty sku is ALLOWED in lenient mode",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "",
					Region:       "us-east-1",
				},
			},
			wantErr: nil, // No error - lenient mode allows empty SKU
		},
		{
			name: "empty region is ALLOWED in lenient mode",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "",
				},
			},
			wantErr: nil, // No error - lenient mode allows empty region
		},
		{
			name: "both sku and region empty is ALLOWED in lenient mode",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "",
					Region:       "",
				},
			},
			wantErr: nil, // No error - lenient mode allows sparse properties
		},
		{
			name: "valid complete request returns nil",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "t3.micro",
					Region:       "us-east-1",
				},
			},
			wantErr: nil,
		},
		{
			name: "sparse old state properties passes validation",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Tags: map[string]string{
						"instanceType": "t3.medium",
						// availabilityZone missing
						// monitoring missing
					},
					// SKU and region extracted from tags - may be empty
					Sku:    "",
					Region: "",
				},
			},
			wantErr: nil, // Lenient mode allows this
		},
		{
			name: "utilization too high still returns error",
			req: &pbc.GetProjectedCostRequest{
				UtilizationPercentage: 1.1,
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "",
					Region:       "",
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
		{
			name: "utilization too low still returns error",
			req: &pbc.GetProjectedCostRequest{
				UtilizationPercentage: -0.1,
				Resource: &pbc.ResourceDescriptor{
					Provider:     "aws",
					ResourceType: "ec2",
					Sku:          "",
					Region:       "",
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
		{
			name: "resource utilization override too high still returns error",
			req: &pbc.GetProjectedCostRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:              "aws",
					ResourceType:          "ec2",
					Sku:                   "",
					Region:                "",
					UtilizationPercentage: proto.Float64(1.1),
				},
			},
			wantErr: pluginsdk.ErrUtilizationOutOfRange,
		},
		{
			name: "valid utilization with sparse properties passes",
			req: &pbc.GetProjectedCostRequest{
				UtilizationPercentage: 0.75,
				Resource: &pbc.ResourceDescriptor{
					Provider:              "aws",
					ResourceType:          "ec2",
					Sku:                   "",
					Region:                "",
					UtilizationPercentage: proto.Float64(0.5),
				},
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.ValidateProjectedCostRequestLenient(tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateProjectedCostRequestLenient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateProjectedCostRequestLenient_DifferenceFromStrictValidation(t *testing.T) {
	t.Run("strict validation rejects empty sku", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "",
				Region:       "us-east-1",
			},
		}

		// Strict validation should fail
		err := pluginsdk.ValidateProjectedCostRequest(req)
		if err == nil {
			t.Error("ValidateProjectedCostRequest() expected error for empty sku, got nil")
		}
		if !errors.Is(err, pluginsdk.ErrProjectedCostSkuEmpty) {
			t.Errorf("ValidateProjectedCostRequest() expected ErrProjectedCostSkuEmpty, got %v", err)
		}

		// Lenient validation should pass
		err = pluginsdk.ValidateProjectedCostRequestLenient(req)
		if err != nil {
			t.Errorf("ValidateProjectedCostRequestLenient() unexpected error: %v", err)
		}
	})

	t.Run("strict validation rejects empty region", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "t3.micro",
				Region:       "",
			},
		}

		// Strict validation should fail
		err := pluginsdk.ValidateProjectedCostRequest(req)
		if err == nil {
			t.Error("ValidateProjectedCostRequest() expected error for empty region, got nil")
		}
		if !errors.Is(err, pluginsdk.ErrProjectedCostRegionEmpty) {
			t.Errorf("ValidateProjectedCostRequest() expected ErrProjectedCostRegionEmpty, got %v", err)
		}

		// Lenient validation should pass
		err = pluginsdk.ValidateProjectedCostRequestLenient(req)
		if err != nil {
			t.Errorf("ValidateProjectedCostRequestLenient() unexpected error: %v", err)
		}
	})

	t.Run("both validations accept complete requests", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Sku:          "t3.micro",
				Region:       "us-east-1",
			},
		}

		// Both should pass
		if err := pluginsdk.ValidateProjectedCostRequest(req); err != nil {
			t.Errorf("ValidateProjectedCostRequest() unexpected error: %v", err)
		}
		if err := pluginsdk.ValidateProjectedCostRequestLenient(req); err != nil {
			t.Errorf("ValidateProjectedCostRequestLenient() unexpected error: %v", err)
		}
	})

	t.Run("both validations reject structural errors", func(t *testing.T) {
		req := &pbc.GetProjectedCostRequest{
			Resource: &pbc.ResourceDescriptor{
				Provider:     "",
				ResourceType: "ec2",
				Sku:          "t3.micro",
				Region:       "us-east-1",
			},
		}

		// Both should fail with same error
		strictErr := pluginsdk.ValidateProjectedCostRequest(req)
		lenientErr := pluginsdk.ValidateProjectedCostRequestLenient(req)

		if !errors.Is(strictErr, pluginsdk.ErrProjectedCostProviderEmpty) {
			t.Errorf("ValidateProjectedCostRequest() expected ErrProjectedCostProviderEmpty, got %v", strictErr)
		}
		if !errors.Is(lenientErr, pluginsdk.ErrProjectedCostProviderEmpty) {
			t.Errorf("ValidateProjectedCostRequestLenient() expected ErrProjectedCostProviderEmpty, got %v", lenientErr)
		}
	})
}

// BenchmarkValidateProjectedCostRequestLenient validates the zero-allocation claim.
func BenchmarkValidateProjectedCostRequestLenient(b *testing.B) {
	req := &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "aws",
			ResourceType: "ec2",
			Sku:          "",
			Region:       "",
		},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = pluginsdk.ValidateProjectedCostRequestLenient(req)
	}
}

func newActualCostRequestWithResource(resource *pbc.ResourceDescriptor) *pbc.GetActualCostRequest {
	now := time.Now()
	return &pbc.GetActualCostRequest{
		ResourceId: "i-abc123",
		Start:      timestamppb.New(now.Add(-time.Hour)),
		End:        timestamppb.New(now),
		Resource:   resource,
	}
}

func TestValidateActualCostRequest_Resource(t *testing.T) {
	smallAttrs, attrErr := structpb.NewStruct(map[string]any{"sku": map[string]any{"capacity": 3}})
	if attrErr != nil {
		t.Fatal(attrErr)
	}
	oversizedAttrs := &structpb.Struct{Fields: map[string]*structpb.Value{
		"p": structpb.NewStringValue(strings.Repeat("x", pluginsdk.MaxAttributesBytes)),
	}}

	valid := []struct {
		name     string
		resource *pbc.ResourceDescriptor
	}{
		{name: "nil resource is skipped", resource: nil},
		{name: "empty resource passes length checks", resource: &pbc.ResourceDescriptor{}},
		{
			name: "full resource with attributes",
			resource: &pbc.ResourceDescriptor{
				Provider:     "azure",
				ResourceType: "azure-native:compute:VirtualMachineScaleSet",
				Sku:          "Standard_D2s_v3",
				Region:       "eastus",
				Tags:         map[string]string{"team": "platform"},
				Attributes:   smallAttrs,
			},
		},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			if err := pluginsdk.ValidateActualCostRequest(newActualCostRequestWithResource(tt.resource)); err != nil {
				t.Errorf("ValidateActualCostRequest() error = %v, want nil", err)
			}
		})
	}

	invalid := []struct {
		name        string
		resource    *pbc.ResourceDescriptor
		errContains string
	}{
		{
			name:        "oversized attributes",
			resource:    &pbc.ResourceDescriptor{Provider: "aws", ResourceType: "ec2", Attributes: oversizedAttrs},
			errContains: "attributes",
		},
		{
			name: "tag value too long",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: "ec2",
				Tags:         map[string]string{"k": strings.Repeat("v", pluginsdk.MaxTagValueLength+1)},
			},
			errContains: "tag value",
		},
		{
			name: "resource_type too long",
			resource: &pbc.ResourceDescriptor{
				Provider:     "aws",
				ResourceType: strings.Repeat("t", pluginsdk.MaxResourceTypeLength+1),
			},
			errContains: "resource_type",
		},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.ValidateActualCostRequest(newActualCostRequestWithResource(tt.resource))
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("ValidateActualCostRequest() code = %v, want InvalidArgument (err %v)", status.Code(err), err)
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("error %q should contain %q", err.Error(), tt.errContains)
			}
		})
	}

	t.Run("existing checks run before the descriptor", func(t *testing.T) {
		req := newActualCostRequestWithResource(&pbc.ResourceDescriptor{Attributes: oversizedAttrs})
		req.ResourceId = ""
		if err := pluginsdk.ValidateActualCostRequest(req); !errors.Is(err, pluginsdk.ErrActualCostResourceIDEmpty) {
			t.Errorf("ValidateActualCostRequest() error = %v, want %v", err, pluginsdk.ErrActualCostResourceIDEmpty)
		}
	})
}

func TestValidateActualCostRequest_ResourceAllocations(t *testing.T) {
	shapes := map[string]*pbc.GetActualCostRequest{
		"nil resource": newActualCostRequestWithResource(nil),
		"resource without attributes": newActualCostRequestWithResource(&pbc.ResourceDescriptor{
			Provider:     "aws",
			ResourceType: "ec2",
			Sku:          "t3.micro",
			Region:       "us-east-1",
			Tags:         map[string]string{"team": "platform"},
		}),
	}
	for name, req := range shapes {
		t.Run(name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(100, func() {
				_ = pluginsdk.ValidateActualCostRequest(req)
			})
			if allocs != 0 {
				t.Errorf("ValidateActualCostRequest() allocs = %v, want 0", allocs)
			}
		})
	}
}

func BenchmarkValidateActualCostRequest_WithResource(b *testing.B) {
	req := newActualCostRequestWithResource(&pbc.ResourceDescriptor{
		Provider:     "aws",
		ResourceType: "ec2",
		Sku:          "t3.micro",
		Region:       "us-east-1",
		Tags:         map[string]string{"team": "platform"},
	})
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateActualCostRequest(req)
	}
}

func supportLifecycleForValidation() *pbc.SupportLifecycle {
	return &pbc.SupportLifecycle{
		Product:      "postgresql",
		CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
		Phases: []*pbc.SupportPhaseWindow{
			{
				Phase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
				Start: timestamppb.New(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
				End:   timestamppb.New(time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)),
			},
			{
				Phase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
				Start: timestamppb.New(time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)),
			},
		},
	}
}

func TestValidateCostResponsesSupportLifecycle(t *testing.T) {
	overlapping := supportLifecycleForValidation()
	overlapping.Phases[0].End = timestamppb.New(time.Date(2027, 8, 1, 0, 0, 0, 0, time.UTC))
	dryRun := &pbc.DryRunResponse{}

	tests := []struct {
		name     string
		validate func() error
		wantErr  error
		wantText string
	}{
		{
			name: "projected response with a lifecycle is valid",
			validate: func() error {
				return pluginsdk.ValidateGetProjectedCostResponse(&pbc.GetProjectedCostResponse{
					CostPerMonth: 100, SupportLifecycle: supportLifecycleForValidation(),
				})
			},
		},
		{
			name: "projected dry-run response with a lifecycle is rejected",
			validate: func() error {
				return pluginsdk.ValidateGetProjectedCostResponse(&pbc.GetProjectedCostResponse{
					DryRunResult: dryRun, SupportLifecycle: supportLifecycleForValidation(),
				})
			},
			wantErr: pluginsdk.ErrSupportLifecycleWithDryRun,
		},
		{
			name: "projected response with an overlapping window names the end",
			validate: func() error {
				return pluginsdk.ValidateGetProjectedCostResponse(&pbc.GetProjectedCostResponse{
					CostPerMonth: 100, SupportLifecycle: overlapping,
				})
			},
			wantErr:  pluginsdk.ErrInvalidSupportLifecycle,
			wantText: "support_lifecycle.phases[0].end",
		},
		{
			name: "estimate response with a lifecycle is valid",
			validate: func() error {
				return pluginsdk.ValidateEstimateCostResponse(&pbc.EstimateCostResponse{
					CostMonthly: 100, SupportLifecycle: supportLifecycleForValidation(),
				})
			},
		},
		{
			name: "estimate response with an overlapping window names the end",
			validate: func() error {
				return pluginsdk.ValidateEstimateCostResponse(&pbc.EstimateCostResponse{
					CostMonthly: 100, SupportLifecycle: overlapping,
				})
			},
			wantErr:  pluginsdk.ErrInvalidSupportLifecycle,
			wantText: "support_lifecycle.phases[0].end",
		},
		{
			name: "projected response without a lifecycle is valid",
			validate: func() error {
				return pluginsdk.ValidateGetProjectedCostResponse(&pbc.GetProjectedCostResponse{CostPerMonth: 100})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.validate()
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
			assert.Contains(t, err.Error(), tt.wantText)
		})
	}
}

func TestOldPayloadsWithoutSupportFieldsStillValidate(t *testing.T) {
	projected := &pbc.GetProjectedCostResponse{CostPerMonth: 42, Currency: "USD", UnitPrice: 0.5}
	estimate := &pbc.EstimateCostResponse{CostMonthly: 42, Currency: "USD"}

	projectedBytes, err := proto.Marshal(projected)
	require.NoError(t, err)
	var decodedProjected pbc.GetProjectedCostResponse
	require.NoError(t, proto.Unmarshal(projectedBytes, &decodedProjected))
	require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(&decodedProjected))
	assert.Nil(t, decodedProjected.GetSupportLifecycle())

	estimateBytes, err := proto.Marshal(estimate)
	require.NoError(t, err)
	var decodedEstimate pbc.EstimateCostResponse
	require.NoError(t, proto.Unmarshal(estimateBytes, &decodedEstimate))
	require.NoError(t, pluginsdk.ValidateEstimateCostResponse(&decodedEstimate))
	assert.Nil(t, decodedEstimate.GetSupportLifecycle())
}

func BenchmarkValidateGetProjectedCostResponse_WithSupportLifecycle(b *testing.B) {
	resp := &pbc.GetProjectedCostResponse{
		UnitPrice:        0.05,
		Currency:         "USD",
		CostPerMonth:     36.50,
		SupportLifecycle: supportLifecycleForValidation(),
	}
	b.ReportAllocs()
	for range b.N {
		_ = pluginsdk.ValidateGetProjectedCostResponse(resp)
	}
}
