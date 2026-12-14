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
  PolicySourceService,
  EvaluatePoliciesRequest,
  EvaluatePoliciesResponse,
} from "../generated/finfocus/v1/policy_source_pb.js";
import { ClientConfig } from "./auxiliary.js";

/**
 * Client for plugins that serve PolicySourceService.
 *
 * The source answers one result per resource, in order. A result holds the
 * outcomes of the plugin's rules, a per-resource error, or neither, which means
 * unknown and is not a pass. Errors for the whole call propagate as
 * ConnectError. Requests are not validated client-side.
 */
export class PolicySourceClient {
  private client: Client<typeof PolicySourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(PolicySourceService, transport);
  }

  /** Evaluates up to 100 resources and answers one result per resource. */
  async evaluatePolicies(request: EvaluatePoliciesRequest): Promise<EvaluatePoliciesResponse> {
    return this.client.evaluatePolicies(request);
  }
}
