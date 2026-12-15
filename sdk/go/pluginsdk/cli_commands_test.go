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

//nolint:testpackage // Exercises unexported command assembly and the runCLI test seam.
package pluginsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	ax "github.com/rshade/ax-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
)

const (
	secretDefaultValue = "s3cr3t-default-value-737"
	badIntValue        = "zz-not-an-int-737"
	badSecretDefault   = "not-this-secret-737"
	successIntValue    = "424242"
	manifestAuthor     = "Example Author"
	manifestBlurb      = "Estimates cost for custom resources"
)

const templateManifest = `{
  "metadata": {
    "name": "from-template",
    "version": "9.9.9",
    "description": "Template description that is long enough",
    "author": "Template Author",
    "license": "Apache-2.0"
  },
  "specification": {
    "spec_version": "0.0.1",
    "supported_providers": ["custom"],
    "supported_resources": {
      "custom": {"resource_types": ["from-template"], "billing_modes": ["per_hour"], "regions": ["east"]},
      "aws": {"resource_types": ["gone"]}
    },
    "service_definition": {
      "service_name": "OldService",
      "package_name": "old.pkg",
      "methods": ["Name"],
      "port": 9,
      "health_check_path": "/healthz"
    }
  },
  "installation": {"installation_method": "container", "checksum": "abc123"}
}
`

func TestRunManifest(t *testing.T) {
	t.Parallel()

	cfg := manifestConfig("manifest-plugin", "v1.2.3")
	code, stdout, stderr := runPluginCLI(t, cfg, manifestArgs())
	require.Equal(t, ax.ExitSuccess, code, stderr)
	require.NotContains(t, stdout, "PORT=")

	require.NoError(t, registry.ValidatePluginManifest([]byte(stdout)))
	doc := decodeObject(t, stdout)
	meta := objectField(t, doc, "metadata")
	spec := objectField(t, doc, "specification")
	assert.Equal(t, "manifest-plugin", stringField(t, meta, "name"))
	assert.Equal(t, "1.2.3", stringField(t, meta, "version"))
	assert.Equal(t, manifestAuthor, stringField(t, meta, "author"))
	assert.Equal(t, strings.TrimPrefix(SpecVersion, "v"), stringField(t, spec, "spec_version"))
	assert.Equal(t, []any{"custom"}, spec["supported_providers"])
	assert.Equal(t, []any{"projected_costs", "actual_costs", "pricing_spec", "estimate_cost"}, spec["capabilities"])

	service := objectField(t, spec, "service_definition")
	assert.Equal(t, "CostSourceService", stringField(t, service, "service_name"))
	assert.Equal(t, "finfocus.v1", stringField(t, service, "package_name"))
	methods := stringList(t, service["methods"])
	assert.Contains(t, methods, "BatchCost")
	assert.Contains(t, methods, "GetPluginInfo")
	assert.NotContains(t, methods, "DryRun")
	assert.NotContains(t, stdout, secretDefaultValue)
}

func TestRunManifestOutputAndTemplate(t *testing.T) {
	t.Parallel()

	cfg := manifestConfig("widget-plugin", "V1.2.3",
		WithSupportedResourceTypes("custom", "widget"),
	)
	template := writeTemp(t, "plugin.manifest.json", templateManifest)
	outPath := filepath.Join(t.TempDir(), "plugin.manifest.yaml")
	args := []string{
		"manifest", "--template", template, "--output", outPath,
		"--author", "Flag Author",
	}
	code, stdout, stderr := runPluginCLI(t, cfg, args)
	require.Equal(t, ax.ExitSuccess, code, stderr)
	assert.Empty(t, stdout)

	loaded, err := LoadManifest(outPath)
	require.NoError(t, err)
	assert.Equal(t, "widget-plugin", loaded.GetMetadata().GetName())
	assert.Equal(t, "1.2.3", loaded.GetMetadata().GetVersion())
	assert.Equal(t, "Flag Author", loaded.GetMetadata().GetAuthor())
	assert.Equal(t, "Apache-2.0", loaded.GetMetadata().GetLicense())
	assert.Equal(t, strings.TrimPrefix(SpecVersion, "v"), loaded.GetSpecification().GetSpecVersion())
	assert.Equal(t,
		pbc.InstallationMethod_INSTALLATION_METHOD_CONTAINER,
		loaded.GetInstallation().GetInstallationMethod(),
	)
	assert.Equal(t, "abc123", loaded.GetInstallation().GetChecksum())
	assert.Equal(t, int32(9), loaded.GetSpecification().GetServiceDefinition().GetPort())
	assert.Equal(t, "/healthz", loaded.GetSpecification().GetServiceDefinition().GetHealthCheckPath())
	assert.Equal(t, manifestServiceName, loaded.GetSpecification().GetServiceDefinition().GetServiceName())

	custom := loaded.GetSpecification().GetSupportedResources()["custom"]
	require.NotNil(t, custom)
	assert.Equal(t, []string{"widget"}, custom.GetResourceTypes())
	assert.Equal(t, []string{"per_hour"}, custom.GetBillingModes())
	assert.Equal(t, []string{"east"}, custom.GetRegions())
	_, keptAWS := loaded.GetSpecification().GetSupportedResources()["aws"]
	assert.False(t, keptAWS)

	canonical, err := MarshalManifestYAML(loaded)
	require.NoError(t, err)
	written, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Equal(t, string(canonical), string(written))
}

func TestRunManifestKeepsTemplateResourcesWhenUnset(t *testing.T) {
	t.Parallel()

	cfg := manifestConfig("hint-plugin", "v1.0.0")
	template := writeTemp(t, "plugin.manifest.json", templateManifest)
	code, stdout, stderr := runPluginCLI(t, cfg, []string{"manifest", "--template", template, "--format=json"})
	require.Equal(t, ax.ExitSuccess, code, stderr)
	loaded := loadManifestJSON(t, stdout)
	resources := loaded.GetSpecification().GetSupportedResources()
	require.NotNil(t, resources["custom"])
	assert.Equal(t, []string{"from-template"}, resources["custom"].GetResourceTypes())
	assert.Equal(t, []string{"per_hour"}, resources["custom"].GetBillingModes())
	require.NotNil(t, resources["aws"])
	assert.Equal(t, []string{"gone"}, resources["aws"].GetResourceTypes())
	assert.Equal(t, "Template Author", loaded.GetMetadata().GetAuthor())
}

func TestRunManifestMetadataKeys(t *testing.T) {
	t.Parallel()

	cfg := manifestConfig("meta-plugin", "v1.0.0",
		WithMetadata(metaManifestAuthor, "Meta Author"),
		WithMetadata(metaManifestDescription, "Description from plugin metadata keys"),
		WithMetadata(metaManifestInstallationMethod, "INSTALLATION_METHOD_SCRIPT"),
		WithMetadata(metaManifestHomepage, "https://example.com/plugin"),
	)
	code, stdout, stderr := runPluginCLI(t, cfg, []string{"manifest", "--format=json"})
	require.Equal(t, ax.ExitSuccess, code, stderr)
	loaded := loadManifestJSON(t, stdout)
	assert.Equal(t, "Meta Author", loaded.GetMetadata().GetAuthor())
	assert.Equal(t, "Description from plugin metadata keys", loaded.GetMetadata().GetDescription())
	assert.Equal(t, pbc.InstallationMethod_INSTALLATION_METHOD_SCRIPT, loaded.GetInstallation().GetInstallationMethod())
	assert.Equal(t, "https://example.com/plugin", loaded.GetMetadata().GetHomepage())
	assert.NotContains(t, stdout, "supports_")
}

func TestRunManifestFailures(t *testing.T) {
	t.Parallel()

	t.Run("missing author writes nothing", func(t *testing.T) {
		t.Parallel()
		cfg := manifestConfig("missing-author", "v1.0.0")
		outPath := filepath.Join(t.TempDir(), "plugin.manifest.json")
		code, stdout, stderr := runPluginCLI(t, cfg, []string{
			"manifest", "--output", outPath,
			"--description", manifestBlurb, "--installation-method", "binary",
		})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "author is required")
		assert.NotContains(t, stdout, "PORT=")
		assert.NotContains(t, stdout, "spec_version")
		_, err := os.Stat(outPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("empty providers", func(t *testing.T) {
		t.Parallel()
		cfg := ServeConfig{
			Plugin:     &mockPlugin{name: "empty-providers"},
			PluginInfo: NewPluginInfo("empty-providers", "v1.0.0"),
		}
		code, stdout, stderr := runPluginCLI(t, cfg, manifestArgs())
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "supported providers are empty")
		assert.NotContains(t, stdout, "PORT=")
	})

	t.Run("format disagrees with extension", func(t *testing.T) {
		t.Parallel()
		cfg := manifestConfig("format-plugin", "v1.0.0")
		outPath := filepath.Join(t.TempDir(), "plugin.manifest.json")
		code, _, stderr := runPluginCLI(t, cfg, append(manifestArgs("--format=yaml"), "--output", outPath))
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "does not match")
		_, err := os.Stat(outPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("long installation method is not quoted", func(t *testing.T) {
		t.Parallel()
		cfg := manifestConfig("method-plugin", "v1.0.0")
		method := strings.Repeat("m", 65)
		code, _, stderr := runPluginCLI(t, cfg, []string{
			"manifest", "--author", manifestAuthor, "--description", manifestBlurb,
			"--installation-method", method,
		})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "installation method")
		assert.NotContains(t, stderr, method)
	})
}

func TestRunManifestProviderWins(t *testing.T) {
	t.Parallel()

	plugin := &cliInfoProviderPlugin{mockPlugin: mockPlugin{name: "static-name"}}
	plugin.resp = &pbc.GetPluginInfoResponse{
		Name:        "from-provider",
		Version:     "v3.4.5",
		SpecVersion: SpecVersion,
		Providers:   []string{"custom"},
		Metadata: map[string]string{
			metaManifestAuthor:             manifestAuthor,
			metaManifestDescription:        manifestBlurb,
			metaManifestInstallationMethod: "package",
		},
	}
	cfg := ServeConfig{
		Plugin:     plugin,
		PluginInfo: NewPluginInfo("static-name", "v1.0.0", WithProviders("custom")),
	}
	code, stdout, stderr := runPluginCLI(t, cfg, []string{"manifest", "--format=json"})
	require.Equal(t, ax.ExitSuccess, code, stderr)
	loaded := loadManifestJSON(t, stdout)
	assert.Equal(t, "from-provider", loaded.GetMetadata().GetName())
	assert.Equal(t, "3.4.5", loaded.GetMetadata().GetVersion())
}

func TestRunManifestExplicitCapabilitiesAndRegistry(t *testing.T) {
	t.Parallel()

	t.Run("explicit capabilities replace discovery", func(t *testing.T) {
		t.Parallel()
		cfg := manifestConfig("explicit-plugin", "v1.0.0",
			WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS),
		)
		cfg.TypeRegistry = NewTypeRegistry()
		code, stdout, stderr := runPluginCLI(t, cfg, manifestArgs())
		require.Equal(t, ax.ExitSuccess, code, stderr)
		loaded := loadManifestJSON(t, stdout)
		assert.Equal(t, []string{"projected_costs"}, loaded.GetSpecification().GetCapabilities())
		assert.NotContains(t, loaded.GetSpecification().GetCapabilities(), "resolve_resource_types")
		assert.Contains(t, loaded.GetSpecification().GetServiceDefinition().GetMethods(), "ResolveResourceTypes")
		assert.Contains(t, loaded.GetSpecification().GetServiceDefinition().GetMethods(), "BatchCost")
	})

	t.Run("type registry adds resolve", func(t *testing.T) {
		t.Parallel()
		cfg := manifestConfig("registry-plugin", "v1.0.0")
		cfg.TypeRegistry = NewTypeRegistry()
		code, stdout, stderr := runPluginCLI(t, cfg, manifestArgs())
		require.Equal(t, ax.ExitSuccess, code, stderr)
		loaded := loadManifestJSON(t, stdout)
		assert.Contains(t, loaded.GetSpecification().GetCapabilities(), "resolve_resource_types")
		assert.Contains(t, loaded.GetSpecification().GetServiceDefinition().GetMethods(), "ResolveResourceTypes")
	})
}

func TestAssembleManifestKeepsPrerelease(t *testing.T) {
	t.Parallel()

	info := &pbc.GetPluginInfoResponse{
		Name: "pre-plugin", Version: "v1.2.3-rc.1", SpecVersion: SpecVersion, Providers: []string{"custom"},
	}
	flags := manifestFlags{author: manifestAuthor, description: manifestBlurb, installationMethod: "binary"}
	manifest, err := assembleManifest(info, nil, flags, &mockPlugin{name: "pre-plugin"}, false)
	require.NoError(t, err)
	assert.Equal(t, "1.2.3-rc.1", manifest.GetMetadata().GetVersion())

	info.SpecVersion = "v1.2.3-rc.1"
	_, err = assembleManifest(info, nil, flags, &mockPlugin{name: "pre-plugin"}, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "major.minor.patch")
	assert.NotContains(t, err.Error(), "1.2.3-rc.1")
}

func TestStripManifestVersionPrefix(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "1.2.3", stripManifestVersionPrefix(" v1.2.3 "))
	assert.Equal(t, "1.2.3", stripManifestVersionPrefix("V1.2.3"))
	assert.Equal(t, "1.2.3-rc.1", stripManifestVersionPrefix("v1.2.3-rc.1"))
	assert.True(t, isStrictSpecVersion("0.8.1"))
	assert.False(t, isStrictSpecVersion("1.2.3-rc.1"))
	assert.False(t, isStrictSpecVersion("01.2.3"))
}

func TestCostSourceMethods(t *testing.T) {
	t.Parallel()

	all := &allOptionalCLIPlugin{mockPlugin: mockPlugin{name: "all-methods"}}
	assert.Equal(t, registry.AllServiceMethods(), costSourceMethods(all, false))

	plain := &mockPlugin{name: "plain"}
	got := costSourceMethods(plain, false)
	assert.Contains(t, got, "BatchCost")
	assert.NotContains(t, got, "DryRun")
	assert.NotContains(t, got, "ResolveResourceTypes")
	assert.Contains(t, costSourceMethods(plain, true), "ResolveResourceTypes")
}

func TestRunInfo(t *testing.T) {
	cfg := manifestConfig("info-plugin", "v1.2.3",
		WithSettings(
			&pbc.PluginSetting{
				Key: "api_token", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
				Required: true, Secret: true, Env: "FF_INFO_SECRET_737",
				Description: "API token", DefaultValue: secretDefaultValue,
			},
			&pbc.PluginSetting{
				Key: "region", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
				Env: "FF_INFO_PLAIN_737", DefaultValue: "east", Description: "Region name",
			},
		),
	)
	t.Setenv("FF_INFO_SECRET_737", "env-secret-should-not-print-737")
	t.Setenv("FF_INFO_PLAIN_737", "env-plain-should-not-print-737")

	code, stdout, stderr := runPluginCLI(t, cfg, []string{"info", "--format=json"})
	require.Equal(t, ax.ExitSuccess, code, stderr)
	assert.NotContains(t, stdout, secretDefaultValue)
	assert.NotContains(t, stdout, "env-secret-should-not-print-737")
	assert.NotContains(t, stdout, "env-plain-should-not-print-737")
	assert.Contains(t, stdout, "east")
	assert.Contains(t, stdout, `"version":"v1.2.3"`)
	assert.Contains(t, stdout, `"spec_version":"`+SpecVersion+`"`)

	var envelope ax.Envelope[infoView]
	require.NoError(t, json.Unmarshal([]byte(stdout), &envelope))
	assert.Equal(t,
		[]string{"projected_costs", "actual_costs", "pricing_spec", "estimate_cost"},
		envelope.Data.Capabilities,
	)
	require.Len(t, envelope.Data.Settings, 2)
	assert.Empty(t, envelope.Data.Settings[0].DefaultValue)
	assert.True(t, envelope.Data.Settings[0].Secret)
	assert.Equal(t, "east", envelope.Data.Settings[1].DefaultValue)
	assert.Equal(t, "string", envelope.Data.Settings[0].Type)

	code, human, humanErr := runPluginCLI(t, cfg, []string{"info", "--format=human"})
	require.Equal(t, ax.ExitSuccess, code, humanErr)
	assert.Contains(t, human, "name: info-plugin")
	assert.Contains(t, human, "version: v1.2.3")
	assert.NotContains(t, human, secretDefaultValue)
	assert.Contains(t, human, "default_value: east")
	assert.NotContains(t, human, "default_value: "+secretDefaultValue)
}

func TestRunInfoNoPluginInfo(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	cfg := ServeConfig{Plugin: &mockPlugin{name: "bare-plugin"}, Logger: &logger}
	code, stdout, stderr := runPluginCLI(t, cfg, []string{"info", "--format=json"})
	assert.Equal(t, ax.ExitValidation, code)
	assert.Contains(t, stderr, "plugin info is not configured")
	assert.NotContains(t, stdout, "PORT=")
	assert.Empty(t, logs.String())
}

func TestRunValidateConfig(t *testing.T) {
	t.Run("unset required", func(t *testing.T) {
		cfg := manifestConfig("need-token", "v1.0.0", WithSettings(&pbc.PluginSetting{
			Key: "api_token", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
			Required: true, Env: "FF_REQUIRED_737",
		}))
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config", "--format=json"})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, `FF_REQUIRED_737) is unset`)
		assert.Contains(t, stderr, "api_token")
		assert.NotContains(t, stdout, "PORT=")
	})

	t.Run("secret default satisfies required", func(t *testing.T) {
		cfg := manifestConfig("secret-ok", "v1.0.0", WithSettings(&pbc.PluginSetting{
			Key: "api_token", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
			Required: true, Secret: true, Env: "FF_SECRET_737", DefaultValue: secretDefaultValue,
		}))
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config", "--format=json"})
		require.Equal(t, ax.ExitSuccess, code, stderr)
		assert.Contains(t, stdout, `"checked":1`)
		assert.NotContains(t, stdout, secretDefaultValue)
		assert.NotContains(t, stderr, secretDefaultValue)
	})

	t.Run("bad integer is not echoed", func(t *testing.T) {
		t.Setenv("FF_INT_737", badIntValue)
		cfg := manifestConfig("bad-int", "v1.0.0", WithSettings(&pbc.PluginSetting{
			Key: "retries", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_INT, Env: "FF_INT_737",
		}))
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config"})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, `not an integer (env FF_INT_737)`)
		assert.NotContains(t, stderr, badIntValue)
		assert.NotContains(t, stdout, badIntValue)
	})

	t.Run("success omits the value", func(t *testing.T) {
		t.Setenv("FF_COUNT_737", successIntValue)
		cfg := manifestConfig("count-ok", "v1.0.0", WithSettings(&pbc.PluginSetting{
			Key: "retries", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_INT, Env: "FF_COUNT_737",
		}))
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config", "--format=human"})
		require.Equal(t, ax.ExitSuccess, code, stderr)
		assert.Equal(t, "ok\nchecked: 1\n", stdout)
		assert.NotContains(t, stdout, successIntValue)
	})

	t.Run("no settings", func(t *testing.T) {
		cfg := manifestConfig("none", "v1.0.0")
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config", "--format=json"})
		require.Equal(t, ax.ExitSuccess, code, stderr)
		assert.Contains(t, stdout, `"ok":true`)
		assert.Contains(t, stdout, `"checked":0`)
	})

	t.Run("bad secret default is not quoted", func(t *testing.T) {
		cfg := manifestConfig("bad-secret", "v1.0.0", WithSettings(&pbc.PluginSetting{
			Key: "retries", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_INT,
			Secret: true, Env: "FF_BAD_SECRET_737", DefaultValue: badSecretDefault,
		}))
		code, _, stderr := runPluginCLI(t, cfg, []string{"validate-config"})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "not an integer")
		assert.NotContains(t, stderr, badSecretDefault)
	})

	t.Run("provider settings failure stays generic", func(t *testing.T) {
		plugin := &cliInfoProviderPlugin{mockPlugin: mockPlugin{name: "provider-settings"}}
		plugin.resp = &pbc.GetPluginInfoResponse{
			Name: "provider-settings", Version: "v1.0.0", SpecVersion: SpecVersion,
			Providers: []string{"custom"},
			Settings: []*pbc.PluginSetting{{
				Key: "retries", Type: pbc.PluginSettingType_PLUGIN_SETTING_TYPE_INT,
				Secret: true, Env: "FF_PROVIDER_SECRET_737", DefaultValue: badSecretDefault,
			}},
		}
		cfg := ServeConfig{
			Plugin:     plugin,
			PluginInfo: NewPluginInfo("provider-settings", "v1.0.0", WithProviders("custom")),
		}
		code, stdout, stderr := runPluginCLI(t, cfg, []string{"validate-config"})
		assert.Equal(t, ax.ExitValidation, code)
		assert.Contains(t, stderr, "plugin settings are invalid")
		assert.NotContains(t, stderr, badSecretDefault)
		assert.NotContains(t, stdout, badSecretDefault)
	})
}

func TestRunCommandsRejectBadFormat(t *testing.T) {
	t.Parallel()

	cfg := manifestConfig("format-plugin", "v1.0.0")
	code, stdout, stderr := runPluginCLI(t, cfg, []string{"info", "--format=yaml"})
	assert.Equal(t, ax.ExitValidation, code)
	assert.NotContains(t, stdout, "PORT=")
	assert.NotEmpty(t, stderr)
}

type cliInfoProviderPlugin struct {
	mockPlugin

	resp *pbc.GetPluginInfoResponse
}

func (p *cliInfoProviderPlugin) GetPluginInfo(
	context.Context, *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	return p.resp, nil
}

type allOptionalCLIPlugin struct {
	mockPlugin
}

func (p *allOptionalCLIPlugin) GetRecommendations(
	context.Context, *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	return &pbc.GetRecommendationsResponse{}, nil
}

func (p *allOptionalCLIPlugin) DismissRecommendation(
	context.Context, *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	return &pbc.DismissRecommendationResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetRecommendationHistory(
	context.Context, *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	return &pbc.GetRecommendationHistoryResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetBudgets(
	context.Context, *pbc.GetBudgetsRequest,
) (*pbc.GetBudgetsResponse, error) {
	return &pbc.GetBudgetsResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetCarbonEmissions(
	context.Context, *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	return &pbc.GetCarbonEmissionsResponse{}, nil
}

func (p *allOptionalCLIPlugin) HandleDryRun(
	context.Context, *pbc.DryRunRequest,
) (*pbc.DryRunResponse, error) {
	return &pbc.DryRunResponse{}, nil
}

func (p *allOptionalCLIPlugin) ResolveResourceTypes(
	context.Context, *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	return &pbc.ResolveResourceTypesResponse{}, nil
}

func (p *allOptionalCLIPlugin) BatchCost(
	context.Context, *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	return &pbc.BatchCostResponse{}, nil
}

func manifestConfig(name, version string, opts ...PluginInfoOption) ServeConfig {
	options := append([]PluginInfoOption{WithProviders("custom")}, opts...)
	return ServeConfig{
		Plugin:     &mockPlugin{name: name},
		PluginInfo: NewPluginInfo(name, version, options...),
	}
}

func manifestArgs(extra ...string) []string {
	args := []string{
		"manifest",
		"--author", manifestAuthor,
		"--description", manifestBlurb,
		"--installation-method", "binary",
		"--format=json",
	}
	return append(args, extra...)
}

func runPluginCLI(t *testing.T, cfg ServeConfig, args []string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runCLI(context.Background(), cfg, args, &stdout, &stderr, bytes.NewReader(nil))
	return code, stdout.String(), stderr.String()
}

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func loadManifestJSON(t *testing.T, stdout string) *pbc.PluginManifest {
	t.Helper()
	require.NoError(t, registry.ValidatePluginManifest([]byte(stdout)))
	path := writeTemp(t, "stdout.manifest.json", stdout)
	loaded, err := LoadManifest(path)
	require.NoError(t, err)
	return loaded
}

func decodeObject(t *testing.T, raw string) map[string]any {
	t.Helper()
	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	return doc
}

func objectField(t *testing.T, doc map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := doc[key].(map[string]any)
	require.True(t, ok, "%s missing", key)
	return value
}

func stringField(t *testing.T, doc map[string]any, key string) string {
	t.Helper()
	value, ok := doc[key].(string)
	require.True(t, ok, "%s = %#v", key, doc[key])
	return value
}

func stringList(t *testing.T, raw any) []string {
	t.Helper()
	items, ok := raw.([]any)
	require.True(t, ok)
	out := make([]string, 0, len(items))
	for _, item := range items {
		text, isString := item.(string)
		require.True(t, isString)
		out = append(out, text)
	}
	return out
}
