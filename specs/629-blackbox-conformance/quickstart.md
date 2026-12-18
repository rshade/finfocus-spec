# Quickstart: Running Black-Box Binary Conformance

## Certifying Any Compiled Plugin Binary

```go
result, err := plugintesting.RunBinaryConformance(
    plugintesting.BinaryConfig{
        BinaryPath: "./my-plugin",
        Env:        []string{"FINFOCUS_LOG_LEVEL=warn"},
    },
    plugintesting.ConformanceLevelStandard,
    plugintesting.WithExpectedName("my-plugin"),
)
if err != nil {
    t.Fatalf("binary conformance failed: %v", err)
}
if !result.Passed() {
    plugintesting.PrintReportTo(result, os.Stdout)
    t.Fail()
}
```

## Certifying Core + Optional Services with `BinaryHarness`

```go
harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
    BinaryPath: "./my-plugin",
})
if err := harness.Start(context.Background()); err != nil {
    t.Fatalf("start plugin binary: %v", err)
}
defer func() {
    if stopErr := harness.Stop(); stopErr != nil {
        t.Errorf("stop plugin binary: %v", stopErr)
    }
}()

res, err := plugintesting.RunConformanceWithConn(harness.Conn(), plugintesting.ConformanceLevelStandard)
if err != nil || !res.Passed() {
    t.Fatalf("core conformance failed: err=%v passed=%v", err, res != nil && res.Passed())
}
plugintesting.RunPolicySourceConformanceWithConn(t, harness.Conn())
plugintesting.RunCostEventSourceConformanceWithConn(t, harness.Conn())
```

## Non-Go Binary Contract

Any executable (Node.js, Python, Rust, etc.) passes `BinaryHarness` if it:

1. Binds to `127.0.0.1:<port>` (ephemeral by default, or honoring `--port` / `FINFOCUS_PLUGIN_PORT`).
2. Writes `PORT=<n>\n` as the first line on stdout and flushes stdout immediately.
3. Sends all structured logs exclusively to stderr.
4. Stops its gRPC server and exits `0` upon receiving `SIGTERM`.
