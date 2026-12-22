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
  ScopedCostSourceService,
  GetScopedCostRequest,
  GetScopedCostResponse,
} from "../generated/finfocus/v1/scoped_cost_pb.js";
import { ClientConfig } from "./auxiliary.js";

/** Query actual costs and an optional forecast over a half-open [start, end) window. */
export class ScopedCostSourceClient {
  private client: Client<typeof ScopedCostSourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(ScopedCostSourceService, transport);
  }

  /** Returns actual costs and an optional source forecast. */
  async getScopedCost(request: GetScopedCostRequest): Promise<GetScopedCostResponse> {
    return this.client.getScopedCost(request);
  }
}
