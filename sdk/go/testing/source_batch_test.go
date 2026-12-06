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

package testing_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestValidateBatchSize(t *testing.T) {
	sentinel := errors.New("invalid test batch")
	tests := []struct {
		name     string
		size     int
		wantErr  bool
		tooLarge bool
	}{
		{"one item", 1, false, false},
		{"at the limit", plugintesting.MaxSourceBatchSize, false, false},
		{"empty", 0, true, false},
		{"one over the limit", plugintesting.MaxSourceBatchSize + 1, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateBatchSize(sentinel, plugintesting.LifecycleSourceErrorDomain, tc.size)
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, sentinel)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
			assert.Equal(t, tc.tooLarge, plugintesting.IsBatchTooLarge(err))
		})
	}
}

func TestIsBatchTooLargeRecognizesSourceDomains(t *testing.T) {
	sentinel := errors.New("invalid test batch")
	for _, domain := range []string{
		plugintesting.LifecycleSourceErrorDomain,
		plugintesting.VulnerabilitySourceErrorDomain,
	} {
		err := plugintesting.ValidateBatchSize(sentinel, domain, plugintesting.MaxSourceBatchSize+1)
		assert.True(t, plugintesting.IsBatchTooLarge(err), domain)
	}
	other := plugintesting.ValidateBatchSize(sentinel, "finfocus.v1.Other", plugintesting.MaxSourceBatchSize+1)
	assert.False(t, plugintesting.IsBatchTooLarge(other))
}
