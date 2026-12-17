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

import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { setupServer } from "msw/node";
import { http, HttpResponse } from "msw";
import { create, protoInt64 } from "@bufbuild/protobuf";
import { Code } from "@connectrpc/connect";

import { CostEventSourceClient, compareCostEvents } from "../src/clients/cost-event-source.js";
import {
  CostEventSchema,
  CostEventSeverity,
  CostEventType,
  ListCostEventsRequestSchema,
} from "../src/generated/finfocus/v1/cost_event_pb.js";

const baseUrl = "https://events.example.com";
const endpoint = `${baseUrl}/finfocus.v1.CostEventSourceService/ListCostEvents`;

function wireEvent(id: string): Record<string, unknown> {
  return {
    id,
    type: "COST_EVENT_TYPE_BUDGET_THRESHOLD",
    severity: "COST_EVENT_SEVERITY_WARNING",
    occurredAt: "2026-12-16T10:00:00Z",
    title: `Event ${id}`,
    source: "aws-budgets",
    provider: "aws",
    amount: 900,
    currency: "USD",
  };
}

const requests: Record<string, unknown>[] = [];

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    const body = (await request.json()) as Record<string, unknown>;
    requests.push(body);
    if (body.cursor === "cur-2") {
      return HttpResponse.json({ events: [wireEvent("evt-2")] });
    }
    if (body.provider === "rejected") {
      return HttpResponse.json(
        { code: "invalid_argument", message: "provider filter rejected" },
        { status: 400 },
      );
    }
    return HttpResponse.json({
      events: [wireEvent("evt-1")],
      nextCursor: "cur-2",
    });
  }),
);

beforeAll(() => server.listen());
afterEach(() => {
  server.resetHandlers();
  requests.length = 0;
});
afterAll(() => server.close());

describe("CostEventSourceClient", () => {
  const client = new CostEventSourceClient({ baseUrl });

  it("returns one page with filters and cursor", async () => {
    const resp = await client.listCostEvents(
      create(ListCostEventsRequestSchema, { provider: "aws", pageSize: 1 }),
    );

    expect(requests[0]).toMatchObject({ provider: "aws", pageSize: 1 });
    expect(resp.events).toHaveLength(1);
    expect(resp.events[0].id).toBe("evt-1");
    expect(resp.events[0].type).toBe(CostEventType.BUDGET_THRESHOLD);
    expect(resp.events[0].severity).toBe(CostEventSeverity.WARNING);
    expect(resp.nextCursor).toBe("cur-2");
  });

  it("iterates every page in order and defaults only missing or zero pageSize", async () => {
    const request = create(ListCostEventsRequestSchema);
    const ids: string[] = [];
    for await (const ev of client.costEvents(request)) {
      ids.push(ev.id);
    }

    expect(ids).toEqual(["evt-1", "evt-2"]);
    expect(requests).toHaveLength(2);
    expect(requests[0]).toMatchObject({ pageSize: 50 });
    expect(requests[1]).toMatchObject({ pageSize: 50, cursor: "cur-2" });
    expect(request.pageSize).toBe(0);
    expect(request.cursor).toBe("");
  });

  it("keeps a pageSize the caller set", async () => {
    const request = create(ListCostEventsRequestSchema, { pageSize: 1 });
    for await (const _ of client.costEvents(request)) {
      void _;
    }
    expect(requests[0]).toMatchObject({ pageSize: 1 });
  });

  it("stops on a repeated nextCursor", async () => {
    server.use(
      http.post(endpoint, () =>
        HttpResponse.json({
          events: [wireEvent("evt-1")],
          nextCursor: "same",
        }),
      ),
    );
    const walk = async () => {
      for await (const _ of client.costEvents(create(ListCostEventsRequestSchema))) {
        void _;
      }
    };
    await expect(walk()).rejects.toThrow("repeated page token");
  });

  it("stops after 10 consecutive empty cursor-bearing pages", async () => {
    let n = 0;
    server.use(
      http.post(endpoint, () => {
        n++;
        return HttpResponse.json({
          events: [],
          nextCursor: `empty-${n}`,
        });
      }),
    );
    const walk = async () => {
      for await (const _ of client.costEvents(create(ListCostEventsRequestSchema))) {
        void _;
      }
    };
    await expect(walk()).rejects.toThrow("exceeded 10 consecutive empty pages");
    expect(n).toBe(10);
  });

  it("propagates Connect errors with their code", async () => {
    await expect(
      client.listCostEvents(create(ListCostEventsRequestSchema, { provider: "rejected" })),
    ).rejects.toMatchObject({ code: Code.InvalidArgument });
  });

  it("compares events by occurredAt ascending then id ascending", () => {
    const missingTs = create(CostEventSchema, { id: "a" });
    const early = create(CostEventSchema, { id: "z", occurredAt: { seconds: protoInt64.parse("100"), nanos: 0 } });
    const midA = create(CostEventSchema, { id: "a", occurredAt: { seconds: protoInt64.parse("200"), nanos: 0 } });
    const midB = create(CostEventSchema, { id: "b", occurredAt: { seconds: protoInt64.parse("200"), nanos: 0 } });
    const midNano = create(CostEventSchema, { id: "a", occurredAt: { seconds: protoInt64.parse("200"), nanos: 5 } });

    expect(compareCostEvents(missingTs, early)).toBeLessThan(0);
    expect(compareCostEvents(early, midA)).toBeLessThan(0);
    expect(compareCostEvents(midA, midB)).toBeLessThan(0);
    expect(compareCostEvents(midB, midNano)).toBeLessThan(0);
    expect(compareCostEvents(midA, midA)).toBe(0);
    expect(compareCostEvents(midNano, early)).toBeGreaterThan(0);
  });
});
