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

import { clone, protoInt64 } from "@bufbuild/protobuf";
import { createClient, Client } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import type { CostEvent } from "../generated/finfocus/v1/cost_event_pb.js";
import {
  CostEventSourceService,
  ListCostEventsRequest,
  ListCostEventsRequestSchema,
  ListCostEventsResponse,
} from "../generated/finfocus/v1/cost_event_pb.js";
import { ClientConfig } from "./auxiliary.js";
import { followCursorPages } from "./pagination.js";

/**
 * Client for plugins that serve CostEventSourceService, a stateless,
 * read-only, cursor-polled feed of normalized cost events. Check
 * PluginCapability.COST_EVENT_SOURCE first.
 *
 * Errors propagate as ConnectError with the code the plugin returned (for
 * example Code.InvalidArgument). Requests are not validated client-side.
 */
export class CostEventSourceClient {
  private client: Client<typeof CostEventSourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(CostEventSourceService, transport);
  }

  /** Returns one chronologically ordered page of normalized cost events. */
  async listCostEvents(request: ListCostEventsRequest): Promise<ListCostEventsResponse> {
    return this.client.listCostEvents(request);
  }

  /**
   * Yields every available cost event matching the request's filters across all
   * pages, following nextCursor with the same filters and page size. The request
   * is cloned, not modified. A missing or zero pageSize becomes 50; a negative
   * pageSize is sent unchanged. Throws after 10 consecutive empty pages that
   * still carry a cursor, or when a non-empty cursor repeats.
   */
  async *costEvents(request: ListCostEventsRequest): AsyncGenerator<CostEvent, void, unknown> {
    const next = clone(ListCostEventsRequestSchema, request);
    yield* followCursorPages(next, () => this.listCostEvents(next), (page) => page.events);
  }
}

/**
 * Compares two CostEvent records in canonical chronological order:
 * occurredAt ascending (seconds, then nanos), breaking ties by id ascending.
 */
export function compareCostEvents(a: CostEvent, b: CostEvent): number {
  const aSec = a.occurredAt ? a.occurredAt.seconds : protoInt64.zero;
  const bSec = b.occurredAt ? b.occurredAt.seconds : protoInt64.zero;
  if (aSec !== bSec) {
    if (typeof aSec === "string" || typeof bSec === "string") {
      const aNum = Number(aSec);
      const bNum = Number(bSec);
      if (aNum !== bNum) {
        return aNum < bNum ? -1 : 1;
      }
    }
    return aSec < bSec ? -1 : 1;
  }
  const aNanos = a.occurredAt?.nanos ?? 0;
  const bNanos = b.occurredAt?.nanos ?? 0;
  if (aNanos !== bNanos) {
    return aNanos - bNanos;
  }
  if (a.id === b.id) {
    return 0;
  }
  return a.id < b.id ? -1 : 1;
}
