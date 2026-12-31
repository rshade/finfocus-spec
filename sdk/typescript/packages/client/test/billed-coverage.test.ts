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
  SplitChargeSchema,
  type ActualCostResult,
  type BilledCoverage,
  type GetActualCostResponse,
} from '../src/generated/finfocus/v1/costsource_pb.js';
import { FocusCostRecordSchema } from '../src/generated/finfocus/v1/focus_pb.js';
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
function failure(fn: () => void): ValidationError | undefined {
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

/** Ten settled days of $12 usage and one $100 fee for all of them. */
const unsplitExample = (billedCoverage: BilledCoverage | undefined): GetActualCostResponse => {
  const usage = Array.from({ length: 10 }, (_, i) => ({ ...row(at(i + 1), BILLED), cost: 12 }));
  const fee = { ...row(at(1), BILLED), cost: 100 };
  fee.focusRecord = create(FocusCostRecordSchema, { chargePeriodStart: at(1), chargePeriodEnd: at(11) });
  return answer(billedCoverage, [...usage, fee]);
};

describe('an unsplit charge', () => {
  it.each([['no coverage', undefined], ['coverage', coverage(1, 11, 11)]])('stays valid with %s', (_name, c) => {
    const response = unsplitExample(c);
    expect(failure(() => validateBilledCoverage(response))).toBeUndefined();
    expect(failure(() => validateBilledCoveragePages([response]))).toBeUndefined();
    expect(response.results.reduce((total, r) => total + r.cost, 0)).toBe(220);
  });

  it('is never kept as one day', () => {
    const err = failure(() => keepableBilledDays([unsplitExample(coverage(1, 11, 11))]));
    expect(err).toMatchObject({ field: 'pages[0].results[10]', code: 'billed_result_not_daily' });
    for (const text of ['2026-03-01', '2026-03-11', 'split_charge']) {
      expect(err?.message).toContain(text);
    }
  });
});

describe('keepableBilledDays needs daily bills', () => {
  const bill = (start?: Timestamp, end?: Timestamp): ActualCostResult => {
    const result = row(at(2), BILLED);
    result.focusRecord = create(FocusCostRecordSchema, { chargePeriodStart: start, chargePeriodEnd: end });
    return result;
  };
  const withBill = (result: ActualCostResult, settledBefore: number) => [
    answer(coverage(1, 5, settledBefore), [row(at(1), BILLED)], 'a'),
    answer(coverage(1, 5, settledBefore), [result]),
  ];

  describe.each([['settled', 3], ['not settled', 1]])('%s', (_state, settledBefore) => {
    it.each<[string, Timestamp | undefined, Timestamp | undefined]>([
      ['nothing stated', undefined, undefined],
      ['exactly the day', at(2), at(3)],
      ['part of the day', at(2, 5), at(2, 6)],
      ['no length', at(2), at(2)],
      ['only a start on the day', at(2, 23), undefined],
      ['only an end at the next midnight', undefined, at(3)],
    ])('accepts %s', (_name, start, end) => {
      expect(keepableBilledDays(withBill(bill(start, end), settledBefore))).toHaveLength(settledBefore - 1);
    });

    it.each<[string, Timestamp | undefined, Timestamp | undefined]>([
      ['several days', at(2), at(5)],
      ['across midnight', at(2, 12), at(3, 12)],
      ['another day', at(1), at(2)],
      ['only a start on another day', at(3), undefined],
      ['only an end after the next midnight', undefined, at(3, 1)],
      ['only an end at the start of the day', undefined, at(2)],
      ['start after end', at(2, 6), at(2, 5)],
      ['invalid start', create(TimestampSchema, { nanos: -1 }), undefined],
    ])('refuses %s', (_name, start, end) => {
      const p = withBill(bill(start, end), settledBefore);
      expect(failure(() => validateBilledCoveragePages(p))).toBeUndefined();
      expect(failure(() => keepableBilledDays(p))).toMatchObject({
        field: 'pages[1].results[0]', code: 'billed_result_not_daily',
      });
    });
  });

  it('ignores estimates and results without a cost', () => {
    const long = create(FocusCostRecordSchema, { chargePeriodStart: at(1), chargePeriodEnd: at(9) });
    const estimate = { ...row(at(3), ESTIMATED), focusRecord: long };
    const impact = { ...impactOnly(1, BILLED), focusRecord: long };
    expect(keepableBilledDays([answer(coverage(1, 5, 2), [row(at(1), BILLED), estimate, impact])])).toHaveLength(1);
  });
});

describe('keepableBilledDays refuses a bad split', () => {
  const share = (day: number): ActualCostResult => ({
    ...row(at(day), BILLED),
    cost: 55,
    splitCharge: create(SplitChargeSchema, {
      chargeId: 'support-1', chargeCost: 100, method: 'even-by-day', chargeStart: at(1), chargeEnd: at(11),
    }),
  });

  it.each([['settled', 3], ['nothing settled', 1]])('with %s', (_name, settledBefore) => {
    const p = [
      answer(coverage(1, 3, settledBefore), [share(1)], 'a', 2),
      answer(coverage(1, 3, settledBefore), [share(2)], '', 2),
    ];
    expect(failure(() => validateBilledCoveragePages(p))).toBeUndefined();
    p.forEach((page) => expect(failure(() => validateBilledCoverage(page))).toBeUndefined());
    expect(failure(() => keepableBilledDays(p))?.code).toBe('split_charge_exceeded');
  });

  it('gives no days and no error without coverage', () => {
    expect(keepableBilledDays([answer(undefined, [share(1), share(2)])])).toEqual([]);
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
