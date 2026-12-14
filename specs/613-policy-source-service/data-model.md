# Data Model: Policy Source Service

| Message | Field | Rule |
| --- | --- | --- |
| `EvaluatePoliciesRequest` | `resources` (1) | 1 to 100; each per research R2 |
| `EvaluatePoliciesResponse` | `results` (1) | one per resource, same order, none nil |
| `PolicyResult` | `evaluation` (1) or `error` (2) | neither set means unknown; a set arm holds a message |
| `PolicyResult.error` | `ResourceError` | code not OK; `resource_type_unsupported` unset |
| `PolicyEvaluation` | `outcomes` (1) | zero or more; no nil entry; unique `rule_id` |
| `PolicyRuleOutcome` | `rule_id` (1) | non-empty |
| `PolicyRuleOutcome` | `outcome` (2) | PASS, FAIL, or NOT_APPLICABLE |
| `PolicyRuleOutcome` | `severity` (3) | defined value; not UNSPECIFIED when outcome is FAIL |
| `PolicyRuleOutcome` | `message` (4) | free text |

`PolicyOutcome`: UNSPECIFIED 0, PASS 1, FAIL 2, NOT_APPLICABLE 3.
`PolicySeverity`: UNSPECIFIED 0, ADVISORY 1, MANDATORY 2.
`PluginCapability`: `PLUGIN_CAPABILITY_POLICY_SOURCE` 24, legacy name `supports_policy_source`, manifest
name `policy_source`.
