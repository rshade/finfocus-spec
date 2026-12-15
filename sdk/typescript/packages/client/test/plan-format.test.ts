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

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { SourceFormat } from "../src/generated/finfocus/v1/enums_pb.js";
import { ParseAction } from "../src/generated/finfocus/v1/parse_pb.js";
import {
  MAX_CLOUDFORMATION_LOGICAL_ID_BYTES,
  MAX_PLAN_ADDRESS_BYTES,
  PLAN_FORMAT_CLOUDFORMATION_CHANGESET,
  PLAN_FORMAT_OPENTOFU_PLAN,
  PLAN_FORMAT_TERRAFORM_PLAN,
  isCanonicalPlanFormat,
  mapPlanChange,
  sourceFormatForPlan,
  validPlanSourceId,
  validatePlanResources,
} from "../src/utils/plan-format.js";

interface MappingCase {
  format: string;
  tokens: string[];
  action?: string;
  error?: string;
}

interface SourceIdCase {
  format: string;
  id: string;
  valid: boolean;
}

interface RegressionCase {
  format: string;
  action?: number | null;
  sourceId: string;
  error: string;
}

interface PlanTable {
  limits: { planAddressBytes: number; cloudformationLogicalIdBytes: number };
  mappings: MappingCase[];
  sourceIds: SourceIdCase[];
  regressions: RegressionCase[];
}

const tablePath = fileURLToPath(
  new URL("../../../../go/testing/testdata/plan_format_cases.json", import.meta.url),
);
const table = JSON.parse(readFileSync(tablePath, "utf8")) as PlanTable;

const actions: Record<string, ParseAction> = {
  CREATE: ParseAction.CREATE,
  UPDATE: ParseAction.UPDATE,
  DELETE: ParseAction.DELETE,
  REPLACE: ParseAction.REPLACE,
  NO_CHANGE: ParseAction.NO_CHANGE,
};

describe("plan format case table", () => {
  it("pins the shared byte limits", () => {
    expect(table.mappings.length).toBeGreaterThanOrEqual(20);
    expect(table.sourceIds.length).toBeGreaterThanOrEqual(20);
    expect(table.regressions.length).toBeGreaterThanOrEqual(2);
    expect(table.regressions).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ action: 99, error: "unknown" }),
        expect.objectContaining({ sourceId: "", error: "unset" }),
      ]),
    );
    expect(MAX_PLAN_ADDRESS_BYTES).toBe(table.limits.planAddressBytes);
    expect(MAX_CLOUDFORMATION_LOGICAL_ID_BYTES).toBe(table.limits.cloudformationLogicalIdBytes);
  });

  it.each(table.mappings)("$format $tokens -> $action $error", (row) => {
    if (row.error === "unmapped") {
      expect(() => mapPlanChange(row.format, row.tokens)).toThrow(/unmapped plan action/);
      return;
    }
    if (row.error === "format") {
      expect(() => mapPlanChange(row.format, row.tokens)).toThrow(/invalid plan format/);
      return;
    }
    expect(mapPlanChange(row.format, row.tokens)).toBe(actions[row.action ?? ""]);
  });

  it.each(table.sourceIds)("$format $id is $valid", (row) => {
    expect(validPlanSourceId(row.format, row.id)).toBe(row.valid);
  });
});

describe("plan format vocabulary", () => {
  it("maps plan names onto the existing source-format vocabulary", () => {
    expect(sourceFormatForPlan(PLAN_FORMAT_TERRAFORM_PLAN)).toBe(SourceFormat.TERRAFORM);
    expect(sourceFormatForPlan(PLAN_FORMAT_OPENTOFU_PLAN)).toBe(SourceFormat.TERRAFORM);
    expect(sourceFormatForPlan(PLAN_FORMAT_CLOUDFORMATION_CHANGESET)).toBe(SourceFormat.CLOUDFORMATION);
    expect(sourceFormatForPlan("cfn")).toBeUndefined();
    expect(isCanonicalPlanFormat("cloudformation")).toBe(false);
  });
});

describe("validatePlanResources", () => {
  it("accepts a declared template that leaves action unset", () => {
    expect(() => validatePlanResources("cfn", [{ sourceId: "WebServer" }])).not.toThrow();
  });

  it("rejects an unset plan action before a bad identity", () => {
    expect(() => validatePlanResources(PLAN_FORMAT_TERRAFORM_PLAN, [{ sourceId: "Item" }])).toThrow(
      /plan action required/,
    );
  });

  it("rejects a plan identity from the other family", () => {
    expect(() =>
      validatePlanResources(PLAN_FORMAT_CLOUDFORMATION_CHANGESET, [
        { sourceId: "aws_instance.web", action: ParseAction.CREATE },
      ]),
    ).toThrow(/invalid plan source id/);
  });

  it("accepts replace on an OpenTofu address and an empty change set", () => {
    expect(() =>
      validatePlanResources(PLAN_FORMAT_OPENTOFU_PLAN, [
        { sourceId: "module.vpc.aws_subnet.public[0]", action: ParseAction.REPLACE },
      ]),
    ).not.toThrow();
    expect(() => validatePlanResources(PLAN_FORMAT_TERRAFORM_PLAN, [])).not.toThrow();
  });

  it("leaves an unknown action on a non-plan format unchecked", () => {
    expect(() =>
      validatePlanResources("cfn", [{ sourceId: "", action: 99 as ParseAction }]),
    ).not.toThrow();
  });

  it.each(table.regressions)("$format action $action id $sourceId reports $error", (row) => {
    const resource: { sourceId: string; action?: ParseAction } = { sourceId: row.sourceId };
    if (typeof row.action === "number") {
      resource.action = row.action as ParseAction;
    }
    let thrown: unknown;
    try {
      validatePlanResources(row.format, [resource]);
    } catch (err) {
      thrown = err;
    }
    expect(thrown).toBeInstanceOf(Error);
    const message = thrown instanceof Error ? thrown.message : "";
    expect(message).not.toMatch(/invalid plan source id/);
    expect(message).not.toMatch(/source_id is empty/);
    if (row.error === "unknown") {
      expect(message).toMatch(/is not a known action/);
      expect(message).not.toMatch(/plan action required/);
      return;
    }
    expect(row.error).toBe("unset");
    expect(message).toMatch(/plan action required/);
    expect(message).not.toMatch(/is not a known action/);
  });
});
