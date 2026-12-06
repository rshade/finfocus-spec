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

import { clone } from "@bufbuild/protobuf";
import { createClient, Client } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import type { LicenseEntitlement } from "../generated/finfocus/v1/license_entitlement_pb.js";
import {
  LicenseEntitlementSourceService,
  GetLicenseEntitlementsRequest,
  GetLicenseEntitlementsRequestSchema,
  GetLicenseEntitlementsResponse,
} from "../generated/finfocus/v1/license_entitlement_pb.js";
import { ClientConfig } from "./auxiliary.js";
import { followPages } from "./pagination.js";

/**
 * Client for plugins that serve LicenseEntitlementSourceService, the licenses an
 * organization owns. Check PluginCapability.LICENSE_ENTITLEMENTS first. The
 * service is not resource-scoped, so there is no coverage check.
 *
 * Errors propagate as ConnectError with the code the plugin returned (for
 * example Code.InvalidArgument). Requests are not validated client-side.
 */
export class LicenseEntitlementSourceClient {
  private client: Client<typeof LicenseEntitlementSourceService>;

  constructor(config: ClientConfig) {
    const transport = config.transport || createConnectTransport({
      baseUrl: config.baseUrl,
      useBinaryFormat: false,
    });
    this.client = createClient(LicenseEntitlementSourceService, transport);
  }

  /** Returns one page of license entitlements matching the request's filters. */
  async getLicenseEntitlements(
    request: GetLicenseEntitlementsRequest,
  ): Promise<GetLicenseEntitlementsResponse> {
    return this.client.getLicenseEntitlements(request);
  }

  /**
   * Yields every entitlement matching the request's filters across all pages,
   * following nextPageToken with the same filters and page size. The request is
   * cloned, not modified. A missing or zero pageSize becomes 50; a negative
   * pageSize is sent unchanged. Throws after 10 consecutive empty pages that still
   * carry a token, or when a non-empty page token repeats.
   */
  async *licenseEntitlements(
    request: GetLicenseEntitlementsRequest,
  ): AsyncGenerator<LicenseEntitlement, void, unknown> {
    const next = clone(GetLicenseEntitlementsRequestSchema, request);
    yield* followPages(next, () => this.getLicenseEntitlements(next), (page) => page.entitlements);
  }
}
