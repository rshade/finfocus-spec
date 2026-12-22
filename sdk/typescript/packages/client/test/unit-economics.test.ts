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
import { it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { newUnitCost, newSciMetric, validateUnitEconomics, ScopedCostRowSchema } from "../src/index.js";

it("preserves a source ratio and a zero intensity", () => {
  const row = create(ScopedCostRowSchema, {
    billingCurrency: "USD",
    unitCosts: [newUnitCost(0.000012, "USD", "turn", "completed inference turn")],
    sciMetrics: [newSciMetric(0, "turn", "completed inference turn")],
  });
  validateUnitEconomics(row);
  expect(row.unitCosts[0].value).toBe(0.000012);
  expect(row.sciMetrics[0].value).toBe(0);
  row.sciMetrics[0].impactUnit = "kgCO2e";
  expect(() => validateUnitEconomics(row)).toThrow(/gCO2e/);
});

it("rejects invalid amounts, descriptions and currency mismatches", () => {
  for (const cost of [
    newUnitCost(-1, "USD", "request", "request"),
    newUnitCost(Infinity, "USD", "request", "request"),
    newUnitCost(1, "USD", "request", " "),
    newUnitCost(1, "EUR", "request", "request"),
  ]) {
    const row = create(ScopedCostRowSchema, { billingCurrency: "USD", unitCosts: [cost] });
    expect(() => validateUnitEconomics(row)).toThrow(RangeError);
  }
});
