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
import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";

import { ScopedCostSourceClient } from "../src/clients/scoped-cost-source.js";
import {
  GetScopedCostRequestSchema,
  ScopedCostSourceService,
} from "../src/generated/finfocus/v1/scoped_cost_pb.js";

const baseUrl = "https://units.example.com";
const endpoint = `${baseUrl}/${ScopedCostSourceService.typeName}/GetScopedCost`;

let lastBody: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    lastBody = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({
      ...lastBody,
      forecast: { start: lastBody.start, currency: "USD", method: "source", point: 5, lower: 0 },
    });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("ScopedCostSourceClient", () => {
  it("keeps a workspace and a zero lower bound without a synthetic resource", async () => {
    const client = new ScopedCostSourceClient({ baseUrl });
    const result = await client.getScopedCost(create(GetScopedCostRequestSchema, {
      scope: { provider: "custom", workspaceId: "demo" },
      start: timestampFromDate(new Date(0)),
      end: timestampFromDate(new Date(1000)),
    }));
    expect(result.scope?.workspaceId).toBe("demo");
    expect(result.forecast?.lower).toBe(0);
    expect(result.forecast?.upper).toBeUndefined();
    expect(lastBody).not.toHaveProperty("resource");
  });
});
