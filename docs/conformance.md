# SDK Conformance Testing

## Opt-in checks

These checks are registered only when the suite is given the value they compare. A run
that does not set the option keeps the same checks, results, and counts as before.

### Spec version

`RPCCorrectness_SpecVersionMatchesManifest` (Basic) compares the manifest field
`specification.spec_version` with the `spec_version` already read from `GetPluginInfo`.
It does not make its own call. Pass the manifest version with `WithManifestSpecVersion`
(`pluginsdk` or `sdk/go/testing`). An empty value leaves the check unregistered.

The manifest schema writes `0.8.1`. `GetPluginInfo` writes `v0.8.1`. Those name the
same version: one leading `v` is ignored, and the rest is compared exactly. Any other
difference fails with `ErrSpecVersionMismatch`, and the error quotes both versions.

A plugin whose `GetPluginInfo` answers `Unimplemented` passes without a comparison.

`pluginsdk.CheckManifestSpecVersion` compares a manifest from `LoadManifest` with the
spec version the test binary was built with. It returns the same sentinel.

## Performance Conformance

### GetPluginInfo Latency

- **Standard Conformance**: ≤100ms average across 10 iterations
- **Advanced Conformance**: ≤50ms average across 10 iterations
- **Legacy Plugin Handling**: Unimplemented errors handled gracefully

### Running Performance Tests

```bash
# Standard conformance
go test -v ./sdk/go/testing -run Conformance

# Advanced conformance
CONFORMANCE_LEVEL=advanced go test -v ./sdk/go/testing -run Conformance
```
