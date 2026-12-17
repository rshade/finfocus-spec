# Usage Source Service

`UsageSourceService` (`proto/finfocus/v1/usage.proto`) is the contract for **usage sources**:
plugins that report CPU, memory, GPU and token usage. A usage source
is backed by the Kubernetes API, Prometheus, Datadog, or a similar system, and it carries no prices.

This page is the canonical reference for what a `GetStats` response means. The proto comments
summarize it, and the SDK helpers enforce it.

## How It Fits Together

```text
host ──GetStats──▶ usage source          rows (per workload / per node) + priceable resources
host ──cost RPCs─▶ cost-source plugins   prices for each priceable resource
host              joins rows to prices on the node name, then allocates cost (#506)
```

- **Usage sources** answer "how much of each node does each workload use?"
- **Cost sources** answer "what does each node cost?" through the existing `CostSourceService`
  RPCs, using the `ResourceDescriptor`s that the usage source returned in `priceable`.
- **Allocation**, meaning the split of node cost across workloads plus idle and cluster overhead,
  is a separate host-side step tracked in #506. Usage sources never do cost math.

## Request

| Field | Meaning |
| ----- | ------- |
| `scope` | Source-defined scope, such as a cluster ID or kubeconfig context. Empty means the source's default. |
| `start`, `end` | Historical window. Leave both unset for run-rate. Setting exactly one is `INVALID_ARGUMENT`, and so is `start` after `end`. |
| `selector` | Workload filter; every entry must match. |
| `metrics` | Metric names to return. Empty means the source's defaults. Unknown names are ignored and reported in `warnings`. |

**Selector.** `namespace` is a reserved key that restricts workloads to that namespace. Every other
key is an exact-match label filter. A label literally named `namespace` therefore cannot be
selected. A selector that matches nothing is not an error; the response simply has no rows.

## Modes

| Mode | When | Amount means | Units |
| ---- | ---- | ------------ | ----- |
| `STATS_MODE_RUN_RATE` | `start` and `end` unset | Point-in-time per-hour rate | `core`, `GiB`, `gpu`, `tokens` |
| `STATS_MODE_HISTORICAL` | Both set | Window total over `[start, end]` | `core-hours`, `GiB-hours`, `gpu-hours`, `tokens` |

The response `mode` is the mode actually served and is never `STATS_MODE_UNSPECIFIED`. In
historical mode **every** amount is integrated, including node CPU, memory and GPU capacity.
A node that ran for half the window reports half its full-window capacity in resource-hours.
A source that only supports run-rate returns `INVALID_ARGUMENT` for a historical window.

## Rows

Each `UsageRow` is one measurement for one subject: `subject` (string map), `metric`, `amount`,
`unit`.

### Subject Keys

| Key | Go constant | Meaning |
| --- | ----------- | ------- |
| `kind` | `SubjectKind` | **Required.** `workload` or `node` |
| `cluster` | `SubjectCluster` | Cluster the row belongs to |
| `namespace` | `SubjectNamespace` | Workload namespace |
| `controller_kind` | `SubjectControllerKind` | Owning controller kind, such as `Deployment` |
| `controller` | `SubjectController` | Owning controller name |
| `pod` | `SubjectPod` | Pod name |
| `node` | `SubjectNode` | Node name; **required** on `kind=node` rows and the join key to priceable nodes |
| `label.<key>` | `SubjectLabelPrefix` | Workload label, such as `label.app.kubernetes.io/name` |

Any other key is invalid. The key `label.` with nothing after the prefix is also invalid.

### Kinds

| Kind | Go constant | Use |
| ---- | ----------- | --- |
| `workload` | `KindWorkload` | A workload's requests or usage |
| `node` | `KindNode` | A node's allocatable capacity |
| `__idle__` | `KindIdle` | Allocator output only (#506). **Invalid in usage rows.** |
| `__cluster__` | `KindCluster` | Allocator output only (#506). **Invalid in usage rows.** |

### Metrics

| Metric | Go constant | Row kind | Notes |
| ------ | ----------- | -------- | ----- |
| `cpu_request` | `MetricCPURequest` | workload | Requested CPU |
| `mem_request` | `MetricMemRequest` | workload | Requested memory |
| `cpu_usage` | `MetricCPUUsage` | workload | Consumed CPU; optional, needs a metrics backend |
| `mem_usage` | `MetricMemUsage` | workload | Consumed memory; optional |
| `cpu_allocatable` | `MetricCPUAllocatable` | node | Allocatable CPU |
| `mem_allocatable` | `MetricMemAllocatable` | node | Allocatable memory |
| `gpu_request` | `MetricGPURequest` | workload | Requested GPU capacity |
| `gpu_usage` | `MetricGPUUsage` | workload | Consumed GPU capacity |
| `gpu_allocatable` | `MetricGPUAllocatable` | node | GPU capacity available to workloads |
| `tokens_input` | `MetricTokensInput` | workload | Input tokens |
| `tokens_output` | `MetricTokensOutput` | workload | Output tokens |
| `tokens_cached` | `MetricTokensCached` | workload | Cached tokens |

Custom names such as `gpu_memory_used` and `gen_ai.vendor.calls` are allowed. A source must supply
a nonblank metric and unit. The validator leaves pairings open for extensions. Hosts ignore
measurements they do not understand. Unknown requested metrics still require a warning.

### Units

| Unit | Go constant | Mode |
| ---- | ----------- | ---- |
| `core` | `UnitCore` | Run-rate CPU |
| `GiB` | `UnitGiB` | Run-rate memory |
| `core-hours` | `UnitCoreHours` | Historical CPU |
| `GiB-hours` | `UnitGiBHours` | Historical memory |
| `gpu` | `UnitGPU` | Run-rate GPU |
| `gpu-hours` | `UnitGPUHours` | Historical GPU |
| `tokens` | `UnitTokens` | Tokens per hour in run-rate mode or total tokens in a historical window |

TypeScript mirrors every constant in `@rshade/finfocus-client` (`SUBJECT_*`, `KIND_*`, `METRIC_*`,
`UNIT_*`).

### Amounts and Duplicates

Amounts are finite and non-negative; `0` is valid. A (subject, metric) pair appears **at most
once** per response. A pod with several containers is reported as one row per metric, so the
source aggregates per-container data before responding.

## Inference attribution

Report fractional GPU shares directly. A workload using half an H100 for two hours reports
`gpu_usage` of 0.5 `gpu` at run rate or 1 `gpu-hours` over that window. A partition such as
an A100 MIG instance can use a fractional share when the source knows its capacity.
Report cached tokens separately and check the source's overlap with input tokens before summing.

Use these literal top-level keys in `ResourceDescriptor.attributes`. The first two follow
OpenTelemetry GenAI naming. Dots are part of the key, so use the SDK readers below.

```json
{
  "gen_ai.request.model": "example-model",
  "gen_ai.system": "local",
  "gpu_type": "H100",
  "gpu_count": 0.5
}
```

Go callers use `mapping.ExtractInferenceAttributes(resource.GetAttributes())` from
`sdk/go/pluginsdk/mapping`. TypeScript callers use `extractInferenceAttributes(resource.attributes)`.
The model, system and GPU type are strings. A finite non-negative numeric count may be zero.
Missing or invalid counts yield `HasGPUCount == false` in Go and `undefined` in TypeScript.

Keep usage price-free. The SDK never converts tokens to money. For unowned API billing spend use
the [FOCUS Cost and Usage fields](focus-columns.md) `principal_id`, `credential_id` and
`requester_details` (#724). Preview SKU Price AI properties remain separate (#723).

## Priceable Resources

`priceable` lists the resources the host should price, as ordinary `ResourceDescriptor`s. Every
entry has a non-empty `id`.

- **Nodes** carry `tags.kind = "node"`, `id` equal to the node's `node` subject value,
  `tags.provider_id`, and `tags.capacity_type` (`spot` or `on-demand`), plus the usual `provider`,
  `resource_type`, `sku`, and `region`.
- **Control planes** carry `tags.kind = "cluster"`. No `node` subject match is required.

### AWS Node

```json
{
  "id": "ip-10-0-1-5.ec2.internal",
  "provider": "aws",
  "resource_type": "aws:ec2/instance:Instance",
  "sku": "m5.large",
  "region": "us-east-1",
  "tags": {
    "kind": "node",
    "provider_id": "aws:///us-east-1a/i-0a1b2c3d4e5f60001",
    "capacity_type": "on-demand"
  }
}
```

### Azure Node

```json
{
  "id": "aks-nodepool1-12345678-vmss000000",
  "provider": "azure",
  "resource_type": "azure-native:compute:VirtualMachineScaleSetVM",
  "sku": "Standard_D4s_v5",
  "region": "eastus",
  "tags": {
    "kind": "node",
    "provider_id": "azure:///subscriptions/<sub>/resourceGroups/<rg>/providers/Microsoft.Compute/virtualMachineScaleSets/aks-nodepool1-12345678-vmss/virtualMachines/0",
    "capacity_type": "spot"
  }
}
```

### GCP Node

```json
{
  "id": "gke-prod-default-pool-1a2b3c4d-x9yz",
  "provider": "gcp",
  "resource_type": "gcp:compute/instance:Instance",
  "sku": "e2-standard-4",
  "region": "us-central1",
  "tags": {
    "kind": "node",
    "provider_id": "gce://my-project/us-central1-a/gke-prod-default-pool-1a2b3c4d-x9yz",
    "capacity_type": "on-demand"
  }
}
```

### EKS Control Plane

```json
{
  "id": "prod-cluster",
  "provider": "aws",
  "resource_type": "aws:eks/cluster:Cluster",
  "region": "us-east-1",
  "tags": { "kind": "cluster" }
}
```

### Unpriceable Nodes

Some nodes cannot be priced as instances, for example EKS Fargate nodes or nodes from an unknown
provider. Report their `cpu_allocatable`/`mem_allocatable` rows and **omit** a priceable entry. The
host can still see the capacity, and the validator accepts node rows without a matching priceable
entry. The reverse is invalid: a priceable node whose `id` matches no row's `node` value.

## Warnings

`warnings` holds human-readable, non-fatal notes, for example `unknown metric "gpu_seconds"
ignored` or `mem_usage unavailable: metrics-server not installed`. A warning never replaces an
error: if the source cannot answer, it returns a status code.

## Errors

| Code | When |
| ---- | ---- |
| `INVALID_ARGUMENT` | Only one of `start`/`end` is set, `start` is after `end`, or the source cannot serve the requested mode |
| `PERMISSION_DENIED` | Credentials lack a permission; the message names the verb and resource, such as `cannot list pods` |
| `UNAUTHENTICATED` | No usable credentials |

`pluginsdk.Serve` delivers the same code and message over gRPC and Connect. Connect clients do not
receive `Unknown` for these errors.

## Capabilities

A plugin that implements `pluginsdk.UsageSourceProvider` has `PLUGIN_CAPABILITY_USAGE_STATS` (14)
inferred, and legacy hosts see `supports_usage_stats=true`. Inference also always reports the four
pricing capabilities implied by the `Plugin` interface, so:

- A **usage-only** plugin must declare
  `WithCapabilities(PLUGIN_CAPABILITY_USAGE_STATS)` explicitly. **Hosts can tell a usage-only plugin
  apart from a pricing plugin only when its capabilities are explicit.**
- `Serve` logs one warning at startup for a usage source that has no explicit capabilities and does
  not implement `PluginInfoProvider`.
- A plugin that really does both pricing and usage can rely on inference.

## Transport Notes

In gRPC mode, `ServeConfig.UnaryInterceptors` and the SDK tracing interceptor wrap `GetStats`, as
they wrap the cost RPCs. In Connect mode (`Web.Enabled`), neither applies, exactly as for
`CostSourceService`. The Connect-mode `grpc.health.v1.Health/Check` reports
`finfocus.v1.UsageSourceService` as `SERVING` only when the plugin implements `GetStats`.

## Self-Checks for Authors

The `sdk/go/testing` package ([README](../sdk/go/testing/README.md)) provides:

- `ValidateGetStatsRequest`: request rules. Call it first in `GetStats` and map failures to
  `codes.InvalidArgument`.
- `ValidateStatsResponse`: response rules V1–V10, returning the first violation.
- `UsageSourceHarness`: serves your `GetStats` over an in-memory connection for tests.
- `RunUsageSourceConformance`: runs the usage scenarios over that harness and over Connect.
  Run-rate must validate. A historical window may validate as historical or return
  `InvalidArgument`. A one-sided or inverted window must return `InvalidArgument`. A selector
  still has to be a valid run-rate; the runner does not judge which rows were kept. An unknown
  metric must be a valid run-rate, carry a non-empty warning, and be absent from the rows. A
  warning does not make a returned unknown metric valid.

See [sdk/go/pluginsdk/README.md](../sdk/go/pluginsdk/README.md#usage-only-plugins) for a complete
usage-only plugin.
