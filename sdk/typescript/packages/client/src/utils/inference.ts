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

import type { AllocationRow } from "../generated/finfocus/v1/allocation_pb.js";
import type { ResourceDescriptor } from "../generated/finfocus/v1/costsource_pb.js";
import type { UsageRow } from "../generated/finfocus/v1/usage_pb.js";
import { KIND_CLUSTER } from "./usage-subjects.js";

function nonNegative(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value) && value >= 0;
}

/** Read literal top-level attributes. A missing or invalid count stays undefined. */
export function extractInferenceAttributes(attrs: ResourceDescriptor["attributes"]) {
  const model = attrs?.["gen_ai.request.model"];
  const system = attrs?.["gen_ai.system"];
  const gpuType = attrs?.gpu_type;
  const gpuCount = attrs?.gpu_count;
  return {
    model: typeof model === "string" ? model : undefined,
    system: typeof system === "string" ? system : undefined,
    gpuType: typeof gpuType === "string" ? gpuType : undefined,
    gpuCount: nonNegative(gpuCount) ? gpuCount : undefined,
  };
}

/** Check the measurement only. Subject and response-level checks are separate. */
export function isValidUsageMeasurement(row: UsageRow): boolean {
  return row.metric.trim() !== "" && row.unit.trim() !== "" && nonNegative(row.amount);
}

/** Check one row's costs independently of response-wide conservation and currency. */
export function isValidAllocationCost(row: AllocationRow): boolean {
  const { cpuCost, memCost, totalCost, costComponents } = row;
  if (![cpuCost, memCost, totalCost].every(nonNegative)) return false;
  const keys = Object.keys(costComponents).sort();
  let sum = 0;
  if (keys.length === 0) {
    if (row.subject.kind === KIND_CLUSTER) return true;
    sum = cpuCost + memCost;
  } else {
    for (const key of keys) {
      const value = costComponents[key];
      if (!nonNegative(value)) return false;
      if (key === "cpu" && value !== cpuCost) return false;
      if (key === "mem" && value !== memCost) return false;
      sum += value;
    }
  }
  return Math.abs(totalCost - sum) <= Math.max(1e-9, 1e-6 * totalCost);
}
