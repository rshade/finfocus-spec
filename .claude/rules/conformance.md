---
paths:
  - "sdk/go/testing/*conformance*.go"
  - "sdk/go/testing/*harness*.go"
  - "sdk/go/testing/binary_*.go"
  - "sdk/go/testing/rpc_correctness*.go"
  - "sdk/go/testing/*sample_resource*.go"
  - "sdk/go/testing/name_consistency*.go"
  - "sdk/go/testing/spec_version_consistency*.go"
  - "sdk/go/testing/capabilities.go"
  - "sdk/go/testing/{concurrency,performance,spec_validation,integration,export}*.go"
  - "sdk/go/testing/mock_plugin*.go"
  - "sdk/go/testing/find_duplicate_test.go"
  - "sdk/go/testing/testdata/mockplugin/**"
  - "sdk/go/pluginsdk/*conformance*.go"
  - "sdk/go/pluginsdk/testdata/exampleplugin/**"
  - "docs/conformance.md"
---

# Conformance Suites and Harnesses

## Shared Harness and Duplicate Scan Pattern (590-shared-supplemental-harness)

- All six bufconn harnesses embed the unexported `bufconnHarness[C]` (`testing/bufconn_harness.go`)
  for `Start` and `Stop`. A new harness embeds it and passes a `register` func and the generated
  `pbc.New*Client`. The one `grpc.DialContext` nolint lives in `dial()`, which spec validation reuses.
- Each harness declares its own `Client()`: `go doc` prints a promoted generic method unsubstituted
  (`Client() C`), so a promoted `Client` would hide the concrete client type.
- Supplemental duplicate checks call `findDuplicate(list, key)` (`supplemental.go`): pairwise up to
  `pairwiseDuplicateLimit` (64), map above; both report the lowest repeat and its earliest match. Pass a
  method expression or top-level func as `key`; a closure can allocate and break the 0-alloc tests.

## Conformance Sample Resource Pattern (598-conformance-sample-resource)

- Every registered check that sends a descriptor reads `harness.SampleResource()` (a `proto.CloneOf` copy);
  `ConformanceSuite.Run`/`RunCategory` validate `SuiteConfig.SampleResource` with
  `ValidateResourceDescriptor` first. Nil means `DefaultSampleResource()` (`aws/ec2/t3.micro/us-east-1`),
  kept for compatibility only. New checks must use `harness.SampleResource()`, never a literal descriptor.
- `RunConformance(impl, level, opts...)` (both `plugintesting` and `pluginsdk`) holds the level presets;
  the three `Run*Conformance` runners delegate to it with unchanged signatures (a variadic parameter on them
  would break callers that store them as typed func values).
- No conformance check sends a bare `GetActualCostRequest`: plain, billing-account, and invalid-time-range
  checks all set `resource`. Accepted error codes did not change.
- `MockPlugin` never rejects an unknown provider on the cost RPCs, so it cannot show provider bias. The
  neutral tests wrap it (`strictCustomPlugin` in `testing/sample_resource_test.go`, `customOnlyPlugin` in
  `pluginsdk/conformance_test.go`) and use the `custom` provider. Keep new tests and docs provider-neutral:
  no vendor resource types, SKUs, or regions beyond the kept default.
- The mock's `GetPricingSpec` answers `billing_mode: not_implemented` for resource types it does not know;
  a test plugin with its own resource type answers `GetPricingSpec` itself.
- Name checks (`testing/name_consistency.go`): `RPCCorrectness_NameMatchesPluginInfo` and
  `RPCCorrectness_NameMatchesExpected` (Basic) are opt-in: `RegisterRPCCorrectnessTests` adds them only when
  `SuiteConfig.ExpectedName` is set (`WithExpectedName`), so an SDK bump changes no existing result or
  count. They are not in `RPCCorrectnessTests()`. A mismatch fails with `ErrPluginNameMismatch`. The plugin info name comes
  from the harness's one `GetPluginInfo` snapshot (`capabilityProfile`), so no extra RPC. `pluginsdk.RunConformance`
  uses `NewServer`, which has no configured `PluginInfo`; only a `PluginInfoProvider` is compared there.

## Black-box Conformance Pattern (629-blackbox-conformance, issue 762)

- `BinaryHarness.Start(ctx)` uses `ctx` only as the startup deadline; the child runs under the harness's own
  context, so a canceled startup context never kills a plugin that already started. stdout keeps being drained
  after the `PORT=` line, and stderr is captured up to 64 KiB, so a chatty plugin cannot block on a full pipe.
- On Unix the plugin runs in its own process group (`binary_process_unix.go`): `Stop` sends SIGTERM to the
  group, waits for every member, and SIGKILLs what remains at `ShutdownTimeout`. Without it, a launcher that
  does not `exec` (`sh -c "plugin; :"`, npx) left the real plugin running. Ctrl-C no longer reaches the
  plugin, so Linux also sets `Pdeathsig: SIGKILL`; macOS has no equivalent. Windows kills the process only.
- The harness creates the stdout and stderr pipes with `os.Pipe` and passes the write ends as `*os.File`, so
  `cmd.Wait` neither copies nor closes them. With `StdoutPipe`/`StderrPipe`, `Wait` closed the pipes while they
  were still being read and lost the last stderr lines (5 failures in 40 race runs). `releaseOutput` closes them
  after EOF or 1s. The first stdout line is capped at 64 bytes.
- `Stop` runs once (`sync.Once`), cancels a `Start` still waiting and waits for it; `Start` checks for a stop
  before publishing the process. A Start after Stop returns `ErrHarnessStopped`. The shutdown-timeout path kills
  the group explicitly, because canceling the command context does nothing once `cmd.Wait` has returned.
- Test fixtures must register their signal handler before writing any output: the harness may send SIGTERM as
  soon as it reads a line, and an unregistered SIGTERM kills the process.
- A plugin with no SIGTERM handler dies by the signal and `Stop` returns `ErrUncleanShutdown`; the message
  says so. The contract requires exit 0 on SIGTERM.
- `checkConn` treats a nil `*grpc.ClientConn` inside the interface as nil (`BinaryHarness.Conn()` before
  `Start`). Every runner calls it; the `*testing.T` ones fail with its error.
- `NewTestHarnessWithConn`: the caller owns the connection, and `Start`/`Stop` do nothing (the embedded
  `bufconnHarness` has no listener).
- Conn runners read optional metadata with `readPluginInfo` (`Unimplemented` means not advertised). The
  in-process scorer still fails `advertised_limits` on any `GetPluginInfo` error; the conn runner skips on
  `Unimplemented`, because a scorer-only binary need not serve `CostSourceService`.
- TCP tests register optional services through `Register*ForTest` (`export_test.go`), which reuse the
  harness adapters; only the combined supplemental adapter and the metadata cost source stay test-local.
- `ParsePortAnnouncement` trims `\n` or `\r\n` only (a lone `\r` fails) and rejects leading zeros.
- Failure-mode tests assert the process is gone: the mock writes `--pid-file`, and `requireProcessGone`
  polls until the pid is gone or a zombie. A zombie still answers `kill(pid, 0)`; a launcher-wrapped plugin
  orphaned under a PID 1 that never reaps (a container without `--init`, a GitHub job container) stays one. On
  Linux `processGroupAlive` reads `/proc/<pid>/stat` and ignores zombies (`TestProcessGroupAliveIgnoresZombies`
  makes a real one); other Unixes cannot tell and wait until `ShutdownTimeout`.
- The example plugin (`pluginsdk/testdata/exampleplugin`) uses the `custom` provider and echoes the requested
  resource in `GetPricingSpec`; its test passes `WithSampleResource`, per the 598 provider-neutral rule.
- `pluginsdk/client_test.go` serves through `startClientTestServer`, whose cleanup calls `client.Close()` and
  `http.DefaultClient.CloseIdleConnections()` before `cancel()`. The Connect client's own `http.Client` left
  an unused pooled dial that held shutdown past the 1s deadline (3 failures in 30 race runs on main, 0 in 60).

## CLI Conformance Runner Pattern (631-cli-conformance-runners)

- `Run<Service>ConformanceWithConnContext(ctx, conn)` needs no `*testing.T`. The `*testing.T` `WithConn` version calls it
  and reports each `TestResult` as a subtest, so a check exists once. All run through `runOptionalScenarios`
  (`sdk/go/testing/optional_conformance.go`).
- A nil connection, an already-done context, or a bad parser config returns an error; anything the plugin gets wrong is
  a failed `TestResult`. A host failure inside a check wraps `errRunnerSetup`, which stops the suite. A skip is
  `skipScenario(reason)`: `Success` is true and `Details` starts with `skipped:`.
- `TestResult.Method` must be a real RPC name (`GetStats`, `GetBillingPeriods`). `TestOptionalRunners_CompliantServices`
  checks it against the proto descriptors; add a new suite to `optionalRunners` and `dialOptionalServices`.
- Parser checks bound each call (`conformanceParse`), never the whole check: `deterministic` makes 100 calls per fixture.
- A black-box probe must be wrong in one way only: `format_rejected` uses an advertised input mode, or a path-only parser
  that checks the mode first fails for the wrong reason. With no `GetPluginInfo` the runner guesses the format and mode,
  so a rejection of the guess is a skip.
- `input_mode_conflict` is in the black-box suite only. `InvalidArgument` alone proves nothing: standard decoding keeps
  the last input member, and the parser may reject that one by itself. `runBlackBoxInputConflict` sends the surviving
  member alone first and skips when it is rejected. `pluginsdk.Serve` rejects the conflict in its codec; tests on a
  plain `grpc.NewServer` need `strictParseCodecOption`.
- `LevelAchieved` on an optional suite is not a certification (Standard means no check failed). Hosts read `Summary`.
- When a plugin accepts a bad request, `err` is nil, and `%w` prints `%!w(<nil>)`. Handle nil before wrapping.
