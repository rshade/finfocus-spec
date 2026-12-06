package pluginsdk_test

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

type largeActualCostPlugin struct {
	clientTestPlugin

	payloadBytes int
}

func (p *largeActualCostPlugin) GetActualCost(
	_ context.Context,
	_ *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return &pbc.GetActualCostResponse{
		Results: []*pbc.ActualCostResult{{Source: strings.Repeat("x", p.payloadBytes)}},
	}, nil
}

// TestClient_AcceptsResponseLargerThanConnectV2Default pins the client's unlimited read size: connect-go v2
// defaults to 4 MiB, v1 did not limit responses, and the SDK keeps the v1 behavior.
func TestClient_AcceptsResponseLargerThanConnectV2Default(t *testing.T) {
	const payloadBytes = 6_000_000
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
			Plugin:   &largeActualCostPlugin{payloadBytes: payloadBytes},
			Listener: listener,
			Web:      pluginsdk.WebConfig{Enabled: true, EnableHealthEndpoint: true},
		})
	}()
	addr := listener.Addr().String()
	waitForServer(t, addr)

	client := pluginsdk.NewConnectClient("http://" + addr)
	resp, err := client.GetActualCost(ctx, &pbc.GetActualCostRequest{})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 1)
	require.Len(t, resp.GetResults()[0].GetSource(), payloadBytes)

	client.Close()
	cancel()
	select {
	case <-errCh:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}
