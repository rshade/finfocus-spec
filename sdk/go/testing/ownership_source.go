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
	"errors"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidOwnershipRecord is wrapped by every ValidateOwnershipRecord failure.
	ErrInvalidOwnershipRecord = errors.New("invalid ownership record")
	// ErrInvalidResolveOwnershipRequest is wrapped by an ownership source request that is
	// empty, over the batch cap, or holds an invalid resource.
	ErrInvalidResolveOwnershipRequest = errors.New("invalid resolve ownership request")
	// ErrInvalidResolveOwnershipResponse is wrapped by an ownership source response with the
	// wrong result count, a nil result, or a bad per-resource error. A bad
	// record wraps ErrInvalidOwnershipRecord instead.
	ErrInvalidResolveOwnershipResponse = errors.New("invalid resolve ownership response")
)

// ValidateResolveOwnershipRequest validates an ownership source batch: 1 to
// MaxSourceBatchSize resources, each with a provider and a resource type and within
// the field limits of pluginsdk.ValidateResourceDescriptor, so every resource the
// cost RPCs accept is accepted here. The provider value is not restricted, because
// catalogs are not tied to a provider list. An oversize batch also
// carries the BATCH_TOO_LARGE reason. A valid request allocates nothing unless a
// resource carries attributes, which cost one size computation each.
func ValidateResolveOwnershipRequest(req *pbc.ResolveOwnershipRequest) error {
	resources := req.GetResources()
	if err := validateBatchSize(
		ErrInvalidResolveOwnershipRequest, OwnershipSourceErrorDomain, "resources", len(resources),
	); err != nil {
		return err
	}
	for i, resource := range resources {
		if problem := sourceResourceProblem(resource); problem != "" {
			return newInvalidArgument(ErrInvalidResolveOwnershipRequest, "resources[%d]: %s", i, problem)
		}
	}
	return nil
}

// validReportedLineage accepts partial chains and opaque IDs. Detect cycles
// without imposing a depth limit on well-formed chains.
func validReportedLineage(node *pbc.LineageNode) bool {
	slow := node
	for node != nil {
		for range 2 {
			if node == nil {
				return true
			}
			if node.GetType() <= 0 {
				return false
			}
			node = node.GetParent()
		}
		slow = slow.GetParent()
		if node == slow {
			return false
		}
	}
	return true
}

// ValidateOwnershipRecord checks reported ancestry and derived tag keys.
func ValidateOwnershipRecord(record *pbc.OwnershipRecord) error {
	if record.GetLineage() == nil && len(record.GetVirtualTags()) == 0 {
		return ErrInvalidOwnershipRecord
	}
	if !validReportedLineage(record.GetLineage()) {
		return ErrInvalidOwnershipRecord
	}
	if _, ok := record.GetVirtualTags()[""]; ok {
		return ErrInvalidOwnershipRecord
	}
	return nil
}

// ValidateResolveOwnershipResponse checks alignment and each result.
func ValidateResolveOwnershipResponse(
	req *pbc.ResolveOwnershipRequest,
	resp *pbc.ResolveOwnershipResponse,
) error {
	resources, results := req.GetResources(), resp.GetResults()
	if len(results) != len(resources) {
		return newInvalidArgument(ErrInvalidResolveOwnershipResponse,
			"%d results for %d resources", len(results), len(resources))
	}
	for i, result := range results {
		if err := validateOwnershipResult(i, result); err != nil {
			return err
		}
	}
	return nil
}

func validateOwnershipResult(i int, result *pbc.OwnershipResult) error {
	if result == nil {
		return newInvalidArgument(ErrInvalidResolveOwnershipResponse, "results[%d] is nil", i)
	}
	switch answer := result.GetResult().(type) {
	case nil:
		return nil
	case *pbc.OwnershipResult_Record:
		if answer == nil || answer.Record == nil {
			return newInvalidArgument(ErrInvalidResolveOwnershipResponse, "results[%d] holds no record", i)
		}
		if err := ValidateOwnershipRecord(answer.Record); err != nil {
			return newInvalidArgument(ErrInvalidOwnershipRecord, "results[%d].record.%v", i, err)
		}
		return nil
	case *pbc.OwnershipResult_Error:
		if answer == nil {
			return ErrInvalidResolveOwnershipResponse
		}
		return validateSourceResultError(ErrInvalidResolveOwnershipResponse, i, answer.Error)
	}
	return nil
}
