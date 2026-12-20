//nolint:testpackage // Tests the unexported descriptorClone implementation.
package pluginsdk

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func descriptorCloneTestCases() map[string]*pbc.ResourceDescriptor {
	zero := 0.0

	return map[string]*pbc.ResourceDescriptor{
		"nil":   nil,
		"empty": {},
		"scalars only": {
			Provider: "aws", ResourceType: "ec2", Sku: "m5.large",
			Region: "us-east-1", Id: "web-1",
			Arn: "arn:aws:ec2:us-east-1:123456789012:instance/i-1234567890abcdef0",
		},
		"all fields": resourceDescriptorAllFields(),
		"empty attributes": {
			Provider: "custom", ResourceType: "vm",
			Attributes: &structpb.Struct{},
		},
		"lineage chain": {
			Provider: "aws", ResourceType: "ec2", Id: "i-1",
			Lineage: &pbc.LineageNode{
				Id:     "child",
				Parent: &pbc.LineageNode{Id: "parent"},
			},
		},
		"optional explicit zero preserved": {
			Provider:              "gcp",
			ResourceType:          "compute_engine",
			UtilizationPercentage: &zero,
			GrowthRate:            &zero,
		},
	}
}

// TestDescriptorCloneMatchesProtoClone verifies the manual copy produces a
// message equal to both the original and the old proto.Clone result, across
// representative field combinations.
func TestDescriptorCloneMatchesProtoClone(t *testing.T) {
	for name, original := range descriptorCloneTestCases() {
		t.Run(name, func(t *testing.T) {
			got := descriptorClone(original)
			if original == nil {
				if got != nil {
					t.Fatalf("descriptorClone(nil) = %v, want nil", got)
				}
				return
			}
			if got == original {
				t.Fatal("descriptorClone returned the input pointer, want a copy")
			}
			if !proto.Equal(original, got) {
				t.Fatalf("clone not equal to original:\noriginal: %v\nclone:    %v", original, got)
			}
			//nolint:forcetypeassert // Type assertion guaranteed by proto.Clone contract.
			want := proto.Clone(original).(*pbc.ResourceDescriptor)
			if !proto.Equal(want, got) {
				t.Fatalf("clone differs from proto.Clone result:\nproto.Clone: %v\nmanual:      %v", want, got)
			}
		})
	}
}

// TestDescriptorCloneIndependence verifies mutating the clone (map entries,
// optional pointers, lineage, and attributes) never leaks back into the original.
func TestDescriptorCloneIndependence(t *testing.T) {
	original := resourceDescriptorAllFields()

	clone := descriptorClone(original)
	if clone.GetAttributes() == nil {
		t.Fatal("descriptorClone dropped attributes")
	}
	if clone.GetAttributes() == original.GetAttributes() {
		t.Fatal("descriptorClone shares attributes with the original")
	}
	clone.GetTags()["env"] = "staging"
	clone.GetTags()["team"] = "platform"
	*clone.UtilizationPercentage = 0.1
	*clone.GrowthRate = 0.9
	clone.GetLineage().Id = "changed"
	clone.GetAttributes().GetFields()["pulumi:cloudId"] = structpb.NewStringValue("changed")
	clone.GetAttributes().GetFields()["spec"].GetStructValue().GetFields()["replicas"] = structpb.NewNumberValue(9)

	if !proto.Equal(original, resourceDescriptorAllFields()) {
		t.Fatalf("original descriptor mutated via clone: %v", original)
	}
}

// TestDescriptorCloneCoversEveryField fails when ResourceDescriptor gains a field
// that the fixture leaves unset, or that descriptorClone does not copy.
func TestDescriptorCloneCoversEveryField(t *testing.T) {
	original := resourceDescriptorAllFields()
	message := original.ProtoReflect()
	fields := message.Descriptor().Fields()
	for i := range fields.Len() {
		fd := fields.Get(i)
		if !message.Has(fd) {
			t.Errorf("fixture leaves %s unset; descriptorClone must be tested with every field set", fd.Name())
		}
	}
	if t.Failed() {
		return
	}
	got := descriptorClone(original)
	//nolint:forcetypeassert // Type assertion guaranteed by proto.Clone contract.
	want := proto.Clone(original).(*pbc.ResourceDescriptor)
	if !proto.Equal(got, want) {
		t.Fatalf("clone differs from proto.Clone:\nclone: %v\nproto.Clone: %v", got, want)
	}
}

func resourceDescriptorAllFields() *pbc.ResourceDescriptor {
	utilization := 0.75
	growthRate := 0.05
	return &pbc.ResourceDescriptor{
		Provider: "custom", ResourceType: "vm", Sku: "small",
		Region: "lab-1",
		Tags: map[string]string{
			"app": "web",
			"env": "production",
		},
		UtilizationPercentage: &utilization,
		Id:                    "vm-1",
		Arn:                   "arn:vm-1",
		GrowthType:            pbc.GrowthType_GROWTH_TYPE_EXPONENTIAL,
		GrowthRate:            &growthRate,
		Lineage: &pbc.LineageNode{
			Id:     "child",
			Parent: &pbc.LineageNode{Id: "parent"},
		},
		Attributes: &structpb.Struct{Fields: map[string]*structpb.Value{
			"pulumi:cloudId": structpb.NewStringValue("i-1"),
			"spec": structpb.NewStructValue(&structpb.Struct{Fields: map[string]*structpb.Value{
				"replicas": structpb.NewNumberValue(2),
			}}),
		}},
	}
}

// TestDescriptorClonePreservesUnknownFields verifies unknown wire fields
// survive the manual copy, matching proto.Clone behavior.
func TestDescriptorClonePreservesUnknownFields(t *testing.T) {
	original := &pbc.ResourceDescriptor{Provider: "aws", ResourceType: "ec2"}
	// Field 99, varint 7 — not part of the ResourceDescriptor schema.
	unknown := []byte{0xF8, 0x06, 0x07}
	original.ProtoReflect().SetUnknown(unknown)

	clone := descriptorClone(original)
	if got := clone.ProtoReflect().GetUnknown(); string(got) != string(unknown) {
		t.Fatalf("unknown fields not preserved: got %x, want %x", got, unknown)
	}
	if !proto.Equal(original, clone) {
		t.Fatalf("clone with unknown fields not equal to original: %v", clone)
	}
}
