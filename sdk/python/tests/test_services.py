import hashlib
import json
import subprocess
import sys
from pathlib import Path
from types import MappingProxyType

import grpc
import pytest
from google.protobuf.json_format import ParseDict

from finfocus.plugin import Client, Plugin, _rules, domain, metadata, plugin_info
from finfocus.plugin.builders import FocusRecordBuilder, recommendation, request, response
from finfocus.plugin.server import running
from finfocus.plugin.services import CAPABILITIES
from finfocus.plugin.validation import ValidationError, focus_errors
from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import enums_pb2 as enums
from finfocus.v1 import focus_pb2

ROOT = Path(__file__).resolve().parents[1]


def test_optional_providers_and_metadata():
    class Events:
        def ListCostEvents(self, req, context):
            assert metadata.credentials(context) == {"token": "demo"}
            assert metadata.trace_id(context) == "a" * 32
            return response("ListCostEvents", next_cursor="opaque")

    plugin = Plugin(plugin_info("events", "1.0.0"), services={"CostEventSourceService": Events()})
    with (
        running(plugin) as port,
        Client(f"127.0.0.1:{port}", credentials={"Token": "demo"}, trace_id="a" * 32) as client,
    ):
        assert list(client.get_plugin_info().capabilities) == [CAPABILITIES["ListCostEvents"]]
        assert client.list_cost_events().next_cursor == "opaque"
        with pytest.raises(grpc.RpcError) as exc:
            client.allocate()
        assert exc.value.code() == grpc.StatusCode.UNIMPLEMENTED


def test_domain():
    assert domain.currency("USD")["MinorUnits"] == 2
    assert domain.billing_modes() and domain.providers()
    assert len(domain.currencies()) > 100
    assert domain.apply_growth(100, enums.GROWTH_TYPE_LINEAR, 0.1, 2) == 120
    assert domain.recommendation_summary([], "monthly").DESCRIPTOR.name == "RecommendationSummary"
    with pytest.raises(ValueError):
        domain.validate_manifest({})
    with pytest.raises(ValueError):
        domain.validate_plugin_name("")
    assert "@context" in domain.jsonld(pb.Recommendation(id="demo"))
    assert len(list(domain.ndjson([pb.Recommendation(id="demo")]))) == 1


def test_cli_manifest_validates(tmp_path):
    path = tmp_path / "manifest.json"
    subprocess.run(
        [
            sys.executable,
            str(ROOT / "examples/plugin.py"),
            "manifest",
            "--author",
            "Example",
            "--description",
            "Example Python plugin",
            "--installation-method",
            "binary",
            "--output",
            str(path),
        ],
        check=True,
        timeout=10,
    )
    manifest = json.loads(path.read_text())
    domain.validate_manifest(manifest)
    domain.validate_manifest(MappingProxyType(manifest))


def test_growth_overflow_is_a_rule_error():
    assert domain.apply_growth(100, enums.GROWTH_TYPE_LINEAR, 0.1, 2) == 120
    pid = _rules._worker.pid
    with pytest.raises(ValueError, match="overflow"):
        domain.apply_growth(100, enums.GROWTH_TYPE_EXPONENTIAL, 0.1, 10000)
    assert domain.apply_growth(100, enums.GROWTH_TYPE_LINEAR, 0.1, 2) == 120
    assert _rules._worker.pid == pid


def test_jsonld_hashes_personal_and_requester_values():
    def digest(value):
        return "sha256:" + hashlib.sha256(value.encode()).hexdigest()

    note = "Ask alice@example.com"
    details = '[{"Type":"User","Name":"Alice","Email":"alice@example.com"}]'
    rec = pb.Recommendation(id="r1", description=note)
    cost = focus_pb2.FocusCostRecord(requester_details=details)

    def render(**options):
        rec_out, cost_out = (domain.jsonld(r, **options) for r in (rec, cost))
        lines = [json.loads(line) for line in domain.ndjson([rec, cost], **options)]
        assert lines == [rec_out, cost_out]
        return rec_out, cost_out

    rec_out, cost_out = render()
    assert rec_out["description"] == digest(note)
    assert cost_out["requesterDetailsHash"] == digest(details)
    assert "requesterDetails" not in cost_out
    assert "alice" not in json.dumps([rec_out, cost_out]).lower()

    rec_out, cost_out = render(raw_personal=True)
    assert rec_out["description"] == note
    assert cost_out["requesterDetailsHash"] == digest(details)
    assert "requesterDetails" not in cost_out

    rec_out, cost_out = render(raw_requester=True)
    assert rec_out["description"] == digest(note)
    assert cost_out["requesterDetails"] == details
    assert "requesterDetailsHash" not in cost_out


def test_domain_helpers():
    from google.protobuf.timestamp_pb2 import Timestamp

    from finfocus.v1.cost_event_pb2 import CostEvent
    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

    assert domain.monthly_hours(0) == 730
    assert domain.map_plan_change("terraform_plan", ["create"])
    assert domain.unpack_policy(domain.pack_policy(PolicyEvaluation())) == PolicyEvaluation()
    assert domain.advertises_resource(plugin_info("test", "1.0.0"), "custom", "vm")
    for method in [
        "GetBillingPeriods",
        "GetInvoiceDetails",
        "GetContractCommitments",
        "GetLicenseEntitlements",
    ]:
        req = request(method, page_size=1)
        first = domain.paginate(req, [{}, {}])
        assert first.total_count == 2 and first.next_page_token
        req.page_token = first.next_page_token
        assert not domain.paginate(req, [{}, {}]).next_page_token
    events = [
        CostEvent(
            id=str(i), occurred_at=Timestamp(seconds=i), type=1, title="example", source="demo"
        )
        for i in [1, 2]
    ]
    req = request("ListCostEvents", page_size=1)
    first = domain.paginate(req, events)
    assert first.next_cursor
    req.cursor = first.next_cursor
    assert domain.paginate(req, events).events[0].id != first.events[0].id


def test_multi_service_example():
    from runpy import run_path

    plugin = run_path(str(ROOT / "examples/multi_service.py"))["create_plugin"]()
    with running(plugin) as port, Client(f"127.0.0.1:{port}") as client:
        assert CAPABILITIES["GetStats"] in client.get_plugin_info().capabilities
        assert client.get_stats().rows[0].metric == "tokens_input"
        assert client.get_stats(request("GetStats", metrics=["unknown"])).warnings
        with pytest.raises(grpc.RpcError) as exc:
            client.get_stats(request("GetStats", start={}))
        assert exc.value.code() == grpc.StatusCode.INVALID_ARGUMENT
        assert client.get_projected_cost().cost_per_month == pytest.approx(146)


def test_focus_builder_and_jsonld():
    from google.protobuf.timestamp_pb2 import Timestamp

    period_start = Timestamp(seconds=1735689600)
    period_end = Timestamp(seconds=1738368000)
    record = FocusRecordBuilder(
        provider_name="Custom",
        billing_account_id="demo",
        billing_account_name="Demo",
        billing_currency="USD",
        billing_period_start=period_start,
        billing_period_end=period_end,
        charge_period_start=period_start,
        charge_period_end=period_end,
        charge_category=enums.FOCUS_CHARGE_CATEGORY_USAGE,
        charge_class=enums.FOCUS_CHARGE_CLASS_REGULAR,
        charge_description="Compute usage",
        service_category=enums.FOCUS_SERVICE_CATEGORY_COMPUTE,
        service_name="Compute",
        billed_cost=10,
        contracted_cost=10,
        consumed_quantity=1,
        consumed_unit="Hours",
    ).build()
    assert not focus_errors(record)
    assert "@context" in domain.jsonld(record)


def test_focus_rules():
    assert len(focus_errors(focus_pb2.FocusCostRecord())) > 1
    with pytest.raises(ValidationError):
        FocusRecordBuilder().set(billed_cost=0).build()


def test_recommendation_builder():
    fields = {
        "id": "r1",
        "category": pb.RECOMMENDATION_CATEGORY_COST,
        "action_type": pb.RECOMMENDATION_ACTION_TYPE_RIGHTSIZE,
        "resource": pb.ResourceRecommendationInfo(id="vm-1", provider="custom", resource_type="vm"),
        "impact": pb.RecommendationImpact(estimated_savings=10, currency="USD"),
    }
    assert recommendation(**fields).id == "r1"
    fields["impact"] = pb.RecommendationImpact(estimated_savings=-5, currency="USD")
    with pytest.raises(ValidationError, match="estimated_savings"):
        recommendation(**fields)


def test_limits():
    from finfocus.plugin.builders import parse_limits, scorer_limits

    assert scorer_limits(10, [1])["scorer_supported_signals"] == "risk"
    assert parse_limits(["terraform_plan"], ["files"], 100)["parse_max_input_bytes"] == "100"


def test_invoice_capability_needs_both_methods():
    class Partial(Plugin):
        def GetBillingPeriods(self, request, context):
            return response("GetBillingPeriods")

    class Both(Partial):
        def GetInvoiceDetails(self, request, context):
            return response("GetInvoiceDetails")

    info = plugin_info("test", "1.0.0")
    assert not Partial(info).GetPluginInfo(None, None).capabilities
    assert list(Both(info).GetPluginInfo(None, None).capabilities) == [
        enums.PLUGIN_CAPABILITY_INVOICE_DATA
    ]


def test_merge_support_lifecycle_reports_skipped():
    plugin = ParseDict({"product": "os", "phases": [{"phase": 2}]}, pb.SupportLifecycle())
    clean = ParseDict({"product": "os", "phases": [{"phase": 3}]}, pb.SupportLifecycle())
    merged, skipped = domain.merge_support_lifecycle(plugin, clean)
    assert not skipped
    assert [w.phase for w in merged.phases] == [2, 3]

    ambiguous = ParseDict(
        {"product": "os", "phases": [{"phase": 2}, {"phase": 2}]}, pb.SupportLifecycle()
    )
    _, skipped = domain.merge_support_lifecycle(plugin, ambiguous)
    assert skipped


def test_currency_list_matches_go():
    from finfocus._currencies import CURRENCIES

    assert CURRENCIES == {entry["Code"] for entry in domain.currencies()}


def test_ownership_validation():
    from finfocus.plugin.validation import validate

    query = request("ResolveOwnership", resources=[{"provider": "custom", "resource_type": "vm"}])
    validate(query)
    validate(response("ResolveOwnership", results=[{}]), request=query)
    with pytest.raises(ValidationError):
        validate(response("ResolveOwnership"), request=query)


def test_unit_metric_validation():
    from finfocus.plugin.validation import validate

    query = request(
        "GetUnitMetrics",
        start={"seconds": 1767225600},
        end={"seconds": 1767229200},
        selector={"service": "api"},
        metrics=["requests"],
    )
    validate(query)
    validate(
        response(
            "GetUnitMetrics",
            rows=[{"subject": {"service": "api"}, "metric": "requests", "amount": 10, "unit": "requests"}],
        )
    )
    with pytest.raises(ValidationError):
        validate(request("GetUnitMetrics", start={"seconds": 1767225600}, end={"seconds": 1767225600}))
    with pytest.raises(ValidationError):
        validate(response("GetUnitMetrics", rows=[{"metric": "requests", "amount": -1, "unit": "requests"}]))


def test_scoped_cost_echo():
    from finfocus.plugin.validation import validate

    fields = dict(scope={"provider": "custom", "workspace_id": "demo"}, start={}, end={"seconds": 10})
    query = request("GetScopedCost", **fields)
    validate(query)
    reply = response("GetScopedCost", **fields)
    validate(reply, request=query)
    reply.scope.workspace_id = "other"
    with pytest.raises(ValidationError):
        validate(reply, request=query)


def test_scoped_unit_economics():
    from finfocus.plugin.validation import validate
    from finfocus.v1.scoped_cost_pb2 import ScopedCostRow, SciMetric, UnitCost

    unit = dict(functional_unit="request", description="completed request")
    row = ScopedCostRow(
        scope={"provider": "custom", "workspace_id": "demo"},
        billing_currency="USD",
        provenance=pb.COST_PROVENANCE_BILLED,
        unit_costs=[UnitCost(value=0.42, currency="USD", **unit)],
        sci_metrics=[SciMetric(value=0, impact_unit="gCO2e", **unit)],
    )
    validate(row)
    row.unit_costs[0].currency = "EUR"
    with pytest.raises(ValidationError):
        validate(row)
