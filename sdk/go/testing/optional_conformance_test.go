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
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/mem"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestConformanceSuite_PopulatesTestResultName(t *testing.T) {
	mock := plugintesting.NewMockPlugin()
	res, err := plugintesting.RunConformance(mock, plugintesting.ConformanceLevelStandard)
	if err != nil {
		t.Fatalf("RunConformance: %v", err)
	}

	var totalResults int
	seenByMethod := make(map[string]map[string]bool)
	for cat, catRes := range res.Categories {
		for _, tr := range catRes.Results {
			totalResults++
			if tr.Name == "" {
				t.Errorf("category %s method %q has empty TestResult.Name", cat, tr.Method)
			}
			if seenByMethod[tr.Method] == nil {
				seenByMethod[tr.Method] = make(map[string]bool)
			}
			seenByMethod[tr.Method][tr.Name] = true
		}
	}
	if totalResults == 0 {
		t.Fatal("expected at least one conformance test result")
	}
	if len(seenByMethod["GetActualCost"]) < 2 {
		t.Errorf("expected multiple distinct TestResult.Name values for GetActualCost, got %v",
			seenByMethod["GetActualCost"])
	}
}

func TestConformanceSuite_RunCategoryPopulatesTestResultName(t *testing.T) {
	suite := plugintesting.NewConformanceSuite()
	plugintesting.RegisterRPCCorrectnessTests(suite)
	res, err := suite.RunCategory(plugintesting.NewMockPlugin(), plugintesting.CategoryRPCCorrectness)
	if err != nil {
		t.Fatalf("RunCategory: %v", err)
	}
	if len(res.Results) == 0 {
		t.Fatal("expected at least one conformance test result")
	}
	for _, tr := range res.Results {
		if tr.Name == "" {
			t.Errorf("method %q has empty TestResult.Name", tr.Method)
		}
	}
}

const reportHelperEnv = "FINFOCUS_REPORT_HELPER"

// TestReportOptionalConformanceHelper only runs in the child process that
// TestOptionalRunners_ReportToTestingT starts, because its failing subtest must fail.
func TestReportOptionalConformanceHelper(t *testing.T) {
	if os.Getenv(reportHelperEnv) == "" {
		t.Skip("child process of TestOptionalRunners_ReportToTestingT")
	}
	categories := make(map[plugintesting.TestCategory]*plugintesting.CategoryResult)
	categories["helper"] = &plugintesting.CategoryResult{Results: []plugintesting.TestResult{
		{Name: "passing", Success: true},
		{Name: "skipping", Success: true, Details: "skipped: does not apply"},
		{Name: "failing", Error: errors.New("plugin is wrong")},
	}}
	plugintesting.ReportOptionalConformanceForTest(t, &plugintesting.ConformanceResult{Categories: categories}, nil)
}

func TestOptionalRunners_ReportToTestingT(t *testing.T) {
	cmd := exec.CommandContext(
		t.Context(), os.Args[0], "-test.run=^TestReportOptionalConformanceHelper$", "-test.v",
	)
	cmd.Env = append(os.Environ(), reportHelperEnv+"=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("a failed check did not fail the test: err = %v\n%s", err, out)
	}
	for _, want := range []string{
		"--- PASS: TestReportOptionalConformanceHelper/passing",
		"--- SKIP: TestReportOptionalConformanceHelper/skipping",
		"--- FAIL: TestReportOptionalConformanceHelper/failing",
		"does not apply",
		"plugin is wrong",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

type optionalRunner func(context.Context, grpc.ClientConnInterface) (*plugintesting.ConformanceResult, error)

func optionalRunners(parseConfig plugintesting.CostParseConformanceConfig) map[string]optionalRunner {
	return map[string]optionalRunner{
		"allocator":                plugintesting.RunAllocatorConformanceWithConnContext,
		"usage_source":             plugintesting.RunUsageSourceConformanceWithConnContext,
		"vulnerability_source":     plugintesting.RunVulnerabilitySourceConformanceWithConnContext,
		"support_lifecycle_source": plugintesting.RunSupportLifecycleSourceConformanceWithConnContext,
		"license_entitlement":      plugintesting.RunLicenseEntitlementConformanceWithConnContext,
		"contract_commitment":      plugintesting.RunContractCommitmentConformanceWithConnContext,
		"invoice_dataset":          plugintesting.RunInvoiceDatasetConformanceWithConnContext,
		"cost_event_source":        plugintesting.RunCostEventSourceConformanceWithConnContext,
		"policy_source":            plugintesting.RunPolicySourceConformanceWithConnContext,
		"scorer":                   plugintesting.RunScorerConformanceWithConnContext,
		"cost_parse_blackbox":      plugintesting.RunCostParseBlackBoxConformanceWithConnContext,
		"cost_parse": func(
			ctx context.Context, conn grpc.ClientConnInterface,
		) (*plugintesting.ConformanceResult, error) {
			return plugintesting.RunCostParseConformanceWithConnContext(ctx, conn, parseConfig)
		},
	}
}

func finfocusRPCNames() map[string]bool {
	names := make(map[string]bool)
	protoregistry.GlobalFiles.RangeFilesByPackage("finfocus.v1", func(fd protoreflect.FileDescriptor) bool {
		for i := range fd.Services().Len() {
			methods := fd.Services().Get(i).Methods()
			for j := range methods.Len() {
				names[string(methods.Get(j).Name())] = true
			}
		}
		return true
	})
	return names
}

func requirePassingResults(t *testing.T, results []plugintesting.TestResult, rpcNames map[string]bool) {
	t.Helper()
	seen := make(map[string]bool)
	for _, tr := range results {
		if tr.Name == "" || seen[tr.Name] {
			t.Errorf("check name %q is empty or repeated", tr.Name)
		}
		seen[tr.Name] = true
		if !rpcNames[tr.Method] {
			t.Errorf("check %s: Method %q is not a finfocus.v1 RPC", tr.Name, tr.Method)
		}
		if metadataOnly := tr.Name == "coverage_map_valid" || tr.Name == "metadata_valid"; metadataOnly &&
			tr.Method != "GetPluginInfo" {
			t.Errorf("check %s: Method = %q, want GetPluginInfo", tr.Name, tr.Method)
		}
		if tr.Error != nil {
			t.Errorf("check %s: %v", tr.Name, tr.Error)
		}
	}
}

func TestOptionalRunners_CompliantServices(t *testing.T) {
	conn, parseConfig := dialOptionalServices(t)
	rpcNames := finfocusRPCNames()
	for name, run := range optionalRunners(parseConfig) {
		t.Run(name, func(t *testing.T) {
			res, err := run(t.Context(), conn)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Summary.Passed == 0 || res.Summary.Failed != 0 {
				t.Errorf("unexpected summary: %+v", res.Summary)
			}
			if got := res.Summary.Passed + res.Summary.Failed + res.Summary.Skipped; got != res.Summary.Total {
				t.Errorf("summary total mismatch: %+v", res.Summary)
			}
			if res.Version != plugintesting.ReportVersion {
				t.Errorf("Version = %q, want %q", res.Version, plugintesting.ReportVersion)
			}
			for _, cat := range res.Categories {
				requirePassingResults(t, cat.Results, rpcNames)
			}
		})
	}
}

func TestOptionalRunners_SetupErrors(t *testing.T) {
	conn, parseConfig := dialOptionalServices(t)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	var unstarted *grpc.ClientConn
	cases := []struct {
		name string
		ctx  context.Context
		conn grpc.ClientConnInterface
		want error
	}{
		{"nil connection", context.Background(), nil, plugintesting.ErrNilConnection},
		{"nil client conn in interface", context.Background(), unstarted, plugintesting.ErrNilConnection},
		{"canceled context", canceled, conn, context.Canceled},
	}
	for _, tc := range cases {
		for name, run := range optionalRunners(parseConfig) {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				res, err := run(tc.ctx, tc.conn)
				if !errors.Is(err, tc.want) {
					t.Fatalf("err = %v, want %v", err, tc.want)
				}
				if res != nil {
					t.Fatalf("result = %v, want nil", res)
				}
			})
		}
	}
}

func TestCostParseConformanceWithConnContext_InvalidConfig(t *testing.T) {
	conn := dialTestBufconn(t, func(*grpc.Server) {})
	res, err := plugintesting.RunCostParseConformanceWithConnContext(
		context.Background(), conn, plugintesting.CostParseConformanceConfig{},
	)
	if err == nil {
		t.Fatal("expected error for invalid CostParseConformanceConfig")
	}
	if res != nil {
		t.Fatalf("result = %v, want nil", res)
	}
}

func TestPolicySourceConformanceWithConnContext_PassingAndNilContext(t *testing.T) {
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		plugintesting.RegisterPolicySourceForTest(s, &plugintesting.MockPolicySource{})
	})

	// Pass nil context intentionally to verify normalization to context.Background().
	//nolint:staticcheck // SA1012: explicitly verifying nil-context normalization contract.
	res, err := plugintesting.RunPolicySourceConformanceWithConnContext(nil, conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Summary.Failed != 0 || res.Summary.Passed == 0 {
		t.Fatalf("unexpected summary: %+v", res.Summary)
	}
	if got := res.Summary.Passed + res.Summary.Failed + res.Summary.Skipped; got != res.Summary.Total {
		t.Fatalf("summary total mismatch: %+v", res.Summary)
	}
	for _, tr := range res.Categories["policy_source"].Results {
		if tr.Name == "" || tr.Method != "EvaluatePolicies" {
			t.Errorf("unexpected TestResult identity: %+v", tr)
		}
	}
}

func TestCostEventSourceConformanceWithConnContext_RecordsPluginFailures(t *testing.T) {
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		// Unimplemented service should record failures inside ConformanceResult, not return runner error.
		pbc.RegisterCostEventSourceServiceServer(s, &pbc.UnimplementedCostEventSourceServiceServer{})
	})

	res, err := plugintesting.RunCostEventSourceConformanceWithConnContext(context.Background(), conn)
	if err != nil {
		t.Fatalf("expected nil runner error for plugin failures, got: %v", err)
	}
	if res.Summary.Failed == 0 {
		t.Fatalf("expected failing checks against unimplemented server, got summary: %+v", res.Summary)
	}
	if res.LevelAchieved != plugintesting.ConformanceLevelBasic {
		t.Errorf("LevelAchieved = %v, want Basic", res.LevelAchieved)
	}
}

// A host that cannot create the probe directory is broken; the plugin is not.
func TestCostParseBlackBoxConformanceWithConnContext_ProbeSetupError(t *testing.T) {
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		pbc.RegisterCostParseServiceServer(s, &fakeBlackBoxParseServer{})
		pbc.RegisterCostSourceServiceServer(s, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			metadata:       plugintesting.FormatParseLimits([]string{"terraform_plan"}, []string{"content"}, 1024),
		})
	}, strictParseCodecOption())
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("TMP", filepath.Join(t.TempDir(), "missing"))
	res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(t.Context(), conn)
	if err == nil || res != nil {
		t.Fatalf("got result %v and error %v, want a setup error only", res, err)
	}
}

func TestScorerConformanceWithConnContext_SkipsUnadvertisedLimits(t *testing.T) {
	infos := map[string]*fakeBlackBoxParseServer{
		"no GetPluginInfo":   {withPluginInfo: false},
		"no scorer metadata": {withPluginInfo: true},
	}
	for name, info := range infos {
		t.Run(name, func(t *testing.T) {
			conn := dialTestBufconn(t, func(s *grpc.Server) {
				plugintesting.RegisterScorerForTest(s, plugintesting.NewMockRecommendationScorer())
				pbc.RegisterCostSourceServiceServer(s, info)
			})
			res, err := plugintesting.RunScorerConformanceWithConnContext(t.Context(), conn)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Summary.Failed != 0 || res.Summary.Skipped != 1 {
				t.Fatalf("summary = %+v, want advertised_limits skipped", res.Summary)
			}
		})
	}
}

type deadlineUsageServer struct {
	pbc.UnimplementedUsageSourceServiceServer

	deadlines []time.Time
}

func (s *deadlineUsageServer) GetStats(ctx context.Context, _ *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error) {
	deadline, _ := ctx.Deadline()
	s.deadlines = append(s.deadlines, deadline)
	time.Sleep(20 * time.Millisecond)
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func TestUsageSourceConformanceWithConnContext_SharesOneDeadline(t *testing.T) {
	srv := &deadlineUsageServer{}
	conn := dialTestBufconn(t, func(s *grpc.Server) { pbc.RegisterUsageSourceServiceServer(s, srv) })
	if _, err := plugintesting.RunUsageSourceConformanceWithConnContext(t.Context(), conn); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	last := len(srv.deadlines) - 1
	if last < 4 {
		t.Fatalf("got %d calls, want one per scenario", last+1)
	}
	if drift := srv.deadlines[last].Sub(srv.deadlines[0]); drift > 40*time.Millisecond {
		t.Errorf("deadline moved %v between scenarios, want one shared budget", drift)
	}
}

type deadlineInfoServer struct {
	pbc.UnimplementedCostSourceServiceServer

	remaining time.Duration
}

func (s *deadlineInfoServer) GetPluginInfo(
	ctx context.Context, _ *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	deadline, _ := ctx.Deadline()
	s.remaining = time.Until(deadline)
	return &pbc.GetPluginInfoResponse{}, nil
}

func TestCoverageCheckBoundsPluginInfo(t *testing.T) {
	info := &deadlineInfoServer{}
	conn := dialTestBufconn(t, func(s *grpc.Server) { pbc.RegisterCostSourceServiceServer(s, info) })
	if _, err := plugintesting.RunVulnerabilitySourceConformanceWithConnContext(t.Context(), conn); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.remaining <= 0 || info.remaining > 10*time.Second {
		t.Errorf("GetPluginInfo had %v left, want at most 10s", info.remaining)
	}
}

type fakeBlackBoxParseServer struct {
	pbc.UnimplementedCostParseServiceServer
	pbc.UnimplementedCostSourceServiceServer

	withPluginInfo bool
	metadata       map[string]string
	capabilities   []pbc.PluginCapability
	acceptAll      bool
	pathOnly       bool   // accepts root_path only, and checks the mode before the format
	formatFirst    bool   // checks the format before the input
	onlyFormat     string // the one accepted format; empty means terraform_plan
	rejectCode     codes.Code
	onParse        func()
	onInfo         func(context.Context)
}

func (f *fakeBlackBoxParseServer) GetPluginInfo(
	ctx context.Context, _ *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	if f.onInfo != nil {
		f.onInfo(ctx)
	}
	if !f.withPluginInfo {
		return nil, status.Error(codes.Unimplemented, "not implemented")
	}
	return &pbc.GetPluginInfoResponse{
		Name:         "fake-parser",
		Capabilities: f.capabilities,
		Metadata:     f.metadata,
	}, nil
}

func (f *fakeBlackBoxParseServer) reject(reason string) error {
	code := codes.FailedPrecondition
	if f.rejectCode != codes.OK {
		code = f.rejectCode
	}
	st, _ := status.New(code, reason).WithDetails(&errdetails.ErrorInfo{
		Reason: reason,
		Domain: plugintesting.ParseErrorDomain,
	})
	return st.Err()
}

func (f *fakeBlackBoxParseServer) Parse(
	_ context.Context, req *pbc.ParseRequest,
) (*pbc.ParseResponse, error) {
	if f.onParse != nil {
		f.onParse()
	}
	if f.acceptAll {
		return &pbc.ParseResponse{}, nil
	}
	wrongFormat := req.GetFormat() != f.format()
	if f.formatFirst && wrongFormat {
		return nil, f.reject(plugintesting.UnsupportedFormatReason)
	}
	if req.GetInput() == nil {
		return nil, status.Error(codes.InvalidArgument, "missing input")
	}
	wrongMode := f.pathOnly == (req.GetFiles() != nil)
	if f.pathOnly && wrongMode {
		return nil, f.reject(plugintesting.UnsupportedInputModeReason)
	}
	if wrongFormat {
		return nil, f.reject(plugintesting.UnsupportedFormatReason)
	}
	if wrongMode {
		return nil, f.reject(plugintesting.UnsupportedInputModeReason)
	}
	return &pbc.ParseResponse{}, nil
}

func (f *fakeBlackBoxParseServer) format() string {
	if f.onlyFormat != "" {
		return f.onlyFormat
	}
	return plugintesting.PlanFormatTerraformPlan
}

func runBlackBoxTestCase(
	t *testing.T, srv *fakeBlackBoxParseServer, wantPassed, wantFailed, wantSkipped int,
) *plugintesting.ConformanceResult {
	t.Helper()
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		pbc.RegisterCostParseServiceServer(s, srv)
		if srv.withPluginInfo {
			pbc.RegisterCostSourceServiceServer(s, srv)
		}
	}, strictParseCodecOption())
	res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(context.Background(), conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Summary.Passed != wantPassed || res.Summary.Failed != wantFailed || res.Summary.Skipped != wantSkipped {
		t.Fatalf("summary = %+v, want passed=%d failed=%d skipped=%d",
			res.Summary, wantPassed, wantFailed, wantSkipped)
	}
	return res
}

func TestRunCostParseBlackBoxConformanceWithConnContext(t *testing.T) {
	t.Run("single_mode_compliant", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			capabilities:   []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE},
			metadata: map[string]string{
				"parse_max_input_bytes": "1048576",
				"parse_formats":         "terraform_plan",
				"parse_input_modes":     "content",
			},
		}, 5, 0, 0)
	})

	t.Run("no_plugin_info_skips_metadata_and_mode", func(t *testing.T) {
		res := runBlackBoxTestCase(t, &fakeBlackBoxParseServer{withPluginInfo: false}, 3, 0, 2)
		for _, tr := range res.Categories["cost_parse"].Results {
			if (tr.Name == "metadata_valid" || tr.Name == "unsupported_input_mode") &&
				!strings.HasPrefix(tr.Details, "skipped: ") {
				t.Errorf("check %s missing skipped prefix in Details: %q", tr.Name, tr.Details)
			}
		}
	})

	t.Run("dual_mode_skips_unsupported_mode", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			capabilities:   []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE},
			metadata: map[string]string{
				"parse_max_input_bytes": "1048576",
				"parse_formats":         "terraform_plan",
				"parse_input_modes":     "content,path",
			},
		}, 4, 0, 1)
	})

	t.Run("path_only_parser_checking_mode_first", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			pathOnly:       true,
			capabilities:   []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE},
			metadata: map[string]string{
				"parse_max_input_bytes": "1048576",
				"parse_formats":         "terraform_plan",
				"parse_input_modes":     "path",
			},
		}, 5, 0, 0)
	})

	t.Run("unknown_limits_do_not_fail_a_compliant_parser", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{formatFirst: true, onlyFormat: "native"}, 1, 0, 4)
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{pathOnly: true}, 2, 0, 3)
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{onlyFormat: "unsupported_0"}, 2, 0, 3)
	})

	t.Run("unknown_limits_still_need_the_right_status", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			formatFirst: true, onlyFormat: "native", rejectCode: codes.Internal,
		}, 0, 3, 2)
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{pathOnly: true, rejectCode: codes.Internal}, 2, 1, 2)
	})

	t.Run("known_limits_need_the_right_reason", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			pathOnly:       true,
			metadata:       plugintesting.FormatParseLimits([]string{"terraform_plan"}, []string{"content"}, 1024),
		}, 3, 2, 0)
	})

	t.Run("missing_capability_and_accept_all_fail", func(t *testing.T) {
		runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
			withPluginInfo: true,
			acceptAll:      true,
			capabilities:   []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS},
			metadata: map[string]string{
				"parse_max_input_bytes": "1048576",
				"parse_formats":         "terraform_plan",
				"parse_input_modes":     "content",
			},
		}, 0, 5, 0)
	})
}

func TestRunCostParseBlackBox_CancellationFailsRemainingChecks(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	srv := &fakeBlackBoxParseServer{onParse: cancel}
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		pbc.RegisterCostParseServiceServer(s, srv)
	}, strictParseCodecOption())
	res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(ctx, conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	results := res.Categories["cost_parse"].Results
	for _, tr := range results[len(results)-3:] {
		if tr.Success || !errors.Is(tr.Error, context.Canceled) {
			t.Errorf("check %s after cancellation: success=%v error=%v", tr.Name, tr.Success, tr.Error)
		}
	}
}

type emptyRootParser struct {
	*plugintesting.MockCostParser

	reject bool
}

func (p *emptyRootParser) Parse(ctx context.Context, req *pbc.ParseRequest) (*pbc.ParseResponse, error) {
	if p.reject && req.GetRootPath() != "" {
		return nil, status.Error(codes.InvalidArgument, "root_path holds no input files")
	}
	return p.MockCostParser.Parse(ctx, req)
}

// Standard decoding drops one input member. Whatever a parser then thinks of the member
// that is left, the check must not report that it noticed the conflict.
func TestRunCostParseBlackBox_StandardDecodingNeverPassesConflict(t *testing.T) {
	cases := []struct {
		name       string
		modes      []string
		rejectRoot bool
		wantSkip   bool
	}{
		{"content only", []string{"content"}, false, false},
		{"path only", []string{"path"}, false, false},
		{"path only, rejects an empty root", []string{"path"}, true, false},
		{"both modes", []string{"content", "path"}, false, false},
		{"both modes, rejects an empty root", []string{"content", "path"}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			limits := plugintesting.ParseLimits{Formats: []string{"fixture"}, InputModes: tc.modes, MaxInputBytes: 1024}
			parser := &emptyRootParser{
				MockCostParser: plugintesting.NewMockCostParser(
					plugintesting.WithMockParseLimits(limits),
				),
				reject: tc.rejectRoot,
			}
			conn := dialTestBufconn(t, func(s *grpc.Server) {
				plugintesting.RegisterCostParseForTest(s, parser)
				pbc.RegisterCostSourceServiceServer(s, &fakeBlackBoxParseServer{
					withPluginInfo: true,
					metadata: plugintesting.FormatParseLimits(
						limits.Formats, limits.InputModes, limits.MaxInputBytes,
					),
				})
			})
			res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(t.Context(), conn)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, tr := range res.Categories["cost_parse"].Results {
				if tr.Name != "input_mode_conflict" {
					continue
				}
				if skipped := strings.HasPrefix(
					tr.Details,
					"skipped: ",
				); skipped != tc.wantSkip ||
					tr.Success != tc.wantSkip {
					t.Errorf(
						"success=%v details=%q error=%v, want skip=%v",
						tr.Success,
						tr.Details,
						tr.Error,
						tc.wantSkip,
					)
				}
			}
		})
	}
}

func TestRunCostParseBlackBox_RemovesProbeDirectories(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	runBlackBoxTestCase(t, &fakeBlackBoxParseServer{
		withPluginInfo: true,
		metadata:       plugintesting.FormatParseLimits([]string{"terraform_plan"}, []string{"content"}, 1024),
	}, 5, 0, 0)
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("probe left %v behind (err %v)", left, err)
	}
}

func TestRunCostParseBlackBox_ReadableErrors(t *testing.T) {
	res := runBlackBoxTestCase(t, &fakeBlackBoxParseServer{withPluginInfo: true, acceptAll: true}, 0, 3, 2)
	want := map[string]string{
		"metadata_valid":      "no parser metadata",
		"input_mode_xor":      "accepted",
		"input_mode_conflict": "accepted",
	}
	for _, tr := range res.Categories["cost_parse"].Results {
		if tr.Error == nil {
			continue
		}
		if text := tr.Error.Error(); strings.Contains(text, "%!") || !strings.Contains(text, want[tr.Name]) {
			t.Errorf("check %s: unreadable error %q", tr.Name, text)
		}
	}
}

func TestRunCostParseBlackBox_StandardDecodingFailsConflict(t *testing.T) {
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		pbc.RegisterCostParseServiceServer(s, &fakeBlackBoxParseServer{})
	})
	res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(t.Context(), conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Summary.Failed != 1 {
		t.Fatalf("summary = %+v, want only input_mode_conflict to fail", res.Summary)
	}
}

// The last check skips when it cannot read the metadata. A canceled read is not a reason
// to skip, so the check must report the cancellation.
func TestRunCostParseBlackBox_CanceledDiscoveryIsNotASkip(t *testing.T) {
	const lastDiscoveryCall = 5
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	srv := &fakeBlackBoxParseServer{
		withPluginInfo: true,
		metadata:       plugintesting.FormatParseLimits([]string{"terraform_plan"}, []string{"content"}, 1024),
		onInfo: func(callCtx context.Context) {
			calls++
			if calls == lastDiscoveryCall {
				cancel()
				// Hold the reply until the client has dropped the call. A reply that wins
				// the race makes discovery succeed.
				<-callCtx.Done()
			}
		},
	}
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		pbc.RegisterCostParseServiceServer(s, srv)
		pbc.RegisterCostSourceServiceServer(s, srv)
	}, strictParseCodecOption())
	res, err := plugintesting.RunCostParseBlackBoxConformanceWithConnContext(ctx, conn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	results := res.Categories["cost_parse"].Results
	last := results[len(results)-1]
	if calls != lastDiscoveryCall || last.Success || !errors.Is(last.Error, context.Canceled) {
		t.Errorf("after %d discovery calls, check %s: success=%v error=%v", calls, last.Name, last.Success, last.Error)
	}
}

// strictParseCodec clears the input of a ParseRequest that carried both input members, as
// pluginsdk.Serve does. Standard decoding keeps only the last member, so the decoded
// message is smaller than the bytes received.
type strictParseCodec struct{ encoding.CodecV2 }

func (c strictParseCodec) Unmarshal(data mem.BufferSlice, message any) error {
	if err := c.CodecV2.Unmarshal(data, message); err != nil {
		return err
	}
	if req, ok := message.(*pbc.ParseRequest); ok && proto.Size(req) < data.Len() {
		req.Input = nil
	}
	return nil
}

func strictParseCodecOption() grpc.ServerOption {
	return grpc.ForceServerCodecV2(strictParseCodec{encoding.GetCodecV2("proto")})
}

func dialTestBufconn(t *testing.T, register func(*grpc.Server), opts ...grpc.ServerOption) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer(opts...)
	register(srv)
	go func() { _ = srv.Serve(lis) }()
	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		srv.Stop()
		_ = lis.Close()
		t.Fatalf("dial bufconn: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
		srv.Stop()
		_ = lis.Close()
	})
	return conn
}

type acceptsMissingProvider struct{ plugintesting.MockPolicySource }

func (s *acceptsMissingProvider) EvaluatePolicies(
	ctx context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
	if len(req.GetResources()) == 1 && req.GetResources()[0].GetProvider() == "" {
		return &pbc.EvaluatePoliciesResponse{}, nil
	}
	return s.MockPolicySource.EvaluatePolicies(ctx, req)
}

func TestDescriptorConformanceRequiresRPCRejection(t *testing.T) {
	conn := dialTestBufconn(t, func(s *grpc.Server) {
		plugintesting.RegisterPolicySourceForTest(s, &acceptsMissingProvider{})
	})
	res, err := plugintesting.RunPolicySourceConformanceWithConnContext(t.Context(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.Failed != 1 {
		t.Fatalf("expected missing_provider to fail, got %+v", res.Summary)
	}
}
