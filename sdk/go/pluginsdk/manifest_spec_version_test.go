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
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestCheckManifestSpecVersion(t *testing.T) {
	core := strings.TrimPrefix(pluginsdk.SpecVersion, "v")
	tests := []struct {
		name     string
		manifest *pbc.PluginManifest
		wantErr  bool
	}{
		{
			name:     "manifest spelling matches the SDK",
			manifest: &pbc.PluginManifest{Specification: &pbc.PluginSpecification{SpecVersion: core}},
		},
		{
			name:     "plugin info spelling matches the SDK",
			manifest: &pbc.PluginManifest{Specification: &pbc.PluginSpecification{SpecVersion: pluginsdk.SpecVersion}},
		},
		{
			name:    "nil manifest",
			wantErr: true,
		},
		{
			name:     "missing specification",
			manifest: &pbc.PluginManifest{},
			wantErr:  true,
		},
		{
			name:     "different version",
			manifest: &pbc.PluginManifest{Specification: &pbc.PluginSpecification{SpecVersion: "0.0.1"}},
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pluginsdk.CheckManifestSpecVersion(tt.manifest)
			if !tt.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, pluginsdk.ErrSpecVersionMismatch)
			assert.Contains(t, err.Error(), pluginsdk.SpecVersion)
		})
	}
}

func TestCheckManifestSpecVersionLoadedManifest(t *testing.T) {
	core := strings.TrimPrefix(pluginsdk.SpecVersion, "v")
	path := filepath.Join(t.TempDir(), "plugin.json")
	require.NoError(t, pluginsdk.SaveManifest(path, &pbc.PluginManifest{
		Specification: &pbc.PluginSpecification{SpecVersion: core},
	}))

	loaded, err := pluginsdk.LoadManifest(path)
	require.NoError(t, err)
	require.NoError(t, pluginsdk.CheckManifestSpecVersion(loaded))

	loaded.GetSpecification().SpecVersion = "0.0.1"
	err = pluginsdk.CheckManifestSpecVersion(loaded)
	require.Error(t, err)
	require.ErrorIs(t, err, pluginsdk.ErrSpecVersionMismatch)
	assert.Contains(t, err.Error(), `"0.0.1"`)
	assert.Contains(t, err.Error(), `"`+pluginsdk.SpecVersion+`"`)
	assert.NotErrorIs(t, err, pluginsdk.ErrNilPlugin)
}
