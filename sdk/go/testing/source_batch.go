// Copyright 2026 The FinFocus Authors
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
	"fmt"
)

const (
	// MaxSourceBatchSize is the most entries a lifecycle, vulnerability, or
	// policy source batch may carry.
	MaxSourceBatchSize = 100

	// LifecycleSourceErrorDomain is the ErrorInfo domain of lifecycle source errors.
	LifecycleSourceErrorDomain = "finfocus.v1.SupportLifecycleSourceService"
	// VulnerabilitySourceErrorDomain is the ErrorInfo domain of vulnerability source errors.
	VulnerabilitySourceErrorDomain = "finfocus.v1.VulnerabilitySourceService"
	// OwnershipSourceErrorDomain identifies ownership batch errors.
	OwnershipSourceErrorDomain = "finfocus.v1.OwnershipSourceService"
	// PolicySourceErrorDomain is the ErrorInfo domain of policy source errors.
	PolicySourceErrorDomain = "finfocus.v1.PolicySourceService"
)

func isBatchErrorDomain(domain string) bool {
	switch domain {
	case OwnershipSourceErrorDomain,
		ScorerErrorDomain,
		LifecycleSourceErrorDomain,
		VulnerabilitySourceErrorDomain,
		PolicySourceErrorDomain:
		return true
	}
	return false
}

// ValidateBatchSize rejects an empty batch and a batch above MaxSourceBatchSize.
// Both errors wrap sentinel and carry InvalidArgument; the oversize error also
// carries an ErrorInfo detail with reason BATCH_TOO_LARGE in the given domain.
func ValidateBatchSize(sentinel error, domain string, n int) error {
	return validateBatchSize(sentinel, domain, "items", n)
}

// validateBatchSize is ValidateBatchSize with the request field named in the message.
func validateBatchSize(sentinel error, domain, field string, n int) error {
	switch {
	case n == 0:
		return newInvalidArgument(sentinel, "%s must not be empty", field)
	case n > MaxSourceBatchSize:
		return &batchTooLargeError{
			invalidArgumentError: invalidArgumentError{
				msg:     fmt.Sprintf("%s: %d %s exceed the limit of %d", sentinel, n, field, MaxSourceBatchSize),
				wrapped: sentinel,
			},
			domain: domain,
		}
	}
	return nil
}
