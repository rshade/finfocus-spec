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

// Plan-format conventions for CostParseService. These helpers classify change
// tokens and source identities. They do not parse Terraform, OpenTofu, or
// CloudFormation documents. The case table is
// sdk/go/testing/testdata/plan_format_cases.json.

import { SourceFormat } from "../generated/finfocus/v1/enums_pb.js";
import { ParseAction } from "../generated/finfocus/v1/parse_pb.js";

/** Canonical ParseRequest.format for Terraform plan JSON. */
export const PLAN_FORMAT_TERRAFORM_PLAN = "terraform_plan";
/** Canonical ParseRequest.format for an OpenTofu plan JSON document. */
export const PLAN_FORMAT_OPENTOFU_PLAN = "opentofu_plan";
/** Canonical ParseRequest.format for a CloudFormation change set. */
export const PLAN_FORMAT_CLOUDFORMATION_CHANGESET = "cloudformation_changeset";

/** Longest accepted Terraform or OpenTofu managed-resource address, in bytes. */
export const MAX_PLAN_ADDRESS_BYTES = 2048;
/** Longest accepted CloudFormation logical id, in bytes. */
export const MAX_CLOUDFORMATION_LOGICAL_ID_BYTES = 255;

const MODULE_PREFIX = "module.";

/** Reports whether format is one of the three plan format names. */
export function isCanonicalPlanFormat(format: string): boolean {
  return (
    format === PLAN_FORMAT_TERRAFORM_PLAN ||
    format === PLAN_FORMAT_OPENTOFU_PLAN ||
    format === PLAN_FORMAT_CLOUDFORMATION_CHANGESET
  );
}

/**
 * Resource-type vocabulary for a canonical plan format.
 * Returns undefined for every other name, including declared templates.
 */
export function sourceFormatForPlan(format: string): SourceFormat | undefined {
  switch (format) {
    case PLAN_FORMAT_TERRAFORM_PLAN:
    case PLAN_FORMAT_OPENTOFU_PLAN:
      return SourceFormat.TERRAFORM;
    case PLAN_FORMAT_CLOUDFORMATION_CHANGESET:
      return SourceFormat.CLOUDFORMATION;
    default:
      return undefined;
  }
}

/**
 * Classifies Terraform plan JSON change.actions. OpenTofu uses the same words.
 * delete+create and create+delete are both REPLACE.
 */
export function mapTerraformPlanActions(actions: readonly string[]): ParseAction {
  if (actions.length === 1) {
    return mapOneTerraformAction(actions[0]);
  }
  if (actions.length === 2 && terraformReplace(actions[0], actions[1])) {
    return ParseAction.REPLACE;
  }
  throw new Error("unmapped plan action");
}

function mapOneTerraformAction(action: string): ParseAction {
  switch (action) {
    case "no-op":
      return ParseAction.NO_CHANGE;
    case "create":
      return ParseAction.CREATE;
    case "update":
      return ParseAction.UPDATE;
    case "delete":
      return ParseAction.DELETE;
    default:
      throw new Error("unmapped plan action");
  }
}

function terraformReplace(first: string, second: string): boolean {
  return (first === "delete" && second === "create") || (first === "create" && second === "delete");
}

/**
 * Classifies a CloudFormation change-set action and replacement word.
 * Conditional replacement is REPLACE. Add and Remove take an empty replacement word.
 */
export function mapCloudFormationChange(action: string, replacement: string): ParseAction {
  if (action === "Add" && replacement === "") {
    return ParseAction.CREATE;
  }
  if (action === "Remove" && replacement === "") {
    return ParseAction.DELETE;
  }
  if (action === "Modify") {
    if (replacement === "False") {
      return ParseAction.UPDATE;
    }
    if (replacement === "True" || replacement === "Conditional") {
      return ParseAction.REPLACE;
    }
  }
  throw new Error("unmapped plan action");
}

/** Classifies tokens for a canonical plan format. A non-plan name throws invalid plan format. */
export function mapPlanChange(format: string, tokens: readonly string[]): ParseAction {
  switch (format) {
    case PLAN_FORMAT_TERRAFORM_PLAN:
    case PLAN_FORMAT_OPENTOFU_PLAN:
      return mapTerraformPlanActions(tokens);
    case PLAN_FORMAT_CLOUDFORMATION_CHANGESET:
      if (tokens.length > 2) {
        throw new Error("unmapped plan action");
      }
      return mapCloudFormationChange(tokens[0] ?? "", tokens[1] ?? "");
    default:
      throw new Error(`invalid plan format: ${format}`);
  }
}

/** Reports whether sourceId is the canonical identity for format. Non-plan formats return false. */
export function validPlanSourceId(format: string, sourceId: string): boolean {
  switch (format) {
    case PLAN_FORMAT_TERRAFORM_PLAN:
    case PLAN_FORMAT_OPENTOFU_PLAN:
      return validTerraformPlanAddress(sourceId);
    case PLAN_FORMAT_CLOUDFORMATION_CHANGESET:
      return validCloudFormationLogicalId(sourceId);
    default:
      return false;
  }
}

/** One returned plan resource, as far as the plan rules read it. */
export interface PlanResourceRef {
  sourceId?: string;
  action?: ParseAction;
}

/**
 * Checks plan action and identity. A non-plan format returns without inspecting resources,
 * so a declared template that leaves action unset stays valid.
 * An unset or unknown action is reported before a missing or invalid source id.
 */
export function validatePlanResources(format: string, resources: readonly PlanResourceRef[]): void {
  if (!isCanonicalPlanFormat(format)) {
    return;
  }
  resources.forEach((resource, index) => {
    const action = resource.action ?? ParseAction.UNSPECIFIED;
    if (action === ParseAction.UNSPECIFIED) {
      throw new Error(
        `resources[${index}].action is unspecified for a plan format: plan action required`,
      );
    }
    if (!isKnownParseAction(action)) {
      throw new Error(`resources[${index}].action ${action} is not a known action`);
    }
    if (!validPlanSourceId(format, resource.sourceId ?? "")) {
      throw new Error(
        `resources[${index}].source_id is not a canonical plan identifier: invalid plan source id`,
      );
    }
  });
}

function isKnownParseAction(action: ParseAction): boolean {
  return Object.prototype.hasOwnProperty.call(ParseAction, action);
}

function validCloudFormationLogicalId(id: string): boolean {
  const size = utf8ByteLength(id);
  if (size === 0 || size > MAX_CLOUDFORMATION_LOGICAL_ID_BYTES || !isASCIILetter(id.charCodeAt(0))) {
    return false;
  }
  for (let i = 1; i < id.length; i++) {
    const c = id.charCodeAt(i);
    if (!isASCIILetter(c) && !isASCIIDigit(c)) {
      return false;
    }
  }
  return true;
}

function validTerraformPlanAddress(id: string): boolean {
  if (id === "" || utf8ByteLength(id) > MAX_PLAN_ADDRESS_BYTES) {
    return false;
  }
  let i = 0;
  while (id.startsWith(MODULE_PREFIX, i)) {
    i += MODULE_PREFIX.length;
    i = scanPlanIdent(id, i);
    if (i < 0) {
      return false;
    }
    i = scanPlanIndexes(id, i);
    if (i < 0 || i >= id.length || id.charCodeAt(i) !== 0x2e) {
      return false;
    }
    i++;
  }
  i = scanPlanIdent(id, i);
  if (i < 0 || i >= id.length || id.charCodeAt(i) !== 0x2e) {
    return false;
  }
  i = scanPlanIdent(id, i + 1);
  if (i < 0) {
    return false;
  }
  i = scanPlanIndexes(id, i);
  return i === id.length;
}

function scanPlanIdent(s: string, i: number): number {
  if (i >= s.length || !isPlanIdentStart(s.charCodeAt(i))) {
    return -1;
  }
  i++;
  while (i < s.length && isPlanIdentCont(s.charCodeAt(i))) {
    i++;
  }
  return i;
}

function scanPlanIndexes(s: string, i: number): number {
  while (i < s.length && s.charCodeAt(i) === 0x5b) {
    i = scanPlanIndex(s, i);
    if (i < 0) {
      return -1;
    }
  }
  return i;
}

function scanPlanIndex(s: string, i: number): number {
  i++;
  if (i >= s.length) {
    return -1;
  }
  if (s.charCodeAt(i) === 0x22) {
    return scanQuotedPlanIndex(s, i + 1);
  }
  const start = i;
  while (i < s.length && isASCIIDigit(s.charCodeAt(i))) {
    i++;
  }
  if (i === start || i >= s.length || s.charCodeAt(i) !== 0x5d) {
    return -1;
  }
  return i + 1;
}

function scanQuotedPlanIndex(s: string, i: number): number {
  const start = i;
  while (i < s.length) {
    const cp = s.codePointAt(i) ?? 0;
    if (cp === 0x22) {
      break;
    }
    if (cp === 0x5c || cp < 0x20) {
      return -1;
    }
    i += cp > 0xffff ? 2 : 1;
  }
  if (i === start || i >= s.length || s.charCodeAt(i) !== 0x22) {
    return -1;
  }
  i++;
  if (i >= s.length || s.charCodeAt(i) !== 0x5d) {
    return -1;
  }
  return i + 1;
}

function isPlanIdentStart(c: number): boolean {
  return c === 0x5f || isASCIILetter(c);
}

function isPlanIdentCont(c: number): boolean {
  return isPlanIdentStart(c) || isASCIIDigit(c) || c === 0x2d;
}

function isASCIILetter(c: number): boolean {
  return (c >= 0x41 && c <= 0x5a) || (c >= 0x61 && c <= 0x7a);
}

function isASCIIDigit(c: number): boolean {
  return c >= 0x30 && c <= 0x39;
}

function utf8ByteLength(value: string): number {
  let bytes = 0;
  for (let i = 0; i < value.length; ) {
    const cp = value.codePointAt(i) ?? 0;
    i += cp > 0xffff ? 2 : 1;
    if (cp <= 0x7f) {
      bytes += 1;
    } else if (cp <= 0x7ff) {
      bytes += 2;
    } else if (cp <= 0xffff) {
      bytes += 3;
    } else {
      bytes += 4;
    }
  }
  return bytes;
}
