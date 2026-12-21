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

import * as http from "http";
import * as http2 from "http2";
import * as net from "net";
import type { AddressInfo, Socket } from "net";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import {
  Code,
  ConnectError,
  type ConnectRouter,
  type Interceptor,
  type ServiceImpl,
} from "@connectrpc/connect";
import { connectNodeAdapter } from "@connectrpc/connect-node";
import {
  CostSourceService,
  GetPluginInfoResponseSchema,
  type GetPluginInfoResponse,
} from "@rshade/finfocus-client";
import { HealthCheckResponseSchema, HealthService, ServingStatus } from "./health.js";

/** Primary environment variable for plugin TCP port, matching Go `pluginsdk.EnvPort`. */
export const ENV_PLUGIN_PORT = "FINFOCUS_PLUGIN_PORT";

/** Legacy fallback environment variable for plugin TCP port, matching Go `pluginsdk.LegacyEnvPort`. */
export const LEGACY_ENV_PLUGIN_PORT = "PULUMICOST_PLUGIN_PORT";

/** Default loopback host for plugin servers, matching Go `listenOnLoopback`. */
export const DEFAULT_PLUGIN_HOST = "127.0.0.1";

/** Default graceful shutdown timeout in milliseconds. */
export const DEFAULT_SHUTDOWN_TIMEOUT_MS = 5000;

const MIN_TCP_PORT = 1;
const MAX_TCP_PORT = 65535;

/** Minimal writable target for the `PORT=<n>\n` startup handshake. */
export interface HandshakeWriter {
  write(chunk: string): unknown;
}

/** Configuration for {@link resolvePluginPort}. */
export interface ResolvePortOptions {
  /** Explicit port requested in config. When > 0, takes highest priority. */
  port?: number;
  /** Command-line arguments to scan for `--port <n>` or `--port=<n>`. Defaults to `process.argv.slice(2)`. */
  args?: readonly string[];
  /** Environment variables to scan for `FINFOCUS_PLUGIN_PORT` / `PULUMICOST_PLUGIN_PORT`. Defaults to `process.env`. */
  env?: Readonly<Record<string, string | undefined>>;
}

/** Configuration for {@link servePlugin}. */
export interface ServePluginConfig {
  /** Implementation of `finfocus.v1.CostSourceService`. */
  costSource?: Partial<ServiceImpl<typeof CostSourceService>>;

  /**
   * Optional plugin metadata returned by `GetPluginInfo`.
   * If `costSource.getPluginInfo` is implemented, that handler takes precedence.
   * If neither is provided, `GetPluginInfo` returns `Code.Unimplemented`.
   */
  pluginInfo?: MessageInitShape<typeof GetPluginInfoResponseSchema>;

  /**
   * Optional callback to register additional services (e.g., `RecommendationScorerService`,
   * `PolicySourceService`, `AllocatorService`, `UsageSourceService`) on the Connect router.
   */
  routes?: (router: ConnectRouter) => void;

  /**
   * Additional fully qualified service names to report as `SERVING` via `grpc.health.v1.Health/Check`.
   * `finfocus.v1.CostSourceService` is included automatically when `costSource` is provided.
   */
  healthServices?: readonly string[];

  /**
   * Optional custom health check hook invoked by `grpc.health.v1.Health/Check`.
   * Return `true` for `SERVING`, `false` for `NOT_SERVING`.
   */
  healthCheck?: (service: string) => boolean | Promise<boolean>;

  /** TCP port to listen on. If omitted or 0, resolves from `--port`, `FINFOCUS_PLUGIN_PORT`, or ephemeral `0`. */
  port?: number;

  /** Bind host. Defaults to `"127.0.0.1"`. */
  host?: string;

  /** Command-line arguments used for `--port` resolution. Defaults to `process.argv.slice(2)`. */
  args?: readonly string[];

  /** Environment variables used for `FINFOCUS_PLUGIN_PORT` resolution. Defaults to `process.env`. */
  env?: Readonly<Record<string, string | undefined>>;

  /** Writer for the `PORT=<n>\n` startup handshake line. Defaults to `process.stdout`. */
  handshakeWriter?: HandshakeWriter;

  /** Set to `false` to suppress writing the `PORT=<n>\n` handshake line. Defaults to `true`. */
  announcePort?: boolean;

  /** Optional Connect interceptors applied to all RPCs. */
  interceptors?: Interceptor[];

  /** Optional AbortSignal to trigger graceful shutdown. */
  signal?: AbortSignal;

  /** Whether to register `SIGINT`/`SIGTERM` handlers for graceful shutdown. Defaults to `true`. */
  handleSignals?: boolean;

  /** Grace period in milliseconds before lingering HTTP/2 sessions and sockets are destroyed. Defaults to 5000. */
  shutdownTimeoutMs?: number;
}

/** Running plugin server handle returned by {@link servePlugin}. */
export interface ServePluginHandle {
  /** Bound TCP port. */
  readonly port: number;
  /** Bound host. */
  readonly host: string;
  /** `host:port` TCP address suitable for gRPC clients (e.g. `127.0.0.1:50051`). */
  readonly address: string;
  /** `http://host:port` URL suitable for Connect/gRPC-Web clients. */
  readonly url: string;
  /** Gracefully stops the server, drains active sessions, and removes signal listeners. Idempotent. */
  close(): Promise<void>;
}

function parsePortValue(raw: string, source: string): number {
  const trimmed = raw.trim();
  if (!/^\d+$/.test(trimmed)) {
    throw new Error(`Invalid port value ${JSON.stringify(raw)} from ${source}`);
  }
  const value = Number.parseInt(trimmed, 10);
  if (value === 0) {
    return 0;
  }
  if (value < MIN_TCP_PORT || value > MAX_TCP_PORT) {
    throw new Error(`Port ${value} from ${source} is out of range [${MIN_TCP_PORT}, ${MAX_TCP_PORT}]`);
  }
  return value;
}

function parsePortFromArgs(args: readonly string[]): number | undefined {
  for (let i = 0; i < args.length; i += 1) {
    const arg = args[i];
    if (arg === "--") {
      break;
    }
    if (arg === "--port" || arg === "-port") {
      const next = args[i + 1];
      if (next === undefined) {
        throw new Error(`Missing value for ${arg}`);
      }
      return parsePortValue(next, arg);
    }
    if (arg.startsWith("--port=")) {
      return parsePortValue(arg.slice("--port=".length), "--port");
    }
    if (arg.startsWith("-port=")) {
      return parsePortValue(arg.slice("-port=".length), "-port");
    }
  }
  return undefined;
}

/**
 * Resolves the TCP port for a plugin server using the same priority as Go `pluginsdk.Serve`:
 * 1. Explicit `options.port` (when `> 0`)
 * 2. `--port <n>` / `--port=<n>` CLI flag
 * 3. `FINFOCUS_PLUGIN_PORT` env var (with legacy fallback `PULUMICOST_PLUGIN_PORT`)
 * 4. `0` (ephemeral OS-assigned port)
 *
 * The generic `PORT` environment variable is intentionally ignored to avoid multi-plugin conflicts.
 */
export function resolvePluginPort(options: ResolvePortOptions = {}): number {
  if (options.port !== undefined && options.port !== 0) {
    if (!Number.isInteger(options.port) || options.port < MIN_TCP_PORT || options.port > MAX_TCP_PORT) {
      throw new Error(`Invalid explicit port ${options.port}; expected integer in [${MIN_TCP_PORT}, ${MAX_TCP_PORT}]`);
    }
    return options.port;
  }

  const args = options.args ?? process.argv.slice(2);
  const flagPort = parsePortFromArgs(args);
  if (flagPort !== undefined) {
    return flagPort;
  }

  const env = options.env ?? process.env;
  const primaryEnv = env[ENV_PLUGIN_PORT];
  if (primaryEnv !== undefined && primaryEnv.trim() !== "") {
    return parsePortValue(primaryEnv, ENV_PLUGIN_PORT);
  }
  const legacyEnv = env[LEGACY_ENV_PLUGIN_PORT];
  if (legacyEnv !== undefined && legacyEnv.trim() !== "") {
    return parsePortValue(legacyEnv, LEGACY_ENV_PLUGIN_PORT);
  }

  return 0;
}

function buildCostSourceImpl(
  costSource: Partial<ServiceImpl<typeof CostSourceService>> | undefined,
  pluginInfo: GetPluginInfoResponse | undefined,
): Partial<ServiceImpl<typeof CostSourceService>> | undefined {
  if (!costSource && !pluginInfo) {
    return undefined;
  }
  const impl: Partial<ServiceImpl<typeof CostSourceService>> = { ...costSource };
  if (pluginInfo && !impl.getPluginInfo) {
    impl.getPluginInfo = () => pluginInfo;
  }
  return impl;
}

function writeHandshake(writer: HandshakeWriter, port: number): Promise<void> {
  const line = `PORT=${port}\n`;
  return new Promise<void>((resolve, reject) => {
    const maybeWritable = writer as {
      write(chunk: string, cb?: (err?: Error | null) => void): unknown;
    };
    if (maybeWritable.write.length >= 2) {
      maybeWritable.write(line, (err) => {
        if (err) {
          reject(err);
        } else {
          resolve();
        }
      });
      return;
    }
    try {
      writer.write(line);
      resolve();
    } catch (err) {
      reject(err);
    }
  });
}

/**
 * Starts a Node.js FinFocus plugin server speaking gRPC (cleartext HTTP/2), gRPC-Web, and Connect
 * on a single loopback TCP port, announces `PORT=<n>\n` on stdout, registers `grpc.health.v1.Health`,
 * and supports graceful shutdown via `close()`, `AbortSignal`, or `SIGINT`/`SIGTERM`.
 */
export async function servePlugin(config: ServePluginConfig = {}): Promise<ServePluginHandle> {
  const host = config.host ?? DEFAULT_PLUGIN_HOST;
  const requestedPort = resolvePluginPort({
    port: config.port,
    args: config.args,
    env: config.env,
  });
  const shutdownTimeoutMs = config.shutdownTimeoutMs ?? DEFAULT_SHUTDOWN_TIMEOUT_MS;
  const pluginInfo = config.pluginInfo
    ? create(GetPluginInfoResponseSchema, config.pluginInfo)
    : undefined;

  const costSourceImpl = buildCostSourceImpl(config.costSource, pluginInfo);

  const servingServices = new Set<string>(config.healthServices ?? []);
  if (costSourceImpl) {
    servingServices.add(CostSourceService.typeName);
  }

  const routes = (router: ConnectRouter) => {
    if (costSourceImpl) {
      router.service(CostSourceService, costSourceImpl);
    }
    if (config.routes) {
      config.routes(router);
    }
    router.service(HealthService, {
      async check(req) {
        const service = req.service ?? "";
        if (service !== "" && !servingServices.has(service)) {
          throw new ConnectError(`unknown service: ${service}`, Code.NotFound);
        }
        if (config.healthCheck) {
          const ok = await config.healthCheck(service);
          return create(HealthCheckResponseSchema, {
            status: ok ? ServingStatus.SERVING : ServingStatus.NOT_SERVING,
          });
        }
        return create(HealthCheckResponseSchema, { status: ServingStatus.SERVING });
      },
    });
  };

  const handler = connectNodeAdapter({
    routes,
    interceptors: config.interceptors,
  });

  // Node's http2.createServer does not support allowHTTP1 for cleartext TCP.
  // Multiplex HTTP/1.1 (Connect/gRPC-Web) and cleartext HTTP/2 (gRPC/h2c) on the
  // same listener by sniffing the HTTP/2 connection preface ("PRI * HTTP/2.0").
  const h2Preface = Buffer.from("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n", "ascii");
  const h1Server = http.createServer(handler);
  const h2Server = http2.createServer(handler);
  const sessions = new Set<http2.ServerHttp2Session>();
  const sockets = new Set<Socket>();

  h2Server.on("session", (session) => {
    sessions.add(session);
    session.once("close", () => sessions.delete(session));
  });

  const server = net.createServer((socket) => {
    sockets.add(socket);
    socket.once("close", () => sockets.delete(socket));

    const onReadable = () => {
      const chunk = socket.read(h2Preface.length) as Buffer | null;
      if (chunk === null) {
        return;
      }
      socket.off("readable", onReadable);
      // Put the sniffed bytes back so the target HTTP server parses them.
      socket.unshift(chunk);
      const isH2 = chunk.length >= 4 && chunk.subarray(0, 4).equals(h2Preface.subarray(0, 4));
      if (isH2) {
        h2Server.emit("connection", socket);
      } else {
        h1Server.emit("connection", socket);
      }
    };
    socket.on("readable", onReadable);
    socket.once("error", () => {
      socket.off("readable", onReadable);
    });
  });

  await new Promise<void>((resolve, reject) => {
    const onError = (err: Error) => {
      server.off("listening", onListening);
      reject(err);
    };
    const onListening = () => {
      server.off("error", onError);
      resolve();
    };
    server.once("error", onError);
    server.once("listening", onListening);
    server.listen(requestedPort, host);
  });

  const addr = server.address() as AddressInfo | null;
  if (!addr || typeof addr === "string") {
    server.close();
    throw new Error("Plugin server listener address is not TCP");
  }

  const boundPort = addr.port;
  const formattedHost = host.includes(":") ? `[${host}]` : host;
  const address = `${formattedHost}:${boundPort}`;
  const url = `http://${address}`;

  let closePromise: Promise<void> | undefined;
  const cleanupListeners = () => {
    if (config.handleSignals !== false) {
      process.off("SIGINT", onSignal);
      process.off("SIGTERM", onSignal);
    }
    if (config.signal) {
      config.signal.removeEventListener("abort", onAbort);
    }
  };

  const close = (): Promise<void> => {
    if (closePromise) {
      return closePromise;
    }
    cleanupListeners();
    closePromise = new Promise<void>((resolve, reject) => {
      let settled = false;
      const forceTimer = setTimeout(() => {
        for (const session of sessions) {
          session.destroy();
        }
        for (const socket of sockets) {
          socket.destroy();
        }
      }, shutdownTimeoutMs);
      forceTimer.unref();

      server.close((err) => {
        clearTimeout(forceTimer);
        if (settled) {
          return;
        }
        settled = true;
        if (err) {
          reject(err);
        } else {
          resolve();
        }
      });

      for (const session of sessions) {
        session.close();
      }
      for (const socket of sockets) {
        socket.end();
      }
    });
    return closePromise;
  };

  const onSignal = () => {
    void close();
  };
  const onAbort = () => {
    void close();
  };

  if (config.handleSignals !== false) {
    process.once("SIGINT", onSignal);
    process.once("SIGTERM", onSignal);
  }
  if (config.signal) {
    if (config.signal.aborted) {
      await close();
      throw config.signal.reason ?? new Error("Plugin startup aborted");
    }
    config.signal.addEventListener("abort", onAbort, { once: true });
  }

  if (config.announcePort !== false) {
    try {
      await writeHandshake(config.handshakeWriter ?? process.stdout, boundPort);
    } catch (err) {
      await close();
      throw err;
    }
  }

  return {
    port: boundPort,
    host,
    address,
    url,
    close,
  };
}
