# Contract: Spec-version agreement

No new RPC. This is the certification behavior callers can rely on.

## Registration

- Check name: `RPCCorrectness_SpecVersionMatchesManifest`
- Category: RPC correctness
- Level: Basic (also runs at Standard and Advanced once registered)
- Registered only when the suite's manifest spec version is non-empty at registration time
- Not included in `RPCCorrectnessTests()`

## Comparison

| Manifest value | Reported `spec_version` | Result |
| --- | --- | --- |
| `1.2.3` | `v1.2.3` | pass |
| `v1.2.3` | `v1.2.3` | pass |
| `1.2.3` | `v1.2.4` | fail, text contains `"1.2.3"` and `"v1.2.4"` |
| `vv1.2.3` | `v1.2.3` | fail |
| any non-empty | plugin info unimplemented | pass, no mismatch |
| empty or unset | any | check not registered |

The failure value is `ErrSpecVersionMismatch` (`errors.Is`). The check's text is
`manifest %q, GetPluginInfo %q`.

## Helper

`CheckManifestSpecVersion(m *pbc.PluginManifest) error`

- Compares `m.specification.spec_version` with the compiled SDK spec version
- Same `v` rule as the check
- Nil manifest: failure text says the manifest is nil and quotes the SDK version
- Missing or different version: `manifest %q, SDK %q`
- Same sentinel
