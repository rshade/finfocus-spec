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

package testing_test

import (
	"context"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/internal/refalloc"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	testShortDialTimeout     = 200 * time.Millisecond
	testShortStartupTimeout  = 400 * time.Millisecond
	testShortShutdownTimeout = 300 * time.Millisecond
	testBinaryStartupTimeout = 10 * time.Second
	testMinValidPort         = 1
	testSamplePort           = 50051
	testMaxValidPort         = 65535
	testParseMaxInputBytes   = 1024
	testCostEventAmount      = 25.0
	testUsageGPUAmount       = 0.5
	testUsageTokenCount      = 128
	testYear2024             = 2024
	testYear2025             = 2025
)

func TestParsePortAnnouncement(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		want    int
		wantErr bool
	}{
		{name: "standard newline", line: "PORT=50051\n", want: testSamplePort},
		{name: "crlf newline", line: "PORT=1\r\n", want: testMinValidPort},
		{name: "lone carriage return", line: "PORT=1\r", wantErr: true},
		{name: "no newline", line: "PORT=65535", want: testMaxValidPort},
		{name: "zero port", line: "PORT=0\n", wantErr: true},
		{name: "leading zero", line: "PORT=050051\n", wantErr: true},
		{name: "above 65535", line: "PORT=65536\n", wantErr: true},
		{name: "negative port", line: "PORT=-1\n", wantErr: true},
		{name: "plus prefix", line: "PORT=+50051\n", wantErr: true},
		{name: "non-numeric", line: "PORT=abc\n", wantErr: true},
		{name: "trailing token", line: "PORT=50051 extra\n", wantErr: true},
		{name: "leading space", line: " PORT=50051\n", wantErr: true},
		{name: "wrong prefix", line: "ADDR=50051\n", wantErr: true},
		{name: "empty value", line: "PORT=\n", wantErr: true},
		{name: "empty line", line: "", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := plugintesting.ParsePortAnnouncement(tc.line)
			if tc.wantErr {
				require.ErrorIs(t, err, plugintesting.ErrInvalidPortAnnouncement)
				assert.Equal(t, 0, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func BenchmarkParsePortAnnouncement(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		port, err := plugintesting.ParsePortAnnouncement("PORT=50051\n")
		if err != nil || port != testSamplePort {
			b.Fatalf("unexpected result: port=%d err=%v", port, err)
		}
	}
}

func TestRunConformanceWithConnAndAddress(t *testing.T) {
	t.Run("nil connection returns ErrNilConnection", func(t *testing.T) {
		res, err := plugintesting.RunConformanceWithConn(nil, plugintesting.ConformanceLevelBasic)
		require.ErrorIs(t, err, plugintesting.ErrNilConnection)
		assert.Nil(t, res)

		suite := plugintesting.NewConformanceSuite()
		suiteRes, suiteErr := suite.RunConn(nil)
		require.ErrorIs(t, suiteErr, plugintesting.ErrNilConnection)
		assert.Nil(t, suiteRes)

		catRes, catErr := suite.RunCategoryConn(nil, plugintesting.CategorySpecValidation)
		require.ErrorIs(t, catErr, plugintesting.ErrNilConnection)
		assert.Nil(t, catRes)
	})

	t.Run("nil *grpc.ClientConn returns ErrNilConnection", func(t *testing.T) {
		unstarted := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{BinaryPath: "unused"})
		res, err := plugintesting.RunConformanceWithConn(unstarted.Conn(), plugintesting.ConformanceLevelBasic)
		require.ErrorIs(t, err, plugintesting.ErrNilConnection)
		assert.Nil(t, res)
		require.ErrorIs(t, plugintesting.CheckConnForTest(unstarted.Conn()), plugintesting.ErrNilConnection)
	})

	t.Run("empty address returns ErrEmptyAddress", func(t *testing.T) {
		res, err := plugintesting.RunConformanceOnAddress("   ", plugintesting.ConformanceLevelBasic)
		require.ErrorIs(t, err, plugintesting.ErrEmptyAddress)
		assert.Nil(t, res)

		_, dialErr := plugintesting.DialTCP(t.Context(), "")
		require.ErrorIs(t, dialErr, plugintesting.ErrEmptyAddress)
	})

	t.Run("unreachable address respects context timeout", func(t *testing.T) {
		lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		closedAddr := lis.Addr().String()
		require.NoError(t, lis.Close())

		ctx, cancel := context.WithTimeout(t.Context(), testShortDialTimeout)
		defer cancel()

		res, runErr := plugintesting.RunConformanceOnAddressContext(
			ctx, closedAddr, plugintesting.ConformanceLevelBasic,
		)
		require.Error(t, runErr)
		assert.Nil(t, res)
	})

	t.Run("valid TCP server passes suite and address runners", func(t *testing.T) {
		mock := plugintesting.NewMockPlugin()
		addr := serveCostSourceOnLoopback(t, mock)
		addrRes, addrErr := plugintesting.RunConformanceOnAddress(
			addr,
			plugintesting.ConformanceLevelStandard,
			plugintesting.WithExpectedName(mock.PluginName),
		)
		require.NoError(t, addrErr)
		assert.True(t, addrRes.Passed())
		assert.Equal(t, mock.PluginName, addrRes.PluginName)

		conn, dialErr := plugintesting.DialTCP(t.Context(), addr)
		require.NoError(t, dialErr)
		t.Cleanup(func() {
			_ = conn.Close()
		})

		connRes, connErr := plugintesting.RunConformanceWithConn(
			conn,
			plugintesting.ConformanceLevelAdvanced,
			plugintesting.WithSampleResource(plugintesting.DefaultSampleResource()),
		)
		require.NoError(t, connErr)
		assert.True(t, connRes.Passed())

		harness := plugintesting.NewTestHarnessWithConn(conn)
		harness.Start(t)
		nameResp, nameErr := harness.Client().Name(t.Context(), &pbc.NameRequest{})
		require.NoError(t, nameErr)
		assert.Equal(t, mock.PluginName, nameResp.GetName())
		harness.Stop()

		suite := plugintesting.NewConformanceSuite()
		plugintesting.RegisterSpecValidationTests(suite)
		catRes, catErr := suite.RunCategoryConn(conn, plugintesting.CategorySpecValidation)
		require.NoError(t, catErr)
		assert.Zero(t, catRes.Failed)
		assert.Positive(t, catRes.Passed)
	})
}

func TestConnRunMatchesInProcessRun(t *testing.T) {
	inProcess, err := plugintesting.RunConformance(
		plugintesting.NewMockPlugin(), plugintesting.ConformanceLevelStandard,
	)
	require.NoError(t, err)

	addr := serveCostSourceOnLoopback(t, plugintesting.NewMockPlugin())
	overTCP, err := plugintesting.RunConformanceOnAddress(addr, plugintesting.ConformanceLevelStandard)
	require.NoError(t, err)

	require.Positive(t, inProcess.Summary.Total)
	assert.Equal(t, inProcess.PluginName, overTCP.PluginName)
	assert.Equal(t, inProcess.Summary, overTCP.Summary)
	assert.Equal(t, conformanceOutcomes(inProcess), conformanceOutcomes(overTCP))
}

func conformanceOutcomes(res *plugintesting.ConformanceResult) map[string]bool {
	outcomes := make(map[string]bool)
	for category, catRes := range res.Categories {
		for _, r := range catRes.Results {
			outcomes[string(category)+"/"+r.Method] = r.Success
		}
	}
	return outcomes
}

func serveCostSourceOnLoopback(t *testing.T, impl pbc.CostSourceServiceServer) string {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := grpc.NewServer()
	pbc.RegisterCostSourceServiceServer(srv, impl)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func buildMockPluginBinary(t *testing.T) string {
	t.Helper()

	binName := "mockplugin"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)

	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, "./testdata/mockplugin")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "build mockplugin failed: %s", string(out))
	return binPath
}

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	tcpAddr, ok := lis.Addr().(*net.TCPAddr)
	require.True(t, ok)
	port := tcpAddr.Port
	require.NoError(t, lis.Close())
	return port
}

func TestBinaryRunner(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary compilation test in short mode")
	}

	binPath := buildMockPluginBinary(t)

	t.Run("conformance levels", func(t *testing.T) {
		levels := []plugintesting.ConformanceLevel{
			plugintesting.ConformanceLevelBasic,
			plugintesting.ConformanceLevelStandard,
			plugintesting.ConformanceLevelAdvanced,
		}
		for _, level := range levels {
			t.Run(level.String(), func(t *testing.T) {
				res, err := plugintesting.RunBinaryConformance(
					plugintesting.BinaryConfig{
						BinaryPath:     binPath,
						StartupTimeout: testBinaryStartupTimeout,
					},
					level,
					plugintesting.WithExpectedName("mock-test-plugin"),
				)
				require.NoError(t, err)
				require.NotNil(t, res)
				assert.True(t, res.Passed())
				assert.Equal(t, "mock-test-plugin", res.PluginName)
			})
		}
	})

	t.Run("harness lifecycle explicit port and optional services", func(t *testing.T) {
		targetPort := freeLoopbackPort(t)
		harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
			BinaryPath:     binPath,
			Args:           []string{"--port=" + strconv.Itoa(targetPort)},
			Env:            []string{"FINFOCUS_LOG_LEVEL=warn"},
			Dir:            t.TempDir(),
			StartupTimeout: testBinaryStartupTimeout,
		})

		require.NoError(t, harness.Start(t.Context()))
		t.Cleanup(func() {
			assert.NoError(t, harness.Stop())
		})

		assert.Equal(t, targetPort, harness.Port())
		assert.Equal(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(targetPort)), harness.Address())
		assert.NotNil(t, harness.Conn())
		assert.NotNil(t, harness.Client())
		require.ErrorIs(t, harness.Start(t.Context()), plugintesting.ErrHarnessAlreadyStarted)

		plugintesting.RunPolicySourceConformanceWithConn(t, harness.Conn())
		plugintesting.RunCostEventSourceConformanceWithConn(t, harness.Conn())

		require.NoError(t, harness.Stop())
		assert.NoError(t, harness.Stop(), "Stop must be idempotent")
	})

	t.Run("extra stdout drained without deadlock", func(t *testing.T) {
		res, err := plugintesting.RunBinaryConformance(
			plugintesting.BinaryConfig{
				BinaryPath:     binPath,
				Args:           []string{"--mode=extra-stdout"},
				StartupTimeout: testBinaryStartupTimeout,
			},
			plugintesting.ConformanceLevelBasic,
		)
		require.NoError(t, err)
		assert.True(t, res.Passed())
	})

	t.Run("failure modes clean up the plugin", func(t *testing.T) {
		for _, tc := range binaryFailureCases(t) {
			t.Run(tc.name, func(t *testing.T) {
				runBinaryFailureCase(t, binPath, tc)
			})
		}
	})

	t.Run("Start after Stop is rejected", func(t *testing.T) {
		harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{BinaryPath: binPath})
		require.NoError(t, harness.Stop())
		require.ErrorIs(t, harness.Start(t.Context()), plugintesting.ErrHarnessStopped)
		require.NoError(t, harness.Stop())
	})

	t.Run("Stop during Start cancels it and stops the plugin", func(t *testing.T) {
		pidFile := pidFilePath(t)
		harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
			BinaryPath:     binPath,
			Args:           []string{"--mode=hang-startup", "--pid-file=" + pidFile},
			StartupTimeout: time.Minute,
		})
		startErr := make(chan error, 1)
		go func() { startErr <- harness.Start(t.Context()) }()
		require.Eventually(t, func() bool {
			_, err := os.Stat(pidFile)
			return err == nil
		}, testBinaryStartupTimeout, 10*time.Millisecond)

		stopped := time.Now()
		require.NoError(t, harness.Stop())
		assert.Less(t, time.Since(stopped), testBinaryStartupTimeout, "Stop waited for the startup deadline")
		require.ErrorIs(t, <-startErr, plugintesting.ErrHarnessStopped)
		assert.Nil(t, harness.Conn())
		requireProcessGone(t, pidFile)
	})

	t.Run("RunBinaryConformance returns the result with a shutdown error", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("requires POSIX signals")
		}
		res, err := plugintesting.RunBinaryConformance(
			plugintesting.BinaryConfig{
				BinaryPath:     binPath,
				Args:           []string{"--mode=nonzero-shutdown"},
				StartupTimeout: testBinaryStartupTimeout,
			},
			plugintesting.ConformanceLevelBasic,
		)
		require.ErrorIs(t, err, plugintesting.ErrUncleanShutdown)
		require.NotNil(t, res)
		assert.True(t, res.Passed())
	})
}

type tcpUsageAdapter struct {
	pbc.UnimplementedUsageSourceServiceServer
}

func (a *tcpUsageAdapter) GetStats(
	_ context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	if err := plugintesting.ValidateGetStatsRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.GetStart() != nil || req.GetEnd() != nil {
		return nil, status.Error(codes.InvalidArgument, "historical mode is not served")
	}
	resp := validStatsResponse()
	gpu := workloadRow("gpu_usage", testUsageGPUAmount)
	gpu.Unit = "gpu"
	tokens := workloadRow("tokens_input", testUsageTokenCount)
	tokens.Unit = "tokens"
	resp.Rows = append(resp.Rows, gpu, tokens)
	for _, metric := range req.GetMetrics() {
		if metric == "not_a_metric" {
			resp.Warnings = append(resp.Warnings, `unknown metric "not_a_metric" ignored`)
		}
	}
	return resp, nil
}

type tcpSupplementalAdapter struct {
	pbc.UnimplementedSupplementalDatasetServiceServer

	commitments plugintesting.ContractCommitmentServer
	invoices    plugintesting.InvoiceDatasetServer
}

func (a *tcpSupplementalAdapter) GetContractCommitments(
	ctx context.Context, req *pbc.GetContractCommitmentsRequest,
) (*pbc.GetContractCommitmentsResponse, error) {
	return a.commitments.GetContractCommitments(ctx, req)
}

func (a *tcpSupplementalAdapter) GetBillingPeriods(
	ctx context.Context, req *pbc.GetBillingPeriodsRequest,
) (*pbc.GetBillingPeriodsResponse, error) {
	return a.invoices.GetBillingPeriods(ctx, req)
}

func (a *tcpSupplementalAdapter) GetInvoiceDetails(
	ctx context.Context, req *pbc.GetInvoiceDetailsRequest,
) (*pbc.GetInvoiceDetailsResponse, error) {
	return a.invoices.GetInvoiceDetails(ctx, req)
}

type tcpInfoCostSourceAdapter struct {
	*plugintesting.MockPlugin

	metadata                 map[string]string
	capabilities             []pbc.PluginCapability
	supportedLifecycle       map[string]*pbc.ProviderResources
	supportedVulnerabilities map[string]*pbc.ProviderResources
}

func (a *tcpInfoCostSourceAdapter) GetPluginInfo(
	ctx context.Context, req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	resp, err := a.MockPlugin.GetPluginInfo(ctx, req)
	if err != nil {
		return nil, err
	}
	resp.Metadata = a.metadata
	resp.Capabilities = a.capabilities
	resp.SupportedLifecycle = a.supportedLifecycle
	resp.SupportedVulnerabilities = a.supportedVulnerabilities
	return resp, nil
}

// dialOptionalServices serves a compliant mock of every optional service over TCP and
// returns a connection to it with the matching parser conformance configuration.
func dialOptionalServices(t *testing.T) (*grpc.ClientConn, plugintesting.CostParseConformanceConfig) {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	parseLimits := plugintesting.ParseLimits{
		Formats:       []string{"fixture"},
		InputModes:    []string{"content"},
		MaxInputBytes: testParseMaxInputBytes,
	}
	lifecycleSrc := referenceLifecycleSource()
	vulnSrc := referenceVulnerabilitySource()

	srv := grpc.NewServer(strictParseCodecOption())
	pbc.RegisterCostSourceServiceServer(srv, &tcpInfoCostSourceAdapter{
		MockPlugin: plugintesting.NewMockPlugin(),
		metadata: plugintesting.FormatParseLimits(
			parseLimits.Formats, parseLimits.InputModes, parseLimits.MaxInputBytes,
		),
		capabilities: []pbc.PluginCapability{
			pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE,
		},
		supportedLifecycle:       lifecycleSrc.SupportedLifecycle(),
		supportedVulnerabilities: vulnSrc.SupportedVulnerabilities(),
	})
	plugintesting.RegisterAllocatorForTest(srv, refalloc.New())
	plugintesting.RegisterScorerForTest(srv, plugintesting.NewMockRecommendationScorer())
	plugintesting.RegisterCostParseForTest(
		srv, plugintesting.NewMockCostParser(plugintesting.WithMockParseLimits(parseLimits)),
	)
	pbc.RegisterUsageSourceServiceServer(srv, &tcpUsageAdapter{})
	plugintesting.RegisterPolicySourceForTest(srv, referencePolicySource())

	now := time.Date(2026, time.January, 2, 15, 0, 0, 0, time.UTC)
	amt := testCostEventAmount
	costEventSrc, err := plugintesting.NewMockCostEventSource([]*pbc.CostEvent{
		{
			Id:         "evt-1",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
			OccurredAt: timestamppb.New(now),
			Title:      "Threshold exceeded",
			Source:     "tcp-test",
			Currency:   "USD",
			Amount:     &amt,
		},
	})
	require.NoError(t, err)
	plugintesting.RegisterCostEventSourceForTest(srv, costEventSrc)

	commitSrc := newFixtureSource(t)
	invoiceSrc, err := plugintesting.NewMockInvoiceDatasetSource(
		[]*pbc.BillingPeriod{
			billingPeriod("A", date(testYear2025, 1, 1), date(testYear2025, 2, 1)),
			billingPeriod("B", date(testYear2024, 1, 1), date(testYear2024, 2, 1)),
		},
		[]*pbc.InvoiceDetail{
			invoiceLine("line-1", date(testYear2025, 1, 1), date(testYear2025, 2, 1)),
		},
	)
	require.NoError(t, err)
	pbc.RegisterSupplementalDatasetServiceServer(srv, &tcpSupplementalAdapter{
		commitments: commitSrc,
		invoices:    invoiceSrc,
	})

	consumed := 1.0
	licenseSrc, err := plugintesting.NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{
		{
			Publisher: "acme",
			Product:   "db",
			Metric:    pbc.LicenseMetric_LICENSE_METRIC_CORE,
			Owned:     1,
			Consumed:  &consumed,
		},
	})
	require.NoError(t, err)
	plugintesting.RegisterLicenseEntitlementSourceForTest(srv, licenseSrc)
	plugintesting.RegisterSupportLifecycleSourceForTest(srv, lifecycleSrc)
	plugintesting.RegisterVulnerabilitySourceForTest(srv, vulnSrc)

	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := plugintesting.DialTCP(t.Context(), lis.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = conn.Close()
	})
	return conn, plugintesting.CostParseConformanceConfig{
		Limits:       parseLimits,
		ValidRequest: costParsePartialRequest("resource NativeId\n"),
	}
}

func TestOptionalServicesConformanceWithConn(t *testing.T) {
	conn, parseConfig := dialOptionalServices(t)

	t.Run("allocator", func(t *testing.T) {
		plugintesting.RunAllocatorConformanceWithConn(t, conn)
	})
	t.Run("scorer", func(t *testing.T) {
		plugintesting.RunScorerConformanceWithConn(t, conn)
	})
	t.Run("cost_parse", func(t *testing.T) {
		plugintesting.RunCostParseConformanceWithConn(t, conn, parseConfig)
	})
	t.Run("usage_source", func(t *testing.T) {
		plugintesting.RunUsageSourceConformanceWithConn(t, conn)
	})
	t.Run("policy_source", func(t *testing.T) {
		plugintesting.RunPolicySourceConformanceWithConn(t, conn)
	})
	t.Run("cost_event_source", func(t *testing.T) {
		plugintesting.RunCostEventSourceConformanceWithConn(t, conn)
	})
	t.Run("contract_commitment", func(t *testing.T) {
		plugintesting.RunContractCommitmentConformanceWithConn(t, conn)
	})
	t.Run("invoice_dataset", func(t *testing.T) {
		plugintesting.RunInvoiceDatasetConformanceWithConn(t, conn)
	})
	t.Run("license_entitlement", func(t *testing.T) {
		plugintesting.RunLicenseEntitlementConformanceWithConn(t, conn)
	})
	t.Run("support_lifecycle_source", func(t *testing.T) {
		plugintesting.RunSupportLifecycleSourceConformanceWithConn(t, conn)
	})
	t.Run("vulnerability_source", func(t *testing.T) {
		plugintesting.RunVulnerabilitySourceConformanceWithConn(t, conn)
	})
}

type binaryFailureCase struct {
	name            string
	binaryPath      string
	mode            string
	startupTimeout  time.Duration
	shutdownTimeout time.Duration
	wantStartErr    error
	wantStopErr     error
	wantStopText    string
	wantStderr      string
	posixSignals    bool
}

func binaryFailureCases(t *testing.T) []binaryFailureCase {
	t.Helper()
	return []binaryFailureCase{
		{name: "empty binary path", binaryPath: " ", wantStartErr: plugintesting.ErrEmptyBinaryPath},
		{
			name:         "missing binary",
			binaryPath:   filepath.Join(t.TempDir(), "does-not-exist"),
			wantStartErr: fs.ErrNotExist,
		},
		{
			name:         "bad port announcement",
			mode:         "bad-port",
			wantStartErr: plugintesting.ErrInvalidPortAnnouncement,
			wantStderr:   "wrote invalid port header",
		},
		{
			name:         "oversized first stdout line",
			mode:         "long-line",
			wantStartErr: plugintesting.ErrInvalidPortAnnouncement,
			wantStderr:   "wrote an oversized first line",
		},
		{
			name:         "early exit without port",
			mode:         "empty-stdout",
			wantStartErr: plugintesting.ErrBinaryExited,
			wantStderr:   "boot configuration error",
		},
		{
			name:         "exit right after port announcement",
			mode:         "exit-after-port",
			wantStartErr: plugintesting.ErrBinaryExited,
		},
		{
			name:            "startup timeout",
			mode:            "hang-startup",
			startupTimeout:  testShortStartupTimeout,
			shutdownTimeout: testShortShutdownTimeout,
			wantStartErr:    plugintesting.ErrStartupTimeout,
		},
		{
			name:            "ignored SIGTERM escalates to SIGKILL",
			mode:            "ignore-sigterm",
			shutdownTimeout: testShortShutdownTimeout,
			wantStopErr:     plugintesting.ErrShutdownTimeout,
			wantStderr:      "ignoring SIGTERM",
			posixSignals:    true,
		},
		{
			name:         "non-zero shutdown exit",
			mode:         "nonzero-shutdown",
			wantStopErr:  plugintesting.ErrUncleanShutdown,
			wantStderr:   "failing shutdown as requested",
			posixSignals: true,
		},
		{
			name:         "no SIGTERM handler",
			mode:         "no-signal-handler",
			wantStopErr:  plugintesting.ErrUncleanShutdown,
			wantStopText: "no SIGTERM handler",
			posixSignals: true,
		},
	}
}

// runBinaryFailureCase starts and stops the mock plugin in one failure mode and checks the
// sentinel errors, the captured stderr, and that no plugin process survives.
func runBinaryFailureCase(t *testing.T, binPath string, tc binaryFailureCase) {
	t.Helper()
	if tc.posixSignals && runtime.GOOS == "windows" {
		t.Skip("requires POSIX signals")
	}

	startupTimeout := tc.startupTimeout
	if startupTimeout == 0 {
		startupTimeout = testBinaryStartupTimeout
	}
	cfg := plugintesting.BinaryConfig{
		BinaryPath:      tc.binaryPath,
		StartupTimeout:  startupTimeout,
		ShutdownTimeout: tc.shutdownTimeout,
	}
	pidFile := pidFilePath(t)
	if tc.mode != "" {
		cfg.BinaryPath = binPath
		cfg.Args = []string{"--mode=" + tc.mode, "--pid-file=" + pidFile}
	}

	harness := plugintesting.NewBinaryHarness(cfg)
	startErr := harness.Start(t.Context())
	if tc.wantStartErr != nil {
		require.ErrorIs(t, startErr, tc.wantStartErr)
	} else {
		require.NoError(t, startErr)
	}

	stopErr := harness.Stop()
	if tc.wantStopErr != nil {
		require.ErrorIs(t, stopErr, tc.wantStopErr)
		assert.Contains(t, stopErr.Error(), tc.wantStopText)
	} else {
		require.NoError(t, stopErr)
	}
	assert.Contains(t, harness.Stderr(), tc.wantStderr)

	if tc.mode != "" {
		requireProcessGone(t, pidFile)
	}
}
