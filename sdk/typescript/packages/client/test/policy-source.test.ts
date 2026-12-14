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

import { PolicySourceClient } from "../src/clients/policy-source.js";
import {
  EvaluatePoliciesRequestSchema,
  PolicyOutcome,
  PolicySeverity,
  PolicySourceService,
} from "../src/generated/finfocus/v1/policy_source_pb.js";

const baseUrl = "https://policies.example.com";
const endpoint = `${baseUrl}/${PolicySourceService.typeName}/EvaluatePolicies`;

let lastBody: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    lastBody = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({
      results: [
        {
          evaluation: {
            outcomes: [
              { ruleId: "required-tags", outcome: "POLICY_OUTCOME_FAIL", severity: "POLICY_SEVERITY_MANDATORY" },
            ],
          },
        },
        {},
        { error: { code: 14, message: "rules offline" } },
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

const resource = { provider: "custom", resourceType: "compute:instance" };

describe("PolicySourceClient", () => {
  it("sends a batch and decodes one result per resource", async () => {
    const client = new PolicySourceClient({ baseUrl });

    const response = await client.evaluatePolicies(
      create(EvaluatePoliciesRequestSchema, { resources: [resource, resource, resource] }),
    );

    expect(lastBody?.resources).toHaveLength(3);
    expect(response.results.map((result) => result.result.case)).toEqual(["evaluation", undefined, "error"]);
    expect(response.results[0].result.value).toMatchObject({
      outcomes: [
        { ruleId: "required-tags", outcome: PolicyOutcome.FAIL, severity: PolicySeverity.MANDATORY },
      ],
    });
  });

  it("propagates a whole-call failure as a ConnectError", async () => {
    server.use(
      http.post(endpoint, () =>
        HttpResponse.json({ code: "invalid_argument", message: "resources must not be empty" }, { status: 400 }),
      ),
    );
    const client = new PolicySourceClient({ baseUrl });

    await expect(client.evaluatePolicies(create(EvaluatePoliciesRequestSchema, {}))).rejects.toMatchObject({
      name: "ConnectError",
    });
  });
});
