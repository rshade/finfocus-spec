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

package pluginsdk //nolint:testpackage // Uses unexported inferCapabilities and the shared in-package server helpers.

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const policySourceInferredWarning = "policy source relies on inferred capabilities, which include " +
	"pricing capabilities; source-only plugins should set PluginInfo.Capabilities explicitly"

// policySourceTestPlugin is a cost-only plugin that also serves PolicySourceService.
type policySourceTestPlugin struct {
	*BasePlugin

	inner PolicySourceProvider
}

func newPolicySourceTestPlugin() *policySourceTestPlugin {
	return &policySourceTestPlugin{
		BasePlugin: NewBasePlugin("policy-source-test"),
		inner: &plugintesting.MockPolicySource{Evaluations: map[string]*pbc.PolicyEvaluation{
			"compute:instance": {Outcomes: []*pbc.PolicyRuleOutcome{{
				RuleId:   "required-tags",
				Outcome:  pbc.PolicyOutcome_POLICY_OUTCOME_FAIL,
				Severity: pbc.PolicySeverity_POLICY_SEVERITY_MANDATORY,
			}}},
		}},
	}
}

func (p *policySourceTestPlugin) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	return p.inner.EvaluatePolicies(ctx, req)
}

type evaluatePoliciesFunc func(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error)

func startPolicySourceServer(
	t *testing.T, plugin Plugin, web bool, opts ...func(*ServeConfig),
) (string, evaluatePoliciesFunc) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()

	config := ServeConfig{Plugin: plugin, Listener: listener, Web: WebConfig{Enabled: web}}
	for _, opt := range opts {
		opt(&config)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- Serve(ctx, config) }()
	t.Cleanup(func() {
		http.DefaultClient.CloseIdleConnections()
		cancel()
		select {
		case <-errCh:
		case <-time.After(usageCallTimeout):
			t.Error("server did not shut down in time")
		}
	})

	if web {
		client := pbcconnect.NewPolicySourceServiceClient(
			connect.NewClient(connecthttp.NewTransport(http.DefaultClient, "http://"+addr)),
		)
		return addr, func(ctx context.Context, req *pbc.EvaluatePoliciesRequest) (
			*pbc.EvaluatePoliciesResponse, error,
		) {
			resp, callErr := client.EvaluatePolicies(ctx, req)
			if callErr != nil {
				return nil, callErr
			}
			return resp, nil
		}
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := pbc.NewPolicySourceServiceClient(conn)
	return addr, func(ctx context.Context, req *pbc.EvaluatePoliciesRequest) (
		*pbc.EvaluatePoliciesResponse, error,
	) {
		return client.EvaluatePolicies(ctx, req)
	}
}

func callEvaluatePolicies(
	t *testing.T, call evaluatePoliciesFunc, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	return call(ctx, req)
}

func TestPolicySourceTransportParity(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startPolicySourceServer(t, newPolicySourceTestPlugin(), tr.web)
			req := &pbc.EvaluatePoliciesRequest{Resources: []*pbc.ResourceDescriptor{
				{Provider: "custom", ResourceType: "database:instance"},
				{Provider: "custom", ResourceType: "compute:instance"},
				{Provider: "custom", ResourceType: "storage:bucket"},
			}}

			resp, err := callEvaluatePolicies(t, call, req)
			require.NoError(t, err)
			require.NoError(t, ValidateEvaluatePoliciesResponse(req, resp))
			require.Len(t, resp.GetResults(), 3)
			assert.Nil(t, resp.GetResults()[0].GetResult())
			assert.Equal(t, "required-tags", resp.GetResults()[1].GetEvaluation().GetOutcomes()[0].GetRuleId())
			assert.Nil(t, resp.GetResults()[2].GetResult())

			_, err = callEvaluatePolicies(t, call, &pbc.EvaluatePoliciesRequest{})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.InvalidArgument, code)

			oversize := make([]*pbc.ResourceDescriptor, plugintesting.MaxSourceBatchSize+1)
			for i := range oversize {
				oversize[i] = &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "t"}
			}
			_, err = callEvaluatePolicies(t, call, &pbc.EvaluatePoliciesRequest{Resources: oversize})
			if tr.web {
				var connectErr *connect.Error
				require.ErrorAs(t, err, &connectErr)
				assert.Len(t, connectErr.Details(), 1, "the BATCH_TOO_LARGE detail survives Connect")
				return
			}
			assert.True(t, IsBatchTooLarge(err))
		})
	}
}

func checkPolicySourceHealth(t *testing.T, addr string) (*healthpb.HealthCheckResponse, error) {
	t.Helper()
	client := connect.NewClient(connecthttp.NewTransport(http.DefaultClient, "http://"+addr))
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	return healthCheckCall(ctx, client, &healthpb.HealthCheckRequest{
		Service: pbcconnect.PolicySourceServiceName,
	})
}

func TestPolicySourceNotRegistered(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			addr, call := startPolicySourceServer(t, NewBasePlugin("cost-only"), tr.web)

			_, err := callEvaluatePolicies(t, call, &pbc.EvaluatePoliciesRequest{})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.Unimplemented, code)

			if tr.web {
				_, healthErr := checkPolicySourceHealth(t, addr)
				assert.Equal(t, connect.CodeNotFound, connect.CodeOf(healthErr))
			}
		})
	}
}

func TestPolicySourceHealth(t *testing.T) {
	addr, _ := startPolicySourceServer(t, newPolicySourceTestPlugin(), true)

	resp, err := checkPolicySourceHealth(t, addr)
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestPolicySourceCapability(t *testing.T) {
	const capability = pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE
	assert.Contains(t, inferCapabilities(newPolicySourceTestPlugin()), capability)
	assert.NotContains(t, inferCapabilities(NewBasePlugin("cost-only")), capability)
	assert.True(t, IsValidCapability(capability))
	assert.Equal(t, "supports_policy_source", CapabilityToLegacyName(capability))
}

func TestPolicySourceWarning(t *testing.T) {
	explicit := NewPluginInfo("policy", "v1.0.0",
		WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE))

	tests := []struct {
		name     string
		plugin   Plugin
		info     *PluginInfo
		wantWarn int
	}{
		{name: "inferred capabilities", plugin: newPolicySourceTestPlugin(), wantWarn: 1},
		{name: "explicit capabilities", plugin: newPolicySourceTestPlugin(), info: explicit},
		{name: "not a policy source", plugin: NewBasePlugin("cost-only")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs syncBuffer
			logger := zerolog.New(&logs)
			_, call := startPolicySourceServer(t, tt.plugin, false, func(c *ServeConfig) {
				c.Logger = &logger
				c.PluginInfo = tt.info
			})

			_, _ = callEvaluatePolicies(t, call, &pbc.EvaluatePoliciesRequest{})

			assert.Equal(t, tt.wantWarn, strings.Count(logs.String(), policySourceInferredWarning))
		})
	}
}
