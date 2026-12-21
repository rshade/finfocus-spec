// Package testing provides a comprehensive testing framework for FinFocus plugins.
// This file implements the Plugin Conformance Test Suite for validating plugin implementations.
package testing

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ConformanceLevel defines the certification level for plugin validation.
// Higher levels include all tests from lower levels.
type ConformanceLevel int

const (
	// ConformanceLevelBasic - Core functionality, required for all plugins.
	// Tests: Name validation, Supports handling, basic GetProjectedCost/GetPricingSpec.
	ConformanceLevelBasic ConformanceLevel = iota

	// ConformanceLevelStandard - Production readiness, recommended for deployment.
	// Includes Basic tests plus: error handling, consistency, 24h data, 10 concurrent.
	ConformanceLevelStandard

	// ConformanceLevelAdvanced - High performance, for demanding environments.
	// Includes Standard tests plus: latency thresholds, 50 concurrent, 30-day data.
	ConformanceLevelAdvanced
)

// String returns the human-readable name for the conformance level.
func (l ConformanceLevel) String() string {
	switch l {
	case ConformanceLevelBasic:
		return "Basic"
	case ConformanceLevelStandard:
		return "Standard"
	case ConformanceLevelAdvanced:
		return "Advanced"
	default:
		return "Unknown"
	}
}

// TestCategory groups related conformance tests.
type TestCategory string

const (
	// CategorySpecValidation validates PricingSpec schema compliance.
	CategorySpecValidation TestCategory = "spec_validation"

	// CategoryRPCCorrectness validates RPC method behavior with valid/invalid inputs.
	CategoryRPCCorrectness TestCategory = "rpc_correctness"

	// CategoryPerformance validates latency and allocation benchmarks.
	CategoryPerformance TestCategory = "performance"

	// CategoryConcurrency validates parallel request handling.
	CategoryConcurrency TestCategory = "concurrency"
)

// String returns the human-readable name for the test category.
func (c TestCategory) String() string {
	switch c {
	case CategorySpecValidation:
		return "Spec Validation"
	case CategoryRPCCorrectness:
		return "RPC Correctness"
	case CategoryPerformance:
		return performanceLevel
	case CategoryConcurrency:
		return "Concurrency"
	default:
		return string(c)
	}
}

// SuiteConfig configures conformance suite execution.
type SuiteConfig struct {
	// TargetLevel is the conformance level to validate against.
	// Default: ConformanceLevelStandard
	TargetLevel ConformanceLevel

	// Timeout is the maximum duration for each individual test.
	// Default: 60 * time.Second
	Timeout time.Duration

	// ParallelRequests is the number of concurrent requests for concurrency tests.
	// Default: 10 (Standard), 50 (Advanced)
	ParallelRequests int

	// EnableBenchmarks controls whether performance benchmarks are run.
	// Default: true
	EnableBenchmarks bool

	// BenchmarkDuration is how long to run each benchmark.
	// Default: 5 * time.Second
	BenchmarkDuration time.Duration

	// SampleResource is the resource descriptor every check that sends a resource
	// sends. Set it to a resource the plugin prices. It must pass
	// ValidateResourceDescriptor; the suite uses its own copy.
	// Default: nil, meaning DefaultSampleResource().
	SampleResource *pbc.ResourceDescriptor

	// ExpectedName is the name the plugin is installed under. When set,
	// RegisterRPCCorrectnessTests adds two Basic checks: the Name RPC must return it,
	// and GetPluginInfo must report the same name as the Name RPC.
	// Default: "", meaning neither check is registered.
	ExpectedName string

	// ManifestSpecVersion is specification.spec_version from the plugin manifest.
	// When set, RegisterRPCCorrectnessTests adds one Basic check: GetPluginInfo
	// spec_version must name that same version. A single leading "v" is ignored.
	// Default: "", meaning the check is not registered.
	ManifestSpecVersion string

	// BillingMode is an explicit billing mode the supported_resources check compares
	// with an advertised billing_modes list. Empty means the run has no mode, and
	// the check does not judge billing modes.
	BillingMode string
}

// DefaultSampleResource returns a new copy of the descriptor the suite sends when
// SuiteConfig.SampleResource is nil: provider "aws", resource type "ec2",
// SKU "t3.micro", region "us-east-1". It is kept for compatibility; a plugin that
// does not price it supplies its own with WithSampleResource.
func DefaultSampleResource() *pbc.ResourceDescriptor {
	return CreateResourceDescriptor(providerAWS, ec2ResourceType, "t3.micro", "us-east-1")
}

// ConformanceOption adjusts the configuration RunConformance uses for a level.
type ConformanceOption func(*SuiteConfig)

// WithSampleResource makes every check that sends a resource descriptor send a copy
// of r. The copy is taken when the option is created. A nil r restores the default.
func WithSampleResource(r *pbc.ResourceDescriptor) ConformanceOption {
	var sample *pbc.ResourceDescriptor
	if r != nil {
		sample = proto.CloneOf(r)
	}
	return func(c *SuiteConfig) {
		c.SampleResource = sample
	}
}

// WithExpectedName turns on the name checks: the Name RPC must return name, the name
// the plugin is installed under (the plugin directory a host discovers it in), and
// GetPluginInfo must report the same name. An empty name restores the default, in
// which neither check runs.
func WithExpectedName(name string) ConformanceOption {
	return func(c *SuiteConfig) {
		c.ExpectedName = name
	}
}

// WithBillingMode supplies the billing mode RPCCorrectness_SupportedResourcesMatchSupports
// compares with an advertised billing_modes list. An empty mode restores the default,
// in which that list is not judged. The sample resource has no billing mode of its own.
func WithBillingMode(mode string) ConformanceOption {
	return func(c *SuiteConfig) {
		c.BillingMode = mode
	}
}

// WithManifestSpecVersion turns on the spec-version check: GetPluginInfo
// spec_version must name the same version as the manifest's specification.spec_version.
// Pass the manifest spelling ("0.8.1") or the plugin-info spelling ("v0.8.1"); a single
// leading "v" is ignored. An empty version restores the default, in which the check
// does not run.
func WithManifestSpecVersion(version string) ConformanceOption {
	return func(c *SuiteConfig) {
		c.ManifestSpecVersion = version
	}
}

// DefaultSuiteConfig returns the default suite configuration.
func DefaultSuiteConfig() SuiteConfig {
	return SuiteConfig{
		TargetLevel:       ConformanceLevelStandard,
		Timeout:           DefaultTestTimeoutSeconds * time.Second,
		ParallelRequests:  StandardParallelRequests,
		EnableBenchmarks:  true,
		BenchmarkDuration: DefaultBenchmarkDurationSeconds * time.Second,
	}
}

// ValidationError provides field-level error details for spec validation failures.
// Implements the error interface for seamless integration with Go error handling.
type ValidationError struct {
	// Field is the field name that failed validation.
	Field string `json:"field"`

	// Value is the actual value received.
	Value interface{} `json:"value"`

	// Expected describes what value or constraint was expected.
	Expected string `json:"expected"`

	// Message is a human-readable error message.
	Message string `json:"message"`
}

// NewValidationError creates a new ValidationError with the given details.
func NewValidationError(field string, value interface{}, expected, message string) ValidationError {
	return ValidationError{
		Field:    field,
		Value:    value,
		Expected: expected,
		Message:  message,
	}
}

// Error implements the error interface.
func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: field=%s value=%v expected=%s: %s",
		e.Field, e.Value, e.Expected, e.Message)
}

// CategoryResult contains results for a single test category.
type CategoryResult struct {
	// Name is the category identifier.
	Name TestCategory `json:"name"`

	// Passed is the number of tests that passed.
	Passed int `json:"passed"`

	// Failed is the number of tests that failed.
	Failed int `json:"failed"`

	// Skipped is the number of tests skipped (due to level).
	Skipped int `json:"skipped"`

	// Results contains individual test results.
	Results []TestResult `json:"-"` // Excluded from JSON for brevity
}

// ResultSummary contains aggregate test counts.
type ResultSummary struct {
	// Total is the total number of tests executed.
	Total int `json:"total"`

	// Passed is the number of tests that passed.
	Passed int `json:"passed"`

	// Failed is the number of tests that failed.
	Failed int `json:"failed"`

	// Skipped is the number of tests skipped.
	Skipped int `json:"skipped"`
}

// ConformanceResult is the complete result of suite execution.
// This struct is JSON-serializable for CI/CD integration.
type ConformanceResult struct {
	// Version is the report schema version.
	Version string `json:"version"`

	// Timestamp is when the suite was executed.
	Timestamp time.Time `json:"timestamp"`

	// PluginName is the name returned by the plugin's Name() RPC.
	PluginName string `json:"plugin_name"`

	// LevelAchieved is the highest conformance level passed. It certifies a plugin only
	// when the core suite ran. The optional-service runners set Standard when no check
	// fails and Basic otherwise; read Summary to judge those results.
	LevelAchieved ConformanceLevel `json:"-"`

	// LevelAchievedStr is the string representation for JSON.
	LevelAchievedStr string `json:"level_achieved"`

	// Summary contains aggregate test counts.
	Summary ResultSummary `json:"summary"`

	// Categories contains results organized by test category.
	Categories map[TestCategory]*CategoryResult `json:"categories"`

	// Duration is the total execution time.
	Duration time.Duration `json:"-"`

	// DurationStr is the string representation for JSON.
	DurationStr string `json:"duration"`
}

// Passed returns true if all tests passed at the target level.
func (r *ConformanceResult) Passed() bool {
	return r.Summary.Failed == 0
}

// ConformanceSuiteTest represents a single conformance test with level and category.
type ConformanceSuiteTest struct {
	// Name is the unique test identifier.
	Name string

	// Description describes what the test validates.
	Description string

	// Category is the test category (spec_validation, rpc_correctness, etc.).
	Category TestCategory

	// MinLevel is the minimum conformance level required to run this test.
	MinLevel ConformanceLevel

	// TestFunc is the test implementation.
	TestFunc func(*TestHarness) TestResult
}

// ConformanceSuite is the main entry point for running conformance tests.
type ConformanceSuite struct {
	tests      []ConformanceSuiteTest
	config     SuiteConfig
	categories map[TestCategory][]int // Test indices by category
}

// NewConformanceSuite creates a new conformance suite with default configuration.
func NewConformanceSuite() *ConformanceSuite {
	return NewConformanceSuiteWithConfig(DefaultSuiteConfig())
}

// NewConformanceSuiteWithConfig creates a new conformance suite with custom configuration.
func NewConformanceSuiteWithConfig(config SuiteConfig) *ConformanceSuite {
	return &ConformanceSuite{
		tests:      make([]ConformanceSuiteTest, 0),
		config:     config,
		categories: make(map[TestCategory][]int),
	}
}

// SetConfig updates the suite configuration.
func (s *ConformanceSuite) SetConfig(config SuiteConfig) {
	s.config = config
}

// GetConfig returns the current suite configuration.
func (s *ConformanceSuite) GetConfig() SuiteConfig {
	return s.config
}

// sampleResource returns a validated copy of the configured sample resource, or
// the default when none is configured.
func (s *ConformanceSuite) sampleResource() (*pbc.ResourceDescriptor, error) {
	if s.config.SampleResource == nil {
		return DefaultSampleResource(), nil
	}
	if err := ValidateResourceDescriptor(s.config.SampleResource); err != nil {
		return nil, fmt.Errorf("invalid sample resource: %w", err)
	}
	return proto.CloneOf(s.config.SampleResource), nil
}

// AddTest adds a conformance test to the suite.
func (s *ConformanceSuite) AddTest(test ConformanceSuiteTest) {
	idx := len(s.tests)
	s.tests = append(s.tests, test)
	s.categories[test.Category] = append(s.categories[test.Category], idx)
}

// Run executes all conformance tests against the plugin implementation.
func (s *ConformanceSuite) Run(impl pbc.CostSourceServiceServer) (*ConformanceResult, error) {
	harness, cleanup, err := s.startImplHarness(impl)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	return s.runWithHarness(harness)
}

// RunConn executes all conformance tests against an existing gRPC connection.
// Returns ErrNilConnection if conn is nil. The caller retains ownership of conn.
func (s *ConformanceSuite) RunConn(conn grpc.ClientConnInterface) (*ConformanceResult, error) {
	harness, err := s.newConnHarness(conn)
	if err != nil {
		return nil, err
	}

	return s.runWithHarness(harness)
}

// RunCategory executes tests for a specific category only.
func (s *ConformanceSuite) RunCategory(
	impl pbc.CostSourceServiceServer,
	category TestCategory,
) (*CategoryResult, error) {
	harness, cleanup, err := s.startImplHarness(impl)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	return s.runCategoryWithHarness(harness, category)
}

// RunCategoryConn executes tests for a specific category against an existing gRPC
// connection. Returns ErrNilConnection if conn is nil. The caller retains ownership
// of conn.
func (s *ConformanceSuite) RunCategoryConn(
	conn grpc.ClientConnInterface,
	category TestCategory,
) (*CategoryResult, error) {
	harness, err := s.newConnHarness(conn)
	if err != nil {
		return nil, err
	}

	return s.runCategoryWithHarness(harness, category)
}

func (s *ConformanceSuite) startImplHarness(impl pbc.CostSourceServiceServer) (*TestHarness, func(), error) {
	sample, err := s.sampleResource()
	if err != nil {
		return nil, nil, err
	}

	harness := NewTestHarness(impl)
	s.applyConfigToHarness(harness, sample)

	conn, err := harness.createClientConnection()
	if err != nil {
		harness.Stop()
		return nil, nil, fmt.Errorf("failed to create test connection: %w", err)
	}
	harness.client = pbc.NewCostSourceServiceClient(conn)

	cleanup := func() {
		_ = conn.Close()
		harness.Stop()
	}
	return harness, cleanup, nil
}

func (s *ConformanceSuite) newConnHarness(conn grpc.ClientConnInterface) (*TestHarness, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	sample, err := s.sampleResource()
	if err != nil {
		return nil, err
	}

	harness := NewTestHarnessWithConn(conn)
	s.applyConfigToHarness(harness, sample)
	return harness, nil
}

func (s *ConformanceSuite) applyConfigToHarness(harness *TestHarness, sample *pbc.ResourceDescriptor) {
	harness.sampleResource = sample
	harness.expectedName = s.config.ExpectedName
	harness.manifestSpecVersion = s.config.ManifestSpecVersion
	harness.billingModeHint = s.config.BillingMode
}

func (s *ConformanceSuite) runWithHarness(harness *TestHarness) (*ConformanceResult, error) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	nameResp, err := harness.Client().Name(ctx, &pbc.NameRequest{})
	cancel()
	pluginName := "unknown"
	if err == nil && nameResp != nil {
		pluginName = nameResp.GetName()
	}

	result := &ConformanceResult{
		Version:    ReportVersion,
		Timestamp:  time.Now(),
		PluginName: pluginName,
		Categories: make(map[TestCategory]*CategoryResult),
	}

	for _, test := range s.tests {
		if test.MinLevel > s.config.TargetLevel {
			if result.Categories[test.Category] == nil {
				result.Categories[test.Category] = &CategoryResult{Name: test.Category}
			}
			result.Categories[test.Category].Skipped++
			result.Summary.Skipped++
			result.Summary.Total++
			continue
		}

		testResult := test.TestFunc(harness)
		testResult.Name = test.Name
		testResult.Category = test.Category

		if result.Categories[test.Category] == nil {
			result.Categories[test.Category] = &CategoryResult{Name: test.Category}
		}

		result.Categories[test.Category].Results = append(
			result.Categories[test.Category].Results, testResult)

		if testResult.Success {
			result.Categories[test.Category].Passed++
			result.Summary.Passed++
		} else {
			result.Categories[test.Category].Failed++
			result.Summary.Failed++
		}
		result.Summary.Total++
	}

	result.LevelAchieved = determineLevelAchieved(result, s.config.TargetLevel)
	result.LevelAchievedStr = result.LevelAchieved.String()
	result.Duration = time.Since(start)
	result.DurationStr = result.Duration.String()

	return result, nil
}

func (s *ConformanceSuite) runCategoryWithHarness(
	harness *TestHarness,
	category TestCategory,
) (*CategoryResult, error) {
	result := &CategoryResult{Name: category}

	indices, ok := s.categories[category]
	if !ok {
		return result, nil
	}

	for _, idx := range indices {
		test := s.tests[idx]

		if test.MinLevel > s.config.TargetLevel {
			result.Skipped++
			continue
		}

		testResult := test.TestFunc(harness)
		testResult.Name = test.Name
		testResult.Category = category
		result.Results = append(result.Results, testResult)

		if testResult.Success {
			result.Passed++
		} else {
			result.Failed++
		}
	}

	return result, nil
}

// determineLevelAchieved determines the highest conformance level passed.
// Since TestResult doesn't store MinLevel, we use a simplified approach:
//   - If no tests failed, return the target level.
//   - If tests failed and target > Basic, return one level below target.
//   - If tests failed at Basic level, return Basic (floor).
func determineLevelAchieved(result *ConformanceResult, targetLevel ConformanceLevel) ConformanceLevel {
	// All tests passed at target level
	if result.Summary.Failed == 0 {
		return targetLevel
	}

	// Some tests failed - return one level below target, with Basic as the floor
	if targetLevel > ConformanceLevelBasic {
		return targetLevel - 1
	}

	// At Basic level with failures - still return Basic as the floor
	// The Summary.Failed > 0 already indicates failure status
	return ConformanceLevelBasic
}

// AggregateResults aggregates results from multiple categories.
// This is a utility function for external use.
func AggregateResults(results map[TestCategory]*CategoryResult) ResultSummary {
	var summary ResultSummary
	for _, catResult := range results {
		summary.Total += catResult.Passed + catResult.Failed + catResult.Skipped
		summary.Passed += catResult.Passed
		summary.Failed += catResult.Failed
		summary.Skipped += catResult.Skipped
	}
	return summary
}

// RunConformance runs the checks for level against impl, using that level's preset
// configuration adjusted by opts. Options cannot change the target level. It returns
// an error for an unknown level or an invalid sample resource.
func RunConformance(
	impl pbc.CostSourceServiceServer,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	suite, err := buildConformanceSuite(level, opts...)
	if err != nil {
		return nil, err
	}

	return suite.Run(impl)
}

// RunConformanceWithConn runs the checks for level against an existing gRPC client
// connection, using that level's preset configuration adjusted by opts. Options
// cannot change the target level. It returns ErrNilConnection if conn is nil, or an
// error for an unknown level or invalid sample resource.
func RunConformanceWithConn(
	conn grpc.ClientConnInterface,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}

	suite, err := buildConformanceSuite(level, opts...)
	if err != nil {
		return nil, err
	}

	return suite.RunConn(conn)
}

func buildConformanceSuite(
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceSuite, error) {
	config, err := levelSuiteConfig(level)
	if err != nil {
		return nil, err
	}
	for _, opt := range opts {
		opt(&config)
	}
	// level decides which checks run, so an option cannot claim a higher level.
	config.TargetLevel = level

	suite := NewConformanceSuiteWithConfig(config)
	RegisterSpecValidationTests(suite)
	RegisterRPCCorrectnessTests(suite)
	if level >= ConformanceLevelStandard {
		RegisterPerformanceTests(suite)
		RegisterConcurrencyTests(suite)
	}

	return suite, nil
}

// levelSuiteConfig returns the preset configuration for a conformance level.
func levelSuiteConfig(level ConformanceLevel) (SuiteConfig, error) {
	switch level {
	case ConformanceLevelBasic:
		return SuiteConfig{
			TargetLevel:      ConformanceLevelBasic,
			Timeout:          DefaultTestTimeoutSeconds * time.Second,
			ParallelRequests: StandardParallelRequests,
			EnableBenchmarks: false,
		}, nil
	case ConformanceLevelStandard:
		return SuiteConfig{
			TargetLevel:      ConformanceLevelStandard,
			Timeout:          DefaultTestTimeoutSeconds * time.Second,
			ParallelRequests: StandardParallelRequests,
			EnableBenchmarks: true,
		}, nil
	case ConformanceLevelAdvanced:
		return SuiteConfig{
			TargetLevel:       ConformanceLevelAdvanced,
			Timeout:           AdvancedTestTimeoutSeconds * time.Second,
			ParallelRequests:  AdvancedParallelRequests,
			EnableBenchmarks:  true,
			BenchmarkDuration: AdvancedBenchmarkDurationSeconds * time.Second,
		}, nil
	default:
		return SuiteConfig{}, fmt.Errorf("unknown conformance level %d", int(level))
	}
}

// RunBasicConformance runs basic conformance tests and returns the result.
func RunBasicConformance(impl pbc.CostSourceServiceServer) (*ConformanceResult, error) {
	return RunConformance(impl, ConformanceLevelBasic)
}

// RunStandardConformance runs standard conformance tests and returns the result.
func RunStandardConformance(impl pbc.CostSourceServiceServer) (*ConformanceResult, error) {
	return RunConformance(impl, ConformanceLevelStandard)
}

// RunAdvancedConformance runs advanced conformance tests and returns the result.
func RunAdvancedConformance(impl pbc.CostSourceServiceServer) (*ConformanceResult, error) {
	return RunConformance(impl, ConformanceLevelAdvanced)
}
