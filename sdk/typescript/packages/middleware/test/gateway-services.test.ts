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

import { describe, expect, it, vi } from "vitest";
import { PassThrough } from "stream";
import * as http from "http";
import { create, fromJson } from "@bufbuild/protobuf";
import {
  AllocateResponseSchema,
  EvaluatePoliciesResponseSchema,
  GetBillingPeriodsResponseSchema,
  GetContractCommitmentsResponseSchema,
  GetInvoiceDetailsResponseSchema,
  GetLicenseEntitlementsResponseSchema,
  GetStatsResponseSchema,
  GetSupportLifecyclesResponseSchema,
  GetVulnerabilitiesResponseSchema,
  ListCostEventsResponseSchema,
  ScoreRecommendationsResponseSchema,
  GetRecommendationsResponseSchema,
  POLICY_EVALUATION_TYPE_URL,
  finfocusJsonRegistry,
  unpackPolicyEvaluation,
  type ScoreRecommendationsRequest,
  type AllocatorClient,
  type CostEventSourceClient,
  type CostSourceClient,
  type LicenseEntitlementSourceClient,
  type PolicySourceClient,
  type RecommendationScorerClient,
  type SupplementalDatasetClient,
  type SupportLifecycleSourceClient,
  type UsageSourceClient,
  type VulnerabilitySourceClient,
} from "@rshade/finfocus-client";
import { RESTGateway, type RESTGatewayConfig } from "../src/gateway.js";
import { currentCallHeaders, MALFORMED_CREDENTIALS_MESSAGE } from "../src/call-headers.js";
import { listen } from "./plugin-server.js";

const TRACE = "abcdef1234567890abcdef1234567890";
const SECRET = "test-secret-value";

function gateway(partial: Partial<RESTGatewayConfig> = {}): RESTGateway {
  return new RESTGateway({ costSourceClient: {} as CostSourceClient, ...partial });
}

describe("RESTGateway service coverage", () => {
  const routes: Array<[string, string, Partial<RESTGatewayConfig>]> = [
    ["/finfocus.v1.UsageSourceService/GetStats", "usageSourceClient", {
      usageSourceClient: { getStats: async () => create(GetStatsResponseSchema) } as unknown as UsageSourceClient,
    }],
    ["/finfocus.v1.AllocatorService/Allocate", "allocatorClient", {
      allocatorClient: { allocate: async () => create(AllocateResponseSchema) } as unknown as AllocatorClient,
    }],
    ["/finfocus.v1.SupplementalDatasetService/GetContractCommitments", "supplementalDatasetClient", {
      supplementalDatasetClient: {
        getContractCommitments: async () => create(GetContractCommitmentsResponseSchema),
      } as unknown as SupplementalDatasetClient,
    }],
    ["/finfocus.v1.SupplementalDatasetService/GetBillingPeriods", "supplementalDatasetClient", {
      supplementalDatasetClient: {
        getBillingPeriods: async () => create(GetBillingPeriodsResponseSchema),
      } as unknown as SupplementalDatasetClient,
    }],
    ["/finfocus.v1.SupplementalDatasetService/GetInvoiceDetails", "supplementalDatasetClient", {
      supplementalDatasetClient: {
        getInvoiceDetails: async () => create(GetInvoiceDetailsResponseSchema),
      } as unknown as SupplementalDatasetClient,
    }],
    ["/finfocus.v1.RecommendationScorerService/ScoreRecommendations", "recommendationScorerClient", {
      recommendationScorerClient: {
        scoreRecommendations: async () => create(ScoreRecommendationsResponseSchema),
      } as unknown as RecommendationScorerClient,
    }],
    ["/finfocus.v1.SupportLifecycleSourceService/GetSupportLifecycles", "supportLifecycleSourceClient", {
      supportLifecycleSourceClient: {
        getSupportLifecycles: async () => create(GetSupportLifecyclesResponseSchema),
      } as unknown as SupportLifecycleSourceClient,
    }],
    ["/finfocus.v1.VulnerabilitySourceService/GetVulnerabilities", "vulnerabilitySourceClient", {
      vulnerabilitySourceClient: {
        getVulnerabilities: async () => create(GetVulnerabilitiesResponseSchema),
      } as unknown as VulnerabilitySourceClient,
    }],
    ["/finfocus.v1.LicenseEntitlementSourceService/GetLicenseEntitlements", "licenseEntitlementSourceClient", {
      licenseEntitlementSourceClient: {
        getLicenseEntitlements: async () => create(GetLicenseEntitlementsResponseSchema),
      } as unknown as LicenseEntitlementSourceClient,
    }],
    ["/finfocus.v1.PolicySourceService/EvaluatePolicies", "policySourceClient", {
      policySourceClient: {
        evaluatePolicies: async () => create(EvaluatePoliciesResponseSchema),
      } as unknown as PolicySourceClient,
    }],
    ["/finfocus.v1.CostEventSourceService/ListCostEvents", "costEventSourceClient", {
      costEventSourceClient: {
        listCostEvents: async () => create(ListCostEventsResponseSchema),
      } as unknown as CostEventSourceClient,
    }],
  ];

  it.each(routes)("routes %s when its client is configured", async (path, _field, config) => {
    const result = await gateway(config).dispatch(path, "{}");

    expect(result.status).toBe(200);
    expect(result.body).not.toMatchObject({ error: expect.anything() });
  });

  it.each(routes)("returns 404 for %s when its client is omitted", async (path) => {
    const result = await gateway().dispatch(path, "{}");

    expect(result.status).toBe(404);
  });

  it("returns 404 for an unknown method on a configured service", async () => {
    const result = await gateway({
      usageSourceClient: { getStats: async () => create(GetStatsResponseSchema) } as unknown as UsageSourceClient,
    }).dispatch("/finfocus.v1.UsageSourceService/Nope", "{}");

    expect(result.status).toBe(404);
  });
});

describe("RESTGateway packed policy evaluations", () => {
  const packed = {
    "@type": POLICY_EVALUATION_TYPE_URL,
    outcomes: [{ ruleId: "owner-tag", outcome: "POLICY_OUTCOME_PASS" }],
  };

  it("reads a packed evaluation from the request body", async () => {
    const scoreRecommendations = vi.fn(async (_request: ScoreRecommendationsRequest) =>
      create(ScoreRecommendationsResponseSchema),
    );

    const result = await gateway({
      recommendationScorerClient: { scoreRecommendations } as unknown as RecommendationScorerClient,
    }).dispatch(
      "/finfocus.v1.RecommendationScorerService/ScoreRecommendations",
      JSON.stringify({ recommendations: [{ id: "r1", resource: { policyEvaluation: packed } }] }),
    );

    expect(result.status).toBe(200);
    const [sent] = scoreRecommendations.mock.calls[0];
    expect(unpackPolicyEvaluation(sent.recommendations[0].resource?.policyEvaluation).outcomes[0].ruleId).toBe("owner-tag");
  });

  it("writes a packed evaluation in the response body", async () => {
    const getRecommendations = vi.fn(async () =>
      fromJson(GetRecommendationsResponseSchema, { recommendations: [{ id: "r1", resource: { policyEvaluation: packed } }] }, {
        registry: finfocusJsonRegistry,
      }),
    );

    const result = await gateway({
      costSourceClient: { getRecommendations } as unknown as CostSourceClient,
    }).dispatch("/finfocus.v1.CostSourceService/GetRecommendations", "{}");

    expect(result.status).toBe(200);
    expect(result.body).toMatchObject({ recommendations: [{ id: "r1", resource: { policyEvaluation: packed } }] });
  });
});

describe("RESTGateway call header forwarding", () => {
  it("leaves incoming credential headers unread unless forwarding is enabled", async () => {
    const getStats = vi.fn(async () => {
      expect(currentCallHeaders()).toBeUndefined();
      return create(GetStatsResponseSchema);
    });
    const req = fakePost("/finfocus.v1.UsageSourceService/GetStats", {
      "x-finfocus-credential-token": SECRET,
      "x-finfocus-trace-id": TRACE,
    });
    const reply = capture();

    await gateway({ usageSourceClient: { getStats } as unknown as UsageSourceClient }).handleRequest(req, reply.res);

    expect(reply.status).toBe(200);
    expect(getStats).toHaveBeenCalledOnce();
  });

  it("copies a valid trace id and credential set into the call context", async () => {
    const getStats = vi.fn(async () => {
      const ctx = currentCallHeaders();
      expect(ctx?.traceId).toBe(TRACE);
      expect(ctx?.credentials?.get("Token")).toBe(SECRET);
      expect(String(ctx?.credentials)).not.toContain(SECRET);
      return create(GetStatsResponseSchema);
    });
    const req = fakePost("/finfocus.v1.UsageSourceService/GetStats", {
      "X-Finfocus-Credential-Token": SECRET,
      "X-Finfocus-Trace-Id": TRACE,
    });
    const reply = capture();

    await gateway({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }).handleRequest(req, reply.res);

    expect(reply.status).toBe(200);
  });

  it("rejects malformed credential headers without quoting them or calling upstream", async () => {
    const getStats = vi.fn(async () => create(GetStatsResponseSchema));
    const log = vi.spyOn(console, "error").mockImplementation(() => {});
    const req = fakePost("/finfocus.v1.UsageSourceService/GetStats", {
      "x-finfocus-credential-token": [SECRET, "second-secret"],
    });
    const reply = capture();

    await gateway({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }).handleRequest(req, reply.res);

    expect(reply.status).toBe(400);
    expect(reply.payload).toContain(MALFORMED_CREDENTIALS_MESSAGE);
    expect(reply.payload).not.toContain(SECRET);
    expect(reply.payload).not.toContain("second-secret");
    expect(log.mock.calls.flat().join(" ")).not.toContain(SECRET);
    expect(getStats).not.toHaveBeenCalled();
    log.mockRestore();
  });

  it("drops an unusable trace id and still calls upstream", async () => {
    const getStats = vi.fn(async () => {
      expect(currentCallHeaders()?.traceId).toBeUndefined();
      return create(GetStatsResponseSchema);
    });
    const req = fakePost("/finfocus.v1.UsageSourceService/GetStats", {
      "x-finfocus-trace-id": "not-a-trace",
    });
    const reply = capture();

    await gateway({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }).handleRequest(req, reply.res);

    expect(reply.status).toBe(200);
  });
});

const TRACE_OTHER = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb";
const COMMA_SECRET = "secret, with comma";

describe("RESTGateway runtime header parsing", () => {
  it("rejects a repeated credential header on a real Node request", async () => {
    const getStats = vi.fn(async () => create(GetStatsResponseSchema));
    const log = vi.spyOn(console, "error").mockImplementation(() => {});
    const reply = await postLive({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }, [
      ["x-finfocus-credential-token", [SECRET, "second-secret"]],
      ["x-finfocus-trace-id", TRACE],
    ]);

    expect(reply.status).toBe(400);
    expect(reply.body).toContain(MALFORMED_CREDENTIALS_MESSAGE);
    expect(reply.body).not.toContain(SECRET);
    expect(reply.body).not.toContain("second-secret");
    expect(log.mock.calls.flat().join(" ")).not.toContain(SECRET);
    expect(getStats).not.toHaveBeenCalled();
    log.mockRestore();
  });

  it("keeps the first trace value when a real Node request repeats it", async () => {
    const getStats = vi.fn(async () => {
      const ctx = currentCallHeaders();
      expect(ctx?.traceId).toBe(TRACE);
      expect(ctx?.credentials?.get("token")).toBe(COMMA_SECRET);
      return create(GetStatsResponseSchema);
    });
    const reply = await postLive({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }, [
      ["x-finfocus-credential-token", COMMA_SECRET],
      ["x-finfocus-trace-id", [TRACE, TRACE_OTHER]],
    ]);

    expect(reply.status).toBe(200);
    expect(reply.body).not.toContain(COMMA_SECRET);
    expect(getStats).toHaveBeenCalledOnce();
  });

  it("drops an unusable first trace value and ignores a later one", async () => {
    const getStats = vi.fn(async () => {
      expect(currentCallHeaders()?.traceId).toBeUndefined();
      return create(GetStatsResponseSchema);
    });
    const reply = await postLive({
      usageSourceClient: { getStats } as unknown as UsageSourceClient,
      forwardCallHeaders: true,
    }, [
      ["x-finfocus-trace-id", ["not-a-trace", TRACE]],
    ]);

    expect(reply.status).toBe(200);
    expect(getStats).toHaveBeenCalledOnce();
  });
});

type Incoming = PassThrough & http.IncomingMessage & { body?: unknown };

function fakePost(url: string, headers: Record<string, string | string[]>): Incoming {
  return Object.assign(new PassThrough(), {
    method: "POST",
    url,
    headers,
    body: {},
  }) as Incoming;
}

async function postLive(
  config: Partial<RESTGatewayConfig>,
  fields: ReadonlyArray<readonly [string, string | readonly string[]]>,
): Promise<{ status: number; body: string }> {
  const server = await listen((req, res) => {
    void gateway(config).handleRequest(req, res);
  });
  try {
    return await postLiveOn(server.baseUrl, fields);
  } finally {
    await server.close();
  }
}

function postLiveOn(
  baseUrl: string,
  fields: ReadonlyArray<readonly [string, string | readonly string[]]>,
): Promise<{ status: number; body: string }> {
  const url = new URL(baseUrl);
  const req = http.request({
    hostname: url.hostname,
    port: url.port,
    path: "/finfocus.v1.UsageSourceService/GetStats",
    method: "POST",
  });
  for (const [name, value] of fields) req.setHeader(name, value);
  req.end("{}");
  return new Promise((resolve, reject) => {
    req.on("error", reject);
    req.on("response", (res) => {
      const chunks: Buffer[] = [];
      res.on("data", (chunk: Buffer) => chunks.push(chunk));
      res.on("end", () => resolve({ status: res.statusCode ?? 0, body: Buffer.concat(chunks).toString() }));
    });
  });
}

function capture() {
  const reply = {
    status: 0,
    payload: "",
    res: undefined as unknown as http.ServerResponse,
  };
  reply.res = {
    writeHead: (code: number) => {
      reply.status = code;
      return reply.res;
    },
    end: (data?: string) => {
      reply.payload = data ?? "";
      return reply.res;
    },
  } as unknown as http.ServerResponse;
  return reply;
}
