import { describe, it, expect } from 'vitest';
import { create, toJson, fromJson } from '@bufbuild/protobuf';
import {
  ImpactMetricSchema,
  MetricKind,
  RecommendationImpactSchema,
} from '../src/generated/finfocus/v1/costsource_pb.js';

describe('RecommendationImpact impact metrics', () => {
  it('defaults both lists to empty, meaning unknown', () => {
    const impact = create(RecommendationImpactSchema);
    expect(impact.currentImpactMetrics).toEqual([]);
    expect(impact.projectedImpactMetrics).toEqual([]);
  });

  it('round trips current and projected metrics through proto3 JSON', () => {
    const impact = create(RecommendationImpactSchema, {
      estimatedSavings: 18,
      currency: 'USD',
      projectionPeriod: 'monthly',
      currentImpactMetrics: [
        create(ImpactMetricSchema, { kind: MetricKind.CARBON_FOOTPRINT, value: 1200, unit: 'gCO2e' }),
        create(ImpactMetricSchema, { kind: MetricKind.ENERGY_CONSUMPTION, value: 14.5, unit: 'kWh' }),
      ],
      projectedImpactMetrics: [
        create(ImpactMetricSchema, { kind: MetricKind.CARBON_FOOTPRINT, value: 950, unit: 'gCO2e' }),
        create(ImpactMetricSchema, { kind: MetricKind.ENERGY_CONSUMPTION, value: 0, unit: 'kWh' }),
      ],
    });
    const decoded = fromJson(RecommendationImpactSchema, toJson(RecommendationImpactSchema, impact));

    expect(decoded.currentImpactMetrics).toHaveLength(2);
    expect(decoded.currentImpactMetrics[0]).toMatchObject({
      kind: MetricKind.CARBON_FOOTPRINT,
      value: 1200,
      unit: 'gCO2e',
    });
    expect(decoded.projectedImpactMetrics[0].value).toBe(950);
    expect(decoded.projectedImpactMetrics[1]).toMatchObject({
      kind: MetricKind.ENERGY_CONSUMPTION,
      value: 0,
      unit: 'kWh',
    });
  });
});
