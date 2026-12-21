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

import { create } from "@bufbuild/protobuf";
import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport, createGrpcTransport } from "@connectrpc/connect-node";
import {
  CostSourceClient,
  CostSourceService,
  GetPluginInfoResponseSchema,
  NameResponseSchema,
  PluginCapability,
  SupportsResponseSchema,
} from "@rshade/finfocus-client";
import { afterEach, describe, expect, it } from "vitest";
import {
  ENV_PLUGIN_PORT,
  HealthCheckRequestSchema,
  HealthService,
  LEGACY_ENV_PLUGIN_PORT,
  resolvePluginPort,
  servePlugin,
  ServingStatus,
  type ServePluginHandle,
} from "../src/index.js";

describe("resolvePluginPort", () => {
  it("prefers explicit port over flags and env vars", () => {
    expect(
      resolvePluginPort({
        port: 50051,
        args: ["--port", "50052"],
        env: { [ENV_PLUGIN_PORT]: "50053", [LEGACY_ENV_PLUGIN_PORT]: "50054" },
      }),
    ).toBe(50051);
  });

  it("reads --port <n>, --port=<n>, and -port=<n> before env vars", () => {
    const env = { [ENV_PLUGIN_PORT]: "50053" };
    expect(resolvePluginPort({ args: ["--port", "50052"], env })).toBe(50052);
    expect(resolvePluginPort({ args: ["--port=50062"], env })).toBe(50062);
    expect(resolvePluginPort({ args: ["-port", "50072"], env })).toBe(50072);
    expect(resolvePluginPort({ args: ["-port=50082"], env })).toBe(50082);
  });

  it("stops scanning flags after --", () => {
    expect(resolvePluginPort({ args: ["--", "--port", "50052"], env: {} })).toBe(0);
  });

  it("falls back to FINFOCUS_PLUGIN_PORT then PULUMICOST_PLUGIN_PORT then 0", () => {
    expect(
      resolvePluginPort({
        args: [],
        env: { [ENV_PLUGIN_PORT]: "50053", [LEGACY_ENV_PLUGIN_PORT]: "50054" },
      }),
    ).toBe(50053);
    expect(
      resolvePluginPort({
        args: [],
        env: { [LEGACY_ENV_PLUGIN_PORT]: "50054" },
      }),
    ).toBe(50054);
    expect(resolvePluginPort({ args: [], env: {} })).toBe(0);
  });

  it("ignores generic PORT env var", () => {
    expect(resolvePluginPort({ args: [], env: { PORT: "9999" } })).toBe(0);
  });

  it("treats explicit 0 as ephemeral port for flags and env vars", () => {
    expect(resolvePluginPort({ args: ["--port", "0"], env: {} })).toBe(0);
    expect(resolvePluginPort({ args: ["--port=0"], env: {} })).toBe(0);
    expect(resolvePluginPort({ args: [], env: { [ENV_PLUGIN_PORT]: "0" } })).toBe(0);
  });

  it("rejects invalid port values", () => {
    expect(() => resolvePluginPort({ port: -1, args: [], env: {} })).toThrow();
    expect(() => resolvePluginPort({ port: 70000, args: [], env: {} })).toThrow();
    expect(() => resolvePluginPort({ args: ["--port"], env: {} })).toThrow();
    expect(() => resolvePluginPort({ args: ["--port=abc"], env: {} })).toThrow();
    expect(() => resolvePluginPort({ args: [], env: { [ENV_PLUGIN_PORT]: "70000" } })).toThrow();
  });
});

describe("servePlugin", () => {
  const handles: ServePluginHandle[] = [];

  const track = (handle: ServePluginHandle): ServePluginHandle => {
    handles.push(handle);
    return handle;
  };

  afterEach(async () => {
    while (handles.length > 0) {
      const h = handles.pop();
      if (h) {
        await h.close();
      }
    }
  });

  it("writes PORT=<n> handshake and serves CostSourceService over HTTP/1.1 Connect and HTTP/2 gRPC", async () => {
    let announced = "";
    const handle = track(
      await servePlugin({
        port: 0,
        args: [],
        env: {},
        handleSignals: false,
        handshakeWriter: {
          write: (chunk) => {
            announced += chunk;
          },
        },
        pluginInfo: {
          name: "ts-example",
          version: "1.0.0",
          specVersion: "0.8.0",
          providers: ["aws"],
          capabilities: [PluginCapability.PROJECTED_COSTS],
        },
        costSource: {
          name: () => create(NameResponseSchema, { name: "ts-example" }),
          supports: () => create(SupportsResponseSchema, { supported: true }),
        },
      }),
    );

    expect(announced).toBe(`PORT=${handle.port}\n`);
    expect(handle.host).toBe("127.0.0.1");
    expect(handle.address).toBe(`127.0.0.1:${handle.port}`);
    expect(handle.url).toBe(`http://127.0.0.1:${handle.port}`);

    // HTTP/1.1 Connect
    const connectClient = new CostSourceClient({
      baseUrl: handle.url,
      transport: createConnectTransport({ baseUrl: handle.url, httpVersion: "1.1" }),
    });
    expect((await connectClient.name()).name).toBe("ts-example");
    const info = await connectClient.getPluginInfo();
    expect(info.name).toBe("ts-example");
    expect(info.version).toBe("1.0.0");
    expect(info.providers).toEqual(["aws"]);

    // HTTP/2 gRPC (matches Go DialTCP)
    const grpcClient = createClient(
      CostSourceService,
      createGrpcTransport({ baseUrl: handle.url }),
    );
    expect((await grpcClient.name({})).name).toBe("ts-example");
    expect((await grpcClient.getPluginInfo({})).name).toBe("ts-example");
  });

  it("lets costSource.getPluginInfo take precedence over config.pluginInfo", async () => {
    const handle = track(
      await servePlugin({
        port: 0,
        args: [],
        env: {},
        handleSignals: false,
        announcePort: false,
        pluginInfo: { name: "from-config", version: "0.1.0" },
        costSource: {
          name: () => create(NameResponseSchema, { name: "from-handler" }),
          getPluginInfo: () => create(GetPluginInfoResponseSchema, { name: "from-handler", version: "2.0.0" }),
        },
      }),
    );

    const client = new CostSourceClient({
      baseUrl: handle.url,
      transport: createConnectTransport({ baseUrl: handle.url, httpVersion: "2" }),
    });
    const info = await client.getPluginInfo();
    expect(info.name).toBe("from-handler");
    expect(info.version).toBe("2.0.0");
  });

  it("returns Unimplemented for GetPluginInfo when neither handler nor pluginInfo is set", async () => {
    const handle = track(
      await servePlugin({
        port: 0,
        args: [],
        env: {},
        handleSignals: false,
        announcePort: false,
        costSource: {
          name: () => create(NameResponseSchema, { name: "legacy-ts" }),
        },
      }),
    );

    const client = new CostSourceClient({
      baseUrl: handle.url,
      transport: createConnectTransport({ baseUrl: handle.url, httpVersion: "1.1" }),
    });
    await expect(client.getPluginInfo()).rejects.toSatisfy(
      (err: unknown) => err instanceof ConnectError && err.code === Code.Unimplemented,
    );
  });

  it("serves grpc.health.v1.Health/Check over gRPC and respects custom healthCheck", async () => {
    let healthy = true;
    const handle = track(
      await servePlugin({
        port: 0,
        args: [],
        env: {},
        handleSignals: false,
        announcePort: false,
        healthServices: ["finfocus.v1.PolicySourceService"],
        healthCheck: () => healthy,
        costSource: {
          name: () => create(NameResponseSchema, { name: "health-ts" }),
        },
      }),
    );

    const health = createClient(
      HealthService,
      createGrpcTransport({ baseUrl: handle.url }),
    );

    const overall = await health.check(create(HealthCheckRequestSchema, { service: "" }));
    expect(overall.status).toBe(ServingStatus.SERVING);

    const costSource = await health.check(
      create(HealthCheckRequestSchema, { service: CostSourceService.typeName }),
    );
    expect(costSource.status).toBe(ServingStatus.SERVING);

    const policy = await health.check(
      create(HealthCheckRequestSchema, { service: "finfocus.v1.PolicySourceService" }),
    );
    expect(policy.status).toBe(ServingStatus.SERVING);

    await expect(
      health.check(create(HealthCheckRequestSchema, { service: "unknown.Service" })),
    ).rejects.toSatisfy(
      (err: unknown) => err instanceof ConnectError && err.code === Code.NotFound,
    );

    healthy = false;
    const degraded = await health.check(create(HealthCheckRequestSchema, { service: "" }));
    expect(degraded.status).toBe(ServingStatus.NOT_SERVING);
  });

  it("shuts down cleanly on AbortSignal and makes close() idempotent", async () => {
    const controller = new AbortController();
    const handle = await servePlugin({
      port: 0,
      args: [],
      env: {},
      handleSignals: false,
      announcePort: false,
      signal: controller.signal,
      costSource: {
        name: () => create(NameResponseSchema, { name: "abort-ts" }),
      },
    });

    controller.abort();
    await expect(handle.close()).resolves.toBeUndefined();
    await expect(handle.close()).resolves.toBeUndefined();
  });

  it("closes the server when handshakeWriter fails", async () => {
    await expect(
      servePlugin({
        port: 0,
        args: [],
        env: {},
        handleSignals: false,
        handshakeWriter: {
          write: () => {
            throw new Error("broken pipe");
          },
        },
        costSource: {
          name: () => create(NameResponseSchema, { name: "broken-ts" }),
        },
      }),
    ).rejects.toThrow("broken pipe");
  });
});
