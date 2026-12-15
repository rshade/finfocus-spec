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

// Readers for ActualCostResult.provenance. They mirror
// sdk/go/pluginsdk/cost_provenance.go: defined values are returned unchanged,
// and a missing result or a value this client does not know reads as
// UNSPECIFIED, which hosts rank between BILLED and ESTIMATED.

import { CostProvenance, type ActualCostResult, type ImpactMetric } from "../generated/finfocus/v1/costsource_pb.js";

const MAX_UNKNOWN_VALUES_TRACKED = 64;

const unknownValuesSeen = new Set<number>();

/** Reports whether p is UNSPECIFIED, BILLED, or ESTIMATED. */
export function isValidCostProvenance(p: CostProvenance): boolean {
  return (
    p === CostProvenance.UNSPECIFIED ||
    p === CostProvenance.BILLED ||
    p === CostProvenance.ESTIMATED
  );
}

/**
 * Returns a result's provenance for host ranking. undefined and values this
 * client does not know return CostProvenance.UNSPECIFIED; each distinct unknown
 * value is warned about once (console.warn), up to 64 values.
 *
 * Hosts rank BILLED, then UNSPECIFIED, then ESTIMATED, and break ties within a
 * rank by plugin priority.
 */
export function actualCostProvenance(result: ActualCostResult | undefined): CostProvenance {
  const provenance = result?.provenance ?? CostProvenance.UNSPECIFIED;
  if (isValidCostProvenance(provenance)) {
    return provenance;
  }
  warnUnknownCostProvenance(provenance);
  return CostProvenance.UNSPECIFIED;
}

function warnUnknownCostProvenance(raw: number): void {
  if (unknownValuesSeen.size >= MAX_UNKNOWN_VALUES_TRACKED || unknownValuesSeen.has(raw)) {
    return;
  }
  unknownValuesSeen.add(raw);
  console.warn(`Unknown actual cost provenance ${raw}, treating as UNSPECIFIED`);
  if (unknownValuesSeen.size === MAX_UNKNOWN_VALUES_TRACKED) {
    console.warn(
      `Too many unknown actual cost provenance values (limit ${MAX_UNKNOWN_VALUES_TRACKED}), no longer warning about new values`,
    );
  }
}

/** @internal Forgets the warned values. For tests only; not exported from the package index. */
export function resetUnknownCostProvenanceWarnings(): void {
  unknownValuesSeen.clear();
}

/** Hosts exclude marked rows from monetary totals. */
export function isImpactOnly(result: ActualCostResult | undefined): boolean {
  return result?.costNotReported ?? false;
}

/** Read the metric's origin independently of the monetary provenance. */
export function impactMetricProvenance(metric: ImpactMetric | undefined): CostProvenance {
  const p = metric?.provenance ?? CostProvenance.UNSPECIFIED;
  return isValidCostProvenance(p) ? p : CostProvenance.UNSPECIFIED;
}
