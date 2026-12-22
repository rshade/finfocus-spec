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
  OwnershipSourceService,
  ResolveOwnershipRequest,
  ResolveOwnershipResponse,
} from "../generated/finfocus/v1/ownership_pb.js";
import { ClientConfig } from "./auxiliary.js";

/** Resolve ownership in input order. An unset result means unknown. */
export class OwnershipSourceClient {
  private client: Client<typeof OwnershipSourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(OwnershipSourceService, transport);
  }

  /** Answers a batch of up to 100 lookups with one result per item. */
  async resolveOwnership(request: ResolveOwnershipRequest): Promise<ResolveOwnershipResponse> {
    return this.client.resolveOwnership(request);
  }
}
