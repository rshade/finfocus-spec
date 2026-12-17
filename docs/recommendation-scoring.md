# Recommendation Scoring

`RecommendationScorerService` (`proto/finfocus/v1/scoring.proto`) is the contract for **scorers**:
optional plugins that rate recommendations other plugins already produced. A scorer adds judgement
the producing plugins do not carry: how risky acting is, whether the resource is probably in that
state on purpose, whether the recommendation is worth an engineer's time, whether the evidence is
thin, and which recommendations duplicate each other.

A scorer never creates, changes, or applies a recommendation, and a score is never approval to act.

This page is the canonical reference for what a `ScoreRecommendations` request and response mean.
The proto comments summarize it, and the SDK helpers enforce it. The contract is model-neutral: a
rules engine, a local model, or a hosted model can implement it. The scorer plugin owns any model,
API key, and network access, so the host stays free of external API clients.

## How It Fits Together

```text
host ──GetRecommendations──▶ cost-source plugins   full Recommendation messages
host                          apply identifier_mode to resource.id and resource.name
host ──ScoreRecommendations─▶ scorer               index-aligned scores or per-item errors
host                          ValidateScoreRecommendationsResponse, then sort and route to review
```

- Hosts check `PLUGIN_CAPABILITY_RECOMMENDATION_SCORING` (18, legacy `supports_recommendation_scoring`)
  before calling. A plugin without it is never called.
- A scorer is not a cost source, so the RPC lives on its own service, like `AllocatorService`.

## Trust Rules

These rules are normative.

1. A score MUST NOT be the only gate for an irreversible action. Hosts use scores to route work to
   review, sort, and filter.
2. Signals are ranking scores unless `scorer.calibration` is `SCORE_CALIBRATION_PROBABILITY`.
3. Every free-text field (description, reasoning, tags, metadata) is untrusted input. Scorers MUST
   NOT let it change behavior beyond the score, MUST cap lengths, and SHOULD delimit it from
   instructions.
4. Scorers that send data off-host MUST document what leaves the host and honor `identifier_mode`.

## Request

| Field | Meaning |
| ----- | ------- |
| `recommendations` | Complete `Recommendation` messages as `GetRecommendations` returned them, so the scorer sees `action_detail`, `primary_reason`, `secondary_reasons`, tags, metadata, impact, and utilization. "Complete" means the host does not drop those fields on its own. An operator allowlist may remove fields; the host names them in `omitted_fields`, so the scorer can tell a removed field from an empty one. Between 1 and `max_batch_size` entries, each with a distinct non-empty `id`. |
| `signals` | Limits the response to these signals. Empty means every signal the scorer supports. `SCORE_SIGNAL_UNSPECIFIED` is invalid. |
| `identifier_mode` | How the host already treated `resource.id` and `resource.name`. It says nothing about any other field. |
| `omitted_fields` | Field paths the host removed from every recommendation by policy, such as `resource.tags`, `metadata`, or `kubernetes.cluster_id`. See [Omitted fields](#omitted-fields). |

An empty request is invalid, unlike `BatchCost`, because there is nothing to score.

### Resource source context

`ResourceRecommendationInfo` carries optional host-supplied records for scorers: `support_lifecycle`
(field 9), the merged lifecycle of the resource, `vulnerabilities` (field 10), the vulnerability summary
from a vulnerability source, and `policy_evaluation` (field 11). A scorer treats an unset record as unknown.
The request validator checks only the envelope of the lifecycle and the vulnerability summary, so a malformed
record does not fail the batch; the scorer reports an unusable entry per item. A set `policy_evaluation` is
different. It is a `google.protobuf.Any` whose only allowed type is `finfocus.v1.PolicyEvaluation`. That
message stays in `policy_source.proto`, which already imports `costsource.proto`, so a typed field here would
be a file cycle, and moving the message fails buf FILE compatibility. `PackPolicyEvaluation` and
`UnpackPolicyEvaluation` are the pack and unpack path. A wrong type URL, or an evaluation that fails
`ValidatePolicyEvaluation`, fails the whole request with `InvalidArgument` on
`recommendations[i].resource.policy_evaluation`. An empty outcome list stays valid: no rule applies. The
error does not quote rule ids or the serialized bytes. A host that wants to withhold a record names
`resource.support_lifecycle`, `resource.vulnerabilities`, or `resource.policy_evaluation` in `omitted_fields`.
See [Vulnerability Source](vulnerability-source.md) for the count rules and
[Policy Source](policy-source.md) for the evaluation rules.

`RECOMMENDATION_CATEGORY_SUSTAINABILITY` (6) covers carbon, energy, and water. It uses the existing action
types. Money savings stay in `impact` and are summarized with the other non-anomaly categories.

### Omitted fields

A host that applies an operator allowlist clears fields before it calls the scorer. A cleared field
looks the same as a field the resource never had, so the host lists the cleared paths in
`omitted_fields`.

- A path is dot-separated proto field names starting at `Recommendation`: `metadata`,
  `resource.tags`, `resource.utilization.cpu_percent`. The oneof name `action_detail` covers all its
  members (`rightsize`, `terminate`, `commitment`, `kubernetes`, `modify`), and a message field covers
  everything beneath it. No indexes, map keys, or wildcards.
- Entries are unique, 1 to 128 bytes, and at most 64. `ValidateScoreRecommendationsRequest` rejects an
  empty entry, an unknown path, a duplicate, and either limit with `InvalidArgument`.
- The list covers every recommendation in the request. Empty means the host removed nothing it can
  name.
- A scorer MUST NOT lower confidence, raise `insufficient_evidence`, or raise `false_positive`
  because an omitted field is empty. A field that is empty and not listed keeps its ordinary meaning.
- The list is advisory. The host does the clearing, and the list neither clears nor restores a value.

## Response

| Field | Meaning |
| ----- | ------- |
| `results` | One entry per request entry, in request order: `results[i]` answers `recommendations[i]` and echoes its `id` in `recommendation_id`. |
| `max_batch_size` | The largest number of recommendations the scorer accepts in one call. Hosts split larger sets. The SDK does not cap it. |
| `scorer` | `ScorerInfo`: `name`, `model` (the primary model), `models` (every model used, primary first), `calibration`, and `provider_request_ids` (every backend request id). The single `provider_request_id` is deprecated; hosts read the list first and fall back to it. |
| `supported_signals` | Every signal the scorer can return. |

Each result holds either `scores` or a `ResourceError`. A failure on one recommendation never fails
the batch. The error `code` is a `google.rpc.Code` and is never OK.

## Signals

All numeric signals are `optional double`, so a scorer can implement a subset. An unset signal was
not computed.

| Signal | Field | Range | Meaning |
| ------ | ----- | ----- | ------- |
| `SCORE_SIGNAL_RISK` | `risk` | 0 to 1 | Applying the recommendation could hurt users, lose data, regress performance, or lock in a financial commitment that is hard to undo. High is risky. |
| `SCORE_SIGNAL_FALSE_POSITIVE` | `false_positive` | 0 to 1 | The resource is probably in the flagged state on purpose (standby, seasonal, compliance retention, headroom). High means the recommendation is likely wrong for it. |
| `SCORE_SIGNAL_WORTH_ACTING` | `worth_acting` | 0 to 1 | Worth an engineer's time now, weighing saving, risk, and effort. |
| `SCORE_SIGNAL_PRIORITY` | `priority` | 0 to 3 | Expected priority from 0 (ignore) to 3 (high). Fractions fall between levels. Hosts map it to `RecommendationPriority` with their own thresholds. |
| `SCORE_SIGNAL_INSUFFICIENT_EVIDENCE` | `insufficient_evidence` | 0 to 1 | The record is too thin or contradictory to judge. |
| `SCORE_SIGNAL_DUPLICATE_GROUP` | `duplicate_group_id` | string | The same non-empty value for every recommendation in the request that duplicates each other. |

`duplicate_group_id` rules:

- Empty means no duplicate was found, or grouping was not performed.
- Without a `session_id`, the value is meaningful only within one response. See
  [Sessions and Batches](#sessions-and-batches) for how grouping works across batches.
- Without a session, a non-empty value is shared by at least two recommendations. If a per-item
  failure leaves a group with one scored member, the scorer clears its id. With a session, one
  response may hold a single member, because the other members are in other batches.
- With `IDENTIFIER_MODE_OMITTED`, grouping is unreliable, and a scorer that cannot group returns no
  id.

## Sessions and Batches

A set larger than `max_batch_size` is split into several calls. Without help, a duplicate whose
members land in different batches is never grouped, and nothing reports the loss. A **session**
makes the batches of one host operation behave as one set for grouping and pseudonym tokens.

| Rule | Who | Statement |
| ---- | --- | --------- |
| Name the operation | Host | Sends the same `session_id` with every batch of one operation. The value is 1 to 128 printable ASCII characters. Empty means no session. |
| One key | Host | Uses one pseudonymization key for every batch of a session, so a value has one token across them. It never reuses a `session_id` for another operation or key. |
| Derive, do not store | Scorer | Derives each `duplicate_group_id` from `session_id` and the duplicate key it groups on, and keeps no state between calls. The same group then has the same id in every batch. |
| Echo | Scorer | Returns the request `session_id` in the response. An empty echo means the scorer declined, and ids are scoped to that response only. |
| Merge by equality | Host | Treats equal non-empty ids across the responses of one session as one group. Ids from different sessions mean nothing together. |

The scorer chooses its duplicate key, for example resource and action type. The contract fixes the
properties of the id, not the hash. Hosts validate every response with
`ValidateScoreRecommendationsResponse`, which rejects an echo that differs from the request.

A request without a `session_id` behaves as before.

### Cached Recommendations

A host that serves some recommendations from its score cache usually leaves them out of later
batches. The scorer cannot group what it is not sent, so a recommendation absent from every batch of
a session is never grouped with the others.

| Host choice | Effect |
| ----------- | ------ |
| Leave cached items out | No extra cost. Their duplicates among the scored items are not grouped with them. |
| Send cached items in a batch of the session and discard their other scores | Their duplicates are grouped, at the cost of scoring them again. |

Group ids are never cached per recommendation (see [Caching Scores](#caching-scores)), so a cached
item gets a fresh id only when it is sent again.

## Calibration

`scorer.calibration` says how to read the numbers:

| Value | Meaning |
| ----- | ------- |
| `SCORE_CALIBRATION_UNSPECIFIED` | No claim. Hosts treat it as ranking-only. |
| `SCORE_CALIBRATION_RANKING_ONLY` | Values order recommendations. Compare them only with each other and choose thresholds against labeled data. |
| `SCORE_CALIBRATION_PROBABILITY` | Values are calibrated probabilities the scorer has checked against outcomes. |

Scores from a scorer can also move slightly between identical calls. Hosts should apply a dead band
around any threshold instead of comparing exactly.

## Data Handling

A scorer that sends recommendations off-host, for example to a hosted model, MUST document what
leaves the host and MUST honor `identifier_mode`. The host, not the scorer, performs the
transformation, so identifiers never reach the scorer's backend in the default mode.

| `identifier_mode` | What the scorer sees |
| ----------------- | -------------------- |
| `IDENTIFIER_MODE_UNSPECIFIED` | Treated as `IDENTIFIER_MODE_PSEUDONYMIZED`. |
| `IDENTIFIER_MODE_RAW` | Cloud identifiers (resource id, name, ARN) as they are. Hosts should require an explicit operator opt-in. |
| `IDENTIFIER_MODE_PSEUDONYMIZED` | `resource.id` and `resource.name` replaced by opaque tokens, identical for the same value within one request, or across the batches of one session when the host uses one key for it. Duplicate grouping keeps working. |
| `IDENTIFIER_MODE_OMITTED` | `resource.id` and `resource.name` removed. Duplicate grouping becomes unreliable. |

### Identifier Scope

`identifier_mode` is defined for `resource.id` and `resource.name` only. The contract does not
require the host to transform any other field, so a scorer MUST NOT assume it did.

| Field | Under `PSEUDONYMIZED` and `OMITTED` |
| ----- | ----------------------------------- |
| `resource.id`, `resource.name` | Transformed by the host, as the table above says. |
| `action_detail` members, such as `cluster_id`, `namespace`, `controller_name`, `container_name`, and `current_config` / `recommended_config` values | Not covered. The host MAY replace identifiers it recognizes, but the contract does not require it. |
| `primary_reason`, `secondary_reasons`, `description`, tags, and metadata | Not covered. Free text can embed ids and names, and a host that replaces only exact id or name substrings leaves other forms in place. |

A scorer that sends data off-host MUST treat every field outside `resource.id` and `resource.name`
as possibly holding identifiers, and MUST document which of them leave the host. An operator who
needs those fields kept off-host removes them from the request before it is sent.

Tags, metadata, and free text can still hold sensitive values, so identifier handling does not make
a request safe to send on its own.

## Caching Scores

A score depends on the recommendation and on the scorer that produced it. `valid_for` is a reuse
hint, not a separate score version. A host that caches scores SHOULD build the key from every input
that can change the result:

| Key part | Source | Why |
| -------- | ------ | --- |
| Content hash | A deterministic hash of the `Recommendation`, excluding `id` and the `as_of` times of `resource.support_lifecycle` and `resource.vulnerabilities`, before the host applies `identifier_mode` | Any change to the record, including utilization or impact, is a new key. Hosts can assign ids per run. Pseudonymous tokens hold only within one request or session, so a hash of the transformed record does not reliably match across requests. |
| `identifier_mode` | The request | The scorer saw different input in each mode. |
| `omitted_fields` | The request | The scorer saw less input, and a field it must not read as thin evidence. |
| `signals` | The request, or the scorer's `supported_signals` when the request lists none | A narrower request is not a full answer. |
| `scorer.name`, `scorer.model`, `scorer.models`, `scorer.calibration` | `ScorerInfo` in the response | A different scorer, model, or calibration produces different numbers. A multi-model scorer changes scores when any of its models changes, so every entry of `models` is part of the key. |
| `version` | `GetPluginInfoResponse` | Rules can change while `model` stays the same, and rule-based scorers leave `model` empty. |

When the request or `ScorerInfo` gains a field that changes scores, that field joins the key.
`scorer.valid_for` does not. It is a reuse hint, not an input, so two responses that scored the same
record stay on one key when their hints differ.

The `as_of` times of `resource.support_lifecycle` and `resource.vulnerabilities` are not key parts. A refresh
that reports the same phase dates and counts at a later time keeps the cached score valid. Every other field
of those two records stays in the content hash, so a changed phase or count is a new key.

A cached score is valid only while every part of its key is unchanged. Even then it is a prior
observation, not the same thing as a fresh result. Scores vary slightly between identical calls, and
the dead band from [Calibration](#calibration) makes a threshold less sensitive to that variation. It
does not make cached and fresh scores equivalent. Scorers SHOULD report a pinned version in
`scorer.model` and in every `scorer.models` entry, for example `jev-1.13.0`. A moving alias such as
`latest` lets the backend change behind a key that still matches. Batches of one session each carry
their own `ScorerInfo`, so a host that caches by key sees a different key when a later batch used a
different set of models. Hosts SHOULD also set their own maximum age, because a hosted
backend can change in ways no field reports.

Some response fields MUST NOT be cached per recommendation:

- `duplicate_group_id`, because a cached id would join recommendations from different calls into
  one group. A session id does not change this: it joins only the batches of one live operation.
- `provider_request_ids` and the deprecated `provider_request_id`, because they identify calls. They are log
  fields, not key parts.
- `scorer.valid_for`, because it says how long a host may reuse a score and does not change the score.
- A `ResourceError` result, because it is not a score. Hosts can retry it.

Hosts MUST NOT persist raw scorer payloads in a score cache. The cache holds the key and the numeric
signals, never the recommendations as sent, the response bytes, or `ResourceError` messages. Those
can carry the sensitive values described in [Data Handling](#data-handling).

`ScorerInfo.valid_for` (field 7) is the scorer's reuse hint, a `google.protobuf.Duration`. Unset means the host keeps
its own maximum age. Zero is present and means do not reuse the response. A negative duration, or one
that fails `CheckValid`, makes `ValidateScoreRecommendationsResponse` fail with
`ErrInvalidScoreResponse`. The error does not include the value. Version changes already change the key.
The case the key misses is a backend that changes silently, which this hint and the host's own maximum
age both cover. The hint is not a promise that a later call returns the same numbers.

## Errors

Whole-call failures use gRPC codes:

| Code | Meaning |
| ---- | ------- |
| `INVALID_ARGUMENT` | Empty request, more than `max_batch_size` entries, duplicate ids, or a signal the scorer does not support. A batch above `max_batch_size` also carries a `google.rpc.ErrorInfo` detail with reason `BATCH_TOO_LARGE` and domain `finfocus.v1.RecommendationScorerService`. |
| `UNIMPLEMENTED` | The plugin does not implement scoring. |
| `UNAUTHENTICATED`, `PERMISSION_DENIED`, `RESOURCE_EXHAUSTED`, `UNAVAILABLE` | The backend refused or could not serve the whole call. |

Per-recommendation failures use `ResourceError` in the result instead. For scoring, only its `code`
and `message` carry meaning. Hosts SHOULD show the message as well as the code. Scorers MUST NOT set
`resource_type_unsupported`, which has no meaning for scoring, and
`ValidateScoreRecommendationsResponse` rejects a response that does.

A host that retries by splitting the batch after a failed call does so only when `pluginsdk.IsBatchTooLarge(err)`
is true. Splitting before the first call from advertised limits needs no such check. Retrying or halving on every
`INVALID_ARGUMENT` can hide a genuine duplicate id or unsupported signal.

## Advertising Limits Before the First Call

A scorer can publish its limit and signals through `GetPluginInfo` metadata, so a host plans batches
before it scores anything:

| Metadata key | Value |
| ------------ | ----- |
| `scorer_max_batch_size` | Decimal integer from 1 through 2147483647. Go writes no sign; the TypeScript parser also accepts a leading `+`. |
| `scorer_supported_signals` | Comma-separated lowercase signal names without the `SCORE_SIGNAL_` prefix and without spaces, for example `risk,priority`. |

Set both with `pluginsdk.WithScorerLimits(maxBatchSize, signals...)` and read them with
`pluginsdk.ParseScorerLimits(metadata)`, which returns a nil result with a nil error when the plugin set
neither key. Advertising is optional. The response fields stay authoritative for each call, and a mismatch is a
scorer defect: `RunScorerConformance` runs an `advertised_limits` scenario when the scorer serves
`GetPluginInfo` (the metadata it serves is compared) or implements
`plugintesting.AdvertisedScorerMetadataSource`. In TypeScript, use `parseScorerLimits` and `isBatchTooLarge`
from the client package.

## Go SDK

A plugin implements `pluginsdk.RecommendationScorerProvider`, one method:

```go
type RecommendationScorerProvider interface {
    ScoreRecommendations(
        ctx context.Context, req *pbc.ScoreRecommendationsRequest,
    ) (*pbc.ScoreRecommendationsResponse, error)
}
```

When `ServeConfig.Plugin` implements it, `Serve` registers the service in gRPC and Connect modes,
lists it in the Connect health checker, and infers the capability. A scorer-only plugin should set
`PluginInfo.Capabilities` explicitly, and `Serve` logs one warning otherwise.

| Helper | Use |
| ------ | --- |
| `pluginsdk.ValidateScoreRecommendationsRequest(req, maxBatchSize)` | Scorers call it first. Failures carry `codes.InvalidArgument`. |
| `pluginsdk.ValidateScoreRecommendationsResponse(req, resp)` | Hosts call it on every response. It checks alignment, ids, ranges, `ResourceError` codes and the unsupported-type flag, signal support, duplicate groups, and the `ScorerInfo` lists (no empty entries; `model` equals `models[0]`). |
| `plugintesting.MockRecommendationScorer` | Reference scorer with fixed rules. No model or network. |
| `plugintesting.RunScorerConformance(t, impl)` | Serves `impl` over bufconn and runs seventeen structural scenarios, plus `advertised_limits` when the scorer advertises. |

## Threshold Guidance (Non-Normative)

This guidance is not part of the contract. It comes from a probe on 80 synthetic recommendations
written by an LLM and labeled by two independent blind labelers. It has not been checked against
sanitized real output, and any threshold must be re-tuned on real data and again when the model
version changes.

- In the probe, risk at or above 0.3 flagged unsafe recommendations with precision 1.00 and recall
  0.78. An auto-approve gate had precision 0.25, which is why rule 1 forbids gating on a score.
- False positive at or above 0.3 flagged "probably intentional" resources with precision 0.81 and
  recall 0.79.
- Ranking quality was good (AUC about 0.91 for risk, false positive, and worth acting) while the
  risk Brier score was 0.236, close to uninformative. Treat the numbers as ranks.
- Per-record noise averaged 0.027 and peaked at 0.07, so use a dead band of about 0.1 around a
  threshold.
- Batches of 5 to 80 recommendations gave equal quality at lower cost per record.
- The full `Recommendation` scored better than a reduced record (risk AUC 0.91 against 0.80), and
  resource id and name added nothing to those signals.
