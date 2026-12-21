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
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	skippedDetailPrefix = "skipped: "
	pluginInfoTimeout   = 10 * time.Second
	methodGetPluginInfo = "GetPluginInfo"
)

// errRunnerSetup marks a failure of the host running the checks, such as a temporary
// directory that cannot be created. It stops the suite instead of failing the plugin.
var errRunnerSetup = errors.New("conformance runner setup")

// scenarioSkipError is the reason an optional-service check did not apply to the plugin.
type scenarioSkipError string

func (s scenarioSkipError) Error() string { return skippedDetailPrefix + string(s) }

type optionalScenario struct {
	name   string
	method string
	run    func(ctx context.Context) error
}

func skipScenario(reason string) error {
	return scenarioSkipError(reason)
}

func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

// runOptionalScenario runs sc unless ctx is already done. A skip decided after ctx ended
// is reported as the context error: the check may have skipped only because a call it
// relies on was canceled.
func runOptionalScenario(ctx context.Context, timeout time.Duration, sc optionalScenario) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	scCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		scCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	err := sc.run(scCtx)
	var skip scenarioSkipError
	if ctxErr := ctx.Err(); ctxErr != nil && errors.As(err, &skip) {
		return ctxErr
	}
	return err
}

// runOptionalScenarios executes scenarios against a caller-supplied context and
// returns a structured ConformanceResult containing one CategoryResult entry. It
// returns the context's error when ctx is already done, so a caller that gave up
// before the first check does not see the plugin reported as failing, and any
// errRunnerSetup error. A timeout of 0 leaves the time limit to the scenarios.
//
// LevelAchieved is not a certification: a suite covers one service, not the core checks
// a level stands for.
func runOptionalScenarios(
	ctx context.Context,
	category TestCategory,
	timeout time.Duration,
	scenarios []optionalScenario,
) (*ConformanceResult, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	catResult := &CategoryResult{
		Name:    category,
		Results: make([]TestResult, 0, len(scenarios)),
	}

	suiteStart := time.Now()
	for _, sc := range scenarios {
		start := time.Now()
		err := runOptionalScenario(ctx, timeout, sc)
		duration := time.Since(start)

		tr := TestResult{
			Name:     sc.name,
			Method:   sc.method,
			Duration: duration,
			Category: category,
		}
		var skip scenarioSkipError
		switch {
		case errors.Is(err, errRunnerSetup):
			return nil, err
		case errors.As(err, &skip):
			tr.Success = true
			tr.Details = skip.Error()
			catResult.Skipped++
		case err != nil:
			tr.Success = false
			tr.Error = err
			catResult.Failed++
		default:
			tr.Success = true
			catResult.Passed++
		}
		catResult.Results = append(catResult.Results, tr)
	}

	totalDuration := time.Since(suiteStart)
	results := make(map[TestCategory]*CategoryResult, 1)
	results[category] = catResult
	summary := AggregateResults(results)
	levelAchieved := ConformanceLevelStandard
	if summary.Failed > 0 {
		levelAchieved = ConformanceLevelBasic
	}

	return &ConformanceResult{
		Version:          ReportVersion,
		Timestamp:        suiteStart,
		LevelAchieved:    levelAchieved,
		LevelAchievedStr: levelAchieved.String(),
		Summary:          summary,
		Categories:       results,
		Duration:         totalDuration,
		DurationStr:      totalDuration.String(),
	}, nil
}

// reportOptionalConformance reports a runner's result as one subtest per check.
func reportOptionalConformance(t *testing.T, res *ConformanceResult, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for _, cat := range res.Categories {
		for _, tr := range cat.Results {
			t.Run(tr.Name, func(t *testing.T) {
				if reason, skipped := strings.CutPrefix(tr.Details, skippedDetailPrefix); tr.Success && skipped {
					t.Skip(reason)
				}
				if !tr.Success {
					t.Error(tr.Error)
				}
			})
		}
	}
}

// servedCoverageScenario validates the coverage map a source serves through
// GetPluginInfo. It is skipped when the plugin does not implement GetPluginInfo or
// serves no map, because advertising coverage is optional.
func servedCoverageScenario(
	conn grpc.ClientConnInterface,
	coverage func(*pbc.GetPluginInfoResponse) map[string]*pbc.ProviderResources,
	validate func(map[string]*pbc.ProviderResources) error,
) optionalScenario {
	return optionalScenario{
		name:   sourceScenarioCoverageMapValid,
		method: methodGetPluginInfo,
		run: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, pluginInfoTimeout)
			defer cancel()
			info, implemented, err := readPluginInfo(ctx, connPluginInfo(conn))
			if err != nil {
				return err
			}
			if !implemented {
				return skipScenario("GetPluginInfo not implemented")
			}
			if len(coverage(info)) == 0 {
				return skipScenario("coverage map not advertised")
			}
			return validate(coverage(info))
		},
	}
}

func sourceScenariosToOptional(method string, scenarios []sourceScenario) []optionalScenario {
	out := make([]optionalScenario, len(scenarios))
	for i, sc := range scenarios {
		out[i] = optionalScenario{name: sc.name, method: method, run: sc.run}
	}
	return out
}
