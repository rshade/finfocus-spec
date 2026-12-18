package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

var errInterrupted = errors.New("conformance interrupted")

// certify runs the suite until it finishes or the bridge is signaled. A launched
// plugin is stopped by the harness either way: it runs in its own process group,
// which the parent-death signal does not reach when a launcher wraps it.
func (c command) certify() (*pt.ConformanceResult, error) {
	level := pt.ConformanceLevelBasic
	switch c.Format {
	case "basic":
	case "standard":
		level = pt.ConformanceLevelStandard
	case "advanced":
		level = pt.ConformanceLevelAdvanced
	default:
		return nil, errors.New("unknown conformance level")
	}
	var opts []pt.ConformanceOption
	if len(c.Request) > 0 {
		sample := new(pbc.ResourceDescriptor)
		if err := proto.Unmarshal(c.Request, sample); err != nil {
			return nil, err
		}
		opts = append(opts, pt.WithSampleResource(sample))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(c.Tokens) == 0 {
		return untilDone(ctx, func() (*pt.ConformanceResult, error) {
			return pt.RunConformanceOnAddressContext(ctx, string(c.Data), level, opts...)
		})
	}
	harness := pt.NewBinaryHarness(pt.BinaryConfig{BinaryPath: c.Tokens[0], Args: c.Tokens[1:]})
	if err := harness.Start(ctx); err != nil {
		return nil, err
	}
	result, runErr := untilDone(ctx, func() (*pt.ConformanceResult, error) {
		return pt.RunConformanceWithConn(harness.Conn(), level, opts...)
	})
	stopErr := harness.Stop()
	if runErr != nil {
		return nil, errors.Join(runErr, stopErr)
	}
	return result, stopErr
}

func untilDone(ctx context.Context, run func() (*pt.ConformanceResult, error)) (*pt.ConformanceResult, error) {
	type outcome struct {
		result *pt.ConformanceResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := run()
		done <- outcome{result, err}
	}()
	select {
	case o := <-done:
		return o.result, o.err
	case <-ctx.Done():
		return nil, errInterrupted
	}
}
