# Contract: Conformance Gaps

The wire contract is unchanged. This file records the certification contract the new checks
enforce.

## Entry points

| Name | Package | Role |
| --- | --- | --- |
| `RunStandardConformance` | `sdk/go/testing` | Runs the six new Standard checks with the existing suite |
| `RunUsageSourceConformance` | `sdk/go/testing` | Usage scenarios over gRPC and Connect |
| `RunConnectTransportConformance` | `sdk/go/testing` | Name and six status codes, gRPC against Connect |

`pluginsdk.RunStandardConformance` picks up the six checks because it delegates to the testing
suite. No pluginsdk edit is required.

## Capability rule

| Capability | When omitted from a non-empty list | When advertised |
| --- | --- | --- |
| Dry run, dismiss, historical carbon | Unimplemented passes. Anything else fails | The structural check runs. Unimplemented fails |
| Batch cost, resource-type resolution | A success is validated. Unimplemented passes | A success is validated. Unimplemented fails |

An empty capability list, and Unimplemented GetPluginInfo, keep the legacy path: the structural
check runs, and Unimplemented passes for an optional operation the plugin did not advertise.

## Ids

| Use | Id |
| --- | --- |
| History, suite | `conformance-disposable` |
| History, Connect pass | The same id with `-grpc` or `-connect` appended |
| Dismiss, every probe | One `crypto/rand.Text` value per call, including the undeclared probe and each transport. The value is stable for that call's echo comparison. Run on an isolated test plugin |

## Carbon limit

The harness record check is structural. It does not enforce the SDK one-month calendar rule.
Plugins that need that rule keep calling `pluginsdk.ValidateGetCarbonEmissionsResponse`.

## Out of contract

- No new proto field, RPC, or capability value.
- History is not paired with a capability until #738.
- The Connect pass does not compare response bodies and does not repeat the Standard suite.
