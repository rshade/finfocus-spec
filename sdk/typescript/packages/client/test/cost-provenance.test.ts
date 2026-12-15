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

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { create } from '@bufbuild/protobuf';
import {
  ActualCostResultSchema,
  ImpactMetricSchema,
  CostProvenance,
} from '../src/generated/finfocus/v1/costsource_pb.js';
import {
  actualCostProvenance,
  impactMetricProvenance,
  isImpactOnly,
  isValidCostProvenance,
  resetUnknownCostProvenanceWarnings,
} from '../src/utils/cost-provenance.js';

describe('isValidCostProvenance', () => {
  it.each([
    [CostProvenance.UNSPECIFIED, true],
    [CostProvenance.BILLED, true],
    [CostProvenance.ESTIMATED, true],
    [3 as CostProvenance, false],
    [-1 as CostProvenance, false],
  ])('%s is %s', (value, want) => {
    expect(isValidCostProvenance(value)).toBe(want);
  });
});

describe('actualCostProvenance', () => {
  let warn: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    resetUnknownCostProvenanceWarnings();
    warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
  });

  afterEach(() => {
    warn.mockRestore();
    resetUnknownCostProvenanceWarnings();
  });

  it('reads a missing result as UNSPECIFIED', () => {
    expect(actualCostProvenance(undefined)).toBe(CostProvenance.UNSPECIFIED);
    expect(warn).not.toHaveBeenCalled();
  });

  it.each([CostProvenance.UNSPECIFIED, CostProvenance.BILLED, CostProvenance.ESTIMATED])(
    'returns the defined value %s unchanged',
    (provenance) => {
      const result = create(ActualCostResultSchema, { cost: 1, source: 'custom', provenance });
      expect(actualCostProvenance(result)).toBe(provenance);
      expect(warn).not.toHaveBeenCalled();
    },
  );

  it('reads an unknown value as UNSPECIFIED and warns once per value', () => {
    const unknown = create(ActualCostResultSchema, { provenance: 7 as CostProvenance });
    expect(actualCostProvenance(unknown)).toBe(CostProvenance.UNSPECIFIED);
    expect(actualCostProvenance(unknown)).toBe(CostProvenance.UNSPECIFIED);
    expect(warn).toHaveBeenCalledTimes(1);
    expect(String(warn.mock.calls[0][0])).toContain('7');

    actualCostProvenance(create(ActualCostResultSchema, { provenance: 8 as CostProvenance }));
    expect(warn).toHaveBeenCalledTimes(2);
  });

  it('stops warning after 64 distinct unknown values', () => {
    for (let raw = 100; raw < 100 + 65; raw++) {
      actualCostProvenance(create(ActualCostResultSchema, { provenance: raw as CostProvenance }));
    }
    const messages = warn.mock.calls.map((call) => String(call[0]));
    expect(messages.filter((m) => m.startsWith('Unknown actual cost provenance'))).toHaveLength(64);
    expect(messages.filter((m) => m.startsWith('Too many unknown actual cost provenance'))).toHaveLength(1);
  });
});

it('distinguishes unreported money from a reported zero', () => {
  expect(isImpactOnly(undefined)).toBe(false);
  expect(isImpactOnly(create(ActualCostResultSchema))).toBe(false);
  expect(isImpactOnly(create(ActualCostResultSchema, { costNotReported: true }))).toBe(true);
  expect(impactMetricProvenance(undefined)).toBe(CostProvenance.UNSPECIFIED);
  const metric = create(ImpactMetricSchema, { provenance: CostProvenance.BILLED });
  expect(impactMetricProvenance(metric)).toBe(CostProvenance.BILLED);
  metric.provenance = 99 as CostProvenance;
  expect(impactMetricProvenance(metric)).toBe(CostProvenance.UNSPECIFIED);
});
