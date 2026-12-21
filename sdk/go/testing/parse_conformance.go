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
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	costParseCategory     = "cost_parse"
	parseCallTimeout      = 10 * time.Second
	parseDeterminismCalls = 100
	parseProbeFixturePath = "probe.fixture"
)

// ParseServer is satisfied by a parser provider or generated gRPC server.
type ParseServer interface {
	Parse(context.Context, *pbc.ParseRequest) (*pbc.ParseResponse, error)
}

type parseAdapter struct {
	pbc.UnimplementedCostParseServiceServer

	impl ParseServer
}

// Parse forwards to the provider under test without changing its behavior.
func (a *parseAdapter) Parse(ctx context.Context, req *pbc.ParseRequest) (*pbc.ParseResponse, error) {
	return a.impl.Parse(ctx, req)
}

// CostParseHarness serves a parser over the shared in-memory gRPC transport.
type CostParseHarness struct {
	bufconnHarness[pbc.CostParseServiceClient]
}

// NewCostParseHarness creates a provider-neutral parser harness. Call Start before Client.
func NewCostParseHarness(impl ParseServer) *CostParseHarness {
	return &CostParseHarness{
		newBufconnHarness(
			func(server *grpc.Server) { pbc.RegisterCostParseServiceServer(server, &parseAdapter{impl: impl}) },
			pbc.NewCostParseServiceClient,
		),
	}
}

// Client returns the generated parser client after Start.
func (h *CostParseHarness) Client() pbc.CostParseServiceClient { return h.client }

// CostParseConformanceConfig supplies advertised limits and caller-owned valid
// fixtures. ValidRequest is required; mode-specific fixtures enable more coverage.
// Path fixtures must refer to accessible caller-owned roots with stable dependencies.
type CostParseConformanceConfig struct {
	Limits         ParseLimits
	ValidRequest   *pbc.ParseRequest
	ContentRequest *pbc.ParseRequest
	PathRequest    *pbc.ParseRequest
}

// RunCostParseConformance runs structural and error scenarios over real gRPC.
// It clones fixtures before mutation, bounds each call to ten seconds, and never
// allocates an advertised-limit-plus-one payload or prescribes vendor contents.
// Binary/JSON conflicting oneof members are tested separately by Serve tests.
func RunCostParseConformance(t *testing.T, server ParseServer, config CostParseConformanceConfig) {
	t.Helper()
	if err := validateConformanceConfig(config); err != nil {
		t.Fatalf("invalid conformance fixture/configuration: %v", err)
	}
	getInfo := func(context.Context) (*pbc.GetPluginInfoResponse, error) {
		return nil, status.Error(codes.Unimplemented, "GetPluginInfo not implemented")
	}
	if provider, ok := server.(pluginInfoServer); ok {
		getInfo = serverPluginInfo(provider)
	}
	harness := NewCostParseHarness(server)
	harness.Start(t)
	defer harness.Stop()
	res, err := runOptionalScenarios(
		t.Context(), costParseCategory, 0, costParseScenarios(harness.Client(), getInfo, config),
	)
	reportOptionalConformance(t, res, err)
}

// RunCostParseConformanceWithConnContext runs structural and error parse scenarios
// over an existing gRPC client connection without requiring *testing.T. It returns
// ErrNilConnection when conn is nil, the context error when ctx is already done, or an
// error when config is invalid; each call is bounded to ten seconds, and plugin
// contract failures (including metadata mismatches) are recorded in the result.
func RunCostParseConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface, config CostParseConformanceConfig,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	if err := validateConformanceConfig(config); err != nil {
		return nil, fmt.Errorf("invalid conformance fixture/configuration: %w", err)
	}
	client := pbc.NewCostParseServiceClient(conn)
	getInfo := connPluginInfo(conn)
	scenarios := costParseScenarios(client, getInfo, config)
	return runOptionalScenarios(ctx, costParseCategory, 0, scenarios)
}

// RunCostParseBlackBoxConformanceWithConnContext runs the fixture-free subset of
// CostParseService conformance checks over an existing gRPC client connection without
// requiring *testing.T or vendor-specific fixtures. It checks metadata validity (when
// GetPluginInfo is implemented), unsupported format rejection, missing and conflicting
// input rejection, and unsupported input-mode rejection (when exactly one input mode is
// advertised). It returns ErrNilConnection when conn is nil and the context error when
// ctx is already done.
func RunCostParseBlackBoxConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	client := pbc.NewCostParseServiceClient(conn)
	getInfo := connPluginInfo(conn)
	const method = "Parse"

	scenarios := []optionalScenario{
		{
			name:   "metadata_valid",
			method: methodGetPluginInfo,
			run: func(scCtx context.Context) error {
				_, implemented, err := readParseDiscoveryLimits(scCtx, getInfo)
				if err != nil {
					return err
				}
				if !implemented {
					return skipScenario("GetPluginInfo not implemented")
				}
				return nil
			},
		},
		{
			name:   "format_rejected",
			method: method,
			run: func(scCtx context.Context) error {
				limits, _, _ := readParseDiscoveryLimits(scCtx, getInfo)
				return runBlackBoxFormatRejected(scCtx, client, limits)
			},
		},
		{
			name:   "input_mode_xor",
			method: method,
			run: func(scCtx context.Context) error {
				limits, _, _ := readParseDiscoveryLimits(scCtx, getInfo)
				return runBlackBoxInputRejected(scCtx, client, limits, &pbc.ParseRequest{})
			},
		},
		{
			name:   "input_mode_conflict",
			method: method,
			run: func(scCtx context.Context) error {
				limits, _, _ := readParseDiscoveryLimits(scCtx, getInfo)
				return runBlackBoxInputConflict(scCtx, client, limits)
			},
		},
		{
			name:   "unsupported_input_mode",
			method: method,
			run: func(scCtx context.Context) error {
				limits, _, err := readParseDiscoveryLimits(scCtx, getInfo)
				if limits == nil && err != nil {
					return skipScenario("parser metadata unavailable")
				}
				if limits == nil {
					return skipScenario("GetPluginInfo not implemented")
				}
				return runUnsupportedParseMode(scCtx, client, &pbc.ParseRequest{Format: blackBoxFormat(limits)}, limits)
			},
		},
	}
	return runOptionalScenarios(ctx, costParseCategory, 0, scenarios)
}

// RunCostParseConformanceWithConn runs structural and error parse scenarios over an
// existing gRPC client connection. When CostSourceService.GetPluginInfo is implemented,
// parser metadata is cross-checked against config.Limits.
func RunCostParseConformanceWithConn(
	t *testing.T, conn grpc.ClientConnInterface, config CostParseConformanceConfig,
) {
	t.Helper()
	res, err := RunCostParseConformanceWithConnContext(t.Context(), conn, config)
	reportOptionalConformance(t, res, err)
}

func costParseScenarios(
	client pbc.CostParseServiceClient, getInfo pluginInfoFunc, config CostParseConformanceConfig,
) []optionalScenario {
	const method = "Parse"
	scenarios := []optionalScenario{
		{
			name:   "metadata_valid",
			method: methodGetPluginInfo,
			run: func(scCtx context.Context) error {
				return crossCheckParseMetadata(scCtx, getInfo, &config.Limits)
			},
		},
		{
			name:   "format_rejected",
			method: method,
			run: func(scCtx context.Context) error {
				req := proto.CloneOf(config.ValidRequest)
				req.Format = pickUnsupportedFormat(&config.Limits)
				_, err := conformanceParse(scCtx, client, req)
				return checkParseCode(err, codes.FailedPrecondition, UnsupportedFormatReason)
			},
		},
		{
			name:   "input_mode_xor",
			method: method,
			run: func(scCtx context.Context) error {
				req := proto.CloneOf(config.ValidRequest)
				req.Input = nil
				_, err := conformanceParse(scCtx, client, req)
				return checkParseCode(err, codes.InvalidArgument, "")
			},
		},
		{
			name:   "unsupported_input_mode",
			method: method,
			run: func(scCtx context.Context) error {
				return runUnsupportedParseMode(scCtx, client, config.ValidRequest, &config.Limits)
			},
		},
		{
			name:   "path_traversal_rejected",
			method: method,
			run: func(scCtx context.Context) error {
				fixture := conformanceContentFixture(config)
				if fixture == nil {
					return skipScenario("no caller-provided content-mode fixture")
				}
				req := proto.CloneOf(fixture)
				req.GetFiles().GetFiles()[0].Path = "../escape"
				_, err := conformanceParse(scCtx, client, req)
				return checkParseCode(err, codes.InvalidArgument, "")
			},
		},
	}
	for _, name := range []string{"source_ids_unique", "unknown_not_absent", "descriptors_valid"} {
		scenarios = append(scenarios, optionalScenario{
			name:   name,
			method: method,
			run: func(scCtx context.Context) error {
				for _, req := range conformanceParseFixtures(config) {
					if _, err := validConformanceParse(scCtx, client, req); err != nil {
						return err
					}
				}
				return nil
			},
		})
	}
	scenarios = append(scenarios, optionalScenario{
		name:   "deterministic",
		method: method,
		run: func(scCtx context.Context) error {
			for _, req := range conformanceParseFixtures(config) {
				if err := checkDeterministicParse(scCtx, client, req); err != nil {
					return err
				}
			}
			return nil
		},
	})
	return scenarios
}

func pickUnsupportedFormat(limits *ParseLimits) string {
	var formats []string
	if limits != nil {
		formats = limits.Formats
	}
	for n := 0; ; n++ {
		candidate := fmt.Sprintf("unsupported_%d", n)
		if !slices.Contains(formats, candidate) {
			return candidate
		}
	}
}

func blackBoxFormat(limits *ParseLimits) string {
	if limits != nil && len(limits.Formats) > 0 {
		return limits.Formats[0]
	}
	return PlanFormatTerraformPlan
}

// runBlackBoxFormatRejected sends an unadvertised format in an advertised input mode, so
// the format is the only thing the parser can reject.
func runBlackBoxFormatRejected(
	ctx context.Context, client pbc.CostParseServiceClient, limits *ParseLimits,
) error {
	mode := parseInputModeContent
	if limits != nil && !slices.Contains(limits.InputModes, parseInputModeContent) {
		mode = parseInputModePath
	}
	req := &pbc.ParseRequest{Format: pickUnsupportedFormat(limits)}
	cleanup, err := setProbeInput(req, mode)
	if err != nil {
		return err
	}
	defer cleanup()
	_, err = conformanceParse(ctx, client, req)
	if limits == nil && err == nil {
		return skipScenario("advertised formats unknown, and the parser accepts the probe format")
	}
	if limits == nil && isParseRejection(err, UnsupportedInputModeReason) {
		return skipScenario("advertised input modes unknown, and the parser checks the mode first")
	}
	return checkParseCode(err, codes.FailedPrecondition, UnsupportedFormatReason)
}

// runBlackBoxInputRejected sends req, whose input is missing or conflicting, in an
// advertised format and requires InvalidArgument.
func runBlackBoxInputRejected(
	ctx context.Context, client pbc.CostParseServiceClient, limits *ParseLimits, req *pbc.ParseRequest,
) error {
	req.Format = blackBoxFormat(limits)
	_, err := conformanceParse(ctx, client, req)
	if limits == nil && isParseRejection(err, UnsupportedFormatReason) {
		return skipScenario("advertised formats unknown, and the parser checks the format first")
	}
	return checkParseCode(err, codes.InvalidArgument, "")
}

// runBlackBoxInputConflict sends both input members on the wire. Standard decoding keeps
// only the last one, the survivor. A parser that rejects the survivor on its own with
// InvalidArgument looks the same as one that noticed the conflict, so the survivor is sent
// alone first, and the check is skipped when that happens. A single-mode parser never
// hides this way: its survivor is the unadvertised mode, which needs FailedPrecondition.
func runBlackBoxInputConflict(
	ctx context.Context, client pbc.CostParseServiceClient, limits *ParseLimits,
) error {
	droppedMode, survivorMode := parseInputModeContent, parseInputModePath
	if limits != nil && !slices.Contains(limits.InputModes, parseInputModeContent) {
		droppedMode, survivorMode = parseInputModePath, parseInputModeContent
	}
	survivor, conflict := &pbc.ParseRequest{}, &pbc.ParseRequest{}
	cleanupSurvivor, err := setProbeInput(survivor, survivorMode)
	if err != nil {
		return err
	}
	defer cleanupSurvivor()
	cleanupDropped, err := setProbeInput(conflict, droppedMode)
	if err != nil {
		return err
	}
	defer cleanupDropped()

	// Generated types cannot hold two members of a oneof, so the survivor is appended as
	// raw bytes, after the member that decoding drops.
	raw, err := proto.Marshal(survivor)
	if err != nil {
		return fmt.Errorf("%w: marshal conflicting input: %w", errRunnerSetup, err)
	}
	conflict.ProtoReflect().SetUnknown(raw)

	survivor.Format = blackBoxFormat(limits)
	if _, err = conformanceParse(ctx, client, survivor); status.Code(err) == codes.InvalidArgument {
		return skipScenario("the parser rejects one probe input on its own, so a conflict cannot be told apart")
	}
	return runBlackBoxInputRejected(ctx, client, limits, conflict)
}

// readParseDiscoveryLimits reads the parser metadata the plugin serves. A plugin that serves
// valid limits without the capability gets both its limits and an error, so the black-box
// checks can still use the limits.
func readParseDiscoveryLimits(
	ctx context.Context, get pluginInfoFunc,
) (*ParseLimits, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, parseCallTimeout)
	defer cancel()
	info, implemented, err := readPluginInfo(ctx, get)
	if err != nil {
		return nil, false, fmt.Errorf("parser discovery: %w", err)
	}
	if !implemented {
		return nil, false, nil
	}
	advertised, err := ParseParseLimits(info.GetMetadata())
	if err != nil {
		return nil, true, fmt.Errorf("invalid parser discovery metadata: %w", err)
	}
	if advertised == nil {
		return nil, true, errors.New("invalid parser discovery metadata: GetPluginInfo has no parser metadata")
	}
	// Empty raw capabilities request interface inference from Serve.
	if len(info.GetCapabilities()) > 0 &&
		!slices.Contains(info.GetCapabilities(), pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE) {
		return advertised, true, errors.New("parser discovery omits COST_PARSE")
	}
	return advertised, true, nil
}

func crossCheckParseMetadata(ctx context.Context, get pluginInfoFunc, limits *ParseLimits) error {
	advertised, implemented, err := readParseDiscoveryLimits(ctx, get)
	if err != nil {
		return err
	}
	if !implemented {
		return skipScenario("GetPluginInfo not implemented")
	}
	formats := slices.Clone(limits.Formats)
	modes := slices.Clone(limits.InputModes)
	slices.Sort(formats)
	slices.Sort(modes)
	slices.Sort(advertised.Formats)
	slices.Sort(advertised.InputModes)
	if limits.MaxInputBytes != advertised.MaxInputBytes || !slices.Equal(formats, advertised.Formats) ||
		!slices.Equal(modes, advertised.InputModes) {
		return errors.New("conformance limits differ from served parser metadata")
	}
	return nil
}

func runUnsupportedParseMode(
	ctx context.Context, client pbc.CostParseServiceClient, base *pbc.ParseRequest, limits *ParseLimits,
) error {
	if slices.Contains(limits.InputModes, parseInputModeContent) &&
		slices.Contains(limits.InputModes, parseInputModePath) {
		return skipScenario("both input modes are advertised")
	}
	mode := parseInputModePath
	if slices.Contains(limits.InputModes, parseInputModePath) {
		mode = parseInputModeContent
	}
	req := proto.CloneOf(base)
	cleanup, err := setProbeInput(req, mode)
	if err != nil {
		return err
	}
	defer cleanup()
	_, err = conformanceParse(ctx, client, req)
	return checkParseCode(err, codes.FailedPrecondition, UnsupportedInputModeReason)
}

// setProbeInput gives req a well-formed input of the given mode that only a rejected
// request ever carries. The caller must run cleanup, which removes the temporary root.
func setProbeInput(req *pbc.ParseRequest, mode string) (func(), error) {
	if mode != parseInputModePath {
		req.Input = &pbc.ParseRequest_Files{
			Files: &pbc.ParseFileSet{Files: []*pbc.ParseFile{{Path: parseProbeFixturePath}}},
		}
		return func() {}, nil
	}
	dir, err := os.MkdirTemp("", "finfocus-parse-probe-*")
	if err != nil {
		return nil, fmt.Errorf("%w: create temp probe dir: %w", errRunnerSetup, err)
	}
	req.Input = &pbc.ParseRequest_RootPath{RootPath: dir}
	return func() { _ = os.RemoveAll(dir) }, nil
}

func validConformanceParse(
	ctx context.Context, client pbc.CostParseServiceClient, req *pbc.ParseRequest,
) (*pbc.ParseResponse, error) {
	response, err := conformanceParse(ctx, client, req)
	if err != nil {
		return nil, fmt.Errorf("Parse valid caller fixture: %w", err)
	}
	if err = ValidateParseResponse(req, response); err != nil {
		return nil, fmt.Errorf("invalid parser response: %w", err)
	}
	return response, nil
}

func checkDeterministicParse(
	ctx context.Context, client pbc.CostParseServiceClient, req *pbc.ParseRequest,
) error {
	baseline, err := validConformanceParse(ctx, client, req)
	if err != nil {
		return err
	}
	baseline.ExpiresAt = nil
	for range parseDeterminismCalls - 1 {
		response, callErr := validConformanceParse(ctx, client, req)
		if callErr != nil {
			return callErr
		}
		response.ExpiresAt = nil
		if !proto.Equal(baseline, response) {
			return errors.New("resources or warnings changed for identical input and dependencies")
		}
	}
	return nil
}

func checkParseCode(err error, want codes.Code, reason string) error {
	if err == nil {
		return fmt.Errorf("Parse accepted the request, want status %v", want)
	}
	if status.Code(err) != want {
		return fmt.Errorf("Parse status %v, want %v: %w", status.Code(err), want, err)
	}
	if reason == "" || isParseRejection(err, reason) {
		return nil
	}
	return fmt.Errorf("Parse error missing ErrorInfo reason %s domain %s: %w", reason, ParseErrorDomain, err)
}

// isParseRejection reports whether err is the FailedPrecondition that parse.proto
// requires for an unadvertised format or input mode, with the matching ErrorInfo reason.
func isParseRejection(err error, reason string) bool {
	if status.Code(err) != codes.FailedPrecondition {
		return false
	}
	for _, detail := range status.Convert(err).Details() {
		if info, ok := detail.(*errdetails.ErrorInfo); ok && info.GetReason() == reason &&
			info.GetDomain() == ParseErrorDomain {
			return true
		}
	}
	return false
}

func validateConformanceConfig(config CostParseConformanceConfig) error {
	if err := ValidateParseRequest(config.ValidRequest, &config.Limits); err != nil {
		return fmt.Errorf("valid_request: %w", err)
	}
	for _, fixture := range []struct {
		name    string
		req     *pbc.ParseRequest
		content bool
	}{
		{"content_request", config.ContentRequest, true},
		{"path_request", config.PathRequest, false},
	} {
		if fixture.req == nil {
			continue
		}
		if err := ValidateParseRequest(fixture.req, &config.Limits); err != nil {
			return fmt.Errorf("%s: %w", fixture.name, err)
		}
		if fixture.content != (fixture.req.GetFiles() != nil) {
			return fmt.Errorf("%w: %s selects the wrong input mode", ErrInvalidParseRequest, fixture.name)
		}
	}
	return nil
}

func conformanceContentFixture(config CostParseConformanceConfig) *pbc.ParseRequest {
	if config.ContentRequest != nil {
		return config.ContentRequest
	}
	if config.ValidRequest.GetFiles() != nil {
		return config.ValidRequest
	}
	return nil
}

func conformanceParseFixtures(config CostParseConformanceConfig) []*pbc.ParseRequest {
	fixtures := []*pbc.ParseRequest{config.ValidRequest}
	for _, req := range []*pbc.ParseRequest{config.ContentRequest, config.PathRequest} {
		if req != nil && !proto.Equal(req, config.ValidRequest) {
			fixtures = append(fixtures, req)
		}
	}
	return fixtures
}

// conformanceParse bounds each call, not each check: the determinism check makes
// parseDeterminismCalls calls per fixture.
func conformanceParse(
	ctx context.Context, client pbc.CostParseServiceClient, req *pbc.ParseRequest,
) (*pbc.ParseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, parseCallTimeout)
	defer cancel()
	return client.Parse(ctx, proto.CloneOf(req))
}
