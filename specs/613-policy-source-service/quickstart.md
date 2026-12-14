# Quickstart: Validate the Policy Source

From the repository root:

```bash
make generate && git diff --exit-code -- sdk/
go test ./sdk/go/testing/ -run 'Polic'
go test ./sdk/go/pluginsdk/ -run 'Polic|Capabilit'
go test ./sdk/go/registry/
(cd sdk/typescript && npm ci && npm run build && npm test)
```

Expected: every test passes, and the mock source passes `RunPolicySourceConformance`, including the batch of
100. The guide is [docs/policy-source.md](../../docs/policy-source.md).
