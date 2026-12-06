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

import { clone, create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";

import { AnomalyActionSchema } from "../generated/finfocus/v1/costsource_pb.js";
import type { AnomalyAction } from "../generated/finfocus/v1/costsource_pb.js";

/**
 * Builds an AnomalyAction, the typed details of a vendor-detected cost anomaly carried by
 * Recommendation.actionDetail (case "anomaly"). Every value is the vendor's: the builder computes
 * nothing, does not validate, and copies its inputs, so later edits to the dimensions object do not
 * change the builder. build() returns a fresh copy each time. The Go validator holds the rules.
 */
export class AnomalyActionBuilder {
  private readonly action: AnomalyAction;

  constructor() {
    this.action = create(AnomalyActionSchema);
  }

  /** Sets the inclusive window start and, when given, the exclusive end. Leave end unset while ongoing. */
  withWindow(start: Date, end?: Date): this {
    this.action.windowStart = timestampFromDate(start);
    this.action.windowEnd = end === undefined ? undefined : timestampFromDate(end);
    return this;
  }

  withDetectedAt(detectedAt: Date): this {
    this.action.detectedAt = timestampFromDate(detectedAt);
    return this;
  }

  withExpectedCost(cost: number): this {
    this.action.expectedCost = cost;
    return this;
  }

  withObservedCost(cost: number): this {
    this.action.observedCost = cost;
    return this;
  }

  /** Sets the vendor's deviation value and, when given, its unit (for example "stddev"). */
  withDeviation(value: number, unit?: string): this {
    this.action.deviation = value;
    if (unit !== undefined) {
      this.action.deviationUnit = unit;
    }
    return this;
  }

  withDetectionMethod(method: string): this {
    this.action.detectionMethod = method;
    return this;
  }

  withAnomalyType(anomalyType: string): this {
    this.action.anomalyType = anomalyType;
    return this;
  }

  withMetric(metric: string): this {
    this.action.metric = metric;
    return this;
  }

  withDimensions(dimensions: Record<string, string>): this {
    this.action.dimensions = { ...dimensions };
    return this;
  }

  build(): AnomalyAction {
    return clone(AnomalyActionSchema, this.action);
  }
}
