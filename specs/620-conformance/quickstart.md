# Quickstart: Conformance Gaps

From the repository root.

## Standard certification

The six operations run with the rest of Standard certification:

```bash
go test ./sdk/go/testing/ -count=1 -timeout 180s -run 'TestFullSuite|TestConformanceDeclared'
```

A plugin author calls the same runner they already use:

```go
result, err := plugintesting.RunStandardConformance(plugin)
```

## Usage runner

```go
func TestMyUsageSource(t *testing.T) {
    plugintesting.RunUsageSourceConformance(t, &MyUsageSource{})
}
```

```bash
go test ./sdk/go/testing/ -count=1 -timeout 120s -run TestUsageSource
```

## Connect parity

```go
func TestMyPluginConnect(t *testing.T) {
    plugintesting.RunConnectTransportConformance(t, plugin)
}
```

```bash
go test ./sdk/go/testing/ -count=1 -timeout 120s -run TestRunConnectTransportConformance
```

## What this does not run

`make validate` is left to the session owner. These commands are the focused set for the new
checks.
