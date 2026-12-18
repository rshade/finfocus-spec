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

// Command mockplugin is a standalone black-box plugin binary for sdk/go/testing
// end-to-end and failure-mode tests. It uses pbc + grpc.NewServer directly so
// sdk/go/testing avoids importing sdk/go/pluginsdk.
package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type policyAdapter struct {
	pbc.UnimplementedPolicySourceServiceServer

	impl plugintesting.PolicySourceServer
}

func (a *policyAdapter) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	return a.impl.EvaluatePolicies(ctx, req)
}

type costEventAdapter struct {
	pbc.UnimplementedCostEventSourceServiceServer

	impl plugintesting.CostEventSourceServer
}

func (a *costEventAdapter) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	return a.impl.ListCostEvents(ctx, req)
}

func main() {
	port := flag.Int("port", 0, "TCP port to listen on (0 for ephemeral)")
	mode := flag.String("mode", "normal", "Startup/shutdown behavior mode")
	pidFile := flag.String("pid-file", "", "Write the process ID to this file before starting")
	flag.Parse()

	// Register before any output: the harness may send SIGTERM as soon as it reads a line.
	var sigCh chan os.Signal
	if *mode != "no-signal-handler" {
		sigCh = make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	}

	if *pidFile != "" {
		if err := os.WriteFile(*pidFile, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write pid file: %v\n", err)
			os.Exit(1)
		}
	}

	if handled := runEarlyFailureMode(*mode, sigCh); handled {
		return
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen failed: %v\n", err)
		os.Exit(1)
	}

	tcpAddr, ok := lis.Addr().(*net.TCPAddr)
	if !ok {
		fmt.Fprintln(os.Stderr, "listener address is not TCP")
		os.Exit(1)
	}

	srv := registerMockServices()
	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- srv.Serve(lis)
	}()

	if _, printErr := fmt.Fprintf(os.Stdout, "PORT=%d\n", tcpAddr.Port); printErr != nil {
		fmt.Fprintf(os.Stderr, "announce port failed: %v\n", printErr)
		os.Exit(1)
	}

	if *mode == "extra-stdout" {
		for i := range 256 {
			_, _ = fmt.Fprintf(os.Stdout, "noise-line-%d %s\n", i, "padding-payload-to-exercise-stdout-drain")
		}
	}

	if *mode == "no-signal-handler" {
		if serveErr := <-serveErrCh; serveErr != nil {
			fmt.Fprintf(os.Stderr, "serve error: %v\n", serveErr)
			os.Exit(1)
		}
		return
	}

	if *mode == "ignore-sigterm" {
		for {
			select {
			case <-sigCh:
				fmt.Fprintln(os.Stderr, "ignoring SIGTERM as requested")
			case serveErr := <-serveErrCh:
				if serveErr != nil {
					fmt.Fprintf(os.Stderr, "serve error: %v\n", serveErr)
					os.Exit(1)
				}
				return
			}
		}
	}

	select {
	case <-sigCh:
		srv.GracefulStop()
		if *mode == "nonzero-shutdown" {
			fmt.Fprintln(os.Stderr, "failing shutdown as requested")
			os.Exit(42)
		}
	case serveErr := <-serveErrCh:
		if serveErr != nil {
			fmt.Fprintf(os.Stderr, "serve error: %v\n", serveErr)
			os.Exit(1)
		}
	}
}

func runEarlyFailureMode(mode string, sigCh <-chan os.Signal) bool {
	switch mode {
	case "empty-stdout":
		fmt.Fprintln(os.Stderr, "boot configuration error on stderr")
		os.Exit(2)
	case "bad-port":
		fmt.Fprintln(os.Stdout, "NOT_A_PORT")
		fmt.Fprintln(os.Stderr, "wrote invalid port header")
		<-sigCh
		os.Exit(0)
	case "long-line":
		fmt.Fprint(os.Stdout, strings.Repeat("x", 4096))
		fmt.Fprintln(os.Stderr, "wrote an oversized first line")
		<-sigCh
		os.Exit(0)
	case "exit-after-port":
		fmt.Fprintln(os.Stdout, "PORT=1")
		fmt.Fprintln(os.Stderr, "exiting right after announcing port")
		os.Exit(3)
	case "hang-startup":
		fmt.Fprintln(os.Stderr, "hanging before PORT announcement")
		select {
		case <-sigCh:
			os.Exit(0)
		case <-time.After(30 * time.Second):
			os.Exit(1)
		}
	default:
		return false
	}
	return true
}

func registerMockServices() *grpc.Server {
	srv := grpc.NewServer()
	mockPlugin := plugintesting.NewMockPlugin()
	pbc.RegisterCostSourceServiceServer(srv, mockPlugin)

	policyMock := &plugintesting.MockPolicySource{
		Evaluations: map[string]*pbc.PolicyEvaluation{
			"compute:instance": {
				Outcomes: []*pbc.PolicyRuleOutcome{
					{
						RuleId:  "required-tags",
						Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS,
					},
				},
			},
		},
	}
	pbc.RegisterPolicySourceServiceServer(srv, &policyAdapter{impl: policyMock})

	now := time.Date(2026, time.January, 2, 15, 0, 0, 0, time.UTC)
	amt := 12.5
	costEventMock, err := plugintesting.NewMockCostEventSource([]*pbc.CostEvent{
		{
			Id:         "evt-1",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
			Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
			OccurredAt: timestamppb.New(now),
			Title:      "Budget threshold reached",
			Source:     "mockplugin",
			Provider:   "aws",
			Currency:   "USD",
			Amount:     &amt,
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "cost event mock setup: %v\n", err)
		os.Exit(1)
	}
	pbc.RegisterCostEventSourceServiceServer(srv, &costEventAdapter{impl: costEventMock})
	return srv
}
