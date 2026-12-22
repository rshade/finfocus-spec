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
import { createClient, Client } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  UnitMetricSourceService,
  GetUnitMetricsRequest,
  GetUnitMetricsResponse,
} from "../generated/finfocus/v1/unit_metric_pb.js";
import { ClientConfig } from "./auxiliary.js";

/** Query raw functional-unit counts over a half-open [start, end) window. */
export class UnitMetricSourceClient {
  private client: Client<typeof UnitMetricSourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(UnitMetricSourceService, transport);
  }

  /** Returns raw non-negative functional-unit count rows and warnings. */
  async getUnitMetrics(request: GetUnitMetricsRequest): Promise<GetUnitMetricsResponse> {
    return this.client.getUnitMetrics(request);
  }
}
