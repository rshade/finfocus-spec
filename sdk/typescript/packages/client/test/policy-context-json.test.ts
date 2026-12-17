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
import { create, fromJson, toJson } from "@bufbuild/protobuf";

import { CostSourceClient } from "../src/clients/cost-source.js";
import { RecommendationScorerClient } from "../src/clients/recommendation-scorer.js";
import { GetRecommendationsRequestSchema } from "../src/generated/finfocus/v1/costsource_pb.js";
import { PolicyEvaluationSchema, PolicyOutcome } from "../src/generated/finfocus/v1/policy_source_pb.js";
import { ScoreRecommendationsRequestSchema } from "../src/generated/finfocus/v1/scoring_pb.js";
import { finfocusJsonRegistry } from "../src/utils/json-registry.js";
import { POLICY_EVALUATION_TYPE_URL, packPolicyEvaluation, unpackPolicyEvaluation } from "../src/utils/policy-context.js";

const baseUrl = "https://plugin.example.com";
const packedJson = {
  "@type": POLICY_EVALUATION_TYPE_URL,
  outcomes: [{ ruleId: "owner-tag", outcome: "POLICY_OUTCOME_PASS" }],
};

let lastScoreRequest: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(`${baseUrl}/finfocus.v1.RecommendationScorerService/ScoreRecommendations`, async ({ request }) => {
    lastScoreRequest = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({ results: [{ recommendationId: "r1", scores: { risk: 0.1 } }] });
  }),
  http.post(`${baseUrl}/finfocus.v1.CostSourceService/GetRecommendations`, () =>
    HttpResponse.json({ recommendations: [{ id: "r1", resource: { policyEvaluation: packedJson } }] }),
  ),
);

beforeAll(() => server.listen());
afterEach(() => {
  server.resetHandlers();
  lastScoreRequest = undefined;
});
afterAll(() => server.close());

function evaluation() {
  return create(PolicyEvaluationSchema, { outcomes: [{ ruleId: "owner-tag", outcome: PolicyOutcome.PASS }] });
}

describe("policy evaluation over JSON", () => {
  it("resolves the packed type through finfocusJsonRegistry", () => {
    const request = create(ScoreRecommendationsRequestSchema, {
      recommendations: [{ id: "r1", resource: { policyEvaluation: packPolicyEvaluation(evaluation()) } }],
    });

    expect(() => toJson(ScoreRecommendationsRequestSchema, request)).toThrow();
    const json = toJson(ScoreRecommendationsRequestSchema, request, { registry: finfocusJsonRegistry });
    const back = fromJson(ScoreRecommendationsRequestSchema, json, { registry: finfocusJsonRegistry });

    expect(unpackPolicyEvaluation(back.recommendations[0].resource?.policyEvaluation)).toEqual(evaluation());
  });

  it("sends a packed evaluation through the default scorer transport", async () => {
    const client = new RecommendationScorerClient({ baseUrl });

    await client.scoreRecommendations(
      create(ScoreRecommendationsRequestSchema, {
        recommendations: [{ id: "r1", resource: { policyEvaluation: packPolicyEvaluation(evaluation()) } }],
      }),
    );

    expect(lastScoreRequest).toMatchObject({
      recommendations: [{ id: "r1", resource: { policyEvaluation: packedJson } }],
    });
  });

  it("reads a packed evaluation through the default cost source transport", async () => {
    const client = new CostSourceClient({ baseUrl });

    const response = await client.getRecommendations(create(GetRecommendationsRequestSchema));

    expect(unpackPolicyEvaluation(response.recommendations[0].resource?.policyEvaluation)).toEqual(evaluation());
  });
});
