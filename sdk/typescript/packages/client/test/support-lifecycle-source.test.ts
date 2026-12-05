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

import { SupportLifecycleSourceClient } from "../src/clients/support-lifecycle-source.js";
import {
  GetSupportLifecyclesRequestSchema,
  SupportLifecycleSourceService,
} from "../src/generated/finfocus/v1/support_lifecycle_pb.js";

const baseUrl = "https://lifecycle.example.com";
const endpoint = `${baseUrl}/${SupportLifecycleSourceService.typeName}/GetSupportLifecycles`;

let lastBody: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    lastBody = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({
      results: [
        {
          lifecycle: {
            product: "engine",
            phases: [{ phase: "SUPPORT_PHASE_STANDARD", end: "2027-01-01T00:00:00Z" }],
          },
        },
        {},
        { error: { code: 14, message: "catalog offline" } },
      ],
    });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  server.resetHandlers();
  lastBody = undefined;
});
afterAll(() => server.close());

describe("SupportLifecycleSourceClient", () => {
  it("sends a batch and decodes one result per item", async () => {
    const client = new SupportLifecycleSourceClient({ baseUrl });
    const request = create(GetSupportLifecyclesRequestSchema, {
      items: [
        {
          resource: { provider: "custom", resourceType: "compute:instance" },
          product: "engine",
          version: "1.2",
        },
        { resource: { provider: "custom", resourceType: "compute:instance" }, product: "unknown" },
        { resource: { provider: "custom", resourceType: "compute:instance" }, product: "broken" },
      ],
    });

    const response = await client.getSupportLifecycles(request);

    expect(lastBody?.items).toHaveLength(3);
    expect(response.results).toHaveLength(3);
    expect(response.results[0].result.case).toBe("lifecycle");
    expect(response.results[0].result.value).toMatchObject({ product: "engine" });
    expect(response.results[1].result.case).toBeUndefined();
    expect(response.results[2].result.case).toBe("error");
    expect(response.results[2].result.value).toMatchObject({ code: 14, message: "catalog offline" });
  });

  it("propagates a whole-call failure as a ConnectError", async () => {
    server.use(
      http.post(endpoint, () =>
        HttpResponse.json({ code: "invalid_argument", message: "items must not be empty" }, { status: 400 }),
      ),
    );
    const client = new SupportLifecycleSourceClient({ baseUrl });

    await expect(client.getSupportLifecycles(create(GetSupportLifecyclesRequestSchema, {}))).rejects.toMatchObject({
      name: "ConnectError",
    });
  });
});
