# Research Notes: Black-Box TCP & Binary Conformance Runner

## Key Technical Decisions

### 1. Reusing `ConformanceSuite` over `grpc.ClientConnInterface`

Instead of duplicating Basic/Standard/Advanced check lists for TCP connections, `ConformanceSuite` extracts
`runWithHarness(harness *TestHarness)` and `runCategoryWithHarness(harness *TestHarness, category TestCategory)`.
`NewTestHarnessWithConn(conn grpc.ClientConnInterface)` sets only `client` (`pbc.NewCostSourceServiceClient(conn)`),
leaving `bufconnHarness.server` and `bufconnHarness.conn` nil so `harness.Stop()` is a safe no-op and the caller
retains ownership of the connection.

### 2. Modern gRPC Client Dialing (`grpc.NewClient` + `connectivity.Ready`)

`bufconn` uses `grpc.DialContext` because `grpc.NewClient` does not dial custom `bufconn` resolvers natively. For
real TCP endpoints (`DialTCP` and `BinaryHarness`), `grpc.NewClient(address, opts...)` is paired with explicit
`conn.Connect()` and a `conn.WaitForStateChange` loop waiting for `connectivity.Ready`. During `BinaryHarness`
startup, the wait also selects on child process exit (`doneCh`) so a process crashing immediately after printing
`PORT=<n>` fails fast with `ErrBinaryExited` instead of blocking until `StartupTimeout`.

### 3. Process Lifecycle Context Ownership & Shutdown Order

- **Separate process context**: Passing the startup timeout context to `exec.CommandContext` would send `SIGKILL`
  the moment `Start` cancels `startCtx`. `BinaryHarness.Start` creates an independent
  `procCtx, procCancel := context.WithCancel(context.Background())` so the child outlives `Start` until `Stop()`.
- **Close client connection before `SIGTERM`**: Closing `h.conn` before signaling `syscall.SIGTERM` prevents
  gRPC servers using `grpcServer.GracefulStop()` from waiting on idle client HTTP/2 streams until `ShutdownTimeout`.
- **Bounded stderr capture + continuous pipe draining**: Dedicated goroutines drain `stdout` (after reading line 1)
  and `stderr` (storing up to 64 KiB, discarding excess) until EOF so neither pipe can fill and deadlock a noisy child.

### 4. Optional Services Over `grpc.ClientConnInterface`

All eleven optional services expose `Run*ConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)` sharing
the internal scenario runners with their `bufconn` counterparts. Where in-process conformance previously inspected
optional Go interfaces for metadata cross-checks (`Scorer`, `Parse`, `SupportLifecycleSource`,
`VulnerabilitySource`), the `*WithConn` variants query `pbc.NewCostSourceServiceClient(conn).GetPluginInfo` and run
the matching cross-check when `GetPluginInfo` is implemented and populates that metadata.

### 5. Avoiding Package Import Cycles

`sdk/go/testing` cannot import `sdk/go/pluginsdk`. End-to-end binary tests inside `sdk/go/testing` compile
`./testdata/mockplugin` (which uses `grpc.NewServer()` and `plugintesting.NewMockPlugin()`), while
`sdk/go/pluginsdk/binary_conformance_test.go` compiles `./testdata/exampleplugin` using `pluginsdk.Run(...)` and
runs `pluginsdk.RunBinaryConformance`.
