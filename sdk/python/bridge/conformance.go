package main

import (
	"errors"

	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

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
	if len(c.Tokens) > 0 {
		return pt.RunBinaryConformance(pt.BinaryConfig{BinaryPath: c.Tokens[0], Args: c.Tokens[1:]}, level, opts...)
	}
	return pt.RunConformanceOnAddress(string(c.Data), level, opts...)
}
