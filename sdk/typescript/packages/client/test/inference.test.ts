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

import { create, fromBinary, toBinary } from "@bufbuild/protobuf";
import { expect, it } from "vitest";
import {
  AllocationRowSchema, UsageRowSchema, extractInferenceAttributes, isValidUsageMeasurement,
  isValidAllocationCost, METRIC_GPU_USAGE, UNIT_GPU, METRIC_TOKENS_INPUT, UNIT_TOKENS,
} from "../src/index.js";

it("round-trips component costs and checks mirrors, totals and legacy rows", () => {
  const row = create(AllocationRowSchema, {
    subject: { kind: "workload" }, cpuCost: 1, totalCost: 4, costComponents: { cpu: 1, gpu: 2, tokens: 1 },
  });
  expect(fromBinary(AllocationRowSchema, toBinary(AllocationRowSchema, row))).toEqual(row);
  expect(isValidAllocationCost(row)).toBe(true);
  expect(isValidAllocationCost({ ...row, cpuCost: 0 })).toBe(false);
  for (const gpu of [-1, NaN, Infinity, 3]) {
    expect(isValidAllocationCost({ ...row, costComponents: { gpu } })).toBe(false);
  }
  row.costComponents = {};
  expect(isValidAllocationCost(row)).toBe(false);
  row.subject.kind = "__cluster__";
  expect(isValidAllocationCost(row)).toBe(true);
  row.costComponents = { tokens: 3 };
  expect(isValidAllocationCost(row)).toBe(false);
});

it("accepts fractional GPUs and open metrics with units", () => {
  const row = create(UsageRowSchema, { metric: METRIC_GPU_USAGE, amount: 0.5, unit: UNIT_GPU });
  expect(isValidUsageMeasurement(row)).toBe(true);
  expect(isValidUsageMeasurement({ ...row, metric: METRIC_TOKENS_INPUT, unit: UNIT_TOKENS })).toBe(true);
  expect(isValidUsageMeasurement({ ...row, metric: "gen_ai.calls", unit: "calls" })).toBe(true);
  expect(isValidUsageMeasurement({ ...row, unit: " " })).toBe(false);
  expect(isValidUsageMeasurement({ ...row, amount: NaN })).toBe(false);
});

it("reads only literal inference attributes and preserves zero", () => {
  expect(extractInferenceAttributes({
    "gen_ai.request.model": "demo", "gen_ai.system": "local", gpu_type: "A100", gpu_count: 0.5, extra: "skip",
  })).toEqual({ model: "demo", system: "local", gpuType: "A100", gpuCount: 0.5 });
  expect(extractInferenceAttributes({ gpu_count: 0 }).gpuCount).toBe(0);
  expect(extractInferenceAttributes({ gpu_count: -1 }).gpuCount).toBeUndefined();
  expect(extractInferenceAttributes(undefined).gpuCount).toBeUndefined();
});
