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
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

type costEventCallLog struct {
	mu      sync.Mutex
	cursors []string
	sizes   []int32
}

func (l *costEventCallLog) add(cursor string, size int32) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cursors = append(l.cursors, cursor)
	l.sizes = append(l.sizes, size)
}

func (l *costEventCallLog) snapshot() ([]string, []int32) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.cursors...), append([]int32(nil), l.sizes...)
}

type costEventPager struct {
	pbcconnect.UnimplementedCostEventSourceServiceHandler

	log *costEventCallLog
	fn  func(req *pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error)
}

func (h costEventPager) ListCostEvents(
	_ context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	if h.log != nil {
		h.log.add(req.GetCursor(), req.GetPageSize())
	}
	return h.fn(req)
}

func startCostEventConnectClient(t *testing.T, handler pbcconnect.CostEventSourceServiceHandler) *pluginsdk.Client {
	t.Helper()
	rpcServer := connect.NewServer()
	pbcconnect.RegisterCostEventSourceServiceHandler(rpcServer, handler)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpcServer)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	httpClient := srv.Client()
	httpClient.Timeout = 5 * time.Second
	return pluginsdk.NewClient(pluginsdk.ClientConfig{
		BaseURL:    srv.URL,
		Protocol:   pluginsdk.ProtocolConnect,
		HTTPClient: httpClient,
	})
}

func TestIterateCostEventsMultiPageAndImmutability(t *testing.T) {
	log := &costEventCallLog{}
	client := startCostEventConnectClient(t, costEventPager{
		log: log,
		fn: func(req *pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error) {
			switch req.GetCursor() {
			case "":
				return &pbc.ListCostEventsResponse{
					Events:     []*pbc.CostEvent{{Id: "e1"}, {Id: "e2"}},
					NextCursor: "cur-2",
				}, nil
			case "cur-2":
				return &pbc.ListCostEventsResponse{
					Events:     []*pbc.CostEvent{{Id: "e3"}},
					NextCursor: "",
				}, nil
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, "unexpected cursor")
			}
		},
	})

	req := &pbc.ListCostEventsRequest{}
	it := client.CostEventSource().IterateCostEvents(context.Background(), req)
	var ids []string
	for it.Next() {
		ids = append(ids, it.Record().GetId())
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"e1", "e2", "e3"}, ids)

	// Caller request is never mutated.
	assert.Equal(t, int32(0), req.GetPageSize())
	assert.Empty(t, req.GetCursor())

	cursors, sizes := log.snapshot()
	assert.Equal(t, []string{"", "cur-2"}, cursors)
	assert.Equal(t, []int32{pluginsdk.DefaultPageSize, pluginsdk.DefaultPageSize}, sizes)
}

func TestIterateCostEventsForwardsInitialCursorAndNegativePageSize(t *testing.T) {
	log := &costEventCallLog{}
	client := startCostEventConnectClient(t, costEventPager{
		log: log,
		fn: func(req *pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error) {
			if req.GetCursor() != "resume-1" {
				return nil, connect.NewError(connect.CodeInvalidArgument, "wrong initial cursor")
			}
			return &pbc.ListCostEventsResponse{Events: []*pbc.CostEvent{{Id: "e2"}}}, nil
		},
	})

	req := &pbc.ListCostEventsRequest{Cursor: "resume-1", PageSize: -3}
	it := client.CostEventSource().IterateCostEvents(context.Background(), req)
	require.True(t, it.Next())
	assert.Equal(t, "e2", it.Record().GetId())
	require.False(t, it.Next())
	require.NoError(t, it.Err())

	cursors, sizes := log.snapshot()
	assert.Equal(t, []string{"resume-1"}, cursors)
	assert.Equal(t, []int32{-3}, sizes)
}

func TestIterateCostEventsSafetyGuards(t *testing.T) {
	t.Run("stops on repeated next_cursor", func(t *testing.T) {
		calls := 0
		client := startCostEventConnectClient(t, costEventPager{
			fn: func(*pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error) {
				calls++
				if calls == 1 {
					return &pbc.ListCostEventsResponse{
						Events:     []*pbc.CostEvent{{Id: "e1"}},
						NextCursor: "stuck",
					}, nil
				}
				return &pbc.ListCostEventsResponse{
					Events:     []*pbc.CostEvent{{Id: "e2"}},
					NextCursor: "stuck",
				}, nil
			},
		})
		it := client.CostEventSource().IterateCostEvents(context.Background(), &pbc.ListCostEventsRequest{})
		require.True(t, it.Next())
		assert.Equal(t, "e1", it.Record().GetId())
		require.False(t, it.Next())
		require.ErrorIs(t, it.Err(), pluginsdk.ErrRepeatedPageToken)
		assert.Equal(t, 2, calls)
	})

	t.Run("stops after 10 consecutive empty cursor-bearing pages", func(t *testing.T) {
		calls := 0
		client := startCostEventConnectClient(t, costEventPager{
			fn: func(*pbc.ListCostEventsRequest) (*pbc.ListCostEventsResponse, error) {
				calls++
				return &pbc.ListCostEventsResponse{
					NextCursor: fmt.Sprintf("empty-%d", calls),
				}, nil
			},
		})
		it := client.CostEventSource().IterateCostEvents(context.Background(), &pbc.ListCostEventsRequest{})
		require.False(t, it.Next())
		require.ErrorContains(t, it.Err(), "pagination safety: exceeded 10 consecutive empty pages")
		assert.Equal(t, 10, calls)
	})
}
