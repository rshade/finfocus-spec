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

// Scoring-context policy attachments and the scorer cache hint.
// PolicyEvaluation stays in policy_source.proto, which already imports
// costsource.proto, so ResourceRecommendationInfo.policyEvaluation is an Any
// limited to this type. These helpers are the only pack and unpack path.

import { anyPack, anyUnpack, type Any, type Duration } from "@bufbuild/protobuf/wkt";
import {
  PolicyEvaluationSchema,
  PolicyOutcome,
  PolicySeverity,
  type PolicyEvaluation,
  type PolicyRuleOutcome,
} from "../generated/finfocus/v1/policy_source_pb.js";
import type { ScorerInfo } from "../generated/finfocus/v1/scoring_pb.js";

/** The only type URL a scoring-context policy attachment may carry. */
export const POLICY_EVALUATION_TYPE_URL = "type.googleapis.com/finfocus.v1.PolicyEvaluation";

const MAX_DURATION_SECONDS = 315_576_000_000;
const NANOS_PER_SECOND = 1_000_000_000;
const notPolicyEvaluationBytes = "policy evaluation bytes are not a PolicyEvaluation";

type ReadPolicyEvaluation =
  | { ok: true; evaluation: PolicyEvaluation }
  | { ok: false; problem: string };

/** Packs evaluation without checking its outcomes. */
export function packPolicyEvaluation(evaluation: PolicyEvaluation): Any {
  return anyPack(PolicyEvaluationSchema, evaluation);
}

/**
 * Returns the packed PolicyEvaluation. A missing Any, any other type URL, or
 * bytes that are not that message throw. Truncated wire bytes throw this same
 * sanitized message. The error names the type URL and never includes the
 * serialized bytes.
 */
export function unpackPolicyEvaluation(packed: Any | undefined): PolicyEvaluation {
  const decoded = readPackedPolicyEvaluation(packed);
  if (!decoded.ok) {
    throw new Error(decoded.problem);
  }
  return decoded.evaluation;
}

/**
 * Reports why packed is not a valid PolicyEvaluation, or undefined when it is.
 * Unset is a problem here. Callers that treat unset as unknown skip this.
 * Truncated wire bytes are a returned diagnostic, not a throw. The text does
 * not quote rule ids or serialized bytes.
 */
export function packedPolicyEvaluationError(packed: Any | undefined): string | undefined {
  const decoded = readPackedPolicyEvaluation(packed);
  if (!decoded.ok) {
    return decoded.problem;
  }
  return policyEvaluationProblem(decoded.evaluation);
}

/**
 * Reads ScorerInfo.validFor in seconds. undefined means the host keeps its own
 * maximum age. 0 is a present zero duration and means do not reuse the response.
 * A positive sub-second hint is a fraction, so it does not read as zero.
 * A negative duration, or one duration validation rejects, throws. The message
 * does not include the value.
 */
export function scorerCacheHintSeconds(info: ScorerInfo | undefined): number | undefined {
  const hint = info?.validFor;
  if (hint === undefined) {
    return undefined;
  }
  if (!isNonNegativeDuration(hint)) {
    throw new Error("scorer.valid_for is not a non-negative duration");
  }
  return Number(hint.seconds) + hint.nanos / NANOS_PER_SECOND;
}

function readPackedPolicyEvaluation(packed: Any | undefined): ReadPolicyEvaluation {
  if (packed === undefined) {
    return { ok: false, problem: "policy evaluation is nil" };
  }
  if (packed.typeUrl !== POLICY_EVALUATION_TYPE_URL) {
    return {
      ok: false,
      problem: `type_url ${JSON.stringify(packed.typeUrl)} is not ${POLICY_EVALUATION_TYPE_URL}`,
    };
  }
  try {
    const evaluation = anyUnpack(packed, PolicyEvaluationSchema);
    if (evaluation === undefined) {
      return { ok: false, problem: notPolicyEvaluationBytes };
    }
    return { ok: true, evaluation };
  } catch {
    // anyUnpack throws on truncated wire bytes, and that error can quote them.
    return { ok: false, problem: notPolicyEvaluationBytes };
  }
}

function policyEvaluationProblem(evaluation: PolicyEvaluation): string | undefined {
  const firstSeen = new Map<string, number>();
  for (let i = 0; i < evaluation.outcomes.length; i++) {
    const problem = outcomeProblem(evaluation.outcomes[i]);
    if (problem !== undefined) {
      return `invalid policy evaluation: outcomes[${i}]${problem}`;
    }
    const ruleID = evaluation.outcomes[i].ruleId;
    const earlier = firstSeen.get(ruleID);
    if (earlier !== undefined) {
      return `invalid policy evaluation: outcomes[${i}].rule_id repeats outcomes[${earlier}]`;
    }
    firstSeen.set(ruleID, i);
  }
  return undefined;
}

function outcomeProblem(outcome: PolicyRuleOutcome | undefined): string | undefined {
  if (outcome === undefined) {
    return " is nil";
  }
  if (outcome.ruleId === "") {
    return ".rule_id must not be empty";
  }
  if (outcome.outcome < PolicyOutcome.PASS || outcome.outcome > PolicyOutcome.NOT_APPLICABLE) {
    return ".outcome must be PASS, FAIL, or NOT_APPLICABLE";
  }
  if (outcome.severity < PolicySeverity.UNSPECIFIED || outcome.severity > PolicySeverity.MANDATORY) {
    return ".severity is not a defined value";
  }
  if (outcome.outcome === PolicyOutcome.FAIL && outcome.severity === PolicySeverity.UNSPECIFIED) {
    return ".severity must be set when outcome is FAIL";
  }
  return undefined;
}

function isNonNegativeDuration(hint: Duration): boolean {
  // int64 may be a bigint or, under BUF_BIGINT_DISABLE, a decimal string. Number keeps every
  // value inside the bound exact, and any value past it stays past it.
  const seconds = Number(hint.seconds);
  const nanos = hint.nanos;
  if (!Number.isInteger(nanos)) {
    return false;
  }
  if (seconds < -MAX_DURATION_SECONDS || seconds > MAX_DURATION_SECONDS) {
    return false;
  }
  if (nanos <= -NANOS_PER_SECOND || nanos >= NANOS_PER_SECOND) {
    return false;
  }
  if ((seconds < 0 && nanos > 0) || (seconds > 0 && nanos < 0)) {
    return false;
  }
  return seconds >= 0 && nanos >= 0;
}
