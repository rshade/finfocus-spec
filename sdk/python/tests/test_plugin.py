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
from finfocus.plugin.server import _CAPABILITIES, SERVICE
from finfocus.plugin.services import SERVICES
from finfocus.plugin.testing import MockPlugin, conformance, loopback
from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import costsource_pb2_grpc as rpc
from finfocus.v1 import enums_pb2 as enums

ROOT = Path(__file__).resolve().parents[1]


@pytest.mark.parametrize("case", json.loads((ROOT / "tests/cases.json").read_text()))
def test_shared_cases(case):
    validate = {
        "GetProjectedCostRequest": v.validate_projected_request,
        "GetActualCostRequest": v.validate_actual_request,
        "GetProjectedCostResponse": v.validate_projected_response,
        "GetActualCostResponse": v.validate_actual_response,
        "EstimateCostResponse": v.validate_estimate_response,
    }[case["type"]]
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

    info = plugin_info("sample", "1.0.0")
    for plugin, expected in [
        (Sample(info), [enums.PLUGIN_CAPABILITY_ACTUAL_COSTS]),
        (Sample(info, capabilities=[]), []),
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


def test_all_rpcs():
    assert set(SERVICE.methods_by_name) == set(_CAPABILITIES) | {
        "Name",
        "GetPluginInfo",
        "Supports",
    }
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
    cases = json.loads((ROOT / "tests/cases.json").read_text())
    for case in cases:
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
