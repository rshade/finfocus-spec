# Verification

Run `go test ./sdk/go/pluginsdk -run 'ConnectTrace|SupportLifecycleMerge' -bench TraceContext -benchmem`.
In sdk/typescript run `npm test`. Compare both merge suites against the same JSON cases.
