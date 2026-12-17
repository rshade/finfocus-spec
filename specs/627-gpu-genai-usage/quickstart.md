# Verification

Run `go test ./sdk/go/testing ./sdk/go/pluginsdk/... -run 'Inference|Components|Conformance'`.
Run `make validate` and the TypeScript workspace build and tests. Compare Buf descriptors
against origin/main. Check that no price is derived from token counts.
