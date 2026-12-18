import importlib
import json
import select
import subprocess
import sys
from pathlib import Path

import grpc
import pytest
from google.protobuf.json_format import ParseDict
from google.protobuf.message_factory import GetMessageClass
from grpc_health.v1 import health_pb2, health_pb2_grpc

from finfocus.plugin import (
    Plugin,
    actual_cost,
    estimate_cost,
    plugin_info,
    projected_cost,
    resource,
)
from finfocus.plugin import validation as v
from finfocus.plugin.builders import Builder, impact_metric, request, response
from finfocus.plugin.server import SERVICE, running
from finfocus.plugin.services import CAPABILITIES, METHODS, SERVICES
from finfocus.plugin.testing import MockPlugin, conformance, loopback
from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import costsource_pb2_grpc as rpc
from finfocus.v1 import enums_pb2 as enums

ROOT = Path(__file__).resolve().parents[1]


CASES = json.loads((ROOT / "tests/cases.json").read_text())
VALIDATORS = {
    "GetProjectedCostRequest": v.validate_projected_request,
    "GetActualCostRequest": v.validate_actual_request,
    "GetProjectedCostResponse": v.validate_projected_response,
    "GetActualCostResponse": v.validate_actual_response,
    "EstimateCostResponse": v.validate_estimate_response,
}


def test_shared_cases_cover_every_validator():
    public = {getattr(v, name) for name in dir(v) if name.startswith("validate_")}
    assert public == set(VALIDATORS.values())
    for kind in VALIDATORS:
        assert {"field" in case for case in CASES if case["type"] == kind} == {True, False}, kind


@pytest.mark.parametrize("case", CASES)
def test_shared_cases(case):
    validate = VALIDATORS[case["type"]]
    msg = ParseDict(case["input"], getattr(pb, case["type"])())
    if "field" in case:
        with pytest.raises(v.ValidationError) as exc:
            validate(msg)
        assert exc.value.field == case["field"]
    else:
        validate(msg)


def test_builders():
    r = resource("custom", "vm", utilization_percentage=0)
    assert r.HasField("utilization_percentage")
    assert projected_cost(1).currency == "USD"
    assert estimate_cost(1, "EUR", cost_breakdown={"cpu": 1}).cost_breakdown["cpu"] == 1
    assert actual_cost([{"source": "meter", "cost": 1}]).results[0].cost == 1


def test_inference():
    class Sample(Plugin):
        def GetActualCost(self, request, context):
            return actual_cost([])

    class History(Plugin):
        def GetCarbonEmissions(self, request, context):
            return pb.GetCarbonEmissionsResponse()

        def GetRecommendationHistory(self, request, context):
            return pb.GetRecommendationHistoryResponse()

    info = plugin_info("sample", "1.0.0")
    carbon = enums.PLUGIN_CAPABILITY_HISTORICAL_CARBON
    for plugin, expected in [
        (Sample(info), [enums.PLUGIN_CAPABILITY_ACTUAL_COSTS]),
        (Sample(info, capabilities=[]), []),
        (History(info), []),
        (History(info, capabilities=[carbon]), [carbon]),
    ]:
        with loopback(plugin) as client:
            assert (
                list(client.GetPluginInfo(pb.GetPluginInfoRequest(), timeout=2).capabilities)
                == expected
            )
    assert not info.capabilities


def test_mock():
    plugin = MockPlugin()
    req = pb.SupportsRequest()
    plugin.Supports.return_value = pb.SupportsResponse(supported=True)
    assert plugin.Supports(req, None).supported
    plugin.Supports.assert_called_once_with(req, None)
    plugin.reset()
    with loopback(plugin) as client:
        plugin.Supports.side_effect = lambda r, c: pb.SupportsResponse(
            supported=r.HasField("resource")
        )
        assert not client.Supports(req, timeout=2).supported
        assert plugin.Supports.call_count == 1
        assert plugin.Supports.call_args.args[0] == req
        plugin.fail("Supports", grpc.StatusCode.INVALID_ARGUMENT, "missing resource")
        with pytest.raises(grpc.RpcError) as exc:
            client.Supports(req, timeout=2)
        assert exc.value.code() == grpc.StatusCode.INVALID_ARGUMENT
        plugin.reset()
        assert not client.Supports(req, timeout=2).supported
    with pytest.raises(ValueError):
        client.Supports(req, timeout=2)


def test_capability_table_covers_every_rpc():
    no_capability = {
        "CostSourceService": {"GetPluginInfo", "Name", "Supports"},
        "ObservabilityService": {"GetMetrics", "GetServiceLevelIndicators", "HealthCheck"},
        "PluginRegistryService": {
            "CheckPluginHealth",
            "DiscoverPlugins",
            "GetPluginManifest",
            "InstallPlugin",
            "ListInstalledPlugins",
            "RemovePlugin",
            "UpdatePlugin",
            "ValidatePlugin",
        },
    }
    assert set(METHODS) - set(CAPABILITIES) == set().union(*no_capability.values())
    for service, names in no_capability.items():
        assert {METHODS[name].containing_service.name for name in names} == {service}
    assert set(CAPABILITIES.values()) <= set(enums.PluginCapability.values())


def test_all_rpcs():
    with loopback(MockPlugin()) as client:
        for method in SERVICE.methods:
            response = getattr(client, method.name)(GetMessageClass(method.input_type)(), timeout=2)
            assert response.DESCRIPTOR == method.output_type


def test_mock_serves_every_service():
    mock = MockPlugin()
    for name, service in SERVICES.items():
        method = service.methods[0]
        with loopback(mock, service=name) as client:
            reply = getattr(client, method.name)(GetMessageClass(method.input_type)(), timeout=2)
        assert reply.DESCRIPTOR == method.output_type
        assert getattr(mock, method.name).call_count == 1


def test_generated_imports():
    for path in (ROOT / "src/finfocus/v1").glob("*_pb2*.py"):
        importlib.import_module("finfocus.v1." + path.stem)


def test_example():
    with subprocess.Popen(
        [sys.executable, str(ROOT / "examples/plugin.py")], stdout=subprocess.PIPE, text=True
    ) as proc:
        try:
            assert select.select([proc.stdout], [], [], 10)[0], "startup timed out"
            line = proc.stdout.readline().strip()
            assert line.startswith("PORT=")
            with grpc.insecure_channel("127.0.0.1:" + line[5:]) as channel:
                status = health_pb2_grpc.HealthStub(channel)
                for service in ("", SERVICE.full_name):
                    assert (
                        status.Check(
                            health_pb2.HealthCheckRequest(service=service), timeout=2
                        ).status
                        == health_pb2.HealthCheckResponse.SERVING
                    )
                client = rpc.CostSourceServiceStub(channel)
                assert not client.Supports(pb.SupportsRequest(), timeout=2).supported
            proc.terminate()
            assert proc.wait(timeout=6) == 0
            assert proc.stdout.read() == ""
        finally:
            if proc.poll() is None:
                proc.kill()


def test_shared_rules():
    for case in CASES:
        msg = ParseDict(case["input"], getattr(pb, case["type"])())
        if "field" in case:
            with pytest.raises(v.ValidationError, match=case["field"].split(".")[-1]):
                v.validate(msg)
        else:
            v.validate(msg)
    with pytest.raises(v.ValidationError, match="original request"):
        v.validate(response("Allocate"))
    with pytest.raises(TypeError):
        v.validate(response("Allocate"), request=request("Parse"))
    assert Builder(pb.GetProjectedCostResponse, cost_per_month=1).build().cost_per_month == 1
    assert impact_metric(pb.METRIC_KIND_ENERGY_CONSUMPTION, 1).unit == "kWh"


def test_binary_conformance():
    report = conformance(command=[sys.executable, str(ROOT / "examples/plugin.py")])
    assert report["summary"]["failed"] == 0 and report["summary"]["passed"] > 0


def test_all_generated_services_are_registered():
    from importlib import import_module

    generated = set()
    for path in (ROOT / "src/finfocus/v1").glob("*_pb2.py"):
        generated.update(import_module("finfocus.v1." + path.stem).DESCRIPTOR.services_by_name)
    assert generated == set(SERVICES)


_STRICT_PLUGIN = """
import grpc

from finfocus.plugin import Plugin, estimate_cost, plugin_info, projected_cost, serve
from finfocus.v1 import costsource_pb2 as pb


class Strict(Plugin):
    def _custom_only(self, resource, context):
        if resource.provider != "custom":
            context.abort(grpc.StatusCode.NOT_FOUND, "only custom resources are priced")

    def Supports(self, request, context):
        return pb.SupportsResponse(supported=request.resource.provider == "custom")

    def GetProjectedCost(self, request, context):
        self._custom_only(request.resource, context)
        return projected_cost(72, unit_price=0.1)

    def GetPricingSpec(self, request, context):
        self._custom_only(request.resource, context)
        spec = pb.PricingSpec(
            provider="custom",
            resource_type=request.resource.resource_type,
            billing_mode="per_hour",
            rate_per_unit=0.1,
            currency="USD",
            unit="hour",
        )
        return pb.GetPricingSpecResponse(spec=spec)

    def EstimateCost(self, request, context):
        return estimate_cost(72)


serve(Strict(plugin_info("strict", "1.0.0", providers=["custom"])))
"""


def test_conformance_sample_resource(tmp_path):
    script = tmp_path / "strict.py"
    script.write_text(_STRICT_PLUGIN)
    command = [sys.executable, str(script)]
    assert conformance(command=command)["summary"]["failed"] > 0
    sample = resource("custom", "instance", sku="standard", region="region-1")
    assert conformance(command=command, sample_resource=sample)["summary"]["failed"] == 0
    with pytest.raises(TypeError):
        conformance(command=command, sample_resource={"provider": "custom"})


def test_checked_parse_uses_advertised_limits():
    from finfocus.plugin.validation import checked
    from finfocus.v1 import parse_pb2

    info = plugin_info("parser", "1.0.0")
    info.metadata.update(
        parse_formats="fixture", parse_input_modes="content", parse_max_input_bytes="1024"
    )

    class Parser(Plugin):
        @checked
        def Parse(self, request, context):
            return parse_pb2.ParseResponse()

    valid = parse_pb2.ParseRequest(format="fixture")
    valid.files.files.add(path="input.fixture", content=b"abc")
    with loopback(Parser(info), service="CostParseService") as client:
        client.Parse(valid, timeout=5)
        with pytest.raises(grpc.RpcError) as err:
            client.Parse(parse_pb2.ParseRequest(format="other", files=valid.files), timeout=5)
    assert err.value.code() == grpc.StatusCode.INVALID_ARGUMENT


def test_parse_conflicting_inputs_are_cleared_at_decoding():
    from finfocus.v1 import parse_pb2

    seen = []

    class Parser(Plugin):
        def Parse(self, request, context):
            seen.append(request.WhichOneof("input"))
            return parse_pb2.ParseResponse()

    files = parse_pb2.ParseRequest(format="fixture")
    files.files.files.add(path="input.fixture", content=b"abc")
    root = parse_pb2.ParseRequest(root_path="root").SerializeToString()
    with (
        running(Parser(plugin_info("parser", "1.0.0")), grace=0) as port,
        grpc.insecure_channel(f"127.0.0.1:{port}") as channel,
    ):
        call = channel.unary_unary(
            "/finfocus.v1.CostParseService/Parse",
            response_deserializer=parse_pb2.ParseResponse.FromString,
        )
        call(files.SerializeToString() + root, timeout=5)
        call(root + files.SerializeToString(), timeout=5)
        call(files.SerializeToString(), timeout=5)
    assert seen == [None, None, "files"]
