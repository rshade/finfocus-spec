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

import { OwnershipSourceClient } from "../src/clients/ownership-source.js";
import {
  ResolveOwnershipRequestSchema,
  OwnershipSourceService,
} from "../src/generated/finfocus/v1/ownership_pb.js";

const baseUrl = "https://ownership.example.com";
const endpoint = `${baseUrl}/${OwnershipSourceService.typeName}/ResolveOwnership`;

let lastBody: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    lastBody = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({
      results: [
        {
          record: { virtualTags: { team: "ops" }, source: "catalog" },
        },
        {},
        { error: { code: 14, message: "offline" } },
      ],
    });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("OwnershipSourceClient", () => {
  it("preserves duplicate descriptors and distinguishes unknown from failure", async () => {
    const client = new OwnershipSourceClient({ baseUrl });
    const vm = { provider: "custom", resourceType: "vm" };
    const resources = [vm, { ...vm, resourceType: "disk" }, vm];
    const response = await client.resolveOwnership(create(ResolveOwnershipRequestSchema, { resources }));
    expect(lastBody).toEqual({ resources });
    expect(response.results.map(r => r.result.case)).toEqual(["record", undefined, "error"]);
    expect(response.results[0].result.value).toMatchObject({ virtualTags: { team: "ops" }, source: "catalog" });
  });
});
