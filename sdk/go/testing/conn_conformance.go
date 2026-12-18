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
	"fmt"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const pluginInfoTimeout = 10 * time.Second

// checkConn returns ErrNilConnection for a nil connection, including a nil
// *grpc.ClientConn stored in the interface (BinaryHarness.Conn before Start).
func checkConn(conn grpc.ClientConnInterface) error {
	if conn == nil {
		return ErrNilConnection
	}
	if cc, ok := conn.(*grpc.ClientConn); ok && cc == nil {
		return ErrNilConnection
	}
	return nil
}

// requireConn stops the calling conformance runner before it sends any RPC on a nil connection.
func requireConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	if err := checkConn(conn); err != nil {
		t.Fatal(err)
	}
}

// pluginInfoServer is implemented by a plugin under test that also serves the
// CostSourceService GetPluginInfo RPC, for example by embedding pluginsdk.BasePlugin.
// sdk/go/testing cannot import pluginsdk (import cycle), so in-process runners read the
// served metadata through this method set.
type pluginInfoServer interface {
	GetPluginInfo(context.Context, *pbc.GetPluginInfoRequest) (*pbc.GetPluginInfoResponse, error)
}

// pluginInfoFunc reads GetPluginInfo from the plugin under test, in process or over a connection.
type pluginInfoFunc func(ctx context.Context) (*pbc.GetPluginInfoResponse, error)

func serverPluginInfo(server pluginInfoServer) pluginInfoFunc {
	return func(ctx context.Context) (*pbc.GetPluginInfoResponse, error) {
		return server.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	}
}

func connPluginInfo(conn grpc.ClientConnInterface) pluginInfoFunc {
	client := pbc.NewCostSourceServiceClient(conn)
	return func(ctx context.Context) (*pbc.GetPluginInfoResponse, error) {
		return client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	}
}

// readPluginInfo calls get. implemented is false, with no error, when the plugin answers
// Unimplemented: advertising metadata is optional.
func readPluginInfo(ctx context.Context, get pluginInfoFunc) (*pbc.GetPluginInfoResponse, bool, error) {
	info, err := get(ctx)
	if status.Code(err) == codes.Unimplemented {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("GetPluginInfo: %w", err)
	}
	return info, true, nil
}
