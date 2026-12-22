# CLAUDE.md - Python SDK

## Python SDK Pattern (764-python-sdk)

- `buf.gen.yaml` writes the Python bindings and `.pyi` stubs to `sdk/python/src/finfocus/v1`; `make generate`
  regenerates them with the Go and TypeScript ones.
- Shared Go rules reach Python through `sdk/python/bridge` (a Go binary built by `setup.py` into the wheel as
  `finfocus/plugin/rules`), driven over a JSON-lines pipe by `_rules.invoke`. Building the wheel needs Go, and
  wheels are platform-tagged. The macOS tag comes from `go env GOARCH`, never from Python: a universal2 Python
  labeled an arm64-only helper `universal2`. `test_wheel.py` compares the installed tag with the binary's header;
  a Go bump that raises the minimum macOS fails it until `MACOS_MINIMUM` in `setup.py` moves. `execute` returns
  `any`; ops that return more than bytes use a small struct (`mergeResult`).
- Two validation stacks: pure-Python `validate_*` (`validation.py`) and Go-backed `validation.validate`.
  `sdk/python/tests/cases.json` is the shared fixture: `parity_test.go` reads it, and `test_plugin.py` runs it
  through both stacks. Go only checks that the error text contains the last segment of `field`, so pick
  cases whose Go message names it (a zero-width prediction interval does not). The bridge keys rules by
  message type, so a second rule for one type needs a flag on `command`, as `Lenient` does for
  `ValidateProjectedCostRequestLenient`; a second `register` silently replaces the first.
- `python-wheels.yml` attaches the wheels to each `v*` GitHub release and never replaces one already there. If the
  release event did not fire (expired `RELEASE_PLEASE_TOKEN`), run it by hand on the tag (tags after v0.8.5:
  GitHub uses the workflow file from the tag). PyPI is a separate, manual `publish=true` dispatch and is deferred,
  so docs must install by release URL, never by package name.
- Python capability inference uses overridden methods only; it does not add Go's four base cost capabilities.
- `_wire.deserializer` is the Python counterpart of Go's `parse_codec.go`: a `ParseRequest` whose raw bytes carry
  both `input` members has the oneof cleared. `testing.conformance(sample_resource=...)` sends the descriptor to
  the bridge in `Request`, which passes `WithSampleResource`.
- Bridge replies carry the rule's gRPC `Code` and marshaled `Status`; `checked` aborts with them through a
  `grpc-status-details-bin` trailer (no `grpcio-status` dependency), so Parse refusals keep Go's code and
  `ErrorInfo`. Certify owns a `BinaryHarness` and stops it on SIGTERM; Python's timeout sends SIGTERM and waits
  10 s before SIGKILL, because `Pdeathsig` misses a plugin started through a launcher.
- `services.PAGES` is derived from descriptors (a `page_token` or `cursor` request field, `next_<token>` and one
  repeated message field in the response); an ambiguous response raises at import. `services.CAPABILITIES` and
  `services.WRITES` (never retried) come from the method options (see the Method Options Pattern); only the
  typed client methods stay hand-kept. `test_capabilities_come_from_method_options` pins the table.
- `MockPlugin` wraps every RPC of every service (`services.METHODS`) in a `Mock`; `loopback(plugin, service=...)`
  yields the generated stub.
- Tests are split by layer: `test_plugin.py` (core), `test_batch.py`, `test_observability.py`, `test_client.py`,
  `test_services.py` (optional services and domain). A lower layer's test never imports a higher layer.
- Conformance runs from Go: `go test -count=1 -tags python_conformance ./sdk/python` (the example uses the
  `custom` provider and passes `WithSampleResource`, per the 598 rule).

## Rate Cards

`src/finfocus/ratecard.py` is a native parser that must match Go. Read `sdk/go/ratecard/CLAUDE.md` before changing it.
