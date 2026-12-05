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

import { SupportPhase } from "../generated/finfocus/v1/enums_pb.js";
import {
  SupportLifecycleSchema,
  SupportPhaseWindowSchema,
} from "../generated/finfocus/v1/costsource_pb.js";
import type { SupportLifecycle, SupportPhaseWindow } from "../generated/finfocus/v1/costsource_pb.js";

/**
 * Builds a SupportLifecycle. Windows are added in chronological list order. Inputs are
 * cloned, so later edits to a window do not change the builder, and build() returns a
 * fresh copy each time. The builder does not validate; the Go validator runs on the
 * server side of the contract.
 */
export class SupportLifecycleBuilder {
  private readonly lifecycle: SupportLifecycle;

  constructor() {
    this.lifecycle = create(SupportLifecycleSchema);
  }

  withProduct(product: string): this {
    this.lifecycle.product = product;
    return this;
  }

  withVersion(version: string): this {
    this.lifecycle.version = version;
    return this;
  }

  withCurrentPhase(phase: SupportPhase): this {
    this.lifecycle.currentPhase = phase;
    return this;
  }

  withAsOf(asOf: Date): this {
    this.lifecycle.asOf = timestampFromDate(asOf);
    return this;
  }

  withWindow(window: SupportPhaseWindow): this {
    this.lifecycle.phases.push(clone(SupportPhaseWindowSchema, window));
    return this;
  }

  build(): SupportLifecycle {
    return clone(SupportLifecycleSchema, this.lifecycle);
  }
}
