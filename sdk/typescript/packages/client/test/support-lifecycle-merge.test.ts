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

// Phase order matches the enum: a later phase has a larger rank.
const phaseRank: Record<string, number> = {
  STANDARD: 1,
  EXTENDED: 2,
  END_OF_LIFE: 3,
};

const ms = (s: string | undefined): number | undefined => (s === undefined ? undefined : Date.parse(s));

function cleared(w: MergeWindow): MergeWindow {
  const { monthly_cost: _cost, ...rest } = w;
  return rest;
}

// orderingHolds mirrors the Go rule: no start before an earlier end, no start at or before an
// earlier start, no end at or before an earlier start or end, and no window that ends at or
// before it starts.
function orderingHolds(windows: MergeWindow[]): boolean {
  let maxStart: number | undefined;
  let maxEnd: number | undefined;
  for (const w of windows) {
    const start = ms(w.start);
    const end = ms(w.end);
    if (start !== undefined && maxEnd !== undefined && start < maxEnd) return false;
    if (start !== undefined && maxStart !== undefined && start <= maxStart) return false;
    if (end !== undefined && maxStart !== undefined && end <= maxStart) return false;
    if (end !== undefined && maxEnd !== undefined && end <= maxEnd) return false;
    if (start !== undefined && end !== undefined && end <= start) return false;
    if (start !== undefined && (maxStart === undefined || start > maxStart)) maxStart = start;
    if (end !== undefined && (maxEnd === undefined || end > maxEnd)) maxEnd = end;
  }
  return true;
}

// mergeReference is the test-only form of FR-016: match windows by phase and
// occurrence, keep the plugin's phase and cost, fill only missing dates, append
// unmatched source windows with no cost, skip ambiguous phases with a warning, and
// drop a merge that breaks ordering.
function mergeReference(plugin: MergeRecord, source: MergeRecord): { phases: MergeWindow[]; warns: boolean } {
  const plugins = plugin.phases ?? [];
  const sources = source.phases ?? [];
  if (plugins.length === 0) {
    const taken = sources.map(cleared);
    return orderingHolds(taken) ? { phases: taken, warns: false } : { phases: [], warns: true };
  }

  const merged = plugins.map((w) => ({ ...w }));
  const appended: MergeWindow[] = [];
  let warns = false;
  for (const phase of Object.keys(phaseRank)) {
    const mine = merged.filter((w) => w.phase === phase);
    const theirs = sources.filter((w) => w.phase === phase);
    if (mine.length === 0) {
      appended.push(...theirs.map(cleared));
    } else if (theirs.length === 0) {
      continue;
    } else if (mine.length !== theirs.length) {
      warns = true;
    } else {
      mine.forEach((w, k) => {
        w.start ??= theirs[k].start;
        w.end ??= theirs[k].end;
      });
    }
  }

  const combined = [...merged, ...appended];
  if (!orderingHolds(combined)) {
    return { phases: plugins.map((w) => ({ ...w })), warns: true };
  }
  return { phases: combined, warns };
}

// impliedPhase reads the phase the dates imply at a time, with the same effective-end
// rule as SupportPhaseAt: an unset end on the last window is open, and on an earlier
// window it runs to the next start. One matching window is required.
function impliedPhase(windows: MergeWindow[], at: number): string | undefined {
  const matches: string[] = [];
  windows.forEach((w, i) => {
    const start = ms(w.start);
    if (start === undefined && ms(w.end) === undefined) return;
    if (start !== undefined && start > at) return;
    let end = ms(w.end);
    if (end === undefined && i < windows.length - 1) end = ms(windows[i + 1].start);
    if (end === undefined && i < windows.length - 1) return;
    if (end === undefined || end > at) matches.push(w.phase);
  });
  return matches.length === 1 ? matches[0] : undefined;
}

describe("support lifecycle merge replay (FR-016)", () => {
  for (const tc of fixture.cases) {
    it(tc.name, () => {
      const at = Date.parse(tc.at);
      const { phases, warns } = mergeReference(tc.plugin, tc.source);

      expect(phases).toEqual(tc.want.phases);
      expect(warns).toBe(tc.want.warns);

      const implied = impliedPhase(phases, at);
      const current = tc.plugin.current_phase ?? "UNSPECIFIED";
      const pastEnd =
        current !== "UNSPECIFIED" &&
        implied !== undefined &&
        (phaseRank[implied] ?? 0) > (phaseRank[current] ?? 0);
      expect(pastEnd).toBe(tc.want.past_support_end);
    });
  }
});
