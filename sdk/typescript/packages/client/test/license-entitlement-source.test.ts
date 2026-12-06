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
import { Code } from "@connectrpc/connect";

import { LicenseEntitlementSourceClient } from "../src/clients/license-entitlement-source.js";
import {
  GetLicenseEntitlementsRequestSchema,
} from "../src/generated/finfocus/v1/license_entitlement_pb.js";
import { LicenseMetric } from "../src/generated/finfocus/v1/enums_pb.js";

const baseUrl = "https://licenses.example.com";
const endpoint = `${baseUrl}/finfocus.v1.LicenseEntitlementSourceService/GetLicenseEntitlements`;

function wireEntitlement(product: string, owned: number): Record<string, unknown> {
  return {
    publisher: "acme",
    product,
    edition: "enterprise",
    metric: "LICENSE_METRIC_CORE",
    owned,
    consumed: 4,
    available: owned - 4,
  };
}

const requests: Record<string, unknown>[] = [];

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    const body = (await request.json()) as Record<string, unknown>;
    requests.push(body);
    if (body.pageToken === "page-2") {
      return HttpResponse.json({ entitlements: [wireEntitlement("db", 8)], totalCount: 2 });
    }
    if (body.product === "rejected") {
      return HttpResponse.json(
        { code: "invalid_argument", message: "product filter rejected" },
        { status: 400 },
      );
    }
    return HttpResponse.json({
      entitlements: [wireEntitlement("db", 16)],
      nextPageToken: "page-2",
      totalCount: 2,
    });
  }),
);

beforeAll(() => server.listen());
afterEach(() => {
  server.resetHandlers();
  requests.length = 0;
});
afterAll(() => server.close());

describe("LicenseEntitlementSourceClient", () => {
  const client = new LicenseEntitlementSourceClient({ baseUrl });

  it("returns one page with the filters and page size sent", async () => {
    const resp = await client.getLicenseEntitlements(
      create(GetLicenseEntitlementsRequestSchema, { product: "db", pageSize: 1 }),
    );

    expect(requests[0]).toMatchObject({ product: "db", pageSize: 1 });
    expect(resp.entitlements).toHaveLength(1);
    expect(resp.entitlements[0].metric).toBe(LicenseMetric.CORE);
    expect(resp.entitlements[0].owned).toBe(16);
    expect(resp.entitlements[0].consumed).toBe(4);
    expect(resp.nextPageToken).toBe("page-2");
    expect(resp.totalCount).toBe(2);
  });

  it("iterates every page in order and defaults only a missing or zero page size", async () => {
    const request = create(GetLicenseEntitlementsRequestSchema);
    const owned: number[] = [];
    for await (const entitlement of client.licenseEntitlements(request)) {
      owned.push(entitlement.owned);
    }

    expect(owned).toEqual([16, 8]);
    expect(requests).toHaveLength(2);
    expect(requests[0]).toMatchObject({ pageSize: 50 });
    expect(requests[1]).toMatchObject({ pageSize: 50, pageToken: "page-2" });
    expect(request.pageSize).toBe(0);
  });

  it("keeps a page size the caller set", async () => {
    const request = create(GetLicenseEntitlementsRequestSchema, { pageSize: 1 });
    for await (const _ of client.licenseEntitlements(request)) {
      void _;
    }
    expect(requests[0]).toMatchObject({ pageSize: 1 });
  });

  it("stops on a repeated page token", async () => {
    const repeating = new LicenseEntitlementSourceClient({ baseUrl });
    server.use(
      http.post(endpoint, () =>
        HttpResponse.json({
          entitlements: [wireEntitlement("db", 1)],
          nextPageToken: "same",
          totalCount: 9,
        }),
      ),
    );
    const walk = async () => {
      for await (const _ of repeating.licenseEntitlements(create(GetLicenseEntitlementsRequestSchema))) {
        void _;
      }
    };
    await expect(walk()).rejects.toThrow("repeated page token");
  });

  it("propagates Connect errors with their code", async () => {
    await expect(
      client.getLicenseEntitlements(create(GetLicenseEntitlementsRequestSchema, { product: "rejected" })),
    ).rejects.toMatchObject({ code: Code.InvalidArgument });
  });
});
