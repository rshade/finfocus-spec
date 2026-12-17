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

import { AsyncLocalStorage } from "node:async_hooks";
import type { Interceptor } from "@connectrpc/connect";

/** gRPC metadata and HTTP header prefix for one credential entry. The header is this prefix plus the lowercase name. */
export const CREDENTIAL_METADATA_PREFIX = "x-finfocus-credential-";

/** gRPC metadata and HTTP header for one OpenTelemetry trace id. */
export const TRACE_ID_METADATA_KEY = "x-finfocus-trace-id";

/** Maximum number of names in one credential set. */
export const MAX_CREDENTIAL_ENTRIES = 16;

/** Maximum name length after ASCII lowercasing. */
export const MAX_CREDENTIAL_NAME_LEN = 64;

/** Maximum length of one credential value. */
export const MAX_CREDENTIAL_VALUE_LEN = 4096;

/** Maximum sum of value lengths in one set. */
export const MAX_CREDENTIAL_BYTES = 16384;

export const EMPTY_CREDENTIALS_MESSAGE = "per-request credentials require at least one value";
export const INVALID_CREDENTIALS_MESSAGE = "per-request credentials are not valid";
export const MALFORMED_CREDENTIALS_MESSAGE = "per-request credentials are malformed";

/** Thrown when createCredentials is given no entries. The message never includes a name or a value. */
export class EmptyCredentialsError extends Error {
  constructor() {
    super(EMPTY_CREDENTIALS_MESSAGE);
    this.name = "EmptyCredentialsError";
  }
}

/** Thrown when a set breaks the name, value, or size rules. The message never includes a name or a value. */
export class InvalidCredentialsError extends Error {
  constructor() {
    super(INVALID_CREDENTIALS_MESSAGE);
    this.name = "InvalidCredentialsError";
  }
}

/**
 * Reported when credential headers arrived but could not be read.
 * The message never includes a name or a value.
 */
export class MalformedCredentialsError extends Error {
  constructor() {
    super(MALFORMED_CREDENTIALS_MESSAGE);
    this.name = "MalformedCredentialsError";
  }
}

/**
 * Thrown when a caller asks to send a trace id that is not 32 lowercase hex characters.
 * The message does not include the supplied id.
 */
export class InvalidTraceIdError extends Error {
  constructor() {
    super("trace ID must be 32 lowercase hexadecimal characters and not all zeros");
    this.name = "InvalidTraceIdError";
  }
}

const entryStore = new WeakMap<Credentials, ReadonlyMap<string, string>>();

/** Runtime seal. TypeScript's private constructor is erased, so JavaScript callers must present this token. */
const credentialsBrand: unique symbol = Symbol("finfocus.Credentials");

/**
 * Named secret material for one call.
 * String forms and JSON only report how many entries are present.
 * Build a set with createCredentials. The constructor rejects a call that does not hold the seal,
 * so an unvalidated map cannot be attached from JavaScript.
 */
export class Credentials {
  private constructor(entries: ReadonlyMap<string, string>, brand: symbol) {
    if (brand !== credentialsBrand) {
      throw new InvalidCredentialsError();
    }
    entryStore.set(this, new Map(entries));
  }

  /** Same rules as createCredentials. */
  static create(entries: Readonly<Record<string, string>>): Credentials {
    return Credentials.seal(Object.entries(entries));
  }

  /** Validates wire pairs. Returns undefined when the pairs are unusable, including when the list is empty. */
  static tryCreate(pairs: ReadonlyArray<readonly [string, string]>): Credentials | undefined {
    try {
      return Credentials.seal(pairs);
    } catch {
      return undefined;
    }
  }

  private static seal(raw: ReadonlyArray<readonly [string, string]>): Credentials {
    const validated = validateEntries(raw);
    if (!validated.ok) {
      throw validated.empty ? new EmptyCredentialsError() : new InvalidCredentialsError();
    }
    return new Credentials(validated.entries, credentialsBrand);
  }

  /** Number of entries. */
  get size(): number {
    return entryStore.get(this)?.size ?? 0;
  }

  /** Value for name. The lookup ignores ASCII letter case. An unusable name returns undefined. */
  get(name: string): string | undefined {
    const entries = entryStore.get(this);
    if (!entries || entries.size === 0) return undefined;
    const norm = canonicalCredentialName(name);
    if (norm === undefined) return undefined;
    return entries.get(norm);
  }

  /** Lowercase names in ascending order. */
  names(): string[] {
    const entries = entryStore.get(this);
    if (!entries || entries.size === 0) return [];
    return [...entries.keys()].sort();
  }

  toString(): string {
    const count = this.size;
    if (count === 0) return "per-request credentials (none)";
    return `per-request credentials (${count} redacted)`;
  }

  toJSON(): string {
    return this.toString();
  }
}

/**
 * Copies entries into an immutable set.
 * Names are matched without regard to ASCII letter case.
 * An empty map throws EmptyCredentialsError. Any other violation throws InvalidCredentialsError.
 */
export function createCredentials(entries: Readonly<Record<string, string>>): Credentials {
  return Credentials.create(entries);
}

/** Outgoing credential headers. Keys are the lowercase metadata form. */
export function credentialHeaders(credentials: Credentials): Record<string, string> {
  const headers: Record<string, string> = {};
  for (const name of credentials.names()) {
    const value = credentials.get(name);
    if (value !== undefined) headers[CREDENTIAL_METADATA_PREFIX + name] = value;
  }
  return headers;
}

/**
 * Reports whether traceId may be sent.
 * The empty string is valid because the header is optional.
 * A present id is 32 lowercase hexadecimal characters and is not all zeros.
 */
export function isValidTraceId(traceId: string): boolean {
  if (traceId === "") return true;
  if (!/^[0-9a-f]{32}$/.test(traceId)) return false;
  return traceId !== "00000000000000000000000000000000";
}

/**
 * Header for one trace id.
 * An empty id returns no header. Any other unusable id throws InvalidTraceIdError.
 */
export function traceHeader(traceId: string): Record<string, string> {
  if (traceId === "") return {};
  if (!isValidTraceId(traceId)) throw new InvalidTraceIdError();
  return { [TRACE_ID_METADATA_KEY]: traceId };
}

/** Credential and trace headers for one call. An unusable trace id throws InvalidTraceIdError. */
export function callHeaders(ctx: CallHeaderContext): Record<string, string> {
  return {
    ...(ctx.credentials ? credentialHeaders(ctx.credentials) : {}),
    ...(ctx.traceId !== undefined ? traceHeader(ctx.traceId) : {}),
  };
}

/** Secrets and trace id for the call that is running now. */
export interface CallHeaderContext {
  credentials?: Credentials;
  traceId?: string;
}

/** Headers read off one request. malformedCredentials means the values were dropped. */
export interface CallHeaderRead {
  credentials?: Credentials;
  traceId?: string;
  malformedCredentials: boolean;
}

/** Node incoming headers, a Fetch Headers object, a Map, or a list of pairs. */
export type HeaderSource =
  | Headers
  | Map<string, string | readonly string[] | undefined>
  | ReadonlyArray<readonly [string, string | readonly string[] | undefined]>
  | { readonly [name: string]: string | readonly string[] | undefined };

/**
 * Reads credential and trace headers.
 * No credential header leaves credentials unset. A present but unusable set sets malformedCredentials
 * and does not return the values. An unusable trace id is omitted.
 * The first trace pair wins even when its value is unusable; a later pair is not substituted.
 *
 * A Fetch `Headers` object, and Node's `req.headers`, have already combined repeated names into one
 * value. Pass a list of raw `[name, value]` tuples, or Node's `headersDistinct`, when a repeated
 * credential must be rejected or the first trace value must be judged on its own.
 */
export function readCallHeaders(source: HeaderSource): CallHeaderRead {
  let traceId: string | undefined;
  let sawTrace = false;
  let sawCredential = false;
  let malformed = false;
  const pairs: Array<[string, string]> = [];

  for (const [name, values] of headerPairs(source)) {
    const lower = name.toLowerCase();
    if (lower === TRACE_ID_METADATA_KEY) {
      if (!sawTrace) {
        sawTrace = true;
        const first = values[0];
        if (first !== undefined && first !== "" && isValidTraceId(first)) traceId = first;
      }
      continue;
    }
    if (!lower.startsWith(CREDENTIAL_METADATA_PREFIX)) continue;
    sawCredential = true;
    if (malformed) continue;
    if (values.length !== 1 || lower.length === CREDENTIAL_METADATA_PREFIX.length) {
      malformed = true;
      continue;
    }
    pairs.push([lower.slice(CREDENTIAL_METADATA_PREFIX.length), values[0]]);
  }

  if (!sawCredential) return { traceId, malformedCredentials: false };
  if (malformed) return { traceId, malformedCredentials: true };

  const credentials = Credentials.tryCreate(pairs);
  if (!credentials) return { traceId, malformedCredentials: true };
  return { credentials, traceId, malformedCredentials: false };
}

/**
 * Copies ctx onto header without replacing a header the caller already set. Does not log.
 * A credential value that Fetch would trim or collapse is refused, and the header is left unset.
 */
export function applyCallHeaders(header: Headers, ctx: CallHeaderContext | undefined): void {
  if (!ctx) return;
  if (ctx.traceId !== undefined && ctx.traceId !== "" && isValidTraceId(ctx.traceId)) {
    if (!header.has(TRACE_ID_METADATA_KEY)) header.set(TRACE_ID_METADATA_KEY, ctx.traceId);
  }
  if (!ctx.credentials || ctx.credentials.size === 0) return;
  for (const name of ctx.credentials.names()) {
    const key = CREDENTIAL_METADATA_PREFIX + name;
    if (header.has(key)) continue;
    const value = ctx.credentials.get(name);
    if (value !== undefined) setPreservedHeader(header, key, value);
  }
}

/** Fetch stores a normalized header value. Refuse a write that would not round-trip. */
function setPreservedHeader(header: Headers, key: string, value: string): void {
  header.set(key, value);
  if (header.get(key) === value) return;
  header.delete(key);
  throw new InvalidCredentialsError();
}

const callStore = new AsyncLocalStorage<CallHeaderContext>();

/** Runs fn with ctx visible to callHeaderInterceptor. The store does not escape fn. */
export function withCallHeaders<T>(ctx: CallHeaderContext, fn: () => T): T {
  return callStore.run(ctx, fn);
}

/** The context for the active withCallHeaders frame, if any. */
export function currentCallHeaders(): CallHeaderContext | undefined {
  return callStore.getStore();
}

/**
 * Connect interceptor that copies the active call context onto the outgoing request.
 * It runs closest to the transport when installed by createNodeTransport, so a header
 * already set by the caller or an earlier interceptor is left as-is. It does not log.
 */
export function callHeaderInterceptor(): Interceptor {
  return (next) => async (req) => {
    applyCallHeaders(req.header, callStore.getStore());
    return next(req);
  };
}

function canonicalCredentialName(name: string): string | undefined {
  if (name.length === 0 || name.length > MAX_CREDENTIAL_NAME_LEN) return undefined;
  let out = "";
  for (let i = 0; i < name.length; i++) {
    const code = name.charCodeAt(i);
    if (code >= 0x41 && code <= 0x5a) out += String.fromCharCode(code + 0x20);
    else if ((code >= 0x61 && code <= 0x7a) || (code >= 0x30 && code <= 0x39) || code === 0x5f || code === 0x2d) {
      out += name[i];
    } else {
      return undefined;
    }
  }
  const first = out.charCodeAt(0);
  if (first < 0x61 || first > 0x7a) return undefined;
  return out;
}

function validCredentialValue(value: string): boolean {
  if (value.length === 0 || value.length > MAX_CREDENTIAL_VALUE_LEN) return false;
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code < 0x20 || code > 0x7e) return false;
  }
  return true;
}

function validateEntries(
  raw: ReadonlyArray<readonly [string, string]>,
): { ok: true; entries: Map<string, string> } | { ok: false; empty: boolean } {
  if (raw.length === 0) return { ok: false, empty: true };
  if (raw.length > MAX_CREDENTIAL_ENTRIES) return { ok: false, empty: false };
  const entries = new Map<string, string>();
  let total = 0;
  for (const [name, value] of raw) {
    const norm = canonicalCredentialName(name);
    if (norm === undefined || entries.has(norm) || !validCredentialValue(value)) {
      return { ok: false, empty: false };
    }
    total += value.length;
    if (total > MAX_CREDENTIAL_BYTES) return { ok: false, empty: false };
    entries.set(norm, value);
  }
  return { ok: true, entries };
}

function headerPairs(source: HeaderSource): Array<[string, readonly string[]]> {
  if (typeof Headers !== "undefined" && source instanceof Headers) {
    // forEach yields the already combined value. Repeated names cannot be recovered here.
    const pairs: Array<[string, readonly string[]]> = [];
    source.forEach((value, name) => pairs.push([name, [value]]));
    return pairs;
  }
  if (source instanceof Map || Array.isArray(source)) {
    const pairs: Array<[string, readonly string[]]> = [];
    for (const [name, raw] of source) pairs.push([name, headerValues(raw)]);
    return pairs;
  }
  return Object.entries(source).map(([name, raw]) => [name, headerValues(raw)]);
}

function headerValues(raw: string | readonly string[] | undefined): readonly string[] {
  if (raw === undefined) return [];
  return typeof raw === "string" ? [raw] : raw;
}
