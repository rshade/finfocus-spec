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

import { describe, expect, it } from 'vitest';
import { create, protoInt64 } from '@bufbuild/protobuf';
import { DurationSchema, TimestampSchema, timestampFromDate, type Timestamp } from '@bufbuild/protobuf/wkt';
import {
  ActualCostResultSchema,
  BilledCoverageSchema,
  CostProvenance,
  GetActualCostResponseSchema,
  ImpactMetricSchema,
  type ActualCostResult,
  type BilledCoverage,
  type GetActualCostResponse,
} from '../src/generated/finfocus/v1/costsource_pb.js';
import { ValidationError } from '../src/errors/validation-error.js';
import {
  keepableBilledDays,
  shouldReplaceActualCost,
  validateBilledCoverage,
  validateBilledCoveragePages,
} from '../src/utils/billed-coverage.js';

const { BILLED, ESTIMATED, UNSPECIFIED } = CostProvenance;

/** The UTC midnight that starts the given day of March 2026, plus some hours. */
const at = (day: number, hour = 0): Timestamp => timestampFromDate(new Date(Date.UTC(2026, 2, day, hour)));

const coverage = (start: number, end: number, settledBefore: number): BilledCoverage =>
  create(BilledCoverageSchema, { start: at(start), end: at(end), settledBefore: at(settledBefore) });

const row = (timestamp: Timestamp | undefined, provenance: CostProvenance): ActualCostResult =>
  create(ActualCostResultSchema, { timestamp, provenance, cost: 1, source: 'custom' });

const impactOnly = (day: number, provenance: CostProvenance): ActualCostResult =>
  create(ActualCostResultSchema, {
    timestamp: at(day), provenance, source: 'custom', costNotReported: true,
    impactMetrics: [create(ImpactMetricSchema)],
  });

const answer = (
  billedCoverage: BilledCoverage | undefined,
  results: ActualCostResult[] = [],
  nextPageToken = '',
  totalCount = 0,
): GetActualCostResponse =>
  create(GetActualCostResponseSchema, { billedCoverage, results, nextPageToken, totalCount });

/** Returns the field of the ValidationError that fn throws, or undefined when it passes. */
function failure(fn: () => void): { field?: string; message: string } | undefined {
  try {
    fn();
    return undefined;
  } catch (err) {
    expect(err).toBeInstanceOf(ValidationError);
    return err as ValidationError;
  }
}

describe('validateBilledCoverage', () => {
  it.each<[string, GetActualCostResponse]>([
    ['no coverage', answer(undefined, [row(at(1, 12), BILLED), row(at(1), ESTIMATED)])],
    ['every settled day billed', answer(coverage(1, 4, 3), [row(at(2), BILLED), row(at(1), BILLED)])],
    ['everything settled', answer(coverage(1, 3, 3), [row(at(1), BILLED), row(at(2), BILLED)])],
    ['nothing settled', answer(coverage(1, 4, 1))],
    ['estimate outside settled days', answer(coverage(1, 4, 2), [row(at(1), BILLED), row(at(2, 5), ESTIMATED)])],
    ['impact-only estimate', answer(coverage(1, 4, 2), [row(at(1), BILLED), impactOnly(1, ESTIMATED)])],
    ['more pages follow', answer(coverage(1, 4, 3), [row(at(2), BILLED)], 'next')],
    ['last page with a total count', answer(coverage(1, 4, 3), [row(at(2), BILLED)], '', 2)],
  ])('accepts %s', (_name, response) => {
    expect(failure(() => validateBilledCoverage(response))).toBeUndefined();
  });

  it.each<[string, (c: BilledCoverage) => void, string]>([
    ['missing start', (c) => { c.start = undefined; }, 'billed_coverage.start'],
    ['start not midnight', (c) => { c.start = at(1, 1); }, 'billed_coverage.start'],
    ['start out of range', (c) => { c.start!.seconds = -86400n * 1000000000n; }, 'billed_coverage.start'],
    ['end with nanoseconds', (c) => { c.end!.nanos = 1; }, 'billed_coverage.end'],
    ['end at start', (c) => { c.end = at(1); }, 'billed_coverage.end'],
    ['missing settled_before', (c) => { c.settledBefore = undefined; }, 'billed_coverage.settled_before'],
    ['settled after end', (c) => { c.settledBefore = at(5); }, 'billed_coverage.settled_before'],
    ['settled before start', (c) => { c.start = at(2); c.settledBefore = at(1); }, 'billed_coverage.settled_before'],
    ['zero retention', (c) => { c.sourceRetention = create(DurationSchema); }, 'billed_coverage.source_retention'],
    ['retention with bad nanos', (c) => {
      c.sourceRetention = create(DurationSchema, { seconds: protoInt64.parse(1), nanos: 1_000_000_000 });
    }, 'billed_coverage.source_retention'],
    ['retention out of range', (c) => {
      c.sourceRetention = create(DurationSchema, { seconds: protoInt64.parse('315576000001') });
    }, 'billed_coverage.source_retention'],
  ])('rejects %s', (_name, change, field) => {
    const c = coverage(1, 4, 3);
    change(c);
    const response = answer(c, [row(at(1), BILLED), row(at(2), BILLED)]);
    expect(failure(() => validateBilledCoverage(response))?.field).toBe(field);
  });

  it.each<[string, GetActualCostResponse, string, string]>([
    ['a missing day', answer(coverage(1, 4, 3), [row(at(1), BILLED)]), 'billed_coverage', '2026-03-02'],
    ['a window total', answer(coverage(1, 15, 13), [row(at(1), BILLED)]), 'billed_coverage', '2026-03-02'],
    ['no results', answer(coverage(1, 4, 3)), 'billed_coverage', '2026-03-01'],
    ['an unmarked day', answer(coverage(1, 4, 2), [row(at(1), UNSPECIFIED)]), 'billed_coverage', '2026-03-01'],
    ['an impact-only day', answer(coverage(1, 4, 2), [impactOnly(1, BILLED)]), 'billed_coverage', '2026-03-01'],
    ['an estimate on a settled day', answer(coverage(1, 4, 2), [row(at(1), BILLED), row(at(1, 9), ESTIMATED)]),
      'results[1]', '2026-03-01'],
    ['a bill not at midnight', answer(coverage(1, 4, 1), [row(at(1, 9), BILLED)]), 'results[0].timestamp', ''],
    ['an undated bill', answer(coverage(1, 4, 1), [row(undefined, BILLED)]), 'results[0].timestamp', ''],
    ['an estimate out of range', answer(coverage(1, 4, 1), [
      row(create(TimestampSchema, { seconds: protoInt64.parse('253402300800') }), ESTIMATED)]), 'results[0].timestamp', ''],
    ['an estimate with bad nanos', answer(coverage(1, 4, 1), [
      row(create(TimestampSchema, { nanos: 1_000_000_000 }), ESTIMATED)]), 'results[0].timestamp', ''],
    ['an undated estimate', answer(coverage(1, 4, 1), [row(undefined, ESTIMATED)]), 'results[0].timestamp', ''],
  ])('rejects %s', (_name, response, field, text) => {
    const err = failure(() => validateBilledCoverage(response));
    expect(err?.field).toBe(field);
    expect(err?.message).toContain(text);
  });
});

const pages = (): GetActualCostResponse[] => [
  answer(coverage(1, 5, 4), [row(at(1), BILLED)], 'a'),
  answer(coverage(1, 5, 4), [row(at(2), BILLED)], 'b'),
  answer(coverage(1, 5, 4), [row(at(3), BILLED), row(at(1), BILLED), row(at(1), UNSPECIFIED), row(at(4), BILLED)]),
];

describe('validateBilledCoveragePages', () => {
  it('accepts a split answer, no pages, and pages without coverage', () => {
    expect(failure(() => validateBilledCoveragePages(pages()))).toBeUndefined();
    expect(failure(() => validateBilledCoveragePages([]))).toBeUndefined();
    expect(failure(() => validateBilledCoveragePages([answer(undefined, [], 'more')]))).toBeUndefined();
  });

  it.each<[string, (p: GetActualCostResponse[]) => GetActualCostResponse[], string]>([
    ['a missing day', (p) => { p[1].results = []; return p; }, 'billed_coverage'],
    ['differing coverage', (p) => { p[2].billedCoverage = coverage(1, 5, 3); return p; }, 'pages[2].billed_coverage'],
    ['coverage on some pages', (p) => { p[1].billedCoverage = undefined; return p; }, 'pages[1].billed_coverage'],
    ['an unfinished answer', (p) => p.slice(0, 2), 'pages[1].next_page_token'],
    ['a charge missing from the total', (p) => {
      p[2].results.push(row(at(2), BILLED));
      p[2].totalCount = 7;
      return p.slice(2);
    }, 'pages[0].total_count'],
    ['two answers joined', (p) => [...p, ...pages()], 'pages[2].next_page_token'],
    ['a page twice', (p) => [p[0], ...p], 'pages[1].next_page_token'],
    ['more results than the total', (p) => { p[0].totalCount = 3; return p; }, 'pages[0].total_count'],
    ['a bill that is not a number', (p) => { p[0].results[0].cost = NaN; return p; }, 'pages[0].results[0].cost'],
    ['an infinite bill', (p) => { p[0].results[0].cost = Infinity; return p; }, 'pages[0].results[0].cost'],
    ['a negative bill', (p) => { p[0].results[0].cost = -1; return p; }, 'pages[0].results[0].cost'],
    ['coverage that differs in a newer field', (p) => {
      p[1].billedCoverage!.$unknown = [{ no: 15, wireType: 0, data: new Uint8Array([1]) }];
      return p;
    }, 'pages[1].billed_coverage'],
    ['an estimate on a later page', (p) => { p[1].results.push(row(at(1), ESTIMATED)); return p; },
      'pages[1].results[1]'],
  ])('rejects %s', (_name, change, field) => {
    expect(failure(() => validateBilledCoveragePages(change(pages())))?.field).toBe(field);
  });
});

describe('keepableBilledDays', () => {
  it('returns settled days in order with their billed results', () => {
    const p = pages();
    const days = keepableBilledDays(p);
    expect(days.map((d) => d.day.toISOString().slice(0, 10))).toEqual(['2026-03-01', '2026-03-02', '2026-03-03']);
    expect(days[0].results).toEqual([p[0].results[0], p[2].results[1]]);
  });

  it('returns no days without a promise and throws on a broken answer', () => {
    expect(keepableBilledDays([])).toEqual([]);
    expect(keepableBilledDays([answer(undefined, [row(at(1), BILLED)])])).toEqual([]);
    expect(keepableBilledDays([answer(coverage(1, 3, 1), [row(at(1), BILLED)])])).toEqual([]);
    expect(() => keepableBilledDays(pages().slice(0, 1))).toThrow(ValidationError);
  });
});

describe('shouldReplaceActualCost', () => {
  const unknown = 7 as CostProvenance;
  it.each([
    [BILLED, BILLED, true],
    [BILLED, UNSPECIFIED, false],
    [BILLED, ESTIMATED, false],
    [UNSPECIFIED, BILLED, true],
    [UNSPECIFIED, UNSPECIFIED, true],
    [UNSPECIFIED, ESTIMATED, false],
    [ESTIMATED, BILLED, true],
    [ESTIMATED, UNSPECIFIED, true],
    [ESTIMATED, ESTIMATED, true],
    [BILLED, unknown, false],
    [unknown, ESTIMATED, false],
    [ESTIMATED, unknown, true],
  ])('stored %s, incoming %s: %s', (stored, incoming, want) => {
    expect(shouldReplaceActualCost(stored, incoming)).toBe(want);
  });
});
