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

package pluginsdk //nolint:testpackage // Uses the unexported mockPlugin and Server wiring.

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"testing"

	connect "connectrpc.com/connect/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestSupportedResources_Configured(t *testing.T) {
	info := NewPluginInfo("p", "v1.0.0",
		WithProviders("custom"),
		WithSupportedResourceTypes("custom", "custom:storage:*"),
		WithSupportedResourceTypes("custom", "custom:compute:Instance"),
	)
	resp := mustPluginInfo(t, &mockPlugin{name: "p"}, info)
	require.Len(t, resp.GetSupportedResources(), 1)
	assert.Equal(t, []string{"custom:storage:*", "custom:compute:Instance"},
		resp.GetSupportedResources()["custom"].GetResourceTypes())
}

func TestSupportedResources_OptionsCopy(t *testing.T) {
	patterns := []string{"custom:storage:*"}
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResourceTypes("custom", patterns...))
	patterns[0] = "custom:changed"
	assert.Equal(t, []string{"custom:storage:*"}, info.SupportedResources["custom"].GetResourceTypes())

	value := &pbc.ProviderResources{
		ResourceTypes: []string{"custom:db"}, BillingModes: []string{"per_hour"}, Regions: []string{"us-east-1"},
	}
	declared := map[string]*pbc.ProviderResources{"custom": value, "gcp": nil}
	info = NewPluginInfo("p", "v1.0.0", WithProviders("custom", "gcp"), WithSupportedResources(declared))
	value.ResourceTypes[0] = "custom:changed"
	value.ResourceTypes = append(value.ResourceTypes, "custom:extra")
	value.BillingModes[0] = "spot"
	value.Regions[0] = "eu-west-1"
	declared["aws"] = &pbc.ProviderResources{ResourceTypes: []string{"aws:ec2"}}
	delete(declared, "gcp")

	require.Len(t, info.SupportedResources, 2)
	assert.Equal(t, []string{"custom:db"}, info.SupportedResources["custom"].GetResourceTypes())
	assert.Equal(t, []string{"per_hour"}, info.SupportedResources["custom"].GetBillingModes())
	assert.Equal(t, []string{"us-east-1"}, info.SupportedResources["custom"].GetRegions())
	gcp, ok := info.SupportedResources["gcp"]
	assert.True(t, ok, "a nil value stays a present key so Validate reports it")
	assert.Nil(t, gcp)

	served := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResources(map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db"}}}))
	resp := mustPluginInfo(t, &mockPlugin{name: "p"}, served)
	served.SupportedResources["custom"].ResourceTypes[0] = "custom:changed"
	assert.Equal(t, []string{"custom:db"}, resp.GetSupportedResources()["custom"].GetResourceTypes())
}

func advertisingInfo() *pbc.GetPluginInfoResponse {
	return &pbc.GetPluginInfoResponse{
		SupportedResources: map[string]*pbc.ProviderResources{
			"custom": {ResourceTypes: []string{"custom:storage:*", "custom:compute:Instance"}},
		},
	}
}

func TestAdvertisesResourceType(t *testing.T) {
	cases := []struct {
		name         string
		info         *pbc.GetPluginInfoResponse
		resourceType string
		want         bool
	}{
		{"nil info", nil, "custom:network:Gateway", true},
		{"empty map", &pbc.GetPluginInfoResponse{}, "custom:network:Gateway", true},
		{"no key for the cloud", &pbc.GetPluginInfoResponse{SupportedResources: map[string]*pbc.ProviderResources{
			"gcp": {ResourceTypes: []string{"gcp:x"}},
		}}, "custom:network:Gateway", true},
		{"pattern matches", advertisingInfo(), "custom:storage:Bucket", true},
		{"exact entry matches", advertisingInfo(), "custom:compute:Instance", true},
		{"nothing matches", advertisingInfo(), "custom:network:Gateway", false},
		{"nil value for the cloud", &pbc.GetPluginInfoResponse{SupportedResources: map[string]*pbc.ProviderResources{
			"custom": nil,
		}}, "custom:network:Gateway", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, AdvertisesResourceType(tc.info, "custom", tc.resourceType))
		})
	}
}

func TestMatchResourceTypePatternDelegates(t *testing.T) {
	for _, tc := range [][2]string{{"custom:*", "custom:a/b"}, {"custom:db?", "custom:db"}, {"*", ""}} {
		assert.Equal(t, plugintesting.MatchResourceTypePattern(tc[0], tc[1]), MatchResourceTypePattern(tc[0], tc[1]))
	}
}

func TestSupportedResources_FilterOptions(t *testing.T) {
	modes := []string{"per_hour", "spot"}
	regions := []string{"us-east-1"}
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResourceTypes("custom", "custom:db"),
		WithSupportedBillingModes("custom", modes...),
		WithSupportedRegions("custom", regions...),
	)
	modes[0] = "changed"
	regions[0] = "changed"
	entry := info.SupportedResources["custom"]
	assert.Equal(t, []string{"custom:db"}, entry.GetResourceTypes())
	assert.Equal(t, []string{"per_hour", "spot"}, entry.GetBillingModes())
	assert.Equal(t, []string{"us-east-1"}, entry.GetRegions())

	replaced := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResourceTypes("custom", "custom:db"),
		WithSupportedBillingModes("custom", "per_hour"),
		WithSupportedBillingModes("custom", "spot"),
		WithSupportedRegions("custom", "us-east-1"),
		WithSupportedRegions("custom", "eu-west-1"),
	)
	assert.Equal(t, []string{"spot"}, replaced.SupportedResources["custom"].GetBillingModes())
	assert.Equal(t, []string{"eu-west-1"}, replaced.SupportedResources["custom"].GetRegions())

	cleared := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResourceTypes("custom", "custom:db"),
		WithSupportedBillingModes("custom", "spot"),
		WithSupportedBillingModes("custom"),
		WithSupportedRegions("custom"),
	)
	clearedEntry := cleared.SupportedResources["custom"]
	assert.Nil(t, clearedEntry.GetBillingModes())
	assert.Nil(t, clearedEntry.GetRegions())
	require.NoError(t, cleared.Validate())

	bad := NewPluginInfo("p", "v1.0.0", WithProviders("custom"),
		WithSupportedResourceTypes("custom", "custom:db"),
		WithSupportedBillingModes("custom", "hourly"),
	)
	err := bad.Validate()
	require.ErrorIs(t, err, ErrInvalidSupportedResources)
	assert.Contains(t, err.Error(), `"hourly" is not a billing mode`)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	err = Serve(context.Background(), ServeConfig{Plugin: &mockPlugin{name: "p"}, Listener: ln, PluginInfo: bad})
	require.ErrorIs(t, err, ErrInvalidSupportedResources)
}

func TestAdvertisesResourceTypeAllocs(t *testing.T) {
	info := advertisingInfo()
	for _, resourceType := range []string{"custom:storage:Bucket", "custom:network:Gateway"} {
		allocs := testing.AllocsPerRun(100, func() { AdvertisesResourceType(info, "custom", resourceType) })
		assert.Zero(t, allocs, resourceType)
	}
	allocs := testing.AllocsPerRun(100, func() { AdvertisesResourceType(info, "gcp", "gcp:x") })
	assert.Zero(t, allocs, "no hint")
}

func TestAdvertisesResourceAllocs(t *testing.T) {
	info := advertisingInfo()
	info.SupportedResources["custom"].BillingModes = []string{"per_hour", "spot"}
	info.SupportedResources["custom"].Regions = []string{"us-east-1"}
	for _, call := range []struct {
		resourceType, region, mode string
	}{
		{"custom:storage:Bucket", "us-east-1", "per_hour"},
		{"custom:network:Gateway", "eu-west-1", "spot"},
	} {
		allocs := testing.AllocsPerRun(100, func() {
			AdvertisesResource(info, "custom", call.resourceType, call.region, call.mode)
		})
		assert.Zero(t, allocs, call.resourceType)
	}
}

func BenchmarkAdvertisesResourceType(b *testing.B) {
	info := advertisingInfo()
	b.ReportAllocs()
	for b.Loop() {
		AdvertisesResourceType(info, "custom", "custom:network:Gateway")
	}
}

func TestSupportedResources_Empty(t *testing.T) {
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"), WithMetadata("build", "1"))
	resp := mustPluginInfo(t, &mockPlugin{name: "p"}, info)
	assert.Empty(t, resp.GetSupportedResources())

	want := &pbc.GetPluginInfoResponse{
		Name:         "p",
		Version:      "v1.0.0",
		SpecVersion:  SpecVersion,
		Providers:    []string{"custom"},
		Metadata:     resp.GetMetadata(),
		Capabilities: resp.GetCapabilities(),
	}
	assert.True(t, proto.Equal(want, resp), "got %v", resp)
	assert.Equal(t, "1", resp.GetMetadata()["build"])
	assert.True(t, AdvertisesResourceType(resp, "custom", "custom:anything"))

	provider := &settingsProvider{mockPlugin: mockPlugin{name: "p"}, resp: &pbc.GetPluginInfoResponse{
		Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion,
	}}
	providerResp, err := NewServer(provider).GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.Empty(t, providerResp.GetSupportedResources())
	assert.True(t, AdvertisesResourceType(providerResp, "custom", "custom:anything"))
}

func TestSupportedResources_NotInMetadata(t *testing.T) {
	list := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:storage:*"}}}
	configured := mustPluginInfo(t, &mockPlugin{name: "p"},
		NewPluginInfo("p", "v1.0.0", WithProviders("custom"), WithSupportedResources(list)))

	provider := &settingsProvider{mockPlugin: mockPlugin{name: "p"}, resp: &pbc.GetPluginInfoResponse{
		Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"custom"},
		SupportedResources: list,
	}}
	fromProvider, err := NewServer(provider).GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)

	for _, resp := range []*pbc.GetPluginInfoResponse{configured, fromProvider} {
		require.Len(t, resp.GetSupportedResources(), 1)
		for key, value := range resp.GetMetadata() {
			for _, needle := range []string{"custom:storage", "supported_resources", "resource_types"} {
				assert.NotContains(t, key, needle)
				assert.NotContains(t, value, needle)
			}
		}
	}
}

func TestPluginInfoValidateNoListAllocs(t *testing.T) {
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"))
	allocs := testing.AllocsPerRun(100, func() { _ = info.Validate() })
	assert.Zero(t, allocs)
}

func duplicateCustomList() map[string]*pbc.ProviderResources {
	return map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db", "custom:db"}}}
}

func TestSupportedResources_RejectStatic(t *testing.T) {
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"), WithSupportedResources(duplicateCustomList()))
	err := info.Validate()
	require.ErrorIs(t, err, ErrInvalidSupportedResources)
	assert.Contains(t, err.Error(), `plugin "p"`)
	assert.Contains(t, err.Error(), `supported_resources["custom"].resource_types[1]: duplicate of resource_types[0]`)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	err = Serve(context.Background(), ServeConfig{
		Plugin:     &mockPlugin{name: "p"},
		Listener:   ln,
		PluginInfo: info,
	})
	require.ErrorIs(t, err, ErrInvalidSupportedResources)
}

func requireInvalidSupportedResources(t *testing.T, resp *pbc.GetPluginInfoResponse, err error, logs string) {
	t.Helper()
	require.Nil(t, resp)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Equal(t, "plugin reported invalid supported resources", st.Message())
	assert.Contains(t, logs, "plugin supported resources are invalid")
}

func TestSupportedResources_RejectProvider(t *testing.T) {
	cases := map[string]*pbc.GetPluginInfoResponse{
		"key not in providers": {
			Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"aws"},
			SupportedResources: map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db"}}},
		},
		"duplicate entry": {
			Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"custom"},
			SupportedResources: duplicateCustomList(),
		},
		"unknown billing mode": {
			Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"custom"},
			SupportedResources: map[string]*pbc.ProviderResources{
				"custom": {ResourceTypes: []string{"custom:db"}, BillingModes: []string{"hourly"}},
			},
		},
	}
	rules := map[string]string{
		"key not in providers": "provider not in providers",
		"duplicate entry":      "duplicate of resource_types[0]",
		"unknown billing mode": "is not a billing mode",
	}
	for name, bad := range cases {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := zerolog.New(&buf)
			provider := &settingsProvider{mockPlugin: mockPlugin{name: "p"}, resp: bad}
			resp, err := NewServerWithOptions(provider, nil, &logger, nil).GetPluginInfo(
				context.Background(), &pbc.GetPluginInfoRequest{})
			requireInvalidSupportedResources(t, resp, err, buf.String())
			assert.Contains(t, buf.String(), rules[name])
		})
	}

	good := &settingsProvider{mockPlugin: mockPlugin{name: "p"}, resp: &pbc.GetPluginInfoResponse{
		Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"custom"},
		SupportedResources: map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db"}}},
	}}
	resp, err := NewServer(good).GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.Equal(t, []string{"custom:db"}, resp.GetSupportedResources()["custom"].GetResourceTypes())
}

func TestSupportedResources_RejectOverConnect(t *testing.T) {
	providerPath := &settingsProvider{mockPlugin: mockPlugin{name: "p"}, resp: &pbc.GetPluginInfoResponse{
		Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, Providers: []string{"custom"},
		SupportedResources: duplicateCustomList(),
	}}
	configured := NewPluginInfo("p", "v1.0.0", WithProviders("custom"), WithSupportedResources(duplicateCustomList()))
	servers := map[string]*Server{
		"provider":   NewServer(providerPath),
		"configured": NewServerWithOptions(&mockPlugin{name: "p"}, nil, nil, configured),
	}
	for name, server := range servers {
		t.Run(name, func(t *testing.T) {
			resp, err := NewConnectHandler(server).GetPluginInfo(
				context.Background(), &pbc.GetPluginInfoRequest{})
			require.Nil(t, resp)
			assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
			var connectErr *connect.Error
			require.ErrorAs(t, err, &connectErr)
			assert.Equal(t, "plugin reported invalid supported resources", connectErr.Message())
		})
	}
}

func TestSupportedResources_RejectConfiguredWithoutServe(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	info := NewPluginInfo("p", "v1.0.0", WithProviders("custom"), WithSupportedResources(duplicateCustomList()))
	resp, err := NewServerWithOptions(&mockPlugin{name: "p"}, nil, &logger, info).GetPluginInfo(
		context.Background(), &pbc.GetPluginInfoRequest{})
	requireInvalidSupportedResources(t, resp, err, buf.String())
	assert.Contains(t, buf.String(), "duplicate of resource_types[0]")
}

func TestAdvertisesSourceCoverage(t *testing.T) {
	lifecycle := &pbc.GetPluginInfoResponse{SupportedLifecycle: map[string]*pbc.ProviderResources{
		"custom": {ResourceTypes: []string{"custom:db"}},
	}}
	vulnerabilities := &pbc.GetPluginInfoResponse{SupportedVulnerabilities: map[string]*pbc.ProviderResources{
		"custom": {ResourceTypes: []string{"custom:*"}},
	}}
	tests := []struct {
		name       string
		info       *pbc.GetPluginInfoResponse
		advertises func(*pbc.GetPluginInfoResponse, string, string) bool
		provider   string
		resource   string
		want       bool
	}{
		{"lifecycle nil info", nil, AdvertisesLifecycle, "custom", "custom:db", true},
		{"lifecycle no map", &pbc.GetPluginInfoResponse{}, AdvertisesLifecycle, "custom", "custom:cache", true},
		{"lifecycle key absent", lifecycle, AdvertisesLifecycle, "aws", "aws:ec2", true},
		{"lifecycle matching entry", lifecycle, AdvertisesLifecycle, "custom", "custom:db", true},
		{"lifecycle no matching entry", lifecycle, AdvertisesLifecycle, "custom", "custom:cache", false},
		{"vulnerabilities nil info", nil, AdvertisesVulnerabilities, "custom", "custom:db", true},
		{"vulnerabilities pattern match", vulnerabilities, AdvertisesVulnerabilities, "custom", "custom:cache", true},
		{"vulnerabilities key absent", vulnerabilities, AdvertisesVulnerabilities, "aws", "aws:ec2", true},
		{"vulnerabilities no matching entry", &pbc.GetPluginInfoResponse{
			SupportedVulnerabilities: map[string]*pbc.ProviderResources{
				"custom": {ResourceTypes: []string{"custom:db"}},
			},
		}, AdvertisesVulnerabilities, "custom", "custom:cache", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.advertises(tt.info, tt.provider, tt.resource))
		})
	}
}

func TestSourceCoverage_RejectStatic(t *testing.T) {
	badEntry := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db", "custom:db"}}}
	tests := []struct {
		name string
		info *PluginInfo
		want error
	}{
		{"lifecycle", NewPluginInfo("p", "v1.0.0", WithSupportedLifecycle(badEntry)),
			ErrInvalidSupportedLifecycle},
		{"vulnerabilities", NewPluginInfo("p", "v1.0.0", WithSupportedVulnerabilities(badEntry)),
			ErrInvalidSupportedVulnerabilities},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.info.Validate(), tt.want)

			ln, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			t.Cleanup(func() { _ = ln.Close() })

			err = Serve(context.Background(), ServeConfig{
				Plugin:     &mockPlugin{name: "p"},
				Listener:   ln,
				PluginInfo: tt.info,
			})
			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestSourceCoverage_RPCRejectionHidesEntries(t *testing.T) {
	logger := zerolog.Nop()
	server := &Server{logger: logger}
	bad := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{""}}}

	tests := []struct {
		name    string
		reject  func(map[string]*pbc.ProviderResources) error
		message string
	}{
		{"lifecycle", server.rejectBadSupportedLifecycle, "plugin reported invalid supported lifecycle"},
		{"vulnerabilities", server.rejectBadSupportedVulnerabilities,
			"plugin reported invalid supported vulnerabilities"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.reject(bad)
			require.Error(t, err)
			assert.Equal(t, codes.Internal, status.Code(err))
			assert.Equal(t, tt.message, status.Convert(err).Message())
			assert.NotContains(t, status.Convert(err).Message(), "custom")
			assert.NoError(t, tt.reject(nil))
		})
	}
}

type supportedResourceFilterCase struct {
	Name          string   `json:"name"`
	Info          string   `json:"info"`
	EntryProvider string   `json:"entryProvider"`
	Types         []string `json:"types"`
	Regions       []string `json:"regions"`
	BillingModes  []string `json:"billingModes"`
	NilEntry      bool     `json:"nilEntry"`
	Provider      string   `json:"provider"`
	ResourceType  string   `json:"resourceType"`
	Region        string   `json:"region"`
	BillingMode   string   `json:"billingMode"`
	Ask           bool     `json:"ask"`
	TypeAsk       bool     `json:"typeAsk"`
}

func TestAdvertisesResourceTable(t *testing.T) {
	data, err := os.ReadFile("../testing/testdata/supported_resource_filters.json")
	require.NoError(t, err)
	var cases []supportedResourceFilterCase
	require.NoError(t, json.Unmarshal(data, &cases))
	require.GreaterOrEqual(t, len(cases), 16)

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			info := filterPluginInfo(tc)
			assert.Equal(t, tc.Ask, AdvertisesResource(info, tc.Provider, tc.ResourceType, tc.Region, tc.BillingMode))
			assert.Equal(t, tc.TypeAsk, AdvertisesResource(info, tc.Provider, tc.ResourceType, "", ""))
			assert.Equal(t, tc.TypeAsk, AdvertisesResourceType(info, tc.Provider, tc.ResourceType))
			assert.Equal(t, AdvertisesResource(info, tc.Provider, tc.ResourceType, tc.Region, tc.BillingMode),
				plugintesting.AdvertisesSupportedResource(
					info.GetSupportedResources(), tc.Provider, tc.ResourceType, tc.Region, tc.BillingMode))
		})
	}
}

func filterPluginInfo(tc supportedResourceFilterCase) *pbc.GetPluginInfoResponse {
	switch tc.Info {
	case "nil":
		return nil
	case "empty":
		return &pbc.GetPluginInfoResponse{}
	}
	entry := &pbc.ProviderResources{ResourceTypes: tc.Types, Regions: tc.Regions, BillingModes: tc.BillingModes}
	if tc.NilEntry {
		entry = nil
	}
	return &pbc.GetPluginInfoResponse{SupportedResources: map[string]*pbc.ProviderResources{tc.EntryProvider: entry}}
}
