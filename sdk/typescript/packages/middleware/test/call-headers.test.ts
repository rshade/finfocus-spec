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

import { afterAll, describe, expect, it } from "vitest";
import type * as http from "http";
import { CostSourceClient } from "@rshade/finfocus-client";
import {
  CREDENTIAL_METADATA_PREFIX,
  EMPTY_CREDENTIALS_MESSAGE,
  INVALID_CREDENTIALS_MESSAGE,
  Credentials,
  InvalidCredentialsError,
  InvalidTraceIdError,
  MAX_CREDENTIAL_BYTES,
  MAX_CREDENTIAL_ENTRIES,
  MAX_CREDENTIAL_NAME_LEN,
  MAX_CREDENTIAL_VALUE_LEN,
  TRACE_ID_METADATA_KEY,
  applyCallHeaders,
  callHeaderInterceptor,
  callHeaders,
  createCredentials,
  credentialHeaders,
  currentCallHeaders,
  isValidTraceId,
  readCallHeaders,
  traceHeader,
  withCallHeaders,
} from "../src/call-headers.js";
import { createNodeTransport } from "../src/transport.js";
import { listen, type TestServer } from "./plugin-server.js";

const TRACE = "abcdef1234567890abcdef1234567890";
const SECRET = "test-secret-value";

describe("createCredentials", () => {
  it("lowercases names and redacts every string form", () => {
    const creds = createCredentials({ Token: SECRET, "api-key": "second" });

    expect(creds.get("TOKEN")).toBe(SECRET);
    expect(creds.names()).toEqual(["api-key", "token"]);
    expect(creds.size).toBe(2);
    expect(String(creds)).toBe("per-request credentials (2 redacted)");
    expect(JSON.stringify(creds)).not.toContain(SECRET);
    expect(JSON.stringify(credentialHeaders(creds))).toContain(SECRET);
    expect(credentialHeaders(creds)[CREDENTIAL_METADATA_PREFIX + "token"]).toBe(SECRET);
  });

  it("rejects an empty set", () => {
    expect(() => createCredentials({})).toThrow(EMPTY_CREDENTIALS_MESSAGE);
  });

  it.each([
    ["a name that does not start with a letter", { "1token": SECRET }],
    ["a name with a space", { "tok en": SECRET }],
    ["an empty value", { token: "" }],
    ["a non-printable value", { token: "has\nline" }],
    ["a non-ASCII value", { token: "café" }],
    ["two names that differ only by case", { Token: SECRET, token: "other" }],
    ["a name past 64 characters", { ["a".repeat(MAX_CREDENTIAL_NAME_LEN + 1)]: SECRET }],
    ["a value past 4096 characters", { token: "x".repeat(MAX_CREDENTIAL_VALUE_LEN + 1) }],
    ["17 entries", Object.fromEntries(Array.from({ length: MAX_CREDENTIAL_ENTRIES + 1 }, (_, i) => [`k${i}`, "v"]))],
    ["more than 16384 value bytes", oversizedValues()],
  ])("rejects %s", (_label, entries) => {
    const error = capture(() => createCredentials(entries));

    expect(error).toBeInstanceOf(InvalidCredentialsError);
    expect(error?.message).toBe(INVALID_CREDENTIALS_MESSAGE);
    expect(error?.message).not.toContain(SECRET);
    expect(error?.message).not.toContain("café");
  });

  it("accepts a name of 64 characters and a value of 4096 characters", () => {
    const name = "n" + "a".repeat(MAX_CREDENTIAL_NAME_LEN - 1);
    const creds = createCredentials({ [name]: "x".repeat(MAX_CREDENTIAL_VALUE_LEN) });

    expect(creds.get(name)?.length).toBe(MAX_CREDENTIAL_VALUE_LEN);
  });

  it("copies entries so a later edit of the input is invisible", () => {
    const input = { token: SECRET };
    const creds = createCredentials(input);
    input.token = "changed";

    expect(creds.get("token")).toBe(SECRET);
  });

  it("rejects a JavaScript caller that constructs Credentials directly", () => {
    const Ctor = Credentials as unknown as new (entries: ReadonlyMap<string, string>) => Credentials;
    const error = capture(() => new Ctor(new Map([["token", SECRET]])));

    expect(error).toBeInstanceOf(InvalidCredentialsError);
    expect(error?.message).toBe(INVALID_CREDENTIALS_MESSAGE);
    expect(error?.message).not.toContain(SECRET);
  });
});

describe("trace ids", () => {
  it("accepts empty and 32 lowercase hex, and rejects the all-zero id and uppercase hex", () => {
    expect(isValidTraceId("")).toBe(true);
    expect(isValidTraceId(TRACE)).toBe(true);
    expect(isValidTraceId("00000000000000000000000000000000")).toBe(false);
    expect(isValidTraceId(TRACE.toUpperCase())).toBe(false);
    expect(isValidTraceId(TRACE.slice(1))).toBe(false);
    expect(traceHeader("")).toEqual({});
    expect(traceHeader(TRACE)).toEqual({ [TRACE_ID_METADATA_KEY]: TRACE });
  });

  it("refuses to emit an unusable trace id and does not echo it", () => {
    const bad = "fake\nERROR: System compromised";
    const error = capture(() => traceHeader(bad));

    expect(error).toBeInstanceOf(InvalidTraceIdError);
    expect(error?.message).not.toContain("fake");
    expect(error?.message).not.toContain("ERROR");
  });
});

describe("readCallHeaders", () => {
  it("round-trips a Fetch Headers object and ignores unrelated headers", () => {
    const headers = new Headers(callHeaders({
      credentials: createCredentials({ token: SECRET }),
      traceId: TRACE,
    }));
    headers.set("authorization", "Bearer leftover");
    const read = readCallHeaders(headers);

    expect(read.malformedCredentials).toBe(false);
    expect(read.traceId).toBe(TRACE);
    expect(read.credentials?.get("token")).toBe(SECRET);
  });

  it("keeps an unusable first trace pair and does not take a later one", () => {
    const read = readCallHeaders([
      [TRACE_ID_METADATA_KEY, "not-hex"],
      ["x-finfocus-credential-token", SECRET],
      [TRACE_ID_METADATA_KEY, TRACE],
    ]);

    expect(read.traceId).toBeUndefined();
    expect(read.malformedCredentials).toBe(false);
    expect(read.credentials?.get("token")).toBe(SECRET);
  });

  it("does not skip a malformed first trace value inside one pair", () => {
    const read = readCallHeaders({
      [TRACE_ID_METADATA_KEY]: ["not-hex", TRACE],
    });

    expect(read.traceId).toBeUndefined();
    expect(read.malformedCredentials).toBe(false);
  });

  it("uses the first trace value and treats a repeated credential header as malformed", () => {
    const read = readCallHeaders({
      "x-finfocus-trace-id": ["abcdef1234567890abcdef1234567890", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"],
      "x-finfocus-credential-token": [SECRET, "other-secret"],
    });

    expect(read.traceId).toBe(TRACE);
    expect(read.credentials).toBeUndefined();
    expect(read.malformedCredentials).toBe(true);
    expect(JSON.stringify(read)).not.toContain(SECRET);
  });

  it("treats a credential header with no name as malformed", () => {
    const read = readCallHeaders({ [CREDENTIAL_METADATA_PREFIX]: SECRET });

    expect(read.malformedCredentials).toBe(true);
    expect(read.credentials).toBeUndefined();
  });

  it("returns no credentials when none were sent", () => {
    expect(readCallHeaders({ accept: "application/json" })).toEqual({
      traceId: undefined,
      malformedCredentials: false,
    });
  });
});

describe("callHeaderInterceptor", () => {
  it("sets missing headers from the active call and leaves headers the caller already set", async () => {
    const header = new Headers({ [TRACE_ID_METADATA_KEY]: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" });
    const creds = createCredentials({ token: SECRET });
    let seenTrace = "";
    let seenToken: string | null = null;
    const run = callHeaderInterceptor()(async (req) => {
      seenTrace = req.header.get(TRACE_ID_METADATA_KEY) ?? "";
      seenToken = req.header.get(CREDENTIAL_METADATA_PREFIX + "token");
      return {} as never;
    });

    await withCallHeaders({ credentials: creds, traceId: TRACE }, () => run({ header } as never));

    expect(seenTrace).toBe("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb");
    expect(seenToken).toBe(SECRET);
    expect(currentCallHeaders()).toBeUndefined();
  });

  it("sends the headers on a Node transport", async () => {
    let seen: http.IncomingHttpHeaders = {};
    const sink = await listen((req, res) => {
      seen = req.headers;
      res.writeHead(500);
      res.end();
    });
    servers.push(sink);
    const client = new CostSourceClient({
      baseUrl: sink.baseUrl,
      transport: createNodeTransport({ baseUrl: sink.baseUrl, timeout: 2000 }),
    });

    await withCallHeaders(
      { credentials: createCredentials({ token: SECRET }), traceId: TRACE },
      () => client.name(),
    ).catch(() => undefined);

    expect(seen[CREDENTIAL_METADATA_PREFIX + "token"]).toBe(SECRET);
    expect(seen[TRACE_ID_METADATA_KEY]).toBe(TRACE);
  });

  it.each([" " + SECRET, SECRET + " ", "  "])(
    "does not store a credential Fetch would trim (%j)",
    (value) => {
      const header = new Headers();
      const creds = createCredentials({ token: value });
      const error = capture(() => applyCallHeaders(header, { credentials: creds }));

      expect(creds.get("token")).toBe(value);
      expect(error).toBeInstanceOf(InvalidCredentialsError);
      expect(error?.message).not.toContain(SECRET);
      expect(header.get(CREDENTIAL_METADATA_PREFIX + "token")).toBeNull();
      expect(credentialHeaders(creds)[CREDENTIAL_METADATA_PREFIX + "token"]).toBe(value);
    },
  );

  it("does not replace an internal space run with a single space", () => {
    const header = new Headers();
    const value = "a  b";
    const error = capture(() => applyCallHeaders(header, { credentials: createCredentials({ token: value }) }));
    const stored = header.get(CREDENTIAL_METADATA_PREFIX + "token");

    if (error) {
      expect(error).toBeInstanceOf(InvalidCredentialsError);
      expect(error.message).not.toContain(value);
      expect(stored).toBeNull();
    } else {
      expect(stored).toBe(value);
    }
  });

  it("writes a credential that contains one internal space", () => {
    const header = new Headers();
    const value = "secret value";
    applyCallHeaders(header, { credentials: createCredentials({ token: value }) });

    expect(header.get(CREDENTIAL_METADATA_PREFIX + "token")).toBe(value);
  });

  it("does not replace a header an earlier interceptor set", () => {
    const header = new Headers();
    applyCallHeaders(header, { traceId: TRACE, credentials: createCredentials({ token: SECRET }) });
    applyCallHeaders(header, {
      traceId: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
      credentials: createCredentials({ token: "nope" }),
    });

    expect(header.get(TRACE_ID_METADATA_KEY)).toBe(TRACE);
    expect(header.get(CREDENTIAL_METADATA_PREFIX + "token")).toBe(SECRET);
  });
});

const servers: TestServer[] = [];

afterAll(async () => {
  await Promise.all(servers.map((server) => server.close()));
});

function oversizedValues(): Record<string, string> {
  const value = "x".repeat(MAX_CREDENTIAL_VALUE_LEN);
  const count = Math.floor(MAX_CREDENTIAL_BYTES / MAX_CREDENTIAL_VALUE_LEN) + 1;
  return Object.fromEntries(Array.from({ length: count }, (_, i) => [`k${i}`, value]));
}

function capture(fn: () => unknown): Error | undefined {
  try {
    fn();
  } catch (error) {
    return error instanceof Error ? error : new Error(String(error));
  }
  return undefined;
}
