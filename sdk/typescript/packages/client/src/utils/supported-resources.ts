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

// Helpers for GetPluginInfoResponse.supportedResources. They mirror
// sdk/go/pluginsdk/supported_resources.go and share its case table,
// sdk/go/testing/testdata/resource_type_patterns.json.

import type { GetPluginInfoResponse } from "../generated/finfocus/v1/costsource_pb.js";

/**
 * Reports whether resourceType matches pattern. "*" matches any run of
 * characters, including "/" and ":"; "?" matches one code point; everything
 * else matches itself, case-sensitively, and the whole type must match the whole
 * pattern. It does not validate the pattern.
 */
export function matchResourceTypePattern(pattern: string, resourceType: string): boolean {
  const pat = Array.from(pattern);
  const str = Array.from(resourceType);
  let p = 0;
  let s = 0;
  let starP = -1;
  let starS = 0;
  while (s < str.length) {
    if (p < pat.length) {
      if (pat[p] === "*") {
        starP = p;
        starS = s;
        p++;
        continue;
      }
      if (pat[p] === "?" || pat[p] === str[s]) {
        p++;
        s++;
        continue;
      }
    }
    if (starP < 0) {
      return false;
    }
    starS++;
    s = starS;
    p = starP + 1;
  }
  while (p < pat.length && pat[p] === "*") {
    p++;
  }
  return p === pat.length;
}

/**
 * Reports whether a host should ask the plugin's Supports about a resource. True
 * when info is undefined, has no supportedResources entry for provider, or an
 * entry matches; false only when the plugin lists types for provider and none
 * matches. Supports stays final either way.
 */
export function advertisesResourceType(
  info: GetPluginInfoResponse | undefined,
  provider: string,
  resourceType: string,
): boolean {
  const resources = info?.supportedResources;
  if (resources === undefined || !Object.prototype.hasOwnProperty.call(resources, provider)) {
    return true;
  }
  const types = resources[provider]?.resourceTypes ?? [];
  return types.some((pattern) => matchResourceTypePattern(pattern, resourceType));
}

/**
 * Reports whether a host should ask Supports, including optional region and
 * billing-mode filters. An empty region or billingMode does not exclude the
 * plugin. A listed region or billing mode is compared exactly and
 * case-sensitively. An empty list is no hint for that dimension. Supports stays
 * final. advertisesResourceType ignores both dimensions.
 */
export function advertisesResource(
  info: GetPluginInfoResponse | undefined,
  provider: string,
  resourceType: string,
  region: string,
  billingMode: string,
): boolean {
  const resources = info?.supportedResources;
  if (resources === undefined || !Object.prototype.hasOwnProperty.call(resources, provider)) {
    return true;
  }
  const entry = resources[provider];
  const types = entry?.resourceTypes ?? [];
  if (!types.some((pattern) => matchResourceTypePattern(pattern, resourceType))) {
    return false;
  }
  return dimensionListed(entry?.regions, region) && dimensionListed(entry?.billingModes, billingMode);
}

function dimensionListed(values: readonly string[] | undefined, requested: string): boolean {
  if (requested === "" || values === undefined || values.length === 0) {
    return true;
  }
  return values.includes(requested);
}
