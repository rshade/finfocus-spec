# CLAUDE.md - TypeScript SDK

## TypeScript SDK Workspaces (issue #513)

- `sdk/typescript/package.json` lists workspaces in dependency order (client, middleware,
  framework-plugins) because `--workspaces` runs in list order, not topologically. A new package
  goes after the packages it imports.
- Workspace packages resolve siblings through `node_modules` links to their built `dist/`, so
  build before testing. Do not add tsconfig `references`: the packages are not `composite` (TS6306).
- Depend on the scoped `@rshade/finfocus-client`, never the unscoped name, which would resolve
  from the public registry without the lockfile.
- TypeScript 6 and later default `types` to `[]`; Node packages need `"types": ["node"]`.
- `@rshade/finfocus-client` has no `exports` map and ships one CJS-flavored `dist/index.d.ts`. An ESM
  consumer on `moduleResolution: nodenext` that passes its own `createConnectTransport(...)` to a
  client gets a CJS-vs-ESM `Transport` type mismatch; bundler resolution and CommonJS are fine.
- Compile-check README TypeScript blocks one per file from the package dir whose imports they use
  (client, middleware, framework-plugins), as `.mts` with `export {};` appended and `--types node`.
- tsup externalizes only `dependencies`/`peerDependencies`. Framework adapters declare express,
  fastify, and NestJS as optional `peerDependencies`, or tsup tries to bundle them.
- `RESTGateway` speaks proto3 JSON (`fromJson`/`toJson` via service descriptors). Never
  `JSON.stringify` a protobuf-es v2 message: int64 and `Timestamp.seconds` are `bigint`.
- Proto3 JSON throws on an `Any` whose type is unregistered. `finfocusJsonRegistry`
  (`client/src/utils/json-registry.ts`) lists every type finfocus.v1 packs (today only
  `PolicyEvaluation`); the JSON client transports that carry `Recommendation` and the gateway pass it.
  A new packed type goes there. Node transports use binary and need none.
- CI (`typescript-sdk` job) runs build, test, and `lint` (`tsc --noEmit`) for every workspace.
  middleware and framework-plugins type-check `test/`; the client `tsconfig.json` excludes it.
- `mise.toml`'s `node` pin must bundle an npm that satisfies root `engines.npm`; nothing upgrades npm
  separately. Check `https://nodejs.org/dist/index.json` for the bundled npm before bumping either.
  Renovate does not manage `mise.toml`, so a Renovate `engines.node` bump needs a manual pin bump;
  `engines.npm` bumps are disabled in `renovate.json`.

## Plugin Authoring (`servePlugin`)

- `servePlugin` (`packages/middleware/src/serve.ts`) is the TypeScript counterpart of Go `pluginsdk.Serve`: one
  loopback port for Connect, gRPC-Web, and gRPC (h2c), and a `PORT=<n>` line on stdout. Log to stderr only.
- Port order: `port` option, `--port`, `FINFOCUS_PLUGIN_PORT`, `PULUMICOST_PLUGIN_PORT`, then 0. `PORT` is ignored.
- `TestTypeScriptServePluginBlackBoxConformance` (`sdk/go/testing`) runs `examples/plugins/ts-minimal/plugin.ts`.
  It skips when artifacts are missing, so a pass proves nothing unless this ran first (from the repo root):

```bash
npm --prefix sdk/typescript ci && npm --prefix sdk/typescript run build
go test -count=1 -v -run TestTypeScriptServePluginBlackBoxConformance ./sdk/go/testing
```
