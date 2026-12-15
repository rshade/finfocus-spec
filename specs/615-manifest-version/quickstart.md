# Quickstart: Manifest Spec Version Matches Plugin Info

## Run the check

```go
result, err := pluginsdk.RunConformance(plugin, pluginsdk.ConformanceLevelBasic,
    pluginsdk.WithManifestSpecVersion("0.8.1"))
```

Use the version in the plugin manifest. `0.8.1` and `v0.8.1` are the same release. A mismatch wraps
`pluginsdk.ErrSpecVersionMismatch` and quotes both versions.

Pass the version on `SuiteConfig.ManifestSpecVersion` before `RegisterRPCCorrectnessTests`. Setting
it later does not add the check.

## Check a loaded manifest

```go
manifest, err := pluginsdk.LoadManifest("plugin.json")
if err != nil {
    t.Fatal(err)
}
if err := pluginsdk.CheckManifestSpecVersion(manifest); err != nil {
    t.Fatal(err)
}
```

This compares the manifest with `pluginsdk.SpecVersion`. It does not see a runtime override. Use
the conformance option for that.

## Tests in this repo

```bash
go test ./sdk/go/internal/semver/ ./sdk/go/testing/ ./sdk/go/pluginsdk/ \
  -count=1 -timeout 180s \
  -run 'TestSameSpecVersion|TestSpecVersion|TestConformanceSpecVersion|TestCheckManifestSpecVersion|TestRunConformanceSpecVersion'
```
