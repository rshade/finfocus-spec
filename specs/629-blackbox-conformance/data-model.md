# Data Model: Black-Box TCP & Binary Conformance Runner

## Types & Configuration

### `BinaryConfig`

```go
type BinaryConfig struct {
    BinaryPath      string
    Args            []string
    Env             []string
    Dir             string
    StartupTimeout  time.Duration // <= 0 uses DefaultBinaryStartupTimeout (10s)
    ShutdownTimeout time.Duration // <= 0 uses DefaultBinaryShutdownTimeout (5s)
}
```

### `BinaryHarness`

Manages the subprocess lifecycle and gRPC TCP client connection of a compiled plugin binary implementing the
`PORT=<n>` startup protocol.

- **Concurrency**: Internal `sync.Mutex` guards `started`, `stopRequested`, the in-progress Start, `port`, `address`,
  `conn`, and `client`; a `sync.Once` runs `Stop` once and caches its error.
- **State transitions**:
  1. Initialized (`NewBinaryHarness(cfg)`).
  2. Running (`Start(ctx)` succeeds: `PORT=<n>` parsed, `127.0.0.1:<n>` reaches `connectivity.Ready`). Calling `Start`
     again returns `ErrHarnessAlreadyStarted`.
  3. Stopped (`Stop()` closes `conn`, sends `SIGTERM`, waits up to `ShutdownTimeout`, escalates to `SIGKILL` on timeout).
     Subsequent `Stop()` calls return the cached result cleanly. A `Stop()` during `Start` cancels it and returns
     once the plugin is gone; `Start` then returns `ErrHarnessStopped`, as does any `Start` after `Stop()`.

## Constants & Defaults

| Constant | Value | Purpose |
| --- | --- | --- |
| `DefaultBinaryStartupTimeout` | `10 * time.Second` | Default wait for `PORT=<n>` + TCP gRPC readiness |
| `DefaultBinaryShutdownTimeout` | `5 * time.Second` | Default grace period after `SIGTERM` before `SIGKILL` |
| `DefaultTCPDialTimeout` | `5 * time.Second` | Default deadline applied by `DialTCP` when `ctx` has none |

## Sentinel Errors

| Sentinel | Condition |
| --- | --- |
| `ErrNilConnection` | Caller passed a nil `grpc.ClientConnInterface` |
| `ErrEmptyAddress` | Caller passed an empty or whitespace-only target address |
| `ErrEmptyBinaryPath` | `BinaryConfig.BinaryPath` is empty or whitespace-only |
| `ErrInvalidPortAnnouncement` | First stdout line is missing, over 64 bytes, lacks `PORT=`, or names invalid port |
| `ErrStartupTimeout` | Startup exceeded deadline waiting for `PORT=<n>` or `connectivity.Ready` |
| `ErrBinaryExited` | Child exited before emitting `PORT=<n>` or before reaching `connectivity.Ready` |
| `ErrShutdownTimeout` | Child failed to exit within `ShutdownTimeout` after `SIGTERM` |
| `ErrUncleanShutdown` | Child exited with non-zero status during `Stop()` |
| `ErrHarnessAlreadyStarted` | `BinaryHarness.Start` was called more than once |
| `ErrHarnessStopped` | `Start` was called after `Stop()`, or `Stop()` ended a `Start` still in progress |
