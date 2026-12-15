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
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type planFormatTable struct {
	Limits struct {
		PlanAddressBytes             int `json:"planAddressBytes"`
		CloudformationLogicalIDBytes int `json:"cloudformationLogicalIdBytes"`
	} `json:"limits"`
	Mappings []struct {
		Format string   `json:"format"`
		Tokens []string `json:"tokens"`
		Action string   `json:"action"`
		Error  string   `json:"error"`
	} `json:"mappings"`
	SourceIDs []struct {
		Format string `json:"format"`
		ID     string `json:"id"`
		Valid  bool   `json:"valid"`
	} `json:"sourceIds"`
}

func loadPlanFormatCases(t *testing.T) planFormatTable {
	t.Helper()
	data, err := os.ReadFile("testdata/plan_format_cases.json")
	require.NoError(t, err)
	var table planFormatTable
	require.NoError(t, json.Unmarshal(data, &table))
	require.GreaterOrEqual(t, len(table.Mappings), 20)
	require.GreaterOrEqual(t, len(table.SourceIDs), 20)
	return table
}

func TestPlanFormatTableLimits(t *testing.T) {
	table := loadPlanFormatCases(t)
	assert.Equal(t, pt.MaxPlanAddressBytes, table.Limits.PlanAddressBytes)
	assert.Equal(t, pt.MaxCloudFormationLogicalIDBytes, table.Limits.CloudformationLogicalIDBytes)
}

func TestPlanFormatMappings(t *testing.T) {
	actions := map[string]pbc.ParseAction{
		"CREATE":    pbc.ParseAction_PARSE_ACTION_CREATE,
		"UPDATE":    pbc.ParseAction_PARSE_ACTION_UPDATE,
		"DELETE":    pbc.ParseAction_PARSE_ACTION_DELETE,
		"REPLACE":   pbc.ParseAction_PARSE_ACTION_REPLACE,
		"NO_CHANGE": pbc.ParseAction_PARSE_ACTION_NO_CHANGE,
	}
	for _, row := range loadPlanFormatCases(t).Mappings {
		name := row.Format + " " + strings.Join(row.Tokens, ",")
		t.Run(name, func(t *testing.T) {
			got, err := pt.MapPlanChange(row.Format, row.Tokens)
			switch row.Error {
			case "":
				require.NoError(t, err)
				require.Equal(t, actions[row.Action], got)
			case "unmapped":
				require.ErrorIs(t, err, pt.ErrUnmappedPlanAction)
			case "format":
				require.ErrorIs(t, err, pt.ErrInvalidPlanFormat)
			default:
				t.Fatalf("unknown error tag %q", row.Error)
			}
		})
	}
}

func TestPlanFormatSourceIDs(t *testing.T) {
	for _, row := range loadPlanFormatCases(t).SourceIDs {
		assert.Equal(t, row.Valid, pt.ValidPlanSourceID(row.Format, row.ID), "%s %q", row.Format, row.ID)
	}
}

func TestPlanFormatVocabulary(t *testing.T) {
	tf, ok := pt.SourceFormatForPlan(pt.PlanFormatTerraformPlan)
	require.True(t, ok)
	assert.Equal(t, pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, tf)
	ot, ok := pt.SourceFormatForPlan(pt.PlanFormatOpenTofuPlan)
	require.True(t, ok)
	assert.Equal(t, pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, ot)
	cfn, ok := pt.SourceFormatForPlan(pt.PlanFormatCloudFormationChangeSet)
	require.True(t, ok)
	assert.Equal(t, pbc.SourceFormat_SOURCE_FORMAT_CLOUDFORMATION, cfn)
	_, ok = pt.SourceFormatForPlan("fixture")
	assert.False(t, ok)
	assert.True(t, pt.IsCanonicalPlanFormat(pt.PlanFormatOpenTofuPlan))
	assert.False(t, pt.IsCanonicalPlanFormat("cloudformation"))
}

func TestPlanFormatIdentityLimits(t *testing.T) {
	logical := "A" + strings.Repeat("b", pt.MaxCloudFormationLogicalIDBytes-1)
	require.Len(t, logical, pt.MaxCloudFormationLogicalIDBytes)
	assert.True(t, pt.ValidPlanSourceID(pt.PlanFormatCloudFormationChangeSet, logical))
	assert.False(t, pt.ValidPlanSourceID(pt.PlanFormatCloudFormationChangeSet, logical+"b"))

	prefix := "aws_instance."
	address := prefix + strings.Repeat("a", pt.MaxPlanAddressBytes-len(prefix))
	require.Len(t, address, pt.MaxPlanAddressBytes)
	assert.True(t, pt.ValidPlanSourceID(pt.PlanFormatOpenTofuPlan, address))
	assert.False(t, pt.ValidPlanSourceID(pt.PlanFormatTerraformPlan, address+"a"))
}

func TestPlanFormatSuccessAllocs(t *testing.T) {
	replace := []string{"create", "delete"}
	allocs := testing.AllocsPerRun(100, func() {
		_, _ = pt.MapTerraformPlanActions(replace)
	})
	assert.Zero(t, allocs)
	allocs = testing.AllocsPerRun(100, func() {
		_, _ = pt.MapCloudFormationChange("Modify", "Conditional")
	})
	assert.Zero(t, allocs)
	id := `module.child["a"].aws_instance.web[0]`
	allocs = testing.AllocsPerRun(100, func() {
		_ = pt.ValidPlanSourceID(pt.PlanFormatTerraformPlan, id)
	})
	assert.Zero(t, allocs)
}

func TestPlanFormatResponse(t *testing.T) {
	base := parseResponse()
	fixture := parseRequest()
	require.NoError(t, pt.ValidateParseResponse(fixture, base))

	planReq := proto.Clone(fixture).(*pbc.ParseRequest)
	planReq.Format = pt.PlanFormatTerraformPlan
	require.ErrorIs(t, pt.ValidateParseResponse(planReq, base), pt.ErrPlanActionRequired)
	require.ErrorIs(t, pt.ValidateParseResponse(planReq, base), pt.ErrInvalidParseResponse)

	created := proto.Clone(base).(*pbc.ParseResponse)
	created.Resources[0].Action = pbc.ParseAction_PARSE_ACTION_CREATE
	require.ErrorIs(t, pt.ValidateParseResponse(planReq, created), pt.ErrInvalidPlanSourceID)

	created.Resources[0].SourceId = "aws_instance.web"
	require.NoError(t, pt.ValidateParseResponse(planReq, created))
	require.NoError(t, pt.ValidateParseResponse(planReq, &pbc.ParseResponse{}))

	unchanged := proto.Clone(created).(*pbc.ParseResponse)
	unchanged.Resources[0].Action = pbc.ParseAction_PARSE_ACTION_NO_CHANGE
	unchanged.Resources[0].UnknownProperties = []string{"Sizing.Cpu"}
	require.NoError(t, pt.ValidateParseResponse(planReq, unchanged))

	attrs, err := structpb.NewStruct(map[string]any{"Sizing": map[string]any{"Cpu": "1"}})
	require.NoError(t, err)
	present := proto.Clone(unchanged).(*pbc.ParseResponse)
	present.Resources[0].Resource.Attributes = attrs
	require.ErrorIs(t, pt.ValidateParseResponse(planReq, present), pt.ErrInvalidParseResponse)
	require.NotErrorIs(t, pt.ValidateParseResponse(planReq, present), pt.ErrPlanActionRequired)

	cfnReq := proto.Clone(fixture).(*pbc.ParseRequest)
	cfnReq.Format = pt.PlanFormatCloudFormationChangeSet
	cfn := proto.Clone(base).(*pbc.ParseResponse)
	cfn.Resources[0].Action = pbc.ParseAction_PARSE_ACTION_DELETE
	cfn.Resources[0].SourceId = "WebServer"
	require.NoError(t, pt.ValidateParseResponse(cfnReq, cfn))
	cfn.Resources[0].SourceId = "aws_instance.web"
	require.ErrorIs(t, pt.ValidateParseResponse(cfnReq, cfn), pt.ErrInvalidPlanSourceID)

	otReq := proto.Clone(fixture).(*pbc.ParseRequest)
	otReq.Format = pt.PlanFormatOpenTofuPlan
	ot := proto.Clone(created).(*pbc.ParseResponse)
	ot.Resources[0].Action = pbc.ParseAction_PARSE_ACTION_REPLACE
	ot.Resources[0].SourceId = `module.vpc.aws_subnet.public[0]`
	require.NoError(t, pt.ValidateParseResponse(otReq, ot))
}
