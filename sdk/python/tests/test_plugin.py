import importlib
import json
import re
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
from finfocus.plugin.services import CAPABILITIES, SERVICES
from finfocus.plugin.testing import MockPlugin, conformance, loopback
from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import costsource_pb2_grpc as rpc
from finfocus.v1 import enums_pb2 as enums

ROOT = Path(__file__).resolve().parents[1]


CASES = json.loads((ROOT / "tests/cases.json").read_text())
VALIDATORS = {
    ("GetProjectedCostRequest", False): v.validate_projected_request,
    ("GetProjectedCostRequest", True): v.validate_projected_request_lenient,
    ("GetActualCostRequest", False): v.validate_actual_request,
    ("GetProjectedCostResponse", False): v.validate_projected_response,
    ("GetActualCostResponse", False): v.validate_actual_response,
    ("EstimateCostResponse", False): v.validate_estimate_response,
}


def _rule(case):
    return case["type"], case.get("lenient", False)


def test_shared_cases_cover_every_validator():
    public = {getattr(v, name) for name in dir(v) if name.startswith("validate_")}
    public.remove(v.validate_actual_pages)  # takes a list of messages; tested below
    assert public == set(VALIDATORS.values())
    for rule in VALIDATORS:
        assert {"field" in case for case in CASES if _rule(case) == rule} == {True, False}, rule


@pytest.mark.parametrize("case", CASES)
def test_shared_cases(case):
    validate = VALIDATORS[_rule(case)]
    msg = ParseDict(case["input"], getattr(pb, case["type"])())
    if "field" in case:
        with pytest.raises(v.ValidationError) as exc:
            validate(msg)
        assert exc.value.field == case["field"]
    else:
        validate(msg)


def _covered_page(
    days, next_page_token="", settled=4, provenance=pb.COST_PROVENANCE_BILLED, total=0, cost=0
):
    def day(n):
        return {"seconds": 1772323200 + (n - 1) * 86400}  # 2026-03-01T00:00:00Z

    return pb.GetActualCostResponse(
        results=[
            {"source": "meter", "timestamp": day(n), "provenance": provenance, "cost": cost}
            for n in days
        ],
        next_page_token=next_page_token,
        total_count=total,
        billed_coverage={"start": day(1), "end": day(6), "settled_before": day(settled)},
    )


def test_actual_pages_accept_a_split_answer():
    v.validate_actual_pages([])
    v.validate_actual_pages([pb.GetActualCostResponse(next_page_token="n")])
    v.validate_actual_pages(
        [_covered_page([1], "a"), _covered_page([2], "b"), _covered_page([3, 4])]
    )


@pytest.mark.parametrize(
    ("pages", "field", "reason"),
    [
        ([_covered_page([1], "a"), _covered_page([3])], "billed_coverage", "2026-03-02"),
        ([_covered_page([1, 2, 3], "a")], "pages[0].next_page_token", "last page"),
        (
            [_covered_page([1, 2, 3], total=4)],
            "pages[0].total_count",
            "3 results but total_count is 4",
        ),
        ([_covered_page([1, 2, 3], total=2)], "pages[0].total_count", "3 results but"),
        (
            [_covered_page([1, 2, 3]), _covered_page([1, 2, 3])],
            "pages[0].next_page_token",
            "missing",
        ),
        (
            [_covered_page([1], "a"), _covered_page([1], "a"), _covered_page([2, 3])],
            "pages[1].next_page_token",
            "repeats",
        ),
        ([_covered_page([1, 2, 3], cost=float("nan"))], "pages[0].results[0].cost", "finite"),
        (
            [_covered_page([1], "a"), _covered_page([2, 3], settled=3)],
            "pages[1].billed_coverage",
            "differs",
        ),
        (
            [_covered_page([1], "a"), pb.GetActualCostResponse()],
            "pages[1].billed_coverage",
            "differs",
        ),
        (
            [
                _covered_page([1, 2, 3], "a"),
                _covered_page([2], provenance=pb.COST_PROVENANCE_ESTIMATED),
            ],
            "pages[1].results[0]",
            "estimated",
        ),
        ([pb.GetActualCostResponse(results=[{"cost": 1}])], "pages[0].results[0].source", ""),
    ],
)
def test_actual_pages_reject_a_broken_answer(pages, field, reason):
    with pytest.raises(v.ValidationError) as exc:
        v.validate_actual_pages(pages)
    assert exc.value.field == field
    assert reason in exc.value.reason


@pytest.mark.parametrize("covered", [True, False])
def test_an_unsplit_charge_keeps_its_place_in_the_total(covered):
    answer = _covered_page([1, 2, 3], cost=12)
    if not covered:
        answer.ClearField("billed_coverage")
    fee = answer.results.add(source="custom", cost=100, provenance=pb.COST_PROVENANCE_BILLED)
    fee.timestamp.CopyFrom(answer.results[0].timestamp)
    fee.focus_record.charge_period_start.CopyFrom(answer.results[0].timestamp)
    fee.focus_record.charge_period_end.seconds = fee.timestamp.seconds + 3 * 86400
    v.validate_actual_response(answer)
    v.validate_actual_pages([answer])
    assert sum(row.cost for row in answer.results) == 136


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


def test_capabilities_come_from_method_options():
    assert CAPABILITIES == {
        "GetProjectedCost": enums.PLUGIN_CAPABILITY_PROJECTED_COSTS,
        "GetActualCost": enums.PLUGIN_CAPABILITY_ACTUAL_COSTS,
        "GetPricingSpec": enums.PLUGIN_CAPABILITY_PRICING_SPEC,
        "EstimateCost": enums.PLUGIN_CAPABILITY_ESTIMATE_COST,
        "GetRecommendations": enums.PLUGIN_CAPABILITY_RECOMMENDATIONS,
        "GetRecommendationHistory": enums.PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY,
        "DismissRecommendation": enums.PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS,
        "GetBudgets": enums.PLUGIN_CAPABILITY_BUDGETS,
        "DryRun": enums.PLUGIN_CAPABILITY_DRY_RUN,
        "BatchCost": enums.PLUGIN_CAPABILITY_BATCH_COST,
        "ResolveResourceTypes": enums.PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES,
        "GetCarbonEmissions": enums.PLUGIN_CAPABILITY_HISTORICAL_CARBON,
        "GetStats": enums.PLUGIN_CAPABILITY_USAGE_STATS,
        "Allocate": enums.PLUGIN_CAPABILITY_ALLOCATION,
        "GetContractCommitments": enums.PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS,
        "GetSkuPrices": enums.PLUGIN_CAPABILITY_SKU_PRICES,
        "GetInvoiceDetails": enums.PLUGIN_CAPABILITY_INVOICE_DATA,
        "GetBillingPeriods": enums.PLUGIN_CAPABILITY_INVOICE_DATA,
        "ScoreRecommendations": enums.PLUGIN_CAPABILITY_RECOMMENDATION_SCORING,
        "Parse": enums.PLUGIN_CAPABILITY_COST_PARSE,
        "GetSupportLifecycles": enums.PLUGIN_CAPABILITY_LIFECYCLE_SOURCE,
        "GetLicenseEntitlements": enums.PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS,
        "GetVulnerabilities": enums.PLUGIN_CAPABILITY_VULNERABILITY_SOURCE,
        "EvaluatePolicies": enums.PLUGIN_CAPABILITY_POLICY_SOURCE,
        "ResolveOwnership": enums.PLUGIN_CAPABILITY_OWNERSHIP_SOURCE,
        "GetUnitMetrics": enums.PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE,
        "GetScopedCost": enums.PLUGIN_CAPABILITY_SCOPED_COST_SOURCE,
        "ListCostEvents": enums.PLUGIN_CAPABILITY_COST_EVENT_SOURCE,
    }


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
        lenient = case.get("lenient", False)
        if "field" in case:
            with pytest.raises(v.ValidationError, match=re.escape(case["field"].split(".")[-1])):
                v.validate(msg, lenient=lenient)
        else:
            v.validate(msg, lenient=lenient)
    with pytest.raises(v.ValidationError, match="no lenient Go validator"):
        v.validate(request("Supports"), lenient=True)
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


@pytest.mark.parametrize(
    ("fmt", "content", "code", "detail"),
    [
        ("other", b"abc", grpc.StatusCode.FAILED_PRECONDITION, b"UNSUPPORTED_FORMAT"),
        ("fixture", b"x" * 1025, grpc.StatusCode.RESOURCE_EXHAUSTED, None),
    ],
)
def test_checked_parse_refuses_with_go_status(fmt, content, code, detail):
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
        refused = parse_pb2.ParseRequest(format=fmt)
        refused.files.files.add(path="input.fixture", content=content)
        with pytest.raises(grpc.RpcError) as err:
            client.Parse(refused, timeout=5)
    assert err.value.code() == code
    assert err.value.details().startswith(("invalid parse request", "input bytes exceed"))
    trailer = dict(err.value.trailing_metadata())
    assert detail is None or detail in trailer["grpc-status-details-bin"]


_SLOW_PLUGIN = """
import os
import sys

with open(sys.argv[1], "w") as pid_file:
    pid_file.write(str(os.getpid()))

import time

from finfocus.plugin import Plugin, plugin_info, serve
from finfocus.v1 import costsource_pb2 as pb


class Slow(Plugin):
    def Name(self, request, context):
        time.sleep(60)
        return pb.NameResponse(name="slow")


serve(Slow(plugin_info("slow", "1.0.0")))
"""


def _running(pid):
    try:
        stat = Path(f"/proc/{pid}/stat").read_text()
    except FileNotFoundError:
        return False
    return stat.rsplit(")", 1)[1].split()[0] != "Z"


@pytest.mark.skipif(sys.platform != "linux", reason="reads /proc")
def test_conformance_timeout_stops_wrapped_plugin(tmp_path):
    script = tmp_path / "slow.py"
    script.write_text(_SLOW_PLUGIN)
    pid_file = tmp_path / "pid"
    # A launcher that does not exec leaves the plugin outside parent-death signals.
    launcher = ["sh", "-c", '"$0" "$1" "$2"; :', sys.executable, str(script), str(pid_file)]
    with pytest.raises(subprocess.TimeoutExpired):
        conformance(command=launcher, timeout=3)
    assert not _running(int(pid_file.read_text()))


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
