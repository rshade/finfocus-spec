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
import type * as http from "http";
import { create } from "@bufbuild/protobuf";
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
  ScoreRecommendationsResponseSchema,
  type AllocatorClient,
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

type Incoming = PassThrough & http.IncomingMessage & { body?: unknown };

function fakePost(url: string, headers: Record<string, string | string[]>): Incoming {
  return Object.assign(new PassThrough(), {
    method: "POST",
    url,
    headers,
    body: {},
  }) as Incoming;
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
