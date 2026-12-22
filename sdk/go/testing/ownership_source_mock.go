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
	"context"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MockOwnershipSource returns copies keyed by descriptor ID. Failures take
// precedence over records. Missing entries produce unknown results.
type MockOwnershipSource struct {
	Records  map[string]*pbc.OwnershipRecord
	Failures map[string]*pbc.ResourceError
}

// ResolveOwnership answers one result per resource, in order.
func (m *MockOwnershipSource) ResolveOwnership(
	_ context.Context, req *pbc.ResolveOwnershipRequest,
) (*pbc.ResolveOwnershipResponse, error) {
	if err := ValidateResolveOwnershipRequest(req); err != nil {
		return nil, err
	}
	resp := &pbc.ResolveOwnershipResponse{Results: make([]*pbc.OwnershipResult, len(req.GetResources()))}
	for i, r := range req.GetResources() {
		result := &pbc.OwnershipResult{}
		id := r.GetId()
		if failure := m.Failures[id]; failure != nil {
			result.Result = &pbc.OwnershipResult_Error{Error: proto.CloneOf(failure)}
		} else if record := m.Records[id]; record != nil {
			result.Result = &pbc.OwnershipResult_Record{Record: proto.CloneOf(record)}
		}
		resp.Results[i] = result
	}
	return resp, nil
}
