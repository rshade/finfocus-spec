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

// Readers for SupportLifecycle. They mirror sdk/go/pluginsdk/support_lifecycle.go and
// share its case table, sdk/go/testing/testdata/support_lifecycle_cases.json. Unknown
// answers are undefined, never zero. Dates are read at millisecond precision.

import { clone, create } from "@bufbuild/protobuf";
import { SupportLifecycleSchema } from "../generated/finfocus/v1/costsource_pb.js";
import { timestampDate, type Timestamp } from "@bufbuild/protobuf/wkt";

import { SupportPhase } from "../generated/finfocus/v1/enums_pb.js";
import type { SupportLifecycle, SupportPhaseWindow } from "../generated/finfocus/v1/costsource_pb.js";

/** The phase a window or a current phase reads as, plus the monthly cost when the window carries one. */
export interface SupportTransition {
  phase: SupportPhase;
  start: Date;
  monthlyCost?: number;
}

export interface SupportPhaseMismatchResult {
  reported: SupportPhase;
  implied: SupportPhase;
  mismatch: boolean;
}

const MAX_UNKNOWN_VALUES_TRACKED = 64;
const unknownValuesSeen = new Set<number>();

/**
 * Returns the phase of the one window whose dates contain at. It returns undefined when
 * no window contains at, or when more than one does. currentPhase is ignored: the plugin
 * reported it when it priced the response.
 */
export function supportPhaseAt(lifecycle: SupportLifecycle | undefined, at: Date): SupportPhase | undefined {
  const windows = lifecycle?.phases ?? [];
  const t = at.getTime();
  if (Number.isNaN(t)) {
    return undefined;
  }
  let found = -1;
  for (let i = 0; i < windows.length; i++) {
    if (!windowContains(windows, i, t)) {
      continue;
    }
    if (found >= 0) {
      return undefined;
    }
    found = i;
  }
  return found < 0 ? undefined : readPhase(windows[found].phase);
}

/** Returns the first window, in list order, that starts after at, or undefined when none has a start after it. */
export function nextSupportTransition(
  lifecycle: SupportLifecycle | undefined,
  at: Date,
): SupportTransition | undefined {
  const t = at.getTime();
  if (Number.isNaN(t)) {
    return undefined;
  }
  for (const window of lifecycle?.phases ?? []) {
    const start = window.start;
    if (!start || timestampDate(start).getTime() <= t) {
      continue;
    }
    return {
      phase: readPhase(window.phase),
      start: timestampDate(start),
      monthlyCost: window.monthlyCost,
    };
  }
  return undefined;
}

/**
 * Returns the seconds from at until the first END_OF_LIFE window starts, zero once that
 * start has passed, or undefined when there is no such window or it has no start.
 */
export function timeToEndOfLife(lifecycle: SupportLifecycle | undefined, at: Date): number | undefined {
  if (Number.isNaN(at.getTime())) {
    return undefined;
  }
  for (const window of lifecycle?.phases ?? []) {
    if (window.phase !== SupportPhase.END_OF_LIFE) {
      continue;
    }
    const start = startMillis(window);
    if (start === undefined) {
      return undefined;
    }
    return Math.max(0, start - at.getTime()) / 1000;
  }
  return undefined;
}

/**
 * Compares the reported phase with the phase the dates imply at at. implied is UNSPECIFIED
 * when the dates settle no phase, and an UNSPECIFIED reported phase is never a mismatch.
 * A later implied phase means the response may be past support end.
 */
export function supportPhaseMismatch(
  lifecycle: SupportLifecycle | undefined,
  at: Date,
): SupportPhaseMismatchResult {
  const reported = readPhase(lifecycle?.currentPhase ?? SupportPhase.UNSPECIFIED);
  const implied = supportPhaseAt(lifecycle, at);
  if (implied === undefined || implied === SupportPhase.UNSPECIFIED) {
    return { reported, implied: SupportPhase.UNSPECIFIED, mismatch: false };
  }
  const mismatch = reported !== SupportPhase.UNSPECIFIED && reported !== implied;
  return { reported, implied, mismatch };
}

function windowContains(windows: SupportPhaseWindow[], index: number, t: number): boolean {
  const window = windows[index];
  const start = startMillis(window);
  if (start === undefined && endMillis(window) === undefined) {
    return false;
  }
  if (start !== undefined && t < start) {
    return false;
  }
  const effective = effectiveEnd(windows, index);
  if (effective === undefined) {
    return false;
  }
  return effective === Infinity || t < effective;
}

/**
 * Applies the end rule. An explicit end wins. An unset end on the last window is open-ended
 * (Infinity). An unset end on an earlier window runs to the next window's start when that is
 * set, and is otherwise undefined (unknown).
 */
function effectiveEnd(windows: SupportPhaseWindow[], index: number): number | undefined {
  const end = endMillis(windows[index]);
  if (end !== undefined) {
    return end;
  }
  if (index === windows.length - 1) {
    return Infinity;
  }
  return startMillis(windows[index + 1]);
}

function startMillis(window: SupportPhaseWindow | undefined): number | undefined {
  return window?.start ? timestampDate(window.start).getTime() : undefined;
}

function endMillis(window: SupportPhaseWindow | undefined): number | undefined {
  return window?.end ? timestampDate(window.end).getTime() : undefined;
}

const KNOWN_PHASES: ReadonlySet<number> = new Set<number>([
  SupportPhase.UNSPECIFIED,
  SupportPhase.STANDARD,
  SupportPhase.EXTENDED,
  SupportPhase.END_OF_LIFE,
]);

function readPhase(phase: number): SupportPhase {
  if (KNOWN_PHASES.has(phase)) {
    return phase as SupportPhase;
  }
  warnUnknownPhase(phase);
  return SupportPhase.UNSPECIFIED;
}

function warnUnknownPhase(raw: number): void {
  if (unknownValuesSeen.size >= MAX_UNKNOWN_VALUES_TRACKED || unknownValuesSeen.has(raw)) {
    return;
  }
  unknownValuesSeen.add(raw);
  console.warn(`Unknown support phase ${raw}, treating as UNSPECIFIED`);
  if (unknownValuesSeen.size === MAX_UNKNOWN_VALUES_TRACKED) {
    console.warn(
      `Too many unknown support phase values (limit ${MAX_UNKNOWN_VALUES_TRACKED}), no longer warning about new values`,
    );
  }
}

/** @internal Forgets the warned values. For tests only; not exported from the package index. */
export function resetUnknownSupportPhaseWarnings(): void {
  unknownValuesSeen.clear();
}

/** Fill missing dates by phase and occurrence, keeping plugin prices and metadata.
 * Ambiguous counts skip that phase. Invalid ordering discards the entire merge.
 */
export function mergeSupportLifecycle(
  plugin: SupportLifecycle | undefined,
  source: SupportLifecycle | undefined,
): { lifecycle: SupportLifecycle; warns: boolean } {
  const copyPlugin = () => plugin ? clone(SupportLifecycleSchema, plugin) : create(SupportLifecycleSchema);
  const lifecycle = copyPlugin();
  const windows = source ? clone(SupportLifecycleSchema, source).phases : [];
  let warns = false;
  if (!lifecycle.phases.length) {
    for (const w of windows) w.monthlyCost = undefined;
    lifecycle.phases = windows;
  } else {
    for (const phase of [SupportPhase.STANDARD, SupportPhase.EXTENDED, SupportPhase.END_OF_LIFE]) {
      const mine = lifecycle.phases.filter(w => w.phase === phase);
      const theirs = windows.filter(w => w.phase === phase);
      if (!mine.length) {
        for (const w of theirs) {
          w.monthlyCost = undefined;
          lifecycle.phases.push(w);
        }
      } else if (theirs.length && mine.length !== theirs.length) {
        warns = true;
      } else if (theirs.length) {
        mine.forEach((w, i) => {
          w.start ??= theirs[i].start;
          w.end ??= theirs[i].end;
        });
      }
    }
  }
  if ((!lifecycle.product && !lifecycle.currentPhase && !lifecycle.phases.length) ||
      !orderedWindows(lifecycle.phases)) {
    return { lifecycle: copyPlugin(), warns: true };
  }
  return { lifecycle, warns };
}

// Compare protobuf timestamps directly so a sub-millisecond overlap also rolls back.
function orderedWindows(windows: SupportPhaseWindow[]): boolean {
  if (windows.length > 16) return false;
  let lastStart: Timestamp | undefined;
  let lastEnd: Timestamp | undefined;
  for (const { start, end } of windows) {
    if (start) {
      if (lastEnd && compareTime(start, lastEnd) < 0) return false;
      if (lastStart && compareTime(start, lastStart) <= 0) return false;
      lastStart = start;
    }
    if (end) {
      if (lastStart && compareTime(end, lastStart) <= 0) return false;
      if (lastEnd && compareTime(end, lastEnd) <= 0) return false;
      lastEnd = end;
    }
  }
  return true;
}

function compareTime(a: Timestamp, b: Timestamp): number {
  if (a.seconds === b.seconds) return a.nanos - b.nanos;
  return a.seconds < b.seconds ? -1 : 1;
}
