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

// Plugin rules for split_charge. They mirror sdk/go/testing/split_charge.go.
// Error fields use protobuf field names, as the Go and Python errors do.

import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { ValidationError } from "../errors/validation-error.js";
import type { ActualCostResult, SplitCharge } from "../generated/finfocus/v1/costsource_pb.js";

const NANOS_PER_SECOND = 1_000_000_000;
const SECONDS_PER_DAY = 86400;

/** Protobuf timestamps run from year 1 to year 9999, so their seconds are safe integers. */
const MIN_SECONDS = -62135596800;
const MAX_SECONDS = 253402300799;

/** The tolerance the project uses for allocated costs: relative, with an absolute floor. */
const RELATIVE_TOLERANCE = 1e-6;
const ABSOLUTE_TOLERANCE = 1e-9;

/** Only Unicode white space, as Go's strings.TrimSpace defines it. String.trim differs on two characters. */
const BLANK = /^[\t-\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]*$/;

/** The codes of the ValidationErrors that the split checks throw, one for each kind of failure. */
type SplitChargeErrorCode =
  | "invalid_split_charge"
  | "split_charge_mismatch"
  | "split_charge_exceeded"
  | "split_charge_incomplete";

/** The running total of one charge's shares. */
interface ChargeShares {
  charge: SplitCharge;
  currency: string;
  total: number;
}

/**
 * Checks the results that carry a splitCharge against the plugin rules on SplitCharge and
 * throws a ValidationError when one is broken: each share is well formed
 * (`invalid_split_charge`), the shares of one charge describe it the same way
 * (`split_charge_mismatch`), and they total no more than the charge
 * (`split_charge_exceeded`). Other results are ignored. Pass the results of one answer, or
 * of all its pages together.
 *
 * Shares that total less than the charge pass, because a request may cover only some of
 * its days or resources. When you hold every share, use validateCompleteSplitCharges.
 *
 * Use it in tests. Don't discard an answer that fails: its costs still count.
 */
export function validateSplitCharges(results: readonly ActualCostResult[]): void {
  const charges = new Map<string, ChargeShares>();
  addShares(charges, results, "");
  requireNotExceeded(charges);
}

/**
 * Applies validateSplitCharges and also throws (`split_charge_incomplete`) when the shares
 * of a charge total less than the charge. Pass every share of each charge, joined across
 * pages, windows, and resources.
 */
export function validateCompleteSplitCharges(results: readonly ActualCostResult[]): void {
  const charges = new Map<string, ChargeShares>();
  addShares(charges, results, "");
  requireNotExceeded(charges);
  for (const { charge, total } of charges.values()) {
    if (total < charge.chargeCost - tolerance(charge)) {
      throw invalid(
        "split_charge",
        `charge "${charge.chargeId}" is ${charge.chargeCost} and its shares total ${total}, ${charge.chargeCost - total} less`,
        "split_charge_incomplete",
      );
    }
  }
}

/** Applies validateSplitCharges to the pages of one answer together, with page paths in errors. */
export function validateSplitChargePages(pages: readonly { results: ActualCostResult[] }[]): void {
  const charges = new Map<string, ChargeShares>();
  pages.forEach((page, i) => addShares(charges, page.results, `pages[${i}].`));
  requireNotExceeded(charges);
}

function addShares(charges: Map<string, ChargeShares>, results: readonly ActualCostResult[], prefix: string): void {
  results.forEach((result, i) => {
    const charge = result.splitCharge;
    if (!charge) {
      return;
    }
    const field = `${prefix}results[${i}].split_charge`;
    const problem = fieldProblem(charge) ?? shareProblem(result, charge);
    if (problem) {
      throw invalid(field, `charge "${charge.chargeId}": ${problem}`, "invalid_split_charge");
    }
    const currency = result.focusRecord?.billingCurrency ?? "";
    let shares = charges.get(charge.chargeId);
    if (!shares) {
      shares = { charge, currency, total: 0 };
      charges.set(charge.chargeId, shares);
    }
    const difference = differingField(shares, charge, currency);
    if (difference) {
      throw invalid(
        field,
        `charge "${charge.chargeId}" has a different ${difference} than an earlier share`,
        "split_charge_mismatch",
      );
    }
    shares.currency ||= currency;
    shares.total += result.cost;
  });
}

function requireNotExceeded(charges: Map<string, ChargeShares>): void {
  for (const { charge, total } of charges.values()) {
    // Subtract, because the amount plus the tolerance can overflow and hide an infinite total.
    if (total - charge.chargeCost > tolerance(charge)) {
      throw invalid(
        "split_charge",
        `charge "${charge.chargeId}" is ${charge.chargeCost} and its shares total ${total}`,
        "split_charge_exceeded",
      );
    }
  }
}

function tolerance(charge: SplitCharge): number {
  return Math.max(charge.chargeCost * RELATIVE_TOLERANCE, ABSOLUTE_TOLERANCE);
}

function fieldProblem(charge: SplitCharge): string | undefined {
  if (BLANK.test(charge.chargeId)) {
    return "charge_id is required";
  }
  if (BLANK.test(charge.method)) {
    return "method is required";
  }
  if (!(charge.chargeCost > 0 && charge.chargeCost < Infinity)) {
    return "charge_cost must be finite and greater than zero";
  }
  const start = instant(charge.chargeStart);
  const end = instant(charge.chargeEnd);
  if (!start) {
    return "charge_start must be a valid timestamp";
  }
  if (!end) {
    return "charge_end must be a valid timestamp";
  }
  return compare(start, end) < 0 ? undefined : "charge_start must be before charge_end";
}

function shareProblem(result: ActualCostResult, charge: SplitCharge): string | undefined {
  if (result.costNotReported) {
    return "a share must report a cost";
  }
  if (!(result.cost >= 0 && result.cost < Infinity)) {
    return "the share's cost must be finite and not negative";
  }
  const day = utcDay(result.timestamp);
  if (!day) {
    return "the share needs a valid timestamp";
  }
  const start = instant(charge.chargeStart);
  const end = instant(charge.chargeEnd);
  if (!start || !end || compare(day.start, end) >= 0 || compare(day.end, start) <= 0) {
    return "the share is dated on a day outside the charge's period";
  }
  if (!statedPeriodInside(result, { start, end })) {
    return "the share's stated charge period is not inside the charge's period";
  }
  return undefined;
}

/** Names the first field that differs from earlier shares. An unstated currency agrees with any other. */
function differingField(shares: ChargeShares, charge: SplitCharge, currency: string): string | undefined {
  const first = shares.charge;
  if (charge.chargeCost !== first.chargeCost) {
    return "charge_cost";
  }
  if (!sameInstant(charge.chargeStart, first.chargeStart)) {
    return "charge_start";
  }
  if (!sameInstant(charge.chargeEnd, first.chargeEnd)) {
    return "charge_end";
  }
  if (charge.method !== first.method) {
    return "method";
  }
  return currency && shares.currency && currency !== shares.currency ? "billing currency" : undefined;
}

/** A point in time as Unix seconds and nanoseconds, which one number cannot hold exactly. */
interface Instant {
  seconds: number;
  nanos: number;
}

/** A span of time. The end is exclusive. */
export interface Span {
  start: Instant;
  end: Instant;
}

/**
 * Reports whether the charge period a result states in its FOCUS record lies inside span.
 * Either end may be unset: a start alone must be before the span's end, and an end alone
 * must be after its start.
 */
export function statedPeriodInside(result: ActualCostResult, span: Span): boolean {
  const { chargePeriodStart, chargePeriodEnd } = result.focusRecord ?? {};
  const start = instant(chargePeriodStart);
  const end = instant(chargePeriodEnd);
  if (chargePeriodStart && (!start || compare(start, span.start) < 0 || compare(start, span.end) >= 0)) {
    return false;
  }
  if (!chargePeriodEnd) {
    return true;
  }
  if (!end || compare(end, span.end) > 0) {
    return false;
  }
  return start ? compare(end, start) >= 0 : compare(end, span.start) > 0;
}

/** Returns the UTC day that holds a timestamp, or undefined when it is missing or invalid. */
export function utcDay(ts: Timestamp | undefined): Span | undefined {
  const at = instant(ts);
  if (!at) {
    return undefined;
  }
  const midnight = Math.floor(at.seconds / SECONDS_PER_DAY) * SECONDS_PER_DAY;
  return { start: { seconds: midnight, nanos: 0 }, end: { seconds: midnight + SECONDS_PER_DAY, nanos: 0 } };
}

/** Returns a timestamp as an Instant, or undefined when it is missing or invalid. */
function instant(ts: Timestamp | undefined): Instant | undefined {
  const seconds = Number(ts?.seconds);
  const inRange = seconds >= MIN_SECONDS && seconds <= MAX_SECONDS;
  if (!ts || !inRange || !Number.isInteger(ts.nanos) || ts.nanos < 0 || ts.nanos >= NANOS_PER_SECOND) {
    return undefined;
  }
  return { seconds, nanos: ts.nanos };
}

function compare(a: Instant, b: Instant): number {
  return a.seconds - b.seconds || a.nanos - b.nanos;
}

function sameInstant(a: Timestamp | undefined, b: Timestamp | undefined): boolean {
  return a?.seconds === b?.seconds && a?.nanos === b?.nanos;
}

function invalid(field: string, reason: string, code: SplitChargeErrorCode): ValidationError {
  return new ValidationError(`${field}: ${reason}`, field, code);
}
