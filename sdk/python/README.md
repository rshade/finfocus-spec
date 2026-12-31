# FinFocus Python plugin SDK

Use Python 3.10 or later. The wheel contains the generated protobuf types, Python SDK, and a
statically linked Go rules executable, so installed plugins need no Go toolchain.

## Install

Every [`v*` release](https://github.com/rshade/finfocus-spec/releases) from v0.8.5 on has a wheel for
each supported platform:

| Platform | `PLATFORM` |
| --- | --- |
| Linux x86-64 | `manylinux_2_17_x86_64` |
| Linux arm64 | `manylinux_2_17_aarch64` |
| macOS arm64 (macOS 13 or later) | `macosx_13_0_arm64` |

Set `VERSION` to a release without its leading `v`, and `PLATFORM` to the value for your machine:

```sh
VERSION=<version>
PLATFORM=manylinux_2_17_x86_64
RELEASE="https://github.com/rshade/finfocus-spec/releases/download/v$VERSION"
python -m pip install "$RELEASE/finfocus_plugin_sdk-$VERSION-py3-none-$PLATFORM.whl"
```

The SDK is not on PyPI, so always install it by URL and not by name. The same URL works in a
plugin's requirements: `finfocus-plugin-sdk @ <wheel URL>`.

## Build from source

Building needs the full repository and the Go version in `go.mod`. Run these commands from the
repository root.

```sh
python -m venv sdk/python/.venv
. sdk/python/.venv/bin/activate
python -m pip install build pytest
python -m build --wheel sdk/python
python -m pip install sdk/python/dist/*.whl
python sdk/python/examples/plugin.py
```

The [example](examples/plugin.py) listens on IPv4 loopback. The first stdout line is
`PORT=<n>`. Send logs to stderr. The server reports gRPC health for the whole process and
`finfocus.v1.CostSourceService`. SIGINT and SIGTERM start graceful shutdown with a default
five-second gRPC grace period. Long-running handlers should check `context.is_active()`.

## Write a plugin

Subclass `Plugin` and override the generated RPC methods you support. Call `serve` on the main
thread. The SDK infers capabilities from handler overrides. Explicitly advertise historical carbon and
recommendation history when implemented. Pass `capabilities=[]` to suppress inference
or supply a complete list of enum values. Use an explicit list for capabilities such as energy
that cannot be inferred from method names.

```python
from finfocus.plugin import Plugin, plugin_info, projected_cost, serve
from finfocus.plugin.validation import validate_projected_response


class Compute(Plugin):
    def GetProjectedCost(self, request, context):
        result = projected_cost(42, cost_breakdown={"compute": 40, "storage": 2})
        validate_projected_response(result)
        return result


if __name__ == "__main__":
    serve(Compute(plugin_info("compute", "1.0.0")))
```

Factories return generated messages. Additional keywords use protobuf field names.
Omit optional values to preserve absence. Use `HasField` to distinguish explicit zero.
Validators run independently and raise `ValidationError` with a `field` path.
Map invalid input to `grpc.StatusCode.INVALID_ARGUMENT` as in the example.

`validate_projected_request` requires a SKU and a region. For resources that have neither, such
as self-hosted VMs, or for sparse old-state properties, use `validate_projected_request_lenient`
or `validate(request, lenient=True)`. These match Go's `ValidateProjectedCostRequestLenient`.
The plugin must then report a missing input it needs instead of returning a misleading cost.

The package ships `py.typed`, and its public API is fully annotated, so plugins can type-check
under `mypy --strict`. Install `types-grpcio` and `types-protobuf` alongside mypy.

## Read a rate card

A [rate card](../../docs/rate-card.md) is a price list that a user writes. `finfocus.ratecard`
checks it strictly and looks up one exact rate. It calculates no prices: your plugin does that.

```python
from datetime import date

from finfocus import ratecard

contract = """
version: 1
kind: catalog
name: example-contract
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 1.10 }
"""
card = ratecard.parse(
    contract, units=[ratecard.UNIT_GPU_HOUR], plans=["on-demand", "reserved"]
)  # raises CardError, which names the field and the line to fix

on = date(2027, 3, 1)
try:
    line = card.lookup(sku="gpu-a", plan="reserved", unit=ratecard.UNIT_GPU_HOUR, on=on)
except ratecard.RateLookupError as error:
    print("no price:", error)  # never report zero, and never try another key
else:
    monthly = line.rate * 730  # the protocol's month for hourly prices
    print(f"{monthly:.2f} {card.currency} a month from {card.name}, stale: {card.is_stale(on)}")
```

- Read [what your plugin must do](../../docs/rate-card.md#what-your-plugin-must-do) before you
  report a price.
- `rate` is a `Decimal` with every digit in the card. Decimal arithmetic rounds to 28 digits by
  default. Convert to a float only when you fill in a response.
- `NoRateError` and `RegionRequiredError` are the two kinds of `RateLookupError`. Report no price
  for either one. A `ValueError` or `TypeError` that isn't a `CardError` is a bug in the plugin.
- `on` is a date, or a datetime with a time zone, which is converted to its UTC day. Check that a
  protobuf timestamp is set before you convert it: an unset one becomes 1970-01-01.
- The module doesn't import gRPC or start the Go rules executable.

## Build and validate records

Use `builders.request` and `builders.response` for any RPC, or construct generated messages
directly. `Builder(MessageType, **fields).set(**updates).build()` validates the output.
`validate_actual_response` also checks `billed_coverage` when it is set. For a paginated answer, pass
every page, in order, to `validate_actual_pages`, which also checks each page's rows; the
[plugin developer guide](../../PLUGIN_DEVELOPER_GUIDE.md) lists the rules.
For a charge split into shares, use the checks in `finfocus.plugin.split_charge` in your tests:

```python
from finfocus.plugin.split_charge import SplitChargeError, validate_complete_split_charges
from finfocus.v1 import costsource_pb2 as pb

fee = {
    "charge_id": "support-1",
    "charge_cost": 100,
    "charge_start": {"seconds": 0},
    "charge_end": {"seconds": 2 * 86400},
    "method": "even-by-day",
}
shares = [
    pb.ActualCostResult(source="custom", cost=50, timestamp={"seconds": day * 86400}, split_charge=fee)
    for day in range(2)
]
validate_complete_split_charges(shares)
try:
    validate_complete_split_charges(shares[:1])
except SplitChargeError as error:
    assert error.kind == "incomplete"
```

`validate_split_charges` accepts shares that total less than the charge, because one answer may hold
only some of them. `SplitChargeError` is a `ValidationError` whose `kind` is `invalid`, `mismatch`,
`exceeded`, or `incomplete`. `validate_actual_response` doesn't run these checks: don't discard an
answer that fails them, because its costs still count.

Use `validation.validate(response, request=req)` for rules that compare responses to their
requests. The [validator registrations](bridge/main.go) define supported standalone checks.
Unregistered types raise an explicit error. Use `build(checked=False)` to construct records
without a standalone rule. Apply `@validation.checked` only where both request and response
checks exist. On `Parse` it checks the request against the parser limits the plugin advertises
in `GetPluginInfo` metadata, or against `@checked(metadata=...)` when given. As in Go, the
server clears a `Parse` request's input when it carries both `files` and `root_path`, so
validation rejects it instead of keeping whichever member came last. A refused request gets
the status Go's rule returns, with its details: an unadvertised format is
`FAILED_PRECONDITION` with reason `UNSUPPORTED_FORMAT`, and oversized input is
`RESOURCE_EXHAUSTED`. Rules without a status refuse with `INVALID_ARGUMENT`.

Shared Go rules execute locally over a private pipe. The first call starts the helper.
Subsequent checks reuse that process and serialize access across threads.
Batch work when possible. Conformance uses a separate process to allow callbacks into the plugin.

## Test a plugin

```python
import grpc
from finfocus.plugin import resource
from finfocus.plugin.testing import MockPlugin, loopback
from finfocus.v1 import costsource_pb2 as pb

mock = MockPlugin()
request = pb.SupportsRequest(resource=resource("custom", "vm"))
mock.Supports.return_value = pb.SupportsResponse(supported=True)
assert mock.Supports(request, None).supported
mock.Supports.assert_called_once_with(request, None)
mock.reset()
mock.Supports.side_effect = lambda req, ctx: pb.SupportsResponse(supported=req.HasField("resource"))
with loopback(mock) as client:
    assert client.Supports(request, timeout=2).supported
    assert mock.Supports.call_args.args[0] == request
    mock.fail("Supports", grpc.StatusCode.UNAVAILABLE, "try again")
    try:
        client.Supports(request, timeout=2)
    except grpc.RpcError as error:
        assert error.code() == grpc.StatusCode.UNAVAILABLE
    assert mock.Supports.call_count == 2
```

`testing.conformance` runs Go's suite against a plugin command or address. Pass
`sample_resource=resource(...)` with a descriptor the plugin supports. Without it, the suite
sends Go's default AWS descriptor. On a timeout or `KeyboardInterrupt`, the helper stops a
launched plugin and its whole process group before the exception propagates, including a
plugin started through a wrapper such as `sh -c`.

## Batch and resource-type fallback

`Plugin` answers `BatchCost` from the single-resource methods it overrides: projected, actual,
estimate, and dry-run queries each call the matching handler once per resource. A failing row
gets its own `ResourceError`, and handler exceptions are reported without their details.
The actual-cost call receives a copy of the item's descriptor in `resource`, including
`attributes`. `resource_id`, `tags`, and `arn` stay set. Changing that copy does not change
the batch request or another item. The estimate call still sends only the resource type.
Requests above `max_batch_size` (default 100, at most 1000) fail with `INVALID_ARGUMENT`.
Pass `registry=TypeRegistry()` from `finfocus.plugin.fallback` to answer
`ResolveResourceTypes`; `ttl=` sets `expires_at` on answers.

## Run from the command line

Use `run(plugin)` for CLI support. Return its exit code with `raise SystemExit(run(plugin))`.
The commands `info`, `manifest`, and `validate-config` use the Go SDK's CLI on the
reported info. Set `FINFOCUS_PLUGIN_PORT` or pass `--port` to choose a listening port.
The CLI reads `FINFOCUS_LOG_LEVEL`, `FINFOCUS_LOG_FORMAT`, and `FINFOCUS_LOG_FILE`.
Calling `configure_logging` again replaces the handler it added and keeps your own handlers.
For Prometheus, install the `metrics` extra, pass `metrics=Metrics()` from
`finfocus.plugin.observability` and wrap the server in `with metrics.listen(9090):`.
Handlers read call credentials and the trace ID with `metadata.credentials(context)` and
`metadata.trace_id(context)`. Keep credentials out of logs.

```sh
python sdk/python/examples/plugin.py info --format json
python sdk/python/examples/plugin.py validate-config
python sdk/python/examples/plugin.py manifest --author Example --description "Example cost plugin" \
    --installation-method binary --output /tmp/finfocus-example.json
```

## Call a plugin

Replace the example port with the announced port. Each client owns one channel unless you
pass an existing channel. The async version supports `async with`, `await` and `async for`.

```python
from finfocus.plugin import Client
from finfocus.plugin.builders import request
from finfocus.plugin.metadata import new_trace_id

with Client("127.0.0.1:50051", timeout=5, trace_id=new_trace_id()) as client:
    print(client.get_plugin_info().name)
    print(client.get_stats(request("GetStats", metrics=["tokens_input"])))
```

`Client` and `AsyncClient` expose snake_case methods and `call("GetStats", request)`.
Use `client.iterate("ListCostEvents", req)` to walk pages. The iterator preserves the original
request and stops on repeated tokens or ten consecutive empty continuation pages.
`attempts=1` disables SDK retries. Higher values enable gRPC retries on UNAVAILABLE for reads.
Use TLS credentials via `tls=` for remote channels. Call metadata accepts `credentials=`
and `trace_id=`.

For HTTP use `finfocus.plugin.web.WebClient(url, protocol="connect")` or
`protocol="grpc-web"`. Mount `RESTGateway(client)` as a WSGI application. It routes
unary POST requests to paths such as `/finfocus.v1.CostSourceService/GetPluginInfo`.
The gateway accepts JSON, protobuf and binary gRPC-Web. Forwarding call headers is opt-in.
A request needs a `Content-Length`, unless the WSGI server marks a chunked body complete with
`wsgi.input_terminated`; otherwise the gateway answers 411. Bodies over 16 MiB get 413.
WSGI normalizes underscores and hyphens in header names. Use gRPC directly for names that
must distinguish those characters.

## Combine services

The [inference plugin](examples/multi_service.py) publishes a price and measures token usage.
Run it with `python sdk/python/examples/multi_service.py`. Implement methods on the plugin
itself or pass a mapping such as `services={"UsageSourceService": TokenMeter()}`.
Use generated RPC names with the signature `(self, request, context)`. Handlers run in a
thread pool and should protect shared mutable state. A plugin can expose any combination
of services. The server reports service-specific health for each registered service, and the
usage source has its own Go conformance check. A provider passed in `services=` has no
`GetPluginInfo`, so decorate its `Parse` with `@checked(metadata=...)` to supply parser limits.

`FocusRecordBuilder` exposes every FOCUS field as a keyword. See the
[FOCUS example and tests](tests/test_services.py). Use `validation.focus_errors(record)`
for aggregate violations. `finfocus.plugin.domain` wraps the Go helpers for currencies,
pricing, manifests, plan changes, pagination, lifecycle merges, policy packing, and JSON-LD.

## Go parity and Principle XIII

| Workflow | Python entry points |
| --- | --- |
| Generated API | All 16 services and 42 unary RPCs, generated types in `finfocus.v1`, `services.METHODS` and `STUBS` |
| Plugin | `Plugin`, `serve`, `server.running` |
| Cost | `resource`, `plugin_info`, `projected_cost`, `actual_cost`, `estimate_cost`, `Builder`, `impact_metric`, standalone cost validators |
| Testing | `MockPlugin`, `loopback(plugin, service=...)`, `testing.conformance(command=[...])` or `address=...` |
| Batch fallback | `Plugin.BatchCost`, `Plugin.ResolveResourceTypes`, `fallback.TypeRegistry` |
| CLI and observability | `run`, `observability.Metrics`, `configure_logging`, `metadata.credentials`, `trace_id` |
| Clients | `Client`, `AsyncClient`, `web.WebClient`, `web.RESTGateway` |
| FOCUS and recommendations | `FocusRecordBuilder`, `recommendation`, `domain.recommendation_summary` |
| Policy, parsing and scoring | `domain.pack_policy`, `unpack_policy`, `map_plan_change`, `builders.parse_limits`, `scorer_limits` |
| Supplemental, licensing and events | `domain.paginate` on already filtered, ordered records, `merge_support_lifecycle` |
| Rate cards | `finfocus.ratecard`: `parse`, `Card.lookup`, `Card.is_stale`, checked by the same [shared cases](../go/ratecard/testdata/cases.json) as Go |
| Registry and pricing | `domain.validate_manifest`, `advertises_resource`, `currency`, `providers`, `billing_modes`, `apply_growth`, `monthly_hours` |
| Serialization | `domain.jsonld` and `ndjson` with Go privacy defaults for all seven record types |

### Gaps and follow-up candidates

- Capability inference differs from Go on purpose. Go's `inferCapabilities` always adds the four
  base cost capabilities, because a Go plugin must implement every CostSource method. A Python
  `Plugin` advertises only the cost RPCs it overrides, so a plugin that overrides only
  `GetActualCost` reports `PLUGIN_CAPABILITY_ACTUAL_COSTS` alone.
- The pure-Python `validate_*` functions and the Go-backed `validation.validate` are separate
  implementations. Only the rules in [the shared cases](tests/cases.json) are checked for agreement.
- Recommendation scoring and policy evaluation have pack, unpack and limit helpers only. The next
  candidates per #732 are typed scorer and policy builders plus their mocks.
- Wheels exist for Linux x86-64, Linux arm64 and macOS arm64 (macOS 13 or later) only. Other
  platforms, Intel Macs included, need Go to build the embedded rules helper from source.

The CostSource example passes Go's Basic conformance over TCP. `MockPlugin` answers every RPC
of every service. Each plugin author is responsible for the business logic and
service-specific conformance of their implementations. Run conformance on disposable
instances. Standard and Advanced probes can modify state.

```sh
python -m pytest sdk/python/tests
go test ./sdk/python/...
go test -count=1 -tags python_conformance ./sdk/python
```

Run `make generate` after protobuf edits and check in regenerated bindings and type hints.
Services, RPCs and the paged RPCs with their item fields come from the generated descriptors, and
so do the capability each RPC advertises (`services.CAPABILITIES`, from the `(finfocus.v1.capability)`
method option) and the RPCs that are never retried (`services.WRITES`, every RPC whose
`idempotency_level` is not `IDEMPOTENT`). The typed client methods stay hand-kept, and a test fails
until a new RPC has one.
Add `cases.json` fixtures for new validation rules: a test requires a valid and an invalid case
for every `validate_*` function. Set `"lenient": true` on a case for the lenient request rule.
Another test compares the ISO currency list with `sdk/go/currency`.
CI checks generated drift, installs the wheel and exercises every RPC. Keep generator minimum
versions aligned with wheel dependencies.

The [wheel workflow](../../.github/workflows/python-wheels.yml) builds Linux x86-64,
Linux arm64 and macOS arm64 wheels, tests them, and attaches them to each `v*` GitHub release. If a
release after v0.8.5 is missing wheels, run the workflow by hand on its tag: it adds the missing files
and never replaces one already there. GitHub uses the workflow file from the tag, so this does not
work for v0.8.5 and earlier. PyPI publication is separate. It requires a matching version tag, explicit
workflow dispatch with publishing enabled, and PyPI trusted publishing for the `pypi` environment.

Scoped rows accept [unit costs and SCI](../../docs/scoped-cost.md#unit-economics-and-carbon-intensity).
