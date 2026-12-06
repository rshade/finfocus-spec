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

import { create, fromJson, toJson } from '@bufbuild/protobuf';
import { timestampDate } from '@bufbuild/protobuf/wkt';
import { describe, it, expect } from 'vitest';
import {
  AnomalyActionBuilder,
  RecommendationCategory,
  RecommendationActionType,
  RecommendationSchema,
} from '../src/index.js';

const start = new Date('2026-12-01T00:00:00Z');
const end = new Date('2026-12-04T00:00:00Z');

describe('AnomalyActionBuilder', () => {
  it('sets every field', () => {
    const detected = new Date('2026-12-02T12:00:00Z');
    const action = new AnomalyActionBuilder()
      .withWindow(start, end)
      .withDetectedAt(detected)
      .withExpectedCost(100)
      .withObservedCost(340)
      .withDeviation(3.2, 'stddev')
      .withDetectionMethod('ai_model')
      .withAnomalyType('cost spike')
      .withMetric('BilledCost')
      .withDimensions({ account: 'a1', region: 'us-east-1' })
      .build();

    expect(timestampDate(action.windowStart!)).toEqual(start);
    expect(timestampDate(action.windowEnd!)).toEqual(end);
    expect(timestampDate(action.detectedAt!)).toEqual(detected);
    expect(action.expectedCost).toBe(100);
    expect(action.observedCost).toBe(340);
    expect(action.deviation).toBe(3.2);
    expect(action.deviationUnit).toBe('stddev');
    expect(action.detectionMethod).toBe('ai_model');
    expect(action.anomalyType).toBe('cost spike');
    expect(action.metric).toBe('BilledCost');
    expect(action.dimensions).toEqual({ account: 'a1', region: 'us-east-1' });
  });

  it('leaves window end unset for an ongoing anomaly and unset costs undefined', () => {
    const action = new AnomalyActionBuilder().withWindow(start).build();
    expect(action.windowEnd).toBeUndefined();
    expect(action.expectedCost).toBeUndefined();
    expect(action.deviation).toBeUndefined();
  });

  it('keeps a real zero distinct from unset', () => {
    const action = new AnomalyActionBuilder().withWindow(start).withExpectedCost(0).build();
    expect(action.expectedCost).toBe(0);
  });

  it('returns independent copies and does not share the dimensions object', () => {
    const dims = { account: 'a1' };
    const builder = new AnomalyActionBuilder().withWindow(start).withDimensions(dims);
    dims.account = 'changed';
    const first = builder.build();
    first.dimensions.account = 'mutated';
    expect(builder.build().dimensions).toEqual({ account: 'a1' });
  });

  it('round-trips inside a Recommendation', () => {
    const action = new AnomalyActionBuilder().withWindow(start, end).withDimensions({ account: 'a1' }).build();
    const rec = create(RecommendationSchema, {
      id: 'a-1',
      category: RecommendationCategory.ANOMALY,
      actionType: RecommendationActionType.INVESTIGATE,
      actionDetail: { case: 'anomaly', value: action },
    });
    const decoded = fromJson(RecommendationSchema, toJson(RecommendationSchema, rec));
    expect(decoded.actionDetail.case).toBe('anomaly');
    if (decoded.actionDetail.case === 'anomaly') {
      expect(decoded.actionDetail.value.dimensions).toEqual({ account: 'a1' });
      expect(timestampDate(decoded.actionDetail.value.windowStart!)).toEqual(start);
    }
  });
});
