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
	"context"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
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
	callCtx, info := connect.NewClientContext(pluginsdk.WithCredentials(ctx, creds))
	info.RequestHeader().Set("X-Caller-Header", "kept")
	info.RequestHeader().Set("X-Finfocus-Credential-Stale", "old")

	_, err = client.Supports(callCtx, &pbc.ResourceDescriptor{ResourceType: "custom/thing"})
	require.NoError(t, err)

	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	assert.Equal(t, "kept", recorder.header.Get("X-Caller-Header"))
	assert.Equal(t, "secret", recorder.header.Get("X-Finfocus-Credential-Api_key"))
	assert.Empty(t, recorder.header.Get("X-Finfocus-Credential-Stale"),
		"a credential header the caller left is not forwarded")
	assert.Empty(t, info.RequestHeader().Get("X-Finfocus-Credential-Api_key"),
		"the caller's CallInfo is not changed")
}
