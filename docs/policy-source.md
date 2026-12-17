# Write Your Own Policy Source

`PolicySourceService.EvaluatePolicies` lets a plugin report which of its rules each planned resource
passes or fails. A host shows the outcomes next to the projected cost, so you can see how much monthly
spend each failing rule covers. You write the rules. FinFocus ships none.

This is a channel, not a policy engine: the specification has no policy language, rule catalogue,
exemption handling, or remediation, and no tag, region, or provider vocabulary. No price is sent to the
plugin.

## Contract

A request holds 1 to 100 `ResourceDescriptor` resources. The response holds one `PolicyResult` per
resource, in the same order. Each result is one of three things:

| Result | Meaning |
| ------ | ------- |
| `evaluation` | The outcomes of the rules the plugin checked |
| `error` | A `ResourceError` with a non-OK code, without `resource_type_unsupported` |
| neither | Unknown: the plugin did not check the resource |

**A plugin must not report `PASS` for a resource it could not evaluate.** Return an error or leave the
result unset. No validator can check this rule, because it cannot know what your rule needed to read.

Each outcome has these fields:

| Field | Rule |
| ----- | ---- |
| `rule_id` | An identifier you choose. Not empty, and unique within one resource |
| `outcome` | `PASS`, `FAIL`, or `NOT_APPLICABLE` |
| `severity` | `ADVISORY` or `MANDATORY`. Required on `FAIL` |
| `message` | Optional text for a person |

`NOT_APPLICABLE` keeps a resource out of a rule's compliance total, for example a type that cannot be
tagged. An evaluation with no outcomes means none of your rules apply. If you grant someone an
exception, return `PASS` or `NOT_APPLICABLE` and say why in `message`.

## Minimal plugin

This plugin requires an `owner` tag on every resource.

```go
package main

import (
    "context"
    "os"

    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

type ownerTagPlugin struct {
    *pluginsdk.BasePlugin
}

func (p *ownerTagPlugin) EvaluatePolicies(
    _ context.Context, req *pbc.EvaluatePoliciesRequest,
) (*pbc.EvaluatePoliciesResponse, error) {
    if err := pluginsdk.ValidateEvaluatePoliciesRequest(req); err != nil {
        return nil, err
    }
    results := make([]*pbc.PolicyResult, len(req.GetResources()))
    for i, resource := range req.GetResources() {
        results[i] = checkOwnerTag(resource)
    }
    return &pbc.EvaluatePoliciesResponse{Results: results}, nil
}

func checkOwnerTag(resource *pbc.ResourceDescriptor) *pbc.PolicyResult {
    outcome := &pbc.PolicyRuleOutcome{
        RuleId:  "owner-tag",
        Outcome: pbc.PolicyOutcome_POLICY_OUTCOME_PASS,
    }
    owner := resource.GetTags()["owner"]
    if value, ok := pluginsdk.AttributeValue(resource.GetAttributes(), "tags.owner"); ok {
        owner = value.GetStringValue() // empty, null, and non-string values are no owner
    }
    if owner == "" {
        outcome.Outcome = pbc.PolicyOutcome_POLICY_OUTCOME_FAIL
        outcome.Severity = pbc.PolicySeverity_POLICY_SEVERITY_MANDATORY
        outcome.Message = "add an owner tag"
    }
    return &pbc.PolicyResult{Result: &pbc.PolicyResult_Evaluation{
        Evaluation: &pbc.PolicyEvaluation{Outcomes: []*pbc.PolicyRuleOutcome{outcome}},
    }}
}

func main() {
    info := pluginsdk.NewPluginInfo("owner-tag", "v0.1.0",
        pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_POLICY_SOURCE))
    os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
        Plugin:     &ownerTagPlugin{BasePlugin: pluginsdk.NewBasePlugin("owner-tag")},
        PluginInfo: info,
    }))
}
```

`Serve` registers the service in gRPC and Connect modes when the plugin implements
`pluginsdk.PolicySourceProvider`. It does not validate requests, so call
`ValidateEvaluatePoliciesRequest` first. Inferred capabilities also include the four pricing
capabilities, which is why the example sets `WithCapabilities`.

## Resource inputs

Read tags and properties from `ResourceDescriptor.attributes`, where `tags`, `tagsAll`, and `labels`
stay maps. `pluginsdk.AttributeValue` reads a dotted path. Fall back to the flat `tags` field when a
host sends no attributes.

The host removes credential-named keys and secret values before it sends a descriptor. A rule cannot
read what the host dropped, so do not write one that depends on a secret.

`provider` can be any non-empty value up to 32 bytes. The other field limits are those of
`pluginsdk.ValidateResourceDescriptor`, for example 256 tags. A batch of large descriptors can exceed
the transport message limit, so hosts split by size as well as by the count of 100.

## SDK

| Piece | Name |
| ----- | ---- |
| Provider interface | `pluginsdk.PolicySourceProvider`, one method, `EvaluatePolicies` |
| Capability | `PLUGIN_CAPABILITY_POLICY_SOURCE` (24), legacy `supports_policy_source` |
| Request and response rules | `pluginsdk.ValidateEvaluatePoliciesRequest`, `pluginsdk.ValidateEvaluatePoliciesResponse` |
| Evaluation rule | `pluginsdk.ValidatePolicyEvaluation` |
| Scoring context | `pluginsdk.PackPolicyEvaluation` returns a packed copy; the caller assigns it to `ResourceRecommendationInfo.policy_evaluation` |
| Reference source | `plugintesting.MockPolicySource` |
| Conformance | `plugintesting.RunPolicySourceConformance(t, impl)` |
| TypeScript client | `PolicySourceClient` with `evaluatePolicies` |

Hosts call `ValidateEvaluatePoliciesResponse` on every answer before they use it. An oversize batch is
`INVALID_ARGUMENT` with the `BATCH_TOO_LARGE` reason, which `pluginsdk.IsBatchTooLarge` recognizes.

## Test your plugin

```go
func TestConformance(t *testing.T) {
    plugintesting.RunPolicySourceConformance(t, &ownerTagPlugin{
        BasePlugin: pluginsdk.NewBasePlugin("owner-tag"),
    })
}
```

The suite checks the contract, not your rules. Test what each rule decides yourself.
