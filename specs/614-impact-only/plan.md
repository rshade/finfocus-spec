# Implementation plan

Generate additive protobuf bindings first. Centralize structural checks in Go testing and
delegate from pluginsdk. Extend the existing paginated Standard check so every page uses
the same rule. Use the existing cost enum to retain its fallback semantics. Leave model
metadata out until callers need it. No new dependencies, calculations or provider calls.

Compare BenchmarkValidateActualCostResponse against main with benchmem. Run buf breaking,
Go tests and TypeScript build and tests. Document aggregation and scope in SDK guides.
