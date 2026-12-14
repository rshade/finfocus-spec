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

// Package descriptorlimits holds the production size limits of ResourceDescriptor.
// pluginsdk and sdk/go/testing share it, because testing cannot import pluginsdk.
package descriptorlimits

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Field limits. Lengths are in bytes; MaxAttributesBytes is the encoded size.
const (
	MaxTagsPerResource    = 256
	MaxProviderLength     = 32
	MaxResourceTypeLength = 256
	MaxIDLength           = 1024
	MaxARNLength          = 2048
	MaxSKULength          = 128
	MaxRegionLength       = 64
	MaxTagKeyLength       = 128
	MaxTagValueLength     = 2048
	MaxAttributesBytes    = 64 << 10
)

// Problem describes the first limit resource exceeds, or returns an empty string.
// A valid resource without attributes costs no allocation.
func Problem(resource *pbc.ResourceDescriptor) string {
	if resource == nil {
		return "resource descriptor must not be nil"
	}
	if n := len(resource.GetProvider()); n > MaxProviderLength {
		return tooLong("provider", n, MaxProviderLength)
	}
	if n := len(resource.GetResourceType()); n > MaxResourceTypeLength {
		return tooLong("resource_type", n, MaxResourceTypeLength)
	}
	if n := len(resource.GetId()); n > MaxIDLength {
		return tooLong("id", n, MaxIDLength)
	}
	if n := len(resource.GetArn()); n > MaxARNLength {
		return tooLong("arn", n, MaxARNLength)
	}
	if n := len(resource.GetSku()); n > MaxSKULength {
		return tooLong("sku", n, MaxSKULength)
	}
	if n := len(resource.GetRegion()); n > MaxRegionLength {
		return tooLong("region", n, MaxRegionLength)
	}
	return inputsProblem(resource)
}

func tooLong(field string, length, limit int) string {
	return fmt.Sprintf("%s length %d exceeds maximum %d", field, length, limit)
}

func inputsProblem(resource *pbc.ResourceDescriptor) string {
	tags := resource.GetTags()
	if len(tags) > MaxTagsPerResource {
		return fmt.Sprintf("tag count %d exceeds maximum %d", len(tags), MaxTagsPerResource)
	}
	for key, value := range tags {
		if len(key) > MaxTagKeyLength {
			return fmt.Sprintf("tag key %q: length %d exceeds maximum %d", key, len(key), MaxTagKeyLength)
		}
		if len(value) > MaxTagValueLength {
			return fmt.Sprintf("tag value for key %q: length %d exceeds maximum %d",
				key, len(value), MaxTagValueLength)
		}
	}
	if attrs := resource.GetAttributes(); attrs != nil {
		if size := proto.Size(attrs); size > MaxAttributesBytes {
			return fmt.Sprintf("attributes size %d bytes exceeds maximum %d", size, MaxAttributesBytes)
		}
	}
	return ""
}
