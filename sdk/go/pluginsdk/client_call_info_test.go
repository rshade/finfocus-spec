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
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

type headerRecorder struct {
	mu     sync.Mutex
	header http.Header
}

func (h *headerRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	h.mu.Lock()
	h.header = req.Header.Clone()
	h.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

// TestClient_KeepsCallerCallInfoHeaders shows that a CallInfo the caller attached keeps its own request
// headers on the call, that stale credential headers are dropped, and that the caller's CallInfo is left unchanged.
func TestClient_KeepsCallerCallInfoHeaders(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
			Plugin:   &clientTestPlugin{name: "call-info"},
			Listener: listener,
			Web:      pluginsdk.WebConfig{Enabled: true, EnableHealthEndpoint: true},
		})
	}()
	t.Cleanup(func() {
		// The recorder and the health probe share http.DefaultTransport, which can
		// pool an unused dial that Shutdown waits 5s for.
		http.DefaultClient.CloseIdleConnections()
		cancel()
		select {
		case <-errCh:
		case <-time.After(5 * time.Second):
			t.Error("server did not shut down in time")
		}
	})
	addr := listener.Addr().String()
	waitForServer(t, addr)

	recorder := &headerRecorder{}
	cfg := pluginsdk.DefaultClientConfig("http://" + addr)
	cfg.HTTPClient = &http.Client{Transport: recorder, Timeout: 5 * time.Second}
	client := pluginsdk.NewClient(cfg)

	creds, err := pluginsdk.NewCredentials(map[string]string{"api_key": "secret"})
	require.NoError(t, err)
	const trace = "abc123456789abcdef0123456789abcd"
	ctxWithTrace := pluginsdk.ContextWithTraceID(ctx, trace)
	callCtx, info := connect.NewClientContext(pluginsdk.WithCredentials(ctxWithTrace, creds))
	info.RequestHeader().Set(pluginsdk.TraceIDMetadataKey, "original")
	info.RequestHeader().Set("X-Caller-Header", "kept")
	info.RequestHeader().Set("X-Finfocus-Credential-Stale", "old")

	_, err = client.Supports(callCtx, &pbc.ResourceDescriptor{ResourceType: "custom/thing"})
	require.NoError(t, err)

	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	assert.Equal(t, trace, recorder.header.Get(pluginsdk.TraceIDMetadataKey))
	assert.Equal(t, "original", info.RequestHeader().Get(pluginsdk.TraceIDMetadataKey))
	assert.Equal(t, "kept", recorder.header.Get("X-Caller-Header"))
	assert.Equal(t, "secret", recorder.header.Get("X-Finfocus-Credential-Api_key"))
	assert.Empty(t, recorder.header.Get("X-Finfocus-Credential-Stale"),
		"a credential header the caller left is not forwarded")
	assert.Empty(t, info.RequestHeader().Get("X-Finfocus-Credential-Api_key"),
		"the caller's CallInfo is not changed")
}

type traceProbe struct {
	clientTestPlugin

	seen chan string
}

func (p *traceProbe) Supports(ctx context.Context, _ *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
	p.seen <- pluginsdk.TraceIDFromContext(ctx)
	return nil, errors.New("probe failure")
}

func TestConnectTrace(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	for _, protocol := range []pluginsdk.Protocol{pluginsdk.ProtocolConnect, pluginsdk.ProtocolGRPCWeb} {
		t.Run(protocol.String(), func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var logs bytes.Buffer
			logger := zerolog.New(zerolog.SyncWriter(&logs))
			probe := &traceProbe{clientTestPlugin: clientTestPlugin{name: "trace"}, seen: make(chan string, 1)}
			done := make(chan error, 1)
			go func() {
				done <- pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
					Plugin: probe, Listener: listener, Logger: &logger,
					Web: pluginsdk.WebConfig{Enabled: true},
				})
			}()
			cfg := pluginsdk.DefaultClientConfig("http://" + listener.Addr().String())
			cfg.Protocol = protocol
			client := pluginsdk.NewClient(cfg)
			defer client.Close()
			for _, value := range []string{id, "", "invalid"} {
				call := pluginsdk.ContextWithTraceID(ctx, value)
				if value == "invalid" {
					var info *connect.CallInfo
					call, info = connect.NewClientContext(ctx)
					info.RequestHeader().SetValues(pluginsdk.TraceIDMetadataKey, []string{value, id})
				}
				_, err = client.Supports(call, &pbc.ResourceDescriptor{ResourceType: "custom/thing"})
				require.Error(t, err)
				select {
				case got := <-probe.seen:
					if value == id {
						assert.Equal(t, id, got)
					} else {
						assert.Regexp(t, "^[a-f0-9]{32}$", got)
						assert.NotEqual(t, id, got)
					}
				case <-time.After(time.Second):
					t.Fatal(err)
				}
			}
			cancel()
			require.NoError(t, <-done)
			assert.Contains(t, logs.String(), `"trace_id":"`+id+`"`)
		})
	}
}
