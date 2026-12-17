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
import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { mergeSupportLifecycle, supportPhaseAt, SupportLifecycleSchema, SupportPhase } from "../src/index.js";

interface MergeWindow {
  phase: string;
  start?: string;
  end?: string;
  monthly_cost?: number;
}

interface MergeRecord {
  current_phase?: string;
  phases?: MergeWindow[];
}

interface MergeCase {
  name: string;
  at: string;
  plugin: MergeRecord;
  source: MergeRecord;
  want: { phases: MergeWindow[]; warns: boolean; past_support_end: boolean };
}

const fixture = JSON.parse(
  readFileSync(
    fileURLToPath(new URL("../../../../go/testing/testdata/support_lifecycle_merge_cases.json", import.meta.url)),
    "utf8",
  ),
) as { cases: MergeCase[] };

function lifecycle(record: MergeRecord) {
  return create(SupportLifecycleSchema, {
    currentPhase: SupportPhase[(record.current_phase ?? "UNSPECIFIED") as keyof typeof SupportPhase],
    phases: record.phases?.map(w => ({
      phase: SupportPhase[w.phase as keyof typeof SupportPhase],
      start: w.start ? timestampFromDate(new Date(w.start)) : undefined,
      end: w.end ? timestampFromDate(new Date(w.end)) : undefined,
      monthlyCost: w.monthly_cost,
    })),
  });
}

describe("support lifecycle merge replay (FR-016)", () => {
  for (const tc of fixture.cases) {
    it(tc.name, () => {
      const plugin = lifecycle(tc.plugin);
      const source = lifecycle(tc.source);
      const { lifecycle: merged, warns } = mergeSupportLifecycle(plugin, source);
      expect(merged).toEqual(lifecycle({ ...tc.plugin, phases: tc.want.phases }));
      expect(warns).toBe(tc.want.warns);
      expect(plugin).toEqual(lifecycle(tc.plugin));
      expect(source).toEqual(lifecycle(tc.source));
      const implied = supportPhaseAt(merged, new Date(tc.at));
      expect(merged.currentPhase !== SupportPhase.UNSPECIFIED && implied !== undefined &&
        implied > merged.currentPhase).toBe(tc.want.past_support_end);
    });
  }
});
