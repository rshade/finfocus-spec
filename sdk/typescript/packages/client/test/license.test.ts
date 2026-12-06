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

import { describe, it, expect } from 'vitest';
import { create, fromJson, toJson } from '@bufbuild/protobuf';
import {
  EstimateCostResponseSchema,
  GetProjectedCostResponseSchema,
  RecommendationActionType,
  RecommendationSchema,
} from '../src/generated/finfocus/v1/costsource_pb.js';
import { LicenseModel } from '../src/generated/finfocus/v1/enums_pb.js';

describe('License model fields on cost responses', () => {
  it('leaves both optional prices unset by default', () => {
    const resp = create(GetProjectedCostResponseSchema, {});
    expect(resp.licenseModel).toBe(LicenseModel.UNSPECIFIED);
    expect(resp.licenseIncludedMonthlyCost).toBeUndefined();
    expect(resp.bringYourOwnMonthlyCost).toBeUndefined();
  });

  it('keeps a real zero price distinct from an unset price on projected responses', () => {
    const resp = create(GetProjectedCostResponseSchema, {
      licenseModel: LicenseModel.INCLUDED,
      licenseIncludedMonthlyCost: 0,
    });
    expect(resp.licenseIncludedMonthlyCost).toBe(0);
    expect(resp.bringYourOwnMonthlyCost).toBeUndefined();

    const json = toJson(GetProjectedCostResponseSchema, resp);
    expect(json.licenseIncludedMonthlyCost).toBe(0);
    expect(json).not.toHaveProperty('bringYourOwnMonthlyCost');
  });

  it('round-trips both prices and the three hints on estimate responses', () => {
    const resp = create(EstimateCostResponseSchema, {
      licenseModel: LicenseModel.BRING_YOUR_OWN,
      licenseIncludedMonthlyCost: 120.5,
      bringYourOwnMonthlyCost: 0,
      licensePublisher: 'microsoft',
      licenseProduct: 'windows-server',
      licenseEdition: 'datacenter',
    });
    const parsed = fromJson(EstimateCostResponseSchema, toJson(EstimateCostResponseSchema, resp));
    expect(parsed.licenseModel).toBe(LicenseModel.BRING_YOUR_OWN);
    expect(parsed.licenseIncludedMonthlyCost).toBe(120.5);
    expect(parsed.bringYourOwnMonthlyCost).toBe(0);
    expect(parsed.licensePublisher).toBe('microsoft');
    expect(parsed.licenseProduct).toBe('windows-server');
    expect(parsed.licenseEdition).toBe('datacenter');
  });

  it('keeps a none model with prices', () => {
    const resp = create(GetProjectedCostResponseSchema, {
      licenseModel: LicenseModel.NONE,
      bringYourOwnMonthlyCost: 80,
    });
    const parsed = fromJson(GetProjectedCostResponseSchema, toJson(GetProjectedCostResponseSchema, resp));
    expect(parsed.licenseModel).toBe(LicenseModel.NONE);
    expect(parsed.bringYourOwnMonthlyCost).toBe(80);
    expect(parsed.licenseIncludedMonthlyCost).toBeUndefined();
  });
});

describe('Recommendation target license model', () => {
  it('defaults to unspecified', () => {
    const rec = create(RecommendationSchema, {});
    expect(rec.targetLicenseModel).toBe(LicenseModel.UNSPECIFIED);
  });

  it('round-trips a typed target on a modify recommendation', () => {
    const rec = create(RecommendationSchema, {
      actionType: RecommendationActionType.MODIFY,
      targetLicenseModel: LicenseModel.INCLUDED,
    });
    const parsed = fromJson(RecommendationSchema, toJson(RecommendationSchema, rec));
    expect(parsed.targetLicenseModel).toBe(LicenseModel.INCLUDED);
    expect(parsed.actionType).toBe(RecommendationActionType.MODIFY);
  });
});
