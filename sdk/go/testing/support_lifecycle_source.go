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
	"fmt"

	"google.golang.org/grpc/codes"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrInvalidProductLookup is wrapped by every ValidateProductLookup failure.
	ErrInvalidProductLookup = errors.New("invalid product lookup")
	// ErrInvalidGetSupportLifecyclesRequest is wrapped by a source request that is empty or over the batch cap.
	ErrInvalidGetSupportLifecyclesRequest = errors.New("invalid get support lifecycles request")
	// ErrInvalidGetSupportLifecyclesResponse is wrapped by a source response whose results do not align with its items.
	ErrInvalidGetSupportLifecyclesResponse = errors.New("invalid get support lifecycles response")
	// ErrInvalidSourceSupportLifecycle is wrapped when a source answer carries a phase or a price it may not.
	ErrInvalidSourceSupportLifecycle = errors.New("invalid source support lifecycle")
)

// ValidateProductLookup validates one batch item of a lifecycle or vulnerability
// source. The item needs a resource descriptor that passes ValidateResourceDescriptor.
// The product and version hints are optional, and each is at most 128 bytes; a
// product is a lowercase slug of a-z, 0-9, '.', '_', and '-'. Errors wrap
// ErrInvalidProductLookup. A valid item allocates nothing.
func ValidateProductLookup(item *pbc.ProductLookup) error {
	if err := productLookupProblem(item); err != nil {
		return newInvalidArgument(ErrInvalidProductLookup, "%v", err)
	}
	return nil
}

func productLookupProblem(item *pbc.ProductLookup) error {
	if item == nil {
		return errors.New("product lookup is nil")
	}
	if err := ValidateResourceDescriptor(item.GetResource()); err != nil {
		return fmt.Errorf("product_lookup.resource: %w", err)
	}
	return productHintProblem("product_lookup", item.GetProduct(), item.GetVersion())
}

// ValidateGetSupportLifecyclesRequest validates a lifecycle source batch. A nil or
// empty batch and a batch over MaxSourceBatchSize are InvalidArgument; the oversize
// error also carries the BATCH_TOO_LARGE reason. Every item must pass
// ValidateProductLookup, and the error names the item index.
func ValidateGetSupportLifecyclesRequest(req *pbc.GetSupportLifecyclesRequest) error {
	return validateSourceBatch(ErrInvalidGetSupportLifecyclesRequest, LifecycleSourceErrorDomain, req.GetItems())
}

// validateSourceBatch checks the batch size and every item of a lifecycle or
// vulnerability source request. sentinel and domain name the request and its service.
func validateSourceBatch(sentinel error, domain string, items []*pbc.ProductLookup) error {
	if err := ValidateBatchSize(sentinel, domain, len(items)); err != nil {
		return err
	}
	for i, item := range items {
		if err := productLookupProblem(item); err != nil {
			return newInvalidArgument(ErrInvalidProductLookup, "items[%d]: %v", i, err)
		}
	}
	return nil
}

// ValidateGetSupportLifecyclesResponse checks a source answer against the request it
// answers. The response must hold exactly one result per item, in order. Each result
// holds a lifecycle that passes ValidateSourceSupportLifecycle, a per-item error with
// a non-OK code that does not set resource_type_unsupported, or neither, which means
// the product is unknown. A nil result, or a lifecycle wrapper with no record, is
// invalid. Errors wrap ErrInvalidGetSupportLifecyclesResponse or
// ErrInvalidSourceSupportLifecycle and name the result index. A valid response
// allocates nothing.
func ValidateGetSupportLifecyclesResponse(
	req *pbc.GetSupportLifecyclesRequest, resp *pbc.GetSupportLifecyclesResponse,
) error {
	items, results := req.GetItems(), resp.GetResults()
	if len(results) != len(items) {
		return newInvalidArgument(ErrInvalidGetSupportLifecyclesResponse,
			"%d results for %d items", len(results), len(items))
	}
	for i, result := range results {
		if err := validateSupportLifecycleResult(i, result); err != nil {
			return err
		}
	}
	return nil
}

func validateSupportLifecycleResult(i int, result *pbc.SupportLifecycleResult) error {
	if result == nil {
		return newInvalidArgument(ErrInvalidGetSupportLifecyclesResponse, "results[%d] is nil", i)
	}
	switch outcome := result.GetResult().(type) {
	case nil:
		return nil
	case *pbc.SupportLifecycleResult_Lifecycle:
		if outcome.Lifecycle == nil {
			return newInvalidArgument(ErrInvalidGetSupportLifecyclesResponse, "results[%d] holds no lifecycle", i)
		}
		if err := sourceLifecycleProblem(outcome.Lifecycle); err != nil {
			return newInvalidArgument(ErrInvalidSourceSupportLifecycle, "results[%d]: %v", i, err)
		}
		return nil
	case *pbc.SupportLifecycleResult_Error:
		return validateSourceResultError(ErrInvalidGetSupportLifecyclesResponse, i, outcome.Error)
	}
	return nil
}

// ValidateSourceSupportLifecycle validates a lifecycle that a source answered with.
// It applies ValidateSupportLifecycle and then requires the answer to leave
// current_phase unspecified and every window's monthly_cost unset, because a source
// carries dates and never a price or a phase. The check is presence-based, so a set
// zero cost is rejected. Errors wrap ErrInvalidSourceSupportLifecycle.
func ValidateSourceSupportLifecycle(l *pbc.SupportLifecycle) error {
	if err := sourceLifecycleProblem(l); err != nil {
		return newInvalidArgument(ErrInvalidSourceSupportLifecycle, "%v", err)
	}
	return nil
}

func sourceLifecycleProblem(l *pbc.SupportLifecycle) error {
	if err := ValidateSupportLifecycle(l); err != nil {
		return err
	}
	if l.GetCurrentPhase() != pbc.SupportPhase_SUPPORT_PHASE_UNSPECIFIED {
		return fmt.Errorf("support_lifecycle.current_phase must be unspecified in a source answer, got %d",
			int32(l.GetCurrentPhase()))
	}
	for i, w := range l.GetPhases() {
		if w.MonthlyCost != nil {
			return fmt.Errorf("support_lifecycle.phases[%d].monthly_cost must be unset in a source answer", i)
		}
	}
	return nil
}

// validateSourceResultError rejects a per-item error that cannot be reported: a nil
// error, an OK code, or the unsupported-resource flag, which a source never sets.
// The sentinel names the response rule that failed. It returns nil for a valid error.
func validateSourceResultError(sentinel error, i int, e *pbc.ResourceError) error {
	switch {
	case e == nil:
		return newInvalidArgument(sentinel, "results[%d].error is nil", i)
	case e.GetCode() == int32(codes.OK):
		return newInvalidArgument(sentinel, "results[%d].error.code must not be OK", i)
	case e.GetResourceTypeUnsupported():
		return newInvalidArgument(sentinel, "results[%d].error.resource_type_unsupported must not be set", i)
	}
	return nil
}
