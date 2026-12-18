package main

import (
	"errors"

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
	if len(c.Tokens) > 0 {
		return pt.RunBinaryConformance(pt.BinaryConfig{BinaryPath: c.Tokens[0], Args: c.Tokens[1:]}, level)
	}
	return pt.RunConformanceOnAddress(string(c.Data), level)
}
