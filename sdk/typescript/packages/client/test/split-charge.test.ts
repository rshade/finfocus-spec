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

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { fromJson, type JsonValue } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { ActualCostResultSchema, type ActualCostResult } from '../src/generated/finfocus/v1/costsource_pb.js';
import { ValidationError } from '../src/errors/validation-error.js';
import { validateCompleteSplitCharges, validateSplitCharges } from '../src/utils/split-charge.js';

interface SplitChargeCase {
  name: string;
  check: 'split' | 'complete';
  wantError?: 'invalid' | 'mismatch' | 'exceeded' | 'incomplete';
  results: JsonValue[];
}

const casesPath = fileURLToPath(
  new URL('../../../../go/testing/testdata/split_charge_cases.json', import.meta.url),
);
const { cases } = JSON.parse(readFileSync(casesPath, 'utf8')) as { cases: SplitChargeCase[] };

const checks = { split: validateSplitCharges, complete: validateCompleteSplitCharges };
const codes = {
  invalid: 'invalid_split_charge',
  mismatch: 'split_charge_mismatch',
  exceeded: 'split_charge_exceeded',
  incomplete: 'split_charge_incomplete',
};

function failure(check: SplitChargeCase['check'], results: ActualCostResult[]): ValidationError | undefined {
  try {
    checks[check](results);
    return undefined;
  } catch (err) {
    expect(err).toBeInstanceOf(ValidationError);
    return err as ValidationError;
  }
}

const load = (tc: SplitChargeCase): ActualCostResult[] =>
  tc.results.map((result) => fromJson(ActualCostResultSchema, result));

describe('split charge checks over the shared Go case file', () => {
  it.each(cases)('$name', (tc) => {
    expect(failure(tc.check, load(tc))?.code).toBe(tc.wantError && codes[tc.wantError]);
  });

  it.each([NaN, 0.5])('rejects %s nanoseconds', (nanos) => {
    const results = load(cases.find((tc) => tc.name === 'one share equals the whole charge')!);
    results[0].timestamp!.nanos = nanos;
    expect(failure('split', results)?.code).toBe('invalid_split_charge');
  });

  it('names the charge and both amounts', () => {
    const over = cases.find((tc) => tc.name === 'shares total more than the charge')!;
    const err = failure(over.check, load(over));
    for (const text of ['"support-1"', '100', '110']) {
      expect(err?.message).toContain(text);
    }
  });
});
