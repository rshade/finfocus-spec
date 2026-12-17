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

// protobuf-es reads BUF_BIGINT_DISABLE once, when it loads, so this file sets it before
// importing anything that loads protobuf-es. Vitest runs each test file in its own process.
import { describe, expect, it } from "vitest";

process.env.BUF_BIGINT_DISABLE = "1";
const { create, protoInt64 } = await import("@bufbuild/protobuf");
const { DurationSchema } = await import("@bufbuild/protobuf/wkt");
const { ScorerInfoSchema } = await import("../src/generated/finfocus/v1/scoring_pb.js");
const { scorerCacheHintSeconds } = await import("../src/utils/policy-context.js");

describe("scorer cache hint with string int64", () => {
  const hint = (seconds: string) =>
    create(ScorerInfoSchema, { validFor: create(DurationSchema, { seconds: protoInt64.parse(seconds) }) });

  it("runs with int64 stored as decimal strings", () => {
    expect(protoInt64.supported).toBe(false);
    expect(typeof protoInt64.parse("5")).toBe("string");
  });

  it("checks the seconds range numerically", () => {
    expect(scorerCacheHintSeconds(hint("5"))).toBe(5);
    expect(scorerCacheHintSeconds(hint("315576000000"))).toBe(315576000000);
    expect(() => scorerCacheHintSeconds(hint("315576000001"))).toThrow(/^scorer\.valid_for is not a non-negative duration$/);
    expect(() => scorerCacheHintSeconds(hint("2000000000000"))).toThrow(/^scorer\.valid_for is not a non-negative duration$/);
    expect(() => scorerCacheHintSeconds(hint("-1"))).toThrow(/^scorer\.valid_for is not a non-negative duration$/);
  });
});
