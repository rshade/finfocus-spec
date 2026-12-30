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

// Plugin rules and host helpers for billed_coverage. They mirror
// sdk/go/testing/billed_coverage.go and sdk/go/pluginsdk/billed_coverage.go.
// Error fields use protobuf field names, as the Go and Python errors do.

import { createRegistry, equals } from "@bufbuild/protobuf";
import type { Duration, Timestamp } from "@bufbuild/protobuf/wkt";
import { ValidationError } from "../errors/validation-error.js";
import {
  BilledCoverageSchema,
  CostProvenance,
  type ActualCostResult,
  type BilledCoverage,
  type GetActualCostResponse,
} from "../generated/finfocus/v1/costsource_pb.js";
import { statedPeriodInside, utcDay, validateSplitChargePages } from "./split-charge.js";

const COVERAGE_REGISTRY = createRegistry(BilledCoverageSchema);

const SECONDS_PER_DAY = 86400;

/** Protobuf timestamps run from year 1 to year 9999, so their seconds are safe integers. */
const MIN_SECONDS = -62135596800;
const MAX_SECONDS = 253402300799;

/** The longest protobuf duration, about 10,000 years. */
const MAX_DURATION_SECONDS = 315576000000;
const NANOS_PER_SECOND = 1_000_000_000;

/** A settled day in Unix seconds, mapped to its billed results. */
type SettledBills = Map<number, ActualCostResult[]>;

/** One settled UTC day of an answer and its BILLED results, in the order the plugin sent them. */
export interface BilledDay {
  /** The UTC midnight that starts the day. */
  day: Date;
  /** The day's BILLED results that report a cost. Never empty. */
  results: ActualCostResult[];
}

/**
 * Checks one response against the plugin rules on BilledCoverage and throws a
 * ValidationError when one is broken. A response without coverage passes.
 *
 * A response with a nextPageToken, or a totalCount above its number of results, is one
 * page, so its missing settled days are not reported. The last page of an answer that
 * sets no totalCount looks like a whole answer: check such pages together with
 * validateBilledCoveragePages.
 */
export function validateBilledCoverage(response: GetActualCostResponse): void {
  const coverage = response.billedCoverage;
  if (!coverage) {
    return;
  }
  const range = settledRange(coverage);
  const bills: SettledBills = new Map();
  collectSettledBills(range, response.results, bills, "");
  if (!response.nextPageToken && response.totalCount <= response.results.length) {
    requireEverySettledDay(range, bills);
  }
}

/**
 * Checks every page of one answer, in order, and throws a ValidationError when a rule is
 * broken: each page carries the same coverage, only the last page has no nextPageToken, no token
 * repeats, a totalCount that is set equals the number of joined results, and the rules
 * hold for those results. Pages that all lack coverage pass.
 *
 * Pass every page you fetched. A lost page before the last is found only when a settled
 * day is left without a bill or totalCount is set.
 */
export function validateBilledCoveragePages(pages: readonly GetActualCostResponse[]): void {
  settledBills(pages);
}

/**
 * Returns the days of one answer that a host can keep, in date order: every settled day
 * with its BILLED results. Pass every page, in order: a lost page can
 * go unnoticed and leave a day with only some of its charges. Pages without coverage give no
 * days, because the plugin makes no promise. Pages that break a rule throw a
 * ValidationError. Results are not summed: they may differ in service or currency.
 * Results on a settled day that are not marked BILLED are left out.
 *
 * Pages with coverage also throw when a BILLED result states a charge period outside its
 * UTC day (code `billed_result_not_daily`), or when shares break a rule of
 * validateSplitCharges. The answer itself stays valid: keep counting its costs, but don't
 * store them as daily bills.
 */
export function keepableBilledDays(pages: readonly GetActualCostResponse[]): BilledDay[] {
  const bills = settledBills(pages);
  if (!pages[0]?.billedCoverage) {
    return [];
  }
  pages.forEach((page, i) => requireDailyBills(page.results, `pages[${i}].`));
  validateSplitChargePages(pages);
  return [...bills.keys()]
    .sort((a, b) => a - b)
    .map((day) => ({ day: toDate(day), results: bills.get(day) ?? [] }));
}

/**
 * Validates the pages of one answer and returns its billed results by settled day. The map
 * is empty when the pages carry no coverage.
 */
function settledBills(pages: readonly GetActualCostResponse[]): SettledBills {
  const bills: SettledBills = new Map();
  const coverage = pages[0]?.billedCoverage;
  pages.forEach((page, i) => {
    if (!sameCoverage(coverage, page.billedCoverage)) {
      throw invalid(`pages[${i}].billed_coverage`, "differs from the first page");
    }
  });
  if (!coverage) {
    return bills;
  }
  const range = settledRange(coverage);
  requireWholeAnswer(pages);
  pages.forEach((page, i) => collectSettledBills(range, page.results, bills, `pages[${i}].`));
  requireEverySettledDay(range, bills);
  return bills;
}

/**
 * Reports whether a new amount for a day replaces the stored one. BILLED ranks above
 * UNSPECIFIED, which ranks above ESTIMATED, and an amount replaces one of the same or
 * lower rank, so nothing but a bill replaces a bill. Values this client does not know
 * rank as UNSPECIFIED.
 */
export function shouldReplaceActualCost(stored: CostProvenance, incoming: CostProvenance): boolean {
  return provenanceStrength(incoming) >= provenanceStrength(stored);
}

function provenanceStrength(p: CostProvenance): number {
  switch (p) {
    case CostProvenance.BILLED:
      return 1;
    case CostProvenance.ESTIMATED:
      return -1;
    default:
      return 0;
  }
}

/**
 * Rejects pages that show they are not exactly one answer. A lost page would leave a day
 * with only some of its charges, and a repeated page or a second answer would count charges twice.
 */
function requireWholeAnswer(pages: readonly GetActualCostResponse[]): void {
  const last = pages.length - 1;
  const tokens = new Set<string>();
  pages.forEach(({ nextPageToken }, i) => {
    const field = `pages[${i}].next_page_token`;
    if (i === last && nextPageToken) {
      throw invalid(field, "set on the last page, so the answer is incomplete");
    }
    if (i < last && !nextPageToken) {
      throw invalid(field, "missing on a page that is not the last");
    }
    if (tokens.has(nextPageToken)) {
      throw invalid(field, "repeats the token of an earlier page");
    }
    tokens.add(nextPageToken);
  });
  const joined = pages.reduce((count, page) => count + page.results.length, 0);
  pages.forEach(({ totalCount }, i) => {
    if (totalCount !== 0 && totalCount !== joined) {
      throw invalid(`pages[${i}].total_count`, `pages hold ${joined} results but total_count is ${totalCount}`);
    }
  });
}

function sameCoverage(a: BilledCoverage | undefined, b: BilledCoverage | undefined): boolean {
  return a && b ? equals(BilledCoverageSchema, a, b, { registry: COVERAGE_REGISTRY, unknown: true }) : a === b;
}

/** Checks the coverage fields and returns the settled days as [first, end) in Unix seconds. */
function settledRange(coverage: BilledCoverage): { first: number; end: number } {
  const start = midnight(coverage.start, "billed_coverage.start");
  const end = midnight(coverage.end, "billed_coverage.end");
  const settledBefore = midnight(coverage.settledBefore, "billed_coverage.settled_before");
  if (start >= end) {
    throw invalid("billed_coverage.end", "must be after start");
  }
  if (settledBefore < start || settledBefore > end) {
    throw invalid("billed_coverage.settled_before", "must be from start to end");
  }
  if (coverage.sourceRetention && !isPositiveDuration(coverage.sourceRetention)) {
    throw invalid("billed_coverage.source_retention", "must be greater than zero");
  }
  return { first: start, end: settledBefore };
}

function isPositiveDuration({ seconds, nanos }: Duration): boolean {
  const whole = Number(seconds);
  const inRange = whole >= 0 && whole <= MAX_DURATION_SECONDS && nanos >= 0 && nanos < NANOS_PER_SECOND;
  return inRange && (whole > 0 || nanos > 0);
}

/** Returns a timestamp's Unix seconds, or throws when it is missing or outside the protobuf range. */
function validSeconds(ts: Timestamp | undefined, field: string): number {
  const seconds = Number(ts?.seconds);
  const inRange = seconds >= MIN_SECONDS && seconds <= MAX_SECONDS;
  if (!ts || !inRange || ts.nanos < 0 || ts.nanos >= NANOS_PER_SECOND) {
    throw invalid(field, "must be a valid timestamp");
  }
  return seconds;
}

function midnight(ts: Timestamp | undefined, field: string): number {
  const seconds = validSeconds(ts, field);
  if (ts?.nanos !== 0 || seconds % SECONDS_PER_DAY !== 0) {
    throw invalid(field, "must be a UTC midnight");
  }
  return seconds;
}

function collectSettledBills(
  range: { first: number; end: number },
  results: readonly ActualCostResult[],
  bills: SettledBills,
  prefix: string,
): void {
  results.forEach((result, i) => {
    const billed = result.provenance === CostProvenance.BILLED;
    if (result.costNotReported || (!billed && result.provenance !== CostProvenance.ESTIMATED)) {
      return;
    }
    const path = `${prefix}results[${i}]`;
    const readSeconds = billed ? midnight : validSeconds;
    const seconds = readSeconds(result.timestamp, `${path}.timestamp`);
    if (billed && !(result.cost >= 0 && result.cost < Infinity)) {
      throw invalid(`${path}.cost`, "a billed cost must be finite and not negative");
    }
    if (seconds < range.first || seconds >= range.end) {
      return;
    }
    if (!billed) {
      throw invalid(path, `estimated result on settled day ${formatDay(seconds)}`);
    }
    const day = bills.get(seconds);
    if (day) {
      day.push(result);
    } else {
      bills.set(seconds, [result]);
    }
  });
}

/** Stops at the first gap, so a long declared range costs no more than the results. */
function requireEverySettledDay(range: { first: number; end: number }, bills: SettledBills): void {
  for (let day = range.first; day < range.end; day += SECONDS_PER_DAY) {
    if (!bills.has(day)) {
      throw invalid("billed_coverage", `no billed result for ${formatDay(day)}`);
    }
  }
}

/**
 * Checks every BILLED result that reports a cost, settled or not. This stays out of
 * validateBilledCoveragePages because an answer with a longer bill still has a correct total.
 */
function requireDailyBills(results: readonly ActualCostResult[], prefix: string): void {
  results.forEach((result, i) => {
    const day = utcDay(result.timestamp);
    if (result.costNotReported || result.provenance !== CostProvenance.BILLED || !day) {
      return;
    }
    if (!statedPeriodInside(result, day)) {
      const field = `${prefix}results[${i}]`;
      const { chargePeriodStart, chargePeriodEnd } = result.focusRecord ?? {};
      throw new ValidationError(
        `${field}: dated ${formatDay(Number(result.timestamp?.seconds))} but its charge period is ` +
          `${formatInstant(chargePeriodStart)} to ${formatInstant(chargePeriodEnd)}; ` +
          "return a longer charge as daily shares with split_charge",
        field,
        "billed_result_not_daily",
      );
    }
  });
}

function formatInstant(ts: Timestamp | undefined): string {
  if (!ts) {
    return "unset";
  }
  return utcDay(ts) ? toDate(Number(ts.seconds)).toISOString() : "invalid";
}

function toDate(seconds: number): Date {
  return new Date(seconds * 1000);
}

function formatDay(seconds: number): string {
  return toDate(seconds).toISOString().slice(0, 10);
}

function invalid(field: string, reason: string): ValidationError {
  return new ValidationError(`${field}: ${reason}`, field, "invalid_billed_coverage");
}
