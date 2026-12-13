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

package pluginsdk_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const requestExamplesDir = "../../../examples/requests"

type requestExampleKind struct {
	prefix   string
	newMsg   func() proto.Message
	validate func(proto.Message) error
}

// requestExampleKinds maps a file-name prefix in examples/requests to the request message the file
// holds and the SDK validator for it, if there is one. A file with no matching prefix fails the test,
// so a new example has to be mapped here before it can land.
func requestExampleKinds() []requestExampleKind {
	return []requestExampleKind{
		{"actual-cost", func() proto.Message { return &pbc.GetActualCostRequest{} }, func(m proto.Message) error {
			return pluginsdk.ValidateActualCostRequest(m.(*pbc.GetActualCostRequest))
		}},
		{"estimate_cost", func() proto.Message { return &pbc.EstimateCostRequest{} }, nil},
		{"get-budgets", func() proto.Message { return &pbc.GetBudgetsRequest{} }, nil},
		{"projected", func() proto.Message { return &pbc.GetProjectedCostRequest{} }, func(m proto.Message) error {
			return pluginsdk.ValidateProjectedCostRequest(m.(*pbc.GetProjectedCostRequest))
		}},
	}
}

// decodeExample strictly decodes raw into msg. A top-level "$comment" key is documentation, not a
// proto field, so it is removed first; any other unknown field fails.
func decodeExample(t *testing.T, raw []byte, msg proto.Message) {
	t.Helper()
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	delete(fields, "$comment")
	stripped, err := json.Marshal(fields)
	require.NoError(t, err)
	require.NoError(t, protojson.Unmarshal(stripped, msg))
}

func TestRequestExamplesDecode(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(requestExamplesDir, "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			raw, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			for _, kind := range requestExampleKinds() {
				if !strings.HasPrefix(name, kind.prefix) {
					continue
				}
				msg := kind.newMsg()
				decodeExample(t, raw, msg)
				if kind.validate != nil {
					require.NoError(t, kind.validate(msg))
				}
				return
			}
			t.Fatalf("no request type is mapped for %s; add its prefix to requestExampleKinds", name)
		})
	}
}

func TestDryRunExamplesDecode(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(requestExamplesDir, "dry_run", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			var pair map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(raw, &pair))
			require.ElementsMatch(t, []string{"request", "response"}, keysOf(pair))
			require.NoError(t, protojson.Unmarshal(pair["request"], &pbc.DryRunRequest{}))
			require.NoError(t, protojson.Unmarshal(pair["response"], &pbc.DryRunResponse{}))
		})
	}
}

func keysOf(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
