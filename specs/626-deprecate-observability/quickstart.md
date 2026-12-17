# Verification

Run `make generate` twice and compare output. Inspect the deprecated flags with
`buf build --as-file-descriptor-set -o image.json`. Run Buf breaking against main,
`make validate` and the TypeScript workspace build and tests.
