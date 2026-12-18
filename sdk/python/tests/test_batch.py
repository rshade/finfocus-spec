import grpc

from finfocus.plugin import Plugin, estimate_cost, plugin_info, resource
from finfocus.plugin.fallback import TypeRegistry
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
