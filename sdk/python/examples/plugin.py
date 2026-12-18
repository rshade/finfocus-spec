"""Run with python examples/plugin.py after installing the wheel."""

import grpc

from finfocus.plugin import Plugin, actual_cost, estimate_cost, plugin_info, projected_cost, run
from finfocus.plugin.validation import validate_actual_request, validate_projected_response
from finfocus.v1 import costsource_pb2 as pb


class Example(Plugin):
    def Supports(self, request, context):
        return pb.SupportsResponse(supported=request.HasField("resource"))

    def GetProjectedCost(self, request, context):
        response = projected_cost(72, unit_price=0.1, cost_breakdown={"compute": 72})
        validate_projected_response(response)
        return response

    def GetActualCost(self, request, context):
        try:
            validate_actual_request(request)
        except ValueError as exc:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(exc))
        return actual_cost([])

    def GetPricingSpec(self, request, context):
        return pb.GetPricingSpecResponse(
            spec=pb.PricingSpec(
                provider=request.resource.provider,
                resource_type=request.resource.resource_type,
                billing_mode="per_hour",
                rate_per_unit=0.1,
                currency="USD",
                unit="hour",
            )
        )

    def EstimateCost(self, request, context):
        return estimate_cost(72)


if __name__ == "__main__":
    raise SystemExit(run(Example(plugin_info("python-example", "1.0.0", providers=["custom"]))))
