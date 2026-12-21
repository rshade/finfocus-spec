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

import { Code, ConnectError } from "@connectrpc/connect";
import {
  create,
  EstimateCostResponseSchema,
  GetActualCostResponseSchema,
  GetPricingSpecResponseSchema,
  GetProjectedCostResponseSchema,
  NameResponseSchema,
  PluginCapability,
  SupportsResponseSchema,
} from "@rshade/finfocus-client";
import { servePlugin } from "finfocus-middleware";

const PLUGIN_NAME = "ts-minimal-example";
const PLUGIN_VERSION = "0.1.0";
const SPEC_VERSION = "0.8.6";

function isSupportedAwsInstance(provider?: string, resourceType?: string): boolean {
  return (
    provider === "aws" &&
    (resourceType === "ec2" || resourceType === "aws:ec2/instance:Instance")
  );
}

async function main(): Promise<void> {
  await servePlugin({
    pluginInfo: {
      name: PLUGIN_NAME,
      version: PLUGIN_VERSION,
      specVersion: SPEC_VERSION,
      providers: ["aws"],
      capabilities: [
        PluginCapability.PROJECTED_COSTS,
        PluginCapability.ACTUAL_COSTS,
        PluginCapability.PRICING_SPEC,
        PluginCapability.ESTIMATE_COST,
      ],
    },
    costSource: {
      name: () => create(NameResponseSchema, { name: PLUGIN_NAME }),

      supports: (req) => {
        const resource = req.resource;
        if (!resource) {
          throw new ConnectError("resource is required", Code.InvalidArgument);
        }
        if (!isSupportedAwsInstance(resource.provider, resource.resourceType)) {
          return create(SupportsResponseSchema, {
            supported: false,
            reason: `unsupported resource: ${resource.provider}/${resource.resourceType}`,
          });
        }
        return create(SupportsResponseSchema, { supported: true });
      },

      getProjectedCost: (req) => {
        const resource = req.resource;
        if (!resource) {
          throw new ConnectError("resource is required", Code.InvalidArgument);
        }
        if (!isSupportedAwsInstance(resource.provider, resource.resourceType)) {
          throw new ConnectError(
            `unsupported resource: ${resource.provider}/${resource.resourceType}`,
            Code.NotFound,
          );
        }
        return create(GetProjectedCostResponseSchema, {
          unitPrice: 0.0416,
          currency: "USD",
          costPerMonth: 30.37,
          billingDetail: "On-demand t3.medium estimate (730 hrs/month)",
        });
      },

      getActualCost: (req) => {
        if (!req.resourceId) {
          throw new ConnectError("resource_id is required", Code.InvalidArgument);
        }
        if (req.start && req.end) {
          const startMs = Number(req.start.seconds) * 1000 + Math.floor(req.start.nanos / 1_000_000);
          const endMs = Number(req.end.seconds) * 1000 + Math.floor(req.end.nanos / 1_000_000);
          if (endMs <= startMs) {
            throw new ConnectError("end must be after start", Code.InvalidArgument);
          }
        }
        return create(GetActualCostResponseSchema, { results: [] });
      },

      getPricingSpec: (req) => {
        const resource = req.resource;
        if (!resource) {
          throw new ConnectError("resource is required", Code.InvalidArgument);
        }
        if (!isSupportedAwsInstance(resource.provider, resource.resourceType)) {
          throw new ConnectError(
            `unsupported resource: ${resource.provider}/${resource.resourceType}`,
            Code.NotFound,
          );
        }
        return create(GetPricingSpecResponseSchema, {
          spec: {
            provider: resource.provider,
            resourceType: resource.resourceType,
            sku: resource.sku || "t3.medium",
            region: resource.region || "us-east-1",
            billingMode: "per_hour",
            ratePerUnit: 0.0416,
            currency: "USD",
            unit: "hour",
            description: "Minimal TypeScript example pricing spec",
          },
        });
      },

      estimateCost: (req) => {
        if (!req.resourceType) {
          throw new ConnectError("resource_type is required", Code.InvalidArgument);
        }
        return create(EstimateCostResponseSchema, {
          currency: "USD",
          costMonthly: 30.37,
        });
      },
    },
  });
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
