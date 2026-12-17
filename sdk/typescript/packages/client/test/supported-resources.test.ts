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

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, it, expect } from 'vitest';
import {
  advertisesResource,
  advertisesResourceType,
  create,
  GetPluginInfoResponseSchema,
  matchResourceTypePattern,
  ProviderResourcesSchema,
  type GetPluginInfoResponse,
} from '../src/index.js';

interface PatternCase {
  pattern: string;
  resourceType: string;
  match: boolean;
}

const tablePath = fileURLToPath(
  new URL('../../../../go/testing/testdata/resource_type_patterns.json', import.meta.url),
);
const cases = JSON.parse(readFileSync(tablePath, 'utf8')) as PatternCase[];

describe('matchResourceTypePattern', () => {
  it('reads the shared Go and TypeScript case table', () => {
    expect(cases.length).toBeGreaterThanOrEqual(20);
  });

  it.each(cases)('$pattern against $resourceType is $match', ({ pattern, resourceType, match }) => {
    expect(matchResourceTypePattern(pattern, resourceType)).toBe(match);
  });
});

describe('advertisesResourceType', () => {
  const advertising = create(GetPluginInfoResponseSchema, {
    supportedResources: {
      custom: create(ProviderResourcesSchema, {
        resourceTypes: ['custom:storage:*', 'custom:compute:Instance'],
      }),
    },
  });

  it('answers true without plugin info', () => {
    expect(advertisesResourceType(undefined, 'custom', 'custom:network:Gateway')).toBe(true);
  });

  it('answers true for an empty list', () => {
    const info = create(GetPluginInfoResponseSchema, {});
    expect(advertisesResourceType(info, 'custom', 'custom:network:Gateway')).toBe(true);
  });

  it('answers true when the cloud has no key', () => {
    expect(advertisesResourceType(advertising, 'gcp', 'gcp:compute:Instance')).toBe(true);
  });

  it('answers true when an entry matches', () => {
    expect(advertisesResourceType(advertising, 'custom', 'custom:storage:Bucket')).toBe(true);
    expect(advertisesResourceType(advertising, 'custom', 'custom:compute:Instance')).toBe(true);
  });

  it('answers false when the cloud is listed and nothing matches', () => {
    expect(advertisesResourceType(advertising, 'custom', 'custom:network:Gateway')).toBe(false);
  });
});

interface FilterCase {
  name: string;
  info: 'nil' | 'empty' | 'entry';
  entryProvider?: string;
  types?: string[];
  regions?: string[];
  billingModes?: string[];
  nilEntry?: boolean;
  provider: string;
  resourceType: string;
  region?: string;
  billingMode?: string;
  ask: boolean;
  typeAsk: boolean;
}

const filterPath = fileURLToPath(
  new URL('../../../../go/testing/testdata/supported_resource_filters.json', import.meta.url),
);
const filterCases = JSON.parse(readFileSync(filterPath, 'utf8')) as FilterCase[];

function filterInfo(row: FilterCase): GetPluginInfoResponse | undefined {
  if (row.info === 'nil') {
    return undefined;
  }
  if (row.info === 'empty') {
    return create(GetPluginInfoResponseSchema, {});
  }
  const provider = row.entryProvider ?? '';
  if (row.nilEntry) {
    return { supportedResources: { [provider]: undefined } } as unknown as GetPluginInfoResponse;
  }
  return create(GetPluginInfoResponseSchema, {
    supportedResources: {
      [provider]: create(ProviderResourcesSchema, {
        resourceTypes: row.types ?? [],
        regions: row.regions ?? [],
        billingModes: row.billingModes ?? [],
      }),
    },
  });
}

describe('advertisesResource', () => {
  it('reads the shared Go and TypeScript case table', () => {
    expect(filterCases.length).toBeGreaterThanOrEqual(16);
  });

  it.each(filterCases)('$name', (row) => {
    const info = filterInfo(row);
    const region = row.region ?? '';
    const billingMode = row.billingMode ?? '';
    expect(advertisesResource(info, row.provider, row.resourceType, region, billingMode)).toBe(row.ask);
    expect(advertisesResource(info, row.provider, row.resourceType, '', '')).toBe(row.typeAsk);
    expect(advertisesResourceType(info, row.provider, row.resourceType)).toBe(row.typeAsk);
  });
});
