---
paths:
  - "sdk/go/pluginsdk/{sdk,connect,handler_status,client,log_level,logging,health,cli,env,parse,recommendation_history}*.go"
---

# Serving, Errors, and Logging

## Handler Status Pattern (600-handler-status-codes)

- `handlerStatus(err, internalMsg)` (`pluginsdk/sdk.go`) classifies provider-handler errors for the
  wrapped RPCs (Parse, GetRecommendationHistory,
  DryRun, Supports, GetRecommendations, GetBudgets, DismissRecommendation, custom BatchCost,
  ResolveResourceTypes, provider GetPluginInfo): a real status passes through (`st.Err()`), `Unimplemented`
  takes the RPC's not-a-provider path, plain/`Unknown`/`OK` errors stay `Internal` with the old message.
  A new wrapped RPC must use it and share its default path with the `!ok` branch.
- The generated stub's methods satisfy most provider interfaces, so a plugin embedding
  `UnimplementedCostSourceServiceServer` reaches the handler path; the `Unimplemented` fallback is what makes
  it behave like a plain plugin. Capability inference still over-advertises for stub embedders (follow-up).
- A stub-embedding test plugin must define `Name`, `GetProjectedCost`, `GetActualCost`, `GetPricingSpec`, and
  `EstimateCost` itself: those collide at the same depth with the stub's RPC methods and drop out of the
  method set (`stubEmbeddingPlugin` in `handler_status_test.go`).
- `testing.ConformanceResult` category maps are keyed by raw `TestCategory` values (`rpc_correctness`), not
  the display names; compare with `plugintesting.CategoryRPCCorrectness`.

## Error Status and Log Level

- `pluginsdk` handler-error log level: `handlerLogLevel(err)` (`log_level.go`) is the one rule. A decline
  (`InvalidArgument`, `Unimplemented`, `NotFound`, `FailedPrecondition`) logs at debug, anything else at ERROR.
  The interceptor and every `handlerStatus` wrapper call it; a new wrapped RPC must log with
  `s.logger.WithLevel(handlerLogLevel(clientErr))`, never `s.logger.Error()`. Wrapper tests reuse
  `errorHandlerPlugin` with `loggedErrorServer`.

- `pluginsdk.Client` errors (`wrapRPCError`) carry `GRPCStatus()` through `withGRPCStatus` (`client_status.go`).
  The connect-go client returns a `*connect.Error` for every wire protocol, and a gRPC server turns any error
  without `GRPCStatus` into `Unknown`, so a router plugin forwarding a child's error lost the code. The status
  message is the connect error's own message; `Error()` text and the `errors.As` chain are unchanged.
  Details the router cannot decode are forwarded as raw `Any`, in their original order.

## Serve and Run

- `pluginsdk.Serve`: Tests dealing with `Serve` should prefer injecting a `net.Listener` (via
  `ServeConfig.Listener`) rather than relying on `Port` and `listenOnLoopback` to avoid race
  conditions and ensure predictable port binding.
- `pluginsdk.Run`: Plugin binary entry point (ax-go CLI). Handshake (`--port` / `serve` / no args)
  calls `Serve()` outside `ax.Execute` so stdout stays `PORT=<n>`. `ServeConfig.Logger` remains
  `*zerolog.Logger`; do not switch it to `ax.Logger`. `ParsePortFlag()` is legacy-only.
- Optional host commands (`refresh-data`, issue 840): `ServeConfig.Commands` is keyed by the closed `Command`
  type. `hostCommandSpecs` (`cli_host_command.go`) drives validation, registration, and the `info` `commands`
  list, so a new command is one constant and one entry there. Dry run, signals, and `*ax.Error` passthrough are
  shared. `PrepareServe` is a serve step, not a command.
- A test that signals its own process must not call `t.Parallel()`: the signal cancels every running `Serve`.
