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

package pluginsdk_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestPlanFormatDelegation(t *testing.T) {
	require.Equal(t, pt.ErrPlanActionRequired, pluginsdk.ErrPlanActionRequired)
	require.Equal(t, pt.ErrUnmappedPlanAction, pluginsdk.ErrUnmappedPlanAction)
	require.Equal(t, pt.ErrInvalidPlanFormat, pluginsdk.ErrInvalidPlanFormat)
	require.Equal(t, pt.ErrInvalidPlanSourceID, pluginsdk.ErrInvalidPlanSourceID)
	require.Equal(t, pt.PlanFormatTerraformPlan, pluginsdk.PlanFormatTerraformPlan)
	require.Equal(t, pt.MaxPlanAddressBytes, pluginsdk.MaxPlanAddressBytes)
	require.Equal(t, pt.MaxCloudFormationLogicalIDBytes, pluginsdk.MaxCloudFormationLogicalIDBytes)

	action, err := pluginsdk.MapPlanChange(pluginsdk.PlanFormatOpenTofuPlan, []string{"create", "delete"})
	require.NoError(t, err)
	require.Equal(t, pbc.ParseAction_PARSE_ACTION_REPLACE, action)
	_, err = pluginsdk.MapCloudFormationChange("Import", "")
	require.ErrorIs(t, err, pluginsdk.ErrUnmappedPlanAction)

	vocab, ok := pluginsdk.SourceFormatForPlan(pluginsdk.PlanFormatCloudFormationChangeSet)
	require.True(t, ok)
	require.Equal(t, pbc.SourceFormat_SOURCE_FORMAT_CLOUDFORMATION, vocab)
	require.True(t, pluginsdk.ValidPlanSourceID(pluginsdk.PlanFormatTerraformPlan, "aws_instance.web"))

	req := &pbc.ParseRequest{Format: pluginsdk.PlanFormatTerraformPlan}
	resp := &pbc.ParseResponse{Resources: []*pbc.ParsedResource{{
		SourceId: "aws_instance.web",
		Action:   pbc.ParseAction_PARSE_ACTION_CREATE,
		Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "fixture:compute:Instance"},
	}}}
	require.NoError(t, pluginsdk.ValidateParseResponse(req, resp))
	resp.Resources[0].Action = pbc.ParseAction_PARSE_ACTION_UNSPECIFIED
	require.ErrorIs(t, pluginsdk.ValidateParseResponse(req, resp), pluginsdk.ErrPlanActionRequired)

	template := &pbc.ParseRequest{Format: "cfn"}
	templateResp := &pbc.ParseResponse{Resources: []*pbc.ParsedResource{{
		SourceId: "WebServer",
		Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "fixture:compute:Instance"},
	}}}
	require.NoError(t, pluginsdk.ValidateParseResponse(template, templateResp))
}
