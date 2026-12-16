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

//nolint:testpackage // White-box test of unexported mergeOneProvider.
package pluginsdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestMergeOneProviderFilters(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                       string
		binaryModes, binaryRegions []string
		templateModes              []string
		templateRegions            []string
		wantModes, wantRegions     []string
	}{
		{
			name:            "both present",
			binaryModes:     []string{"per_hour"},
			binaryRegions:   []string{"east"},
			templateModes:   []string{"spot"},
			templateRegions: []string{"west"},
			wantModes:       []string{"per_hour"},
			wantRegions:     []string{"east"},
		},
		{
			name:            "mixed",
			binaryModes:     []string{"per_hour"},
			templateModes:   []string{"spot"},
			templateRegions: []string{"west"},
			wantModes:       []string{"per_hour"},
			wantRegions:     []string{"west"},
		},
		{
			name:            "mixed billing mode from the template",
			binaryRegions:   []string{"east"},
			templateModes:   []string{"spot"},
			templateRegions: []string{"west"},
			wantModes:       []string{"spot"},
			wantRegions:     []string{"east"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			entry := &pbc.ProviderResources{
				ResourceTypes: []string{"binary-type"},
				BillingModes:  append([]string(nil), tc.binaryModes...),
				Regions:       append([]string(nil), tc.binaryRegions...),
			}
			template := &pbc.ProviderResources{
				ResourceTypes: []string{"template-type"},
				BillingModes:  append([]string(nil), tc.templateModes...),
				Regions:       append([]string(nil), tc.templateRegions...),
			}
			entryBefore := proto.CloneOf(entry)
			templateBefore := proto.CloneOf(template)

			merged, err := mergeOneProvider("custom", entry, template)
			require.NoError(t, err)
			require.NotSame(t, entry, merged)
			require.NotSame(t, template, merged)
			assert.Equal(t, []string{"binary-type"}, merged.GetResourceTypes())
			assert.Equal(t, tc.wantModes, merged.GetBillingModes())
			assert.Equal(t, tc.wantRegions, merged.GetRegions())
			assert.True(t, proto.Equal(entryBefore, entry))
			assert.True(t, proto.Equal(templateBefore, template))

			rewriteFirst(entry.GetResourceTypes(), "entry-type")
			rewriteFirst(entry.GetBillingModes(), "entry-mode")
			rewriteFirst(entry.GetRegions(), "entry-region")
			rewriteFirst(template.GetResourceTypes(), "template-type-changed")
			rewriteFirst(template.GetBillingModes(), "template-mode")
			rewriteFirst(template.GetRegions(), "template-region")
			assert.Equal(t, []string{"binary-type"}, merged.GetResourceTypes())
			assert.Equal(t, tc.wantModes, merged.GetBillingModes())
			assert.Equal(t, tc.wantRegions, merged.GetRegions())

			rewriteFirst(merged.GetResourceTypes(), "merged-type")
			rewriteFirst(merged.GetBillingModes(), "merged-mode")
			rewriteFirst(merged.GetRegions(), "merged-region")
			assert.Equal(t, []string{"entry-type"}, entry.GetResourceTypes())
			assert.Equal(t, rewrittenOrSame(tc.binaryModes, "entry-mode"), entry.GetBillingModes())
			assert.Equal(t, rewrittenOrSame(tc.binaryRegions, "entry-region"), entry.GetRegions())
			assert.Equal(t, []string{"template-type-changed"}, template.GetResourceTypes())
			assert.Equal(t, rewrittenOrSame(tc.templateModes, "template-mode"), template.GetBillingModes())
			assert.Equal(t, rewrittenOrSame(tc.templateRegions, "template-region"), template.GetRegions())
		})
	}
}

func rewriteFirst(values []string, marker string) {
	if len(values) > 0 {
		values[0] = marker
	}
}

func rewrittenOrSame(values []string, marker string) []string {
	if len(values) == 0 {
		return nil
	}
	out := append([]string(nil), values...)
	out[0] = marker
	return out
}
