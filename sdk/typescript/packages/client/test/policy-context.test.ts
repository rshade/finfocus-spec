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

import { create } from "@bufbuild/protobuf";
import { DurationSchema, type Any } from "@bufbuild/protobuf/wkt";
import { describe, expect, it } from "vitest";
import { PolicyEvaluationSchema, PolicyOutcome, PolicySeverity } from "../src/generated/finfocus/v1/policy_source_pb.js";
import { ScorerInfoSchema } from "../src/generated/finfocus/v1/scoring_pb.js";
import {
  POLICY_EVALUATION_TYPE_URL,
  packPolicyEvaluation,
  packedPolicyEvaluationError,
  scorerCacheHintSeconds,
  unpackPolicyEvaluation,
} from "../src/utils/policy-context.js";

describe("policy evaluation any", () => {
  it("round-trips a pass and does not validate at pack time", () => {
    const packed = packPolicyEvaluation(
      create(PolicyEvaluationSchema, {
        outcomes: [{ ruleId: "owner-tag", outcome: PolicyOutcome.PASS }],
      }),
    );
    expect(packed.typeUrl).toBe(POLICY_EVALUATION_TYPE_URL);
    expect(unpackPolicyEvaluation(packed).outcomes[0].ruleId).toBe("owner-tag");
    expect(packedPolicyEvaluationError(packed)).toBeUndefined();

    const unchecked = packPolicyEvaluation(
      create(PolicyEvaluationSchema, {
        outcomes: [{ ruleId: "hidden-rule", outcome: PolicyOutcome.FAIL, severity: PolicySeverity.UNSPECIFIED }],
      }),
    );
    const problem = packedPolicyEvaluationError(unchecked);
    expect(problem).toContain("outcomes[0].severity must be set when outcome is FAIL");
    expect(problem).not.toContain("hidden-rule");
  });

  it("rejects a different type without quoting the bytes", () => {
    const packed = { typeUrl: "type.googleapis.com/finfocus.v1.ResourceError", value: new Uint8Array([9]) } as Any;
    expect(() => unpackPolicyEvaluation(packed)).toThrow(/type_url "type.googleapis.com\/finfocus.v1.ResourceError"/);
    expect(packedPolicyEvaluationError(packed)).not.toContain("9");
    expect(() => unpackPolicyEvaluation(undefined)).toThrow(/policy evaluation is nil/);
  });

  it("returns a sanitized diagnostic for truncated bytes of the policy type", () => {
    const marker = "secret-bytes";
    const packed = {
      typeUrl: POLICY_EVALUATION_TYPE_URL,
      value: Uint8Array.from([0x0a, 0x40, ...new TextEncoder().encode(marker)]),
    } as Any;
    const diagnostic = "policy evaluation bytes are not a PolicyEvaluation";
    expect(packedPolicyEvaluationError(packed)).toBe(diagnostic);
    expect(() => unpackPolicyEvaluation(packed)).toThrow(diagnostic);
    expect(packedPolicyEvaluationError(packed)).not.toContain(marker);
  });
});

describe("scorer cache hint", () => {
  it("reads unset, zero, and positive durations", () => {
    expect(scorerCacheHintSeconds(undefined)).toBeUndefined();
    expect(scorerCacheHintSeconds(create(ScorerInfoSchema, {}))).toBeUndefined();
    expect(
      scorerCacheHintSeconds(create(ScorerInfoSchema, { validFor: create(DurationSchema, { seconds: 0n, nanos: 0 }) })),
    ).toBe(0);
    expect(
      scorerCacheHintSeconds(create(ScorerInfoSchema, { validFor: create(DurationSchema, { seconds: 3600n }) })),
    ).toBe(3600);
    expect(
      scorerCacheHintSeconds(create(ScorerInfoSchema, { validFor: create(DurationSchema, { nanos: 1 }) })),
    ).toBe(1e-9);
  });

  it("checks the seconds range", () => {
    const hint = (seconds: bigint) => create(ScorerInfoSchema, { validFor: create(DurationSchema, { seconds }) });
    expect(scorerCacheHintSeconds(hint(315576000000n))).toBe(315576000000);
    expect(() => scorerCacheHintSeconds(hint(315576000001n))).toThrow(
      /^scorer\.valid_for is not a non-negative duration$/,
    );
  });

  it("rejects fractional nanos", () => {
    const info = create(ScorerInfoSchema, { validFor: create(DurationSchema, { nanos: 0.5 }) });
    expect(() => scorerCacheHintSeconds(info)).toThrow(/^scorer\.valid_for is not a non-negative duration$/);
  });

  it("rejects a negative duration without the value", () => {
    const info = create(ScorerInfoSchema, { validFor: create(DurationSchema, { seconds: -1n }) });
    expect(() => scorerCacheHintSeconds(info)).toThrow(/^scorer\.valid_for is not a non-negative duration$/);
  });
});
