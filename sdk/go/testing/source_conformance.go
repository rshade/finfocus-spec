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

	"google.golang.org/grpc"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// sourceConformanceProvider is the provider every source conformance lookup names.
	sourceConformanceProvider      = "custom"
	sourceScenarioCoverageMapValid = "coverage_map_valid"
)

// sourceScenario is one check of a source service, run as a subtest.
type sourceScenario struct {
	name string
	run  func(ctx context.Context) error
}

// sourceConformanceScenarios builds the batch scenarios every source service shares.
// send calls the service with a batch of items, and check validates an answer against
// the items it answers. The scenarios cover alignment, unknown products, the empty batch,
// and the batch cap.
func sourceConformanceScenarios[Resp any](
	send func(ctx context.Context, items []*pbc.ProductLookup) (Resp, error),
	check func(items []*pbc.ProductLookup, resp Resp) error,
) []sourceScenario {
	return []sourceScenario{
		{"batch_aligns", func(ctx context.Context) error {
			items := []*pbc.ProductLookup{
				sourceConformanceLookup("conformance-engine"),
				sourceConformanceLookup(""),
				sourceConformanceLookup("conformance-unknown"),
			}
			resp, err := send(ctx, items)
			if err != nil {
				return fmt.Errorf("a valid batch failed: %w", err)
			}
			return check(items, resp)
		}},
		{"unknown_is_normal", func(ctx context.Context) error {
			items := []*pbc.ProductLookup{sourceConformanceLookup("conformance-unknown")}
			resp, err := send(ctx, items)
			if err != nil {
				return fmt.Errorf("an unknown product failed the call instead of answering per item: %w", err)
			}
			return check(items, resp)
		}},
		{"empty_batch", func(ctx context.Context) error {
			_, err := send(ctx, nil)
			return wantInvalidArgument(err, "an empty batch")
		}},
		{"batch_cap", func(ctx context.Context) error {
			_, err := send(ctx, oversizeSourceBatch())
			return wantSourceBatchCap(err)
		}},
	}
}

// runSourceConformance starts harness, runs the shared batch scenarios against its client,
// and stops it. send calls the service through the client, and check validates each answer.
func runSourceConformance[C any, Resp any](
	t *testing.T,
	harness *bufconnHarness[C],
	send func(ctx context.Context, client C, items []*pbc.ProductLookup) (Resp, error),
	check func(items []*pbc.ProductLookup, resp Resp) error,
) {
	t.Helper()
	harness.Start(t)
	defer harness.Stop()
	runSourceConformanceWithClient(t, harness.client, send, check)
}

// runSourceConformanceWithClient runs the shared batch scenarios against client.
func runSourceConformanceWithClient[C any, Resp any](
	t *testing.T,
	client C,
	send func(ctx context.Context, client C, items []*pbc.ProductLookup) (Resp, error),
	check func(items []*pbc.ProductLookup, resp Resp) error,
) {
	t.Helper()
	runSourceScenarios(t, sourceConformanceScenarios(
		func(ctx context.Context, items []*pbc.ProductLookup) (Resp, error) {
			return send(ctx, client, items)
		},
		check,
	))
}

// runServedCoverageCheck validates the coverage map a source serves through
// GetPluginInfo. A source that does not implement GetPluginInfo, or serves no map, is
// skipped; advertising coverage is optional.
func runServedCoverageCheck(
	t *testing.T,
	conn grpc.ClientConnInterface,
	coverage func(*pbc.GetPluginInfoResponse) map[string]*pbc.ProviderResources,
	validate func(map[string]*pbc.ProviderResources) error,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), pluginInfoTimeout)
	defer cancel()
	info, implemented, err := readPluginInfo(ctx, connPluginInfo(conn))
	if err == nil && (!implemented || len(coverage(info)) == 0) {
		return
	}
	t.Run(sourceScenarioCoverageMapValid, func(t *testing.T) {
		if err != nil {
			t.Error(err)
			return
		}
		if valErr := validate(coverage(info)); valErr != nil {
			t.Error(valErr)
		}
	})
}

// runSourceScenarios runs each scenario as a subtest under the commitment scenario timeout.
func runSourceScenarios(t *testing.T, scenarios []sourceScenario) {
	t.Helper()
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), commitmentScenarioTimeout)
			defer cancel()
			if err := sc.run(ctx); err != nil {
				t.Error(err)
			}
		})
	}
}

func sourceConformanceLookup(product string) *pbc.ProductLookup {
	return &pbc.ProductLookup{
		Resource: &pbc.ResourceDescriptor{Provider: sourceConformanceProvider, ResourceType: "compute:instance"},
		Product:  product,
	}
}

// oversizeSourceBatch returns a batch one item over MaxSourceBatchSize.
func oversizeSourceBatch() []*pbc.ProductLookup {
	items := make([]*pbc.ProductLookup, MaxSourceBatchSize+1)
	for i := range items {
		items[i] = sourceConformanceLookup("conformance-engine")
	}
	return items
}

// wantSourceBatchCap checks that err answers an oversize batch with InvalidArgument and
// the BATCH_TOO_LARGE reason.
func wantSourceBatchCap(err error) error {
	if werr := wantInvalidArgument(err, "a batch over the cap"); werr != nil {
		return werr
	}
	if !IsBatchTooLarge(err) {
		return fmt.Errorf("a batch over the cap did not carry the %s reason: %w", BatchTooLargeReason, err)
	}
	return nil
}
