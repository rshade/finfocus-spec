"""An inference endpoint priced per million input tokens with a usage source."""

import grpc

from finfocus.plugin import Plugin, estimate_cost, plugin_info, projected_cost, run
from finfocus.plugin.validation import checked
from finfocus.v1 import costsource_pb2 as cost
from finfocus.v1 import usage_pb2 as usage

TOKENS_PER_HOUR = 100_000
USD_PER_TOKEN = 2 / 1_000_000
MONTHLY = 730 * TOKENS_PER_HOUR * USD_PER_TOKEN


class TokenMeter:
    @checked
    def GetStats(self, request, context):
        if request.HasField("start"):
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "historical usage unavailable")
        result = usage.GetStatsResponse(mode=usage.STATS_MODE_RUN_RATE)
        for metric in set(request.metrics) - {"tokens_input"}:
            result.warnings.append(f"unknown metric {metric}")
        if request.metrics and "tokens_input" not in request.metrics:
            return result
        if request.scope not in ("", "demo") or any(
            key != "namespace" or value != "inference" for key, value in request.selector.items()
        ):
            return result
        result.rows.add(
            subject={"kind": "workload", "cluster": "demo", "namespace": "inference"},
            metric="tokens_input",
            unit="tokens",
            amount=TOKENS_PER_HOUR,
        )
        return result


class Inference(Plugin):
    def Supports(self, request, context):
        res = request.resource
        return cost.SupportsResponse(
            supported=res.provider == "demo" and res.resource_type == "inference"
        )

    def GetProjectedCost(self, request, context):
        return projected_cost(
            MONTHLY, unit_price=USD_PER_TOKEN, cost_breakdown={"input_tokens": MONTHLY}
        )

    def EstimateCost(self, request, context):
        return estimate_cost(MONTHLY)


def create_plugin():
    return Inference(
        plugin_info("inference", "1.0.0", providers=["demo"]),
        services={"UsageSourceService": TokenMeter()},
    )


if __name__ == "__main__":
    raise SystemExit(run(create_plugin()))
