from datetime import timedelta

import grpc
import pytest

from finfocus.plugin import (
    Plugin,
    actual_cost,
    estimate_cost,
    plugin_info,
    projected_cost,
    resource,
)
from finfocus.plugin.fallback import TypeRegistry, batch
from finfocus.plugin.testing import loopback
from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import enums_pb2 as enums


def test_registry_and_batch():
    class PluginImpl(Plugin):
        def EstimateCost(self, req, context):
            if req.resource_type == "bad":
                context.abort(grpc.StatusCode.INVALID_ARGUMENT, "bad type")
            return estimate_cost(42)

    registry = TypeRegistry()
    registry.register(1, "vm", "custom:compute:Instance")
    plugin = PluginImpl(plugin_info("test", "1.0.0"), registry=registry)
    with loopback(plugin) as client:
        assert (
            client.ResolveResourceTypes(
                pb.ResolveResourceTypesRequest(source_format=1, source_types=["vm"]), timeout=2
            )
            .mappings["vm"]
            .supported
        )
        req = pb.BatchCostRequest(resources=[resource("custom", "bad"), resource("custom", "vm")])
        rows = client.BatchCost(req, timeout=2).results
        assert rows[0].error.code == 3
        assert rows[1].cost_data.estimate.cost_monthly == 42
        req.dry_run = True
        assert (
            client.BatchCost(req, timeout=2).results[0].cost_data.dry_run_result.configuration_valid
        )


class _Status(grpc.Status):
    def __init__(self, code, details):
        self.code, self.details, self.trailing_metadata = code, details, ()


def test_batch_row_errors_stay_in_their_row():
    class PluginImpl(Plugin):
        def EstimateCost(self, req, context):
            if req.resource_type == "bad":
                context.abort_with_status(_Status(grpc.StatusCode.INVALID_ARGUMENT, "bad type"))
            return estimate_cost(42)

        def GetActualCost(self, req, context):
            context.set_code(grpc.StatusCode.NOT_FOUND)
            context.set_details("no billing data")

    with loopback(PluginImpl(plugin_info("test", "1.0.0"))) as client:
        req = pb.BatchCostRequest(resources=[resource("custom", "bad"), resource("custom", "vm")])
        rows = client.BatchCost(req, timeout=2).results
        assert (rows[0].error.code, rows[0].error.message) == (3, "bad type")
        assert rows[1].cost_data.estimate.cost_monthly == 42
        req = pb.BatchCostRequest(
            resources=[resource("custom", "vm", id="vm-1")],
            query_type=enums.COST_QUERY_TYPE_ACTUAL,
            start={"seconds": 1},
            end={"seconds": 2},
        )
        row = client.BatchCost(req, timeout=2).results[0]
        assert (row.error.code, row.error.message) == (5, "no billing data")


def test_registry_advertises_resource_type_resolution():
    resolve = enums.PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES
    for registry, expected in ((None, False), (TypeRegistry(), True)):
        with loopback(Plugin(plugin_info("test", "1.0.0"), registry=registry)) as client:
            info = client.GetPluginInfo(pb.GetPluginInfoRequest(), timeout=2)
        assert (resolve in info.capabilities) is expected


def test_batch_dispatches_each_query_type():
    seen = {}

    class PluginImpl(Plugin):
        def GetProjectedCost(self, req, context):
            seen["projected"] = req.resource.resource_type
            return projected_cost(7)

        def GetActualCost(self, req, context):
            seen["actual"] = (req.resource_id, req.start.seconds, req.end.seconds)
            return actual_cost([pb.ActualCostResult(cost=3, source="billing")])

        def DryRun(self, req, context):
            seen["dry_run"] = req.resource.resource_type
            return pb.DryRunResponse(resource_type_supported=True)

    with loopback(PluginImpl(plugin_info("test", "1.0.0"))) as client:
        req = pb.BatchCostRequest(
            resources=[resource("custom", "vm", id="vm-1")],
            query_type=enums.COST_QUERY_TYPE_PROJECTED,
        )
        assert (
            client.BatchCost(req, timeout=2).results[0].cost_data.projected_cost.cost_per_month == 7
        )
        req.query_type = enums.COST_QUERY_TYPE_ACTUAL
        req.start.seconds, req.end.seconds = 1, 2
        actual = client.BatchCost(req, timeout=2).results[0].cost_data.actual_cost
        assert actual.results[0].cost == 3
        req.dry_run = True
        row = client.BatchCost(req, timeout=2).results[0]
        assert row.cost_data.dry_run_result.resource_type_supported
    assert seen == {"projected": "vm", "actual": ("vm-1", 1, 2), "dry_run": "vm"}


def test_batch_enforces_its_size_and_redacts_handler_errors():
    class PluginImpl(Plugin):
        def EstimateCost(self, req, context):
            raise RuntimeError("secret credential")

    with loopback(PluginImpl(plugin_info("test", "1.0.0"), max_batch_size=1)) as client:
        one = pb.BatchCostRequest(resources=[resource("custom", "vm")])
        row = client.BatchCost(one, timeout=2).results[0]
        assert (row.error.code, row.error.message) == (13, "cost handler failed")
        two = pb.BatchCostRequest(resources=[resource("custom", "vm"), resource("custom", "db")])
        with pytest.raises(grpc.RpcError) as err:
            client.BatchCost(two, timeout=2)
    assert err.value.code() == grpc.StatusCode.INVALID_ARGUMENT


def test_batch_stops_dispatching_after_cancellation():
    calls = []

    class Context:
        def is_active(self):
            return not calls

    class PluginImpl(Plugin):
        def EstimateCost(self, req, context):
            calls.append(req.resource_type)
            return estimate_cost(1)

    req = pb.BatchCostRequest(resources=[resource("custom", "a"), resource("custom", "b")])
    rows = batch(PluginImpl(plugin_info("test", "1.0.0")), req, Context()).results
    assert calls == ["a"]
    assert (rows[1].error.code, rows[1].error.message) == (
        grpc.StatusCode.CANCELLED.value[0],
        "request canceled",
    )


class _Active:
    def is_active(self):
        return True


def _struct(values):
    from google.protobuf.struct_pb2 import Struct

    parsed = Struct()
    parsed.update(values)
    return parsed


def test_actual_fallback_passes_a_resource_copy():
    """A plugin without its own batch handler receives each item's descriptor."""
    seen = []

    class PluginImpl(Plugin):
        def GetActualCost(self, req, context):
            snap = pb.GetActualCostRequest()
            snap.CopyFrom(req)
            seen.append(snap)
            if snap.HasField("resource"):
                req.resource.provider = "mutated"
                req.resource.tags["env"] = "changed"
                req.resource.attributes.fields["pulumi:cloudId"].string_value = "changed"
                nested = req.resource.attributes.fields["spec"].struct_value.fields["replicas"]
                nested.number_value = 9
            if req.tags:
                req.tags["env"] = "changed"
            return actual_cost([pb.ActualCostResult(cost=1, source="billing")])

    items = [
        resource(
            "custom",
            "vm",
            id="vm-1",
            arn="arn:vm-1",
            sku="small",
            region="lab-1",
            tags={"env": "prod", "name": "i-vm"},
            attributes=_struct({"pulumi:cloudId": "i-vm", "spec": {"replicas": 2}}),
        ),
        resource(
            "custom",
            "disk",
            arn="arn:disk-1",
            sku="small",
            region="lab-1",
            tags={"env": "prod", "name": "vol-1"},
            attributes=_struct({"pulumi:cloudId": "vol-1", "spec": {"replicas": 1}}),
        ),
    ]
    originals = []
    for item in items:
        copy = pb.ResourceDescriptor()
        copy.CopyFrom(item)
        originals.append(copy)
    req = pb.BatchCostRequest(
        resources=items,
        query_type=enums.COST_QUERY_TYPE_ACTUAL,
        start={"seconds": 1},
        end={"seconds": 2},
    )
    rows = batch(PluginImpl(plugin_info("test", "1.0.0")), req, _Active()).results

    assert len(seen) == len(originals)
    for snap, original, row, live in zip(seen, originals, rows, req.resources, strict=True):
        want_id = original.id or original.arn or original.resource_type or "unknown-resource"
        assert (snap.resource_id, snap.arn, dict(snap.tags)) == (
            want_id,
            original.arn,
            dict(original.tags),
        )
        assert snap.HasField("resource")
        assert snap.resource == original
        assert live == original
        assert row.resource == original


def test_registry_resolution_and_inference():
    registry = TypeRegistry(ttl=timedelta(minutes=5))
    registry.register(
        1, "vm", "custom:compute:Instance", property_mappings={"size": "instanceType"}
    )
    registry.register(0, "vm", "custom:compute:Unspecified")
    found = registry.resolve(
        pb.ResolveResourceTypesRequest(source_format=1, source_types=["vm", "x"])
    )
    assert list(found.mappings) == ["vm"]
    assert found.mappings["vm"].property_mappings == {"size": "instanceType"}
    assert found.HasField("expires_at")
    unspecified = pb.ResolveResourceTypesRequest(source_format=0, source_types=["vm"])
    assert registry.resolve(unspecified) == pb.ResolveResourceTypesResponse()

    resolver = enums.PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES
    info = plugin_info("test", "1.0.0")
    assert resolver in Plugin(info, registry=registry).GetPluginInfo(None, None).capabilities
    assert resolver not in Plugin(info).GetPluginInfo(None, None).capabilities
    assert (
        not Plugin(info, registry=registry, capabilities=[]).GetPluginInfo(None, None).capabilities
    )


def test_batch_actual_cost_carries_split_charge():
    share = pb.ActualCostResult(
        source="custom",
        cost=10,
        timestamp={"seconds": 0},
        split_charge={
            "charge_id": "support-1",
            "charge_cost": 100,
            "charge_start": {"seconds": 0},
            "charge_end": {"seconds": 10 * 86400},
            "method": "even-by-day",
        },
    )

    class PluginImpl(Plugin):
        def GetActualCost(self, req, context):
            return actual_cost([share])

    with loopback(PluginImpl(plugin_info("test", "1.0.0"))) as client:
        req = pb.BatchCostRequest(
            resources=[resource("custom", "vm")],
            query_type=enums.COST_QUERY_TYPE_ACTUAL,
            start={"seconds": 0},
            end={"seconds": 86400},
        )
        row = client.BatchCost(req, timeout=2).results[0]
    assert list(row.cost_data.actual_cost.results) == [share]


def test_batch_actual_cost_carries_billed_coverage():
    coverage = pb.BilledCoverage(
        start={"seconds": 0}, end={"seconds": 86400}, settled_before={"seconds": 0}
    )

    class PluginImpl(Plugin):
        def GetActualCost(self, req, context):
            return actual_cost(
                [], billed_coverage=None if req.resource.resource_type == "disk" else coverage
            )

    with loopback(PluginImpl(plugin_info("test", "1.0.0"))) as client:
        req = pb.BatchCostRequest(
            resources=[resource("custom", "vm"), resource("custom", "disk")],
            query_type=enums.COST_QUERY_TYPE_ACTUAL,
            start={"seconds": 0},
            end={"seconds": 86400},
        )
        vm, disk = (row.cost_data.actual_cost for row in client.BatchCost(req, timeout=2).results)
    assert vm.billed_coverage == coverage
    assert not disk.HasField("billed_coverage")
