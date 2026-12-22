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

import { UnitMetricSourceClient } from "../src/clients/unit-metric-source.js";
import {
  GetUnitMetricsRequestSchema,
  UnitMetricSourceService,
} from "../src/generated/finfocus/v1/unit_metric_pb.js";

const baseUrl = "https://units.example.com";
const endpoint = `${baseUrl}/${UnitMetricSourceService.typeName}/GetUnitMetrics`;

let lastBody: Record<string, unknown> | undefined;

const server = setupServer(
  http.post(endpoint, async ({ request }) => {
    lastBody = (await request.json()) as Record<string, unknown>;
    return HttpResponse.json({
      rows: [
        {
          subject: { service: "api" },
          metric: "requests",
          amount: 1200,
          unit: "requests",
        },
      ],
      warnings: ["unknown unit metric \"nope\""],
    });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("UnitMetricSourceClient", () => {
  it("queries raw functional-unit counts and returns rows and warnings", async () => {
    const client = new UnitMetricSourceClient({ baseUrl });
    const start = timestampFromDate(new Date("2026-01-01T00:00:00.000Z"));
    const end = timestampFromDate(new Date("2026-01-01T01:00:00.000Z"));
    const response = await client.getUnitMetrics(
      create(GetUnitMetricsRequestSchema, {
        scope: "prod",
        start,
        end,
        selector: { service: "api" },
        metrics: ["requests", "nope"],
      }),
    );
    expect(lastBody).toMatchObject({
      scope: "prod",
      selector: { service: "api" },
      metrics: ["requests", "nope"],
    });
    expect(response.rows).toEqual([
      {
        $typeName: "finfocus.v1.UnitMetricRow",
        subject: { service: "api" },
        metric: "requests",
        amount: 1200,
        unit: "requests",
      },
    ]);
    expect(response.warnings).toEqual(["unknown unit metric \"nope\""]);
  });
});
