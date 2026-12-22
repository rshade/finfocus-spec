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
import {
  UnitCostSchema, SciMetricSchema, type UnitCost, type SciMetric, type ScopedCostRow,
} from "../generated/finfocus/v1/scoped_cost_pb.js";

/** Carry the upstream value without currency conversion or rounding. */
export function newUnitCost(value: number, currency: string, functionalUnit: string, description: string): UnitCost {
  return create(UnitCostSchema, { value, currency, functionalUnit, description });
}

/** The upstream value is expressed in grams of CO2e per functional unit. */
export function newSciMetric(value: number, functionalUnit: string, description: string): SciMetric {
  return create(SciMetricSchema, { value, impactUnit: "gCO2e", functionalUnit, description });
}

function checkMeasure(m: UnitCost | SciMetric): void {
  if (!Number.isFinite(m.value) || m.value < 0 || !m.functionalUnit.trim() || !m.description.trim()) {
    throw new RangeError("Expected a finite nonnegative value, functional unit and description");
  }
}

/** Check optional measures and consistency with the parent row. Throws on invalid input. */
export function validateUnitEconomics(row: ScopedCostRow): void {
  for (const cost of row.unitCosts) {
    checkMeasure(cost);
    if (!cost.currency || cost.currency !== row.billingCurrency) {
      throw new RangeError("Unit cost currency must match billingCurrency");
    }
  }
  for (const metric of row.sciMetrics) {
    checkMeasure(metric);
    if (metric.impactUnit !== "gCO2e") throw new RangeError("SCI requires gCO2e");
  }
}
