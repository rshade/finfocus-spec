# Data Model: Conformance Gaps

No new persisted data and no proto messages. The checks judge answers that already exist.

## Capability snapshot

Already stored on the harness after one GetPluginInfo call.

| State | Meaning for the new checks |
| --- | --- |
| Discovery error | The check fails with the existing discovery-failed detail |
| Empty list, or GetPluginInfo Unimplemented | Legacy. The real check runs |
| List contains the capability | The real check runs. Unimplemented fails for a gated capability |
| Non-empty list omits a strict capability | The probe must observe Unimplemented |

Strict capabilities: dry run, dismiss, historical carbon.

Lenient capabilities: batch cost, resource-type resolution. The real check always runs.

History reads no capability.

## Check outcomes

| Check | Pass | Fail |
| --- | --- | --- |
| Dry run | Each mapping is non-nil and its status is in the defined range. Unsupported resource type is allowed | Nil response, nil mapping, undefined status, unexpected error, declared Unimplemented |
| Batch cost | One result per requested resource. A result error has a non-zero code | Nil response, length mismatch, nil result, zero error code, advertised Unimplemented |
| Resolve types | Every mapping key was requested and has a non-empty token. An empty map is valid | Nil response, extra key, empty token, advertised Unimplemented |
| Carbon | Empty page, or each record has id, provider, explicit finite nonnegative `gCO2e`, resolved method and scope, and end after start | Nil response, a record that misses those, declared Unimplemented |
| Dismiss | NotFound, success false, or success true echoing the probe id from that call. Unimplemented only when not declared. Run on an isolated test plugin | Any other error, success true with a different id, declared Unimplemented |
| History | Unimplemented, NotFound, or events that are non-nil with valid timestamps when set | Any other error, a nil event, an invalid timestamp |

## Usage scenarios

| Scenario | Request | Pass |
| --- | --- | --- |
| run_rate | No window | Mode run-rate and the response validator |
| historical_or_declined | Both bounds, start before end | Historical mode that validates, or InvalidArgument |
| inverted_window | Start after end | InvalidArgument |
| one_sided_window | Only start | InvalidArgument |
| selector_kept | A namespace selector, no window | Valid run-rate. Rows are not filtered by the runner |
| unknown_metric_accepted | Metric `not_a_metric` | Success, mode run-rate, valid response, a non-empty warning, and no row for that metric |

## Connect parity

| Call | Compared |
| --- | --- |
| Name | Status code. On success, the name string |
| Six operations | Status code only. Each dismiss call has its own fresh id, stable for that call. History ids differ by transport |
