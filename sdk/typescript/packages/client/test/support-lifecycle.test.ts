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
import { create, fromJson, toJson } from '@bufbuild/protobuf';
import { describe, it, expect } from 'vitest';
import {
  SupportLifecycleBuilder,
  SupportLifecycleSchema,
  SupportPhase,
  SupportPhaseWindowSchema,
  nextSupportTransition,
  supportPhaseAt,
  supportPhaseMismatch,
  timeToEndOfLife,
} from '../src/index.js';
import type { SupportLifecycle } from '../src/index.js';

interface LifecycleCases {
  lifecycles: Record<string, unknown>;
  phaseAt: { name: string; lifecycle: string; at: string; wantOk: boolean; wantPhase?: string }[];
  nextTransition: {
    name: string;
    lifecycle: string;
    at: string;
    wantOk: boolean;
    wantPhase?: string;
    wantStart?: string;
    wantMonthlyCost?: number;
  }[];
  timeToEndOfLife: { name: string; lifecycle: string; at: string; wantOk: boolean; wantSeconds?: number }[];
  mismatch: {
    name: string;
    lifecycle: string;
    reported: string;
    at: string;
    wantImplied: string;
    wantMismatch: boolean;
  }[];
}

const casesPath = fileURLToPath(
  new URL('../../../../go/testing/testdata/support_lifecycle_cases.json', import.meta.url),
);
const cases = JSON.parse(readFileSync(casesPath, 'utf8')) as LifecycleCases;

function lifecycleFor(name: string): SupportLifecycle {
  const raw = cases.lifecycles[name];
  if (raw === undefined) {
    throw new Error(`unknown lifecycle ${name}`);
  }
  return fromJson(SupportLifecycleSchema, raw as Parameters<typeof fromJson>[1]);
}

function phaseFromName(name: string): SupportPhase {
  const key = name.replace(/^SUPPORT_PHASE_/, '') as keyof typeof SupportPhase;
  return SupportPhase[key];
}

describe('support lifecycle readers over the shared Go case file', () => {
  it.each(cases.phaseAt)('supportPhaseAt: $name', (tc) => {
    const phase = supportPhaseAt(lifecycleFor(tc.lifecycle), new Date(tc.at));
    if (!tc.wantOk) {
      expect(phase).toBeUndefined();
      return;
    }
    expect(phase).toBe(phaseFromName(tc.wantPhase ?? ''));
  });

  it.each(cases.nextTransition)('nextSupportTransition: $name', (tc) => {
    const next = nextSupportTransition(lifecycleFor(tc.lifecycle), new Date(tc.at));
    if (!tc.wantOk) {
      expect(next).toBeUndefined();
      return;
    }
    expect(next?.phase).toBe(phaseFromName(tc.wantPhase ?? ''));
    expect(next?.start.toISOString()).toBe(new Date(tc.wantStart ?? '').toISOString());
    expect(next?.monthlyCost).toBe(tc.wantMonthlyCost);
  });

  it.each(cases.timeToEndOfLife)('timeToEndOfLife: $name', (tc) => {
    const remaining = timeToEndOfLife(lifecycleFor(tc.lifecycle), new Date(tc.at));
    if (!tc.wantOk) {
      expect(remaining).toBeUndefined();
      return;
    }
    expect(remaining).toBe(tc.wantSeconds);
  });

  it.each(cases.mismatch)('supportPhaseMismatch: $name', (tc) => {
    const lifecycle = lifecycleFor(tc.lifecycle);
    lifecycle.currentPhase = phaseFromName(tc.reported);
    const result = supportPhaseMismatch(lifecycle, new Date(tc.at));
    expect(result.reported).toBe(lifecycle.currentPhase);
    expect(result.implied).toBe(phaseFromName(tc.wantImplied));
    expect(result.mismatch).toBe(tc.wantMismatch);
  });
});

describe('an invalid Date', () => {
  it('settles nothing', () => {
    const lifecycle = create(SupportLifecycleSchema, {
      phases: [
        create(SupportPhaseWindowSchema, { phase: SupportPhase.STANDARD }),
        create(SupportPhaseWindowSchema, {
          phase: SupportPhase.END_OF_LIFE,
          start: { seconds: BigInt(Date.UTC(2030, 0, 1) / 1000), nanos: 0 },
        }),
      ],
    });
    const invalid = new Date(Number.NaN);
    expect(supportPhaseAt(lifecycle, invalid)).toBeUndefined();
    expect(nextSupportTransition(lifecycle, invalid)).toBeUndefined();
    expect(timeToEndOfLife(lifecycle, invalid)).toBeUndefined();
  });
});

describe('supportPhaseMismatch with an unknown window phase', () => {
  it('is not a mismatch when the dates imply an unknown phase', () => {
    const lifecycle = create(SupportLifecycleSchema, {
      currentPhase: SupportPhase.STANDARD,
      phases: [
        create(SupportPhaseWindowSchema, {
          phase: 9 as SupportPhase,
          start: { seconds: BigInt(Date.UTC(2020, 0, 1) / 1000), nanos: 0 },
        }),
      ],
    });
    const result = supportPhaseMismatch(lifecycle, new Date(Date.UTC(2025, 0, 1)));
    expect(result.mismatch).toBe(false);
    expect(result.implied).toBe(SupportPhase.UNSPECIFIED);
  });
});

describe('SupportLifecycleBuilder', () => {
  it('clones the window it is given', () => {
    const window = create(SupportPhaseWindowSchema, {
      phase: SupportPhase.STANDARD,
      monthlyCost: 80,
    });
    const built = new SupportLifecycleBuilder().withWindow(window).build();
    window.monthlyCost = 999;

    expect(built.phases[0].monthlyCost).toBe(80);
  });

  it('returns an independent lifecycle on each build', () => {
    const builder = new SupportLifecycleBuilder().withProduct('postgresql').withCurrentPhase(SupportPhase.STANDARD);
    const first = builder.build();
    first.product = 'changed';
    const second = builder.build();

    expect(second.product).toBe('postgresql');
    expect(second.currentPhase).toBe(SupportPhase.STANDARD);
  });

  it('builds a lifecycle that round-trips through protobuf JSON', () => {
    const built = new SupportLifecycleBuilder()
      .withProduct('postgresql')
      .withVersion('16')
      .withCurrentPhase(SupportPhase.EXTENDED)
      .withWindow(
        create(SupportPhaseWindowSchema, {
          phase: SupportPhase.EXTENDED,
          start: { seconds: BigInt(Date.parse('2027-07-01T00:00:00Z') / 1000) },
          monthlyCost: 130,
        }),
      )
      .build();

    const decoded = fromJson(SupportLifecycleSchema, toJson(SupportLifecycleSchema, built));
    expect(decoded.phases[0].monthlyCost).toBe(130);
    expect(decoded.currentPhase).toBe(SupportPhase.EXTENDED);
  });
});
