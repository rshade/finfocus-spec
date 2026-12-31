# FinFocus TypeScript SDK

Official TypeScript/JavaScript client library for FinFocus cost source plugins. Provides type-safe
Connect RPC clients for browser and Node.js environments with comprehensive builder patterns and
error handling.

## Features

- **Type-Safe RPC Clients** - Full TypeScript support with generated types from protobuf definitions
- **Universal Runtime** - Works in browsers, Node.js, AWS Lambda, and edge environments
- **Builder Patterns** - Fluent APIs for constructing complex requests
- **Automatic Pagination** - AsyncIterator support for large result sets
- **Comprehensive Error Handling** - Validation errors and Connect RPC error handling
- **Framework Integration** - Ready-to-use adapters for Express, Fastify, and NestJS
- **Usage Sources** - `UsageSourceClient` for CPU, memory, GPU and token usage (`UsageSourceService.GetStats`)
- **Allocators** - `AllocatorClient` for splitting priced nodes across workloads (`AllocatorService.Allocate`)
- **Supplemental Datasets** - `SupplementalDatasetClient` for FOCUS contract commitments
- **Policy Source** - `PolicySourceClient` for rule outcomes per resource
- **Cost Event Source** - `CostEventSourceClient` for cursor-polled normalized cost events (`listCostEvents`, `costEvents`)
- **Source Services** - `SupportLifecycleSourceClient`, `LicenseEntitlementSourceClient`, and
  `VulnerabilitySourceClient` for price-free lifecycle, entitlement, and vulnerability sources
  (`SupplementalDatasetService.GetContractCommitments`)

## Packages

This SDK is organized as a monorepo with three packages:

- **[@rshade/finfocus-client](./packages/client)** - Core client SDK (browser + Node.js)
- **[finfocus-middleware](./packages/middleware)** - Node.js HTTP transport and REST gateway
- **[finfocus-framework-plugins](./packages/framework-plugins)** - Express, Fastify, NestJS adapters

Only `@rshade/finfocus-client` is published. `finfocus-middleware` and `finfocus-framework-plugins`
are built and tested in this workspace but not yet released, so use them from a checkout of this repository.

## Installation

### Core Client (Browser & Node.js)

```bash
npm install @rshade/finfocus-client
```

### Node.js Middleware (Server-Side)

For server-side Node.js environments, the middleware package provides the Node.js HTTP transport (unpublished; see
[Packages](#packages)):

```bash
npm install @rshade/finfocus-client finfocus-middleware
```

### Framework Plugins (Optional)

For Express, Fastify, or NestJS integration (unpublished; see [Packages](#packages)). The frameworks are optional
peer dependencies, so install the one you use alongside the adapters:

```bash
npm install @rshade/finfocus-client finfocus-framework-plugins express
```

## Quick Start

### Browser Usage

```typescript
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { actualCostIterator, CostSourceClient, create } from "@rshade/finfocus-client";
import { GetActualCostRequestSchema } from "@rshade/finfocus-client";

// Create client with default browser transport
const client = new CostSourceClient({
  baseUrl: "https://plugin.example.com"
});

// Wrap in async function for CommonJS compatibility
(async () => {
  // Get plugin name
  const nameResp = await client.name();
  console.log(`Plugin: ${nameResp.name}`);

  // Fetch actual costs for January 2024, following every page
  const request = create(GetActualCostRequestSchema, {
    resourceId: "i-1234567890abcdef0",
    start: timestampFromDate(new Date("2024-01-01T00:00:00Z")),
    end: timestampFromDate(new Date("2024-02-01T00:00:00Z"))
  });

  let total = 0;
  for await (const result of actualCostIterator(client, request)) {
    total += result.cost;
  }
  console.log(`Total cost: ${total}`);
})();
```

**Note**: The example above uses top-level `await` inside an async IIFE for CommonJS compatibility.
If you're using ESM (`"type": "module"` in `package.json`), you can use top-level `await` directly.

### Node.js Server Usage

For server-side Node.js environments (Express, Lambda, etc.), use the Node.js HTTP transport:

```typescript
import { CostSourceClient } from "@rshade/finfocus-client";
import { createNodeTransport } from "finfocus-middleware";

const transport = createNodeTransport({
  baseUrl: "https://plugin.example.com",
  timeout: 30000 // 30 second deadline; elapsed calls reject with Code.DeadlineExceeded
});

const client = new CostSourceClient({ baseUrl: "https://plugin.example.com", transport });
```

**Why use Node transport?**

- Supports HTTP/1.1 (default) and HTTP/2
- Uses Node's `http`/`https` modules instead of the browser `fetch` API
- Applies a per-call deadline via `timeout`
- Accepts Node request options, such as a keep-alive `agent`

## Core API

### CostSourceClient

The main client for interacting with FinFocus cost source plugins:

```typescript
import {
  CostSourceClient,
  create,
  GetProjectedCostRequestSchema,
  ResourceDescriptorBuilder,
  SupportsRequestSchema,
  ValidationError,
} from "@rshade/finfocus-client";

const client = new CostSourceClient({
  baseUrl: "https://plugin.example.com"
});

// Get plugin info
const info = await client.getPluginInfo();
console.log(`Plugin: ${info.name} v${info.version}`);
console.log(`Providers: ${info.providers.join(", ")}`);

const resource = new ResourceDescriptorBuilder()
  .withProvider("aws")
  .withResourceType("aws:ec2/instance:Instance")
  .withSku("t3.medium")
  .withRegion("us-east-1")
  .build();

// Check resource support
const supports = await client.supports(create(SupportsRequestSchema, { resource }));
console.log(`Supported: ${supports.supported}`);

// Get projected costs
const projectedReq = create(GetProjectedCostRequestSchema, { resource });

try {
  const projected = await client.getProjectedCost(projectedReq);
  console.log(`Projected monthly cost: ${projected.costPerMonth} ${projected.currency}`);
} catch (error) {
  if (error instanceof ValidationError) {
    console.error(`Validation error: ${error.message} (field: ${error.field})`);
  } else {
    throw error;
  }
}
```

To ask about the one capability you are about to call, set `capability` on the request. An unset capability
(`PluginCapability.UNSPECIFIED`) means any capability. A plugin can then report actual cost for a resource it
cannot price, and a plugin built before the field existed ignores it and answers for any capability:

```typescript
import {
  CostSourceClient,
  create,
  PluginCapability,
  SupportsRequestSchema,
} from "@rshade/finfocus-client";

const client = new CostSourceClient({ baseUrl: "https://plugin.example.com" });

const projected = await client.supports(create(SupportsRequestSchema, {
  resource: { provider: "custom", resourceType: "custom:compute:Instance" },
  capability: PluginCapability.PROJECTED_COSTS,
}));
if (!projected.supported) {
  console.log(`Projected cost not available: ${projected.reason}`);
}
```

### Supported Resources

A plugin may list, per cloud, the resource types it prices in `GetPluginInfoResponse.supportedResources`,
and optionally the regions and billing modes it prices them in.
`advertisesResource(info, provider, resourceType, region, billingMode)` gives the Go SDK's answer:
`false` when the plugin lists that cloud and the type misses, or a non-empty region or billing-mode
list excludes the value passed in. An empty `region` or `billingMode` does not exclude the plugin.
`advertisesResourceType(info, provider, resourceType)` is the type-only answer and ignores both
dimensions. Otherwise call `supports`, whose answer is final. `matchResourceTypePattern(pattern, resourceType)`
is the type matcher: `*` matches any run including `/` and `:`, `?` matches one character. Regions and
billing modes match exactly.

```typescript
import {
  advertisesResourceType,
  CostSourceClient,
  create,
  SupportsRequestSchema,
  type ResourceDescriptor,
} from "@rshade/finfocus-client";

async function pluginPrices(client: CostSourceClient, resource: ResourceDescriptor): Promise<boolean> {
  const info = await client.getPluginInfo();
  if (!advertisesResourceType(info, resource.provider, resource.resourceType)) {
    return false; // The plugin lists this cloud and no entry matches: skip it.
  }
  const answer = await client.supports(create(SupportsRequestSchema, { resource }));
  return answer.supported; // Supports decides.
}
```

### Actual Cost Provenance

Skip rows where `isImpactOnly(result)` is true when totaling money. Use
`impactMetricProvenance(metric)` to read an observation’s origin, defaulting to UNSPECIFIED.
See [impact-only results](../../docs/impact-only.md) for comparison rules.

Each `ActualCostResult` can say who produced its cost: `CostProvenance.BILLED` (read from the provider's
billing data) or `CostProvenance.ESTIMATED` (computed by the plugin). Rank results for one resource as
billed, then unspecified, then estimated, with plugin priority breaking ties; an estimate lets the host
keep asking later plugins. `actualCostProvenance(result)` gives the Go SDK's answer: `undefined` and
values this client does not know read as `UNSPECIFIED`, with one `console.warn` per unknown value (up to
64). `isValidCostProvenance(p)` is the predicate.

```typescript
import { actualCostProvenance, CostProvenance, type ActualCostResult } from "@rshade/finfocus-client";

function provenanceRank(result: ActualCostResult): number {
  switch (actualCostProvenance(result)) {
    case CostProvenance.BILLED:
      return 0;
    case CostProvenance.ESTIMATED:
      return 2;
    default:
      return 1;
  }
}
```

### Billed Coverage

`GetActualCostResponse.billedCoverage` says which UTC days an answer's billing data covers and which have
finished posting, so a host can keep a bill after the provider drops it. The
[plugin developer guide](../../PLUGIN_DEVELOPER_GUIDE.md) lists the rules.

- `keepableBilledDays(pages)` returns each settled day with its billed results. Pass every page, in order:
  a lost page can go unnoticed when the plugin sets no `totalCount`. It returns no days when the plugin sets no
  coverage
- `shouldReplaceActualCost(stored, incoming)` decides whether a new amount replaces a stored one. Only a bill
  replaces a bill
- `validateBilledCoverage(response)` checks one response, and `validateBilledCoveragePages(pages)` checks a
  whole answer

The validators and `keepableBilledDays` throw a `ValidationError` whose `field` names the problem.
`keepableBilledDays` also throws when a billed result covers more than its UTC day (`code` is
`billed_result_not_daily`) or a [split charge](#split-charges) is wrong. Such an answer is still valid, so keep
counting its costs.
`actualCostIterator` yields results, not responses, so fetch the pages yourself:

```typescript
import {
  keepableBilledDays,
  type BilledDay,
  type CostSourceClient,
  type GetActualCostRequest,
  type GetActualCostResponse,
} from "@rshade/finfocus-client";

async function billedDays(client: CostSourceClient, request: GetActualCostRequest): Promise<BilledDay[]> {
  const pages: GetActualCostResponse[] = [];
  const seen = new Set<string>();
  let pageToken = "";
  do {
    seen.add(pageToken);
    const page = await client.getActualCost({ ...request, pageToken });
    pages.push(page);
    pageToken = page.nextPageToken;
    if (pageToken && seen.has(pageToken)) {
      throw new Error("the plugin repeated a page token");
    }
  } while (pageToken);
  return keepableBilledDays(pages);
}
```

### Split Charges

A result with a `splitCharge` is one share of a larger charge, such as one day of a monthly support fee. The
[plugin developer guide](../../PLUGIN_DEVELOPER_GUIDE.md) lists the rules. Add `cost` to totals, as for any result, and
never `chargeCost`. To separate shares from direct charges, when all results are in one currency:

```typescript
import type { GetActualCostResponse } from "@rshade/finfocus-client";

function directAndShared(response: GetActualCostResponse) {
  let direct = 0;
  const shared = new Map<string, number>();
  for (const { cost, splitCharge } of response.results) {
    if (splitCharge) {
      shared.set(splitCharge.chargeId, (shared.get(splitCharge.chargeId) ?? 0) + cost);
    } else {
      direct += cost;
    }
  }
  return { direct, shared };
}
```

- `validateSplitCharges(results)` checks the shares of one answer
- `validateCompleteSplitCharges(results)` also checks that they total the full charge, so pass it every share

Both throw a `ValidationError` whose `code` is `invalid_split_charge`, `split_charge_mismatch`,
`split_charge_exceeded`, or `split_charge_incomplete`. Use them in tests, and don't discard an answer that fails.

### UsageSourceClient

Calls plugins that serve `UsageSourceService`, which reports CPU, memory, GPU and token
usage plus the priceable resources (nodes, control planes) that the workloads run on. See
[docs/usage-source.md](../../docs/usage-source.md) for the row and subject semantics.
Use `METRIC_GPU_USAGE` with `UNIT_GPU` or `UNIT_GPU_HOURS`, and `METRIC_TOKENS_INPUT` with `UNIT_TOKENS`.
`isValidUsageMeasurement(row)` checks the metric, amount and unit.
`extractInferenceAttributes(resource.attributes)` reads model, system, GPU type and count.

```typescript
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import {
  UsageSourceClient,
  GetStatsRequestSchema,
  StatsMode,
  SUBJECT_KIND,
  SUBJECT_NAMESPACE,
  KIND_WORKLOAD,
  METRIC_CPU_REQUEST,
} from "@rshade/finfocus-client";

const usage = new UsageSourceClient({ baseUrl: "https://usage-plugin.example.com" });

try {
  const resp = await usage.getStats(
    create(GetStatsRequestSchema, { scope: "prod-cluster", selector: { namespace: "payments" } }),
  );
  if (resp.mode === StatsMode.RUN_RATE) {
    for (const row of resp.rows) {
      if (row.subject[SUBJECT_KIND] === KIND_WORKLOAD && row.metric === METRIC_CPU_REQUEST) {
        console.log(`${row.subject[SUBJECT_NAMESPACE]}: ${row.amount} ${row.unit}`);
      }
    }
  }
  console.log(`Priceable nodes: ${resp.priceable.map((r) => r.id).join(", ")}`);
} catch (error) {
  if (error instanceof ConnectError && error.code === Code.PermissionDenied) {
    console.error(`Usage source lacks permissions: ${error.rawMessage}`);
  } else {
    throw error;
  }
}
```

Errors arrive as `ConnectError` with the code the source returned. The client does no request
validation. The `SUBJECT_*`, `KIND_*`, `METRIC_*`, and `UNIT_*` constants mirror the Go SDK.

### AllocatorClient

Calls plugins that serve `AllocatorService`, which divides priced nodes and control planes across
workloads and returns workload, idle, and cluster rows. See
[docs/allocator.md](../../docs/allocator.md) for the invariants and policy rules.
Use `isValidAllocationCost(row)` to check a populated `costComponents` map against its row total
and any CPU and memory mirrors. Empty maps retain the legacy rules. Check response totals separately.
Rows can also carry optional FOCUS 1.3 provenance (`allocatedMethodId`, `allocatedMethodDetails`,
`allocatedResourceId`); see [Row provenance](../../docs/allocator.md#row-provenance).

```typescript
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import {
  AllocatorClient,
  AllocateRequestSchema,
  UsageSourceClient,
  GetStatsRequestSchema,
  SUBJECT_KIND,
  SUBJECT_NODE,
  KIND_IDLE,
} from "@rshade/finfocus-client";

const usage = new UsageSourceClient({ baseUrl: "https://usage-plugin.example.com" });
const allocator = new AllocatorClient({ baseUrl: "https://allocator-plugin.example.com" });

try {
  const stats = await usage.getStats(create(GetStatsRequestSchema, { scope: "prod-cluster" }));
  const resp = await allocator.allocate(
    create(AllocateRequestSchema, {
      usage: stats.rows,
      priced: [{ resource: { id: "ip-10-0-1-5", tags: { kind: "node" } }, cost: 0.096, currency: "USD", priced: true }],
      policyJson: new TextEncoder().encode('{"node_split":{"cpu_weight":0.6}}'),
    }),
  );
  for (const row of resp.rows) {
    if (row.subject[SUBJECT_KIND] === KIND_IDLE) {
      console.log(`idle on ${row.subject[SUBJECT_NODE]}: ${row.totalCost} ${row.currency}`);
    }
  }
  console.log(`policy ${new TextDecoder().decode(resp.effectivePolicyJson)} (${resp.policyDigest})`);
} catch (error) {
  if (error instanceof ConnectError && error.code === Code.InvalidArgument) {
    console.error(`Allocator rejected the request or policy: ${error.rawMessage}`);
  } else {
    throw error;
  }
}
```

Errors arrive as `ConnectError` with the code the allocator returned; a bad policy is
`Code.InvalidArgument` naming the field's path. The client does not validate requests or check
conservation.

### RecommendationScorerClient

Calls plugins that serve `RecommendationScorerService` and advertise
`PluginCapability.RECOMMENDATION_SCORING`. See
[docs/recommendation-scoring.md](../../docs/recommendation-scoring.md) for signals and trust rules.
Scores are ranking signals and never approval to act.

```typescript
import { create } from "@bufbuild/protobuf";
import {
  CostSourceClient,
  RecommendationScorerClient,
  ScoreRecommendationsRequestSchema,
  ScoreSignal,
} from "@rshade/finfocus-client";

const costSource = new CostSourceClient({ baseUrl: "https://plugin.example.com" });
const { recommendations } = await costSource.getRecommendations();

const scorer = new RecommendationScorerClient({ baseUrl: "https://scorer-plugin.example.com" });
const resp = await scorer.scoreRecommendations(
  create(ScoreRecommendationsRequestSchema, {
    recommendations,
    signals: [ScoreSignal.RISK],
  }),
);
resp.results.forEach((result, i) => {
  if (result.result.case === "scores") {
    console.log(recommendations[i].id, result.result.value.risk);
  }
});
```

Results are index-aligned with the request. Errors arrive as `ConnectError` with the scorer's code.
The client does not validate requests or responses.

`packPolicyEvaluation` and `unpackPolicyEvaluation` move a `PolicyEvaluation` through
`ResourceRecommendationInfo.policyEvaluation`. The field is an `Any` limited to
`type.googleapis.com/finfocus.v1.PolicyEvaluation`, because the evaluation message cannot move into
`costsource.proto` without a buf FILE break. `packedPolicyEvaluationError` reports a wrong type or an
evaluation that fails the outcome rules, and does not quote rule ids. Proto3 JSON needs the packed
type registered: the default `CostSourceClient` and `RecommendationScorerClient` transports and
`RESTGateway` use `finfocusJsonRegistry`. A JSON transport you build yourself needs
`jsonOptions: { registry: finfocusJsonRegistry }`; the binary format needs nothing. `scorerCacheHintSeconds` reads
`ScorerInfo.validFor`: `undefined` when unset, `0` for a zero duration, and seconds otherwise.
`PluginCapability.RECOMMENDATION_HISTORY` (25) is how a host discovers `GetRecommendationHistory`.
The Go SDK infers it from `RecommendationHistorySupport` when `SupportsRecommendationHistory`
returns true. `WithCapabilities` replaces that inference.

### SupplementalDatasetClient

Calls plugins that serve `SupplementalDatasetService` and advertise
`PluginCapability.CONTRACT_COMMITMENTS`. See
[docs/supplemental-datasets.md](../../docs/supplemental-datasets.md) for window matching and
pagination.

```typescript
import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import {
  GetContractCommitmentsRequestSchema,
  SupplementalDatasetClient,
} from "@rshade/finfocus-client";

const client = new SupplementalDatasetClient({ baseUrl: "https://billing-plugin.example.com" });

// One page
const page = await client.getContractCommitments(
  create(GetContractCommitmentsRequestSchema, { pageSize: 100 }),
);

// Every commitment active in June 2025, across all pages
const request = create(GetContractCommitmentsRequestSchema, {
  start: timestampFromDate(new Date("2025-06-01T00:00:00Z")),
  end: timestampFromDate(new Date("2025-07-01T00:00:00Z")),
});
for await (const commitment of client.contractCommitments(request)) {
  console.log(commitment.contractCommitmentId, commitment.contractCommitmentCost);
}
```

`contractCommitments`, `billingPeriods`, and `invoiceDetails` clone the request. A missing or zero
page size becomes 50, and a negative page size is sent unchanged. The iterator throws after 10
consecutive empty pages that still carry a token, and when a non-empty page token repeats. Errors
arrive as `ConnectError` with the plugin's code.

### Support Lifecycle, License, and Vulnerability Source Clients

`SupportLifecycleSourceClient` calls `getSupportLifecycles`, `LicenseEntitlementSourceClient` calls
`getLicenseEntitlements` and offers a `licenseEntitlements` iterator, and `VulnerabilitySourceClient` calls
`getVulnerabilities`. Each takes the same `baseUrl` or transport config as the other clients. A source answers
one result per item, in order: a result holds the record, a per-item error, or neither, which means unknown.

Lifecycle helpers in `utils/support-lifecycle` (`supportPhaseAt`, `nextSupportTransition`, `timeToEndOfLife`,
and `supportPhaseMismatch`) return `undefined` for unknown and take a `Date`. `SupportLifecycleBuilder` builds a
lifecycle and clones its input. In a vulnerability summary, an unset count is unknown and a set zero is none
known, so read presence rather than a default.

Use `const { lifecycle, warns } = mergeSupportLifecycle(plugin, source)` to fill missing dates by phase
and occurrence. The result keeps plugin prices and drops source prices. Check `warns` for ambiguous
window counts or a merge rejected for invalid ordering. Both inputs stay unchanged.

### Policy Source Client

`PolicySourceClient` calls `evaluatePolicies` with up to 100 resources. The source answers one result per
resource, in order: an evaluation of the plugin's rules, a per-resource error, or neither, which means
unknown and is not a pass. See [docs/policy-source.md](../../docs/policy-source.md).

### Cost Event Source Client

`CostEventSourceClient` calls `listCostEvents` for one chronologically ordered page and provides the
`costEvents(request)` async generator to walk all pages via `nextCursor` (defaulting missing/zero `pageSize`
to 50, rejecting repeated cursors and 10 consecutive empty cursor-bearing pages), plus `compareCostEvents`
for canonical `(occurredAt ASC, id ASC)` ordering. See
[docs/cost-event-source.md](../../docs/cost-event-source.md).

### Pagination

Iterate through large result sets using the async iterator pattern:

```typescript
import {
  CostSourceClient,
  create,
  GetRecommendationsRequestSchema,
  RecommendationPriority,
  recommendationsIterator,
} from "@rshade/finfocus-client";

const client = new CostSourceClient({ baseUrl: "https://plugin.example.com" });

const request = create(GetRecommendationsRequestSchema, {
  filter: {
    priority: RecommendationPriority.HIGH
  },
  pageSize: 100 // Optional: defaults to server-defined page size
});

// Automatically handles pagination across all pages
for await (const rec of recommendationsIterator(client, request)) {
  console.log(`${rec.id}: ${rec.description}`);
  console.log(`Estimated savings: ${rec.impact?.estimatedSavings ?? 0} ${rec.impact?.currency ?? ""}`);
}
```

**Resume pagination** from a specific page token:

```typescript
import {
  CostSourceClient,
  create,
  GetRecommendationsRequestSchema,
  recommendationsIterator,
} from "@rshade/finfocus-client";

// pageToken is the nextPageToken of an earlier response
async function resume(client: CostSourceClient, pageToken: string) {
  const resumeRequest = create(GetRecommendationsRequestSchema, {
    filter: { /* same filters as the first request */ },
    pageToken
  });

  // Continue iterating from that point
  for await (const rec of recommendationsIterator(client, resumeRequest)) {
    console.log(rec.description);
  }
}
```

**Actual cost results** page the same way with `actualCostIterator`. It clones the request, so every
field (including `billingAccountId` and `resource`) reaches every page. It sets `pageSize` to 50 when
the request leaves it at zero or below, because a request with neither a page size nor a token asks
older plugins for all results at once. It throws after 10 consecutive empty pages that still carry a
token:

```typescript
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { actualCostIterator, CostSourceClient, create, GetActualCostRequestSchema } from "@rshade/finfocus-client";

async function monthlyCost(client: CostSourceClient): Promise<number> {
  const request = create(GetActualCostRequestSchema, {
    resourceId: "i-1234567890abcdef0",
    start: timestampFromDate(new Date("2024-01-01T00:00:00Z")),
    end: timestampFromDate(new Date("2024-02-01T00:00:00Z")),
  });

  let total = 0;
  for await (const result of actualCostIterator(client, request)) {
    total += result.cost;
  }
  return total;
}
```

**When to use pagination:**

- Fetching large recommendation lists (100+ items)
- Processing results incrementally (streaming)
- Implementing infinite scroll or load-more UIs
- Resuming interrupted queries

### Builder Patterns

Construct complex requests using fluent builder APIs:

#### ResourceDescriptorBuilder

```typescript
import { ResourceDescriptorBuilder } from "@rshade/finfocus-client";

const resource = new ResourceDescriptorBuilder()
  .withProvider("aws")
  .withResourceType("aws:ec2/instance:Instance")
  .withSku("t3.medium")
  .withRegion("us-east-1")
  .withTags({ Environment: "production", Team: "platform" })
  .withAttributes({
    instanceType: "t3.medium",
    availabilityZone: "us-east-1a",
    rootBlockDevice: { volumeSize: 100 },
  })
  .build();
```

`withAttributes` sets the resource's declared properties as a nested object (`ResourceDescriptor.attributes`).
Hosts redact secrets and credential-like keys first, and the encoded size must stay at or under 65536 bytes.
Keep sending `tags`: plugins prefer `attributes` and fall back to `tags` when it is absent.

#### RecommendationFilterBuilder

```typescript
import {
  RecommendationCategory,
  RecommendationFilterBuilder,
  RecommendationPriority,
} from "@rshade/finfocus-client";

const filter = new RecommendationFilterBuilder()
  .withPriority(RecommendationPriority.HIGH)
  .withCategory(RecommendationCategory.COST)
  .withTags({ Environment: "production" })
  .withMinConfidenceScore(0.8)
  .build();
```

#### FocusRecordBuilder

```typescript
import { FocusRecordBuilder } from "@rshade/finfocus-client";

// FOCUS billing periods are half-open: [start, end).
const record = new FocusRecordBuilder()
  .withResourceId("i-1234567890abcdef0")
  .withBillingPeriod(new Date("2024-01-01T00:00:00Z"), new Date("2024-02-01T00:00:00Z"))
  .withBilledCost(150.25, "USD")
  .withInvoiceDetailId("INV-2024-01-L3")
  .build();
```

FOCUS 1.5 columns have their own setters. `withAllocatedServiceName`, `withPrincipalId`, and
`withCredentialId` reject empty strings. `withRequesterDetails` rejects text that is not a JSON array
and never quotes it in the error; the full schema check runs in the Go validator. Requester details
can identify a person, so do not log them. An allocated service name is valid only on a record that
also sets `allocatedMethodId`, which this builder has no setter for, so the example leaves it out.

```typescript
const attributed = new FocusRecordBuilder()
  .withPrincipalId("user-0001")
  .withRequesterDetails('[{"key":"Principal","value":{"Type":"User"}}]')
  .build();
```

## Error Handling

### Comprehensive Error Handling Pattern

The SDK provides two types of errors to handle:

```typescript
import {
  CostSourceClient,
  create,
  DismissalReason,
  DismissRecommendationRequestSchema,
  ValidationError,
} from "@rshade/finfocus-client";
import { ConnectError, Code } from "@connectrpc/connect";

const client = new CostSourceClient({
  baseUrl: "https://plugin.example.com"
});

try {
  await client.dismissRecommendation(create(DismissRecommendationRequestSchema, {
    recommendationId: "rec-123",
    reason: DismissalReason.ALREADY_IMPLEMENTED
  }));
} catch (error) {
  if (error instanceof ValidationError) {
    // Client-side validation failure (before request is sent)
    console.error("Validation error:", error.message);
    console.error("Field:", error.field);
    console.error("Code:", error.code);
  } else if (error instanceof ConnectError) {
    // Server or transport error (from Connect RPC)
    switch (error.code) {
      case Code.InvalidArgument:
        console.error("Server validation error:", error.message);
        break;
      case Code.NotFound:
        console.error("Resource not found:", error.message);
        break;
      case Code.DeadlineExceeded:
        console.error("Request timeout");
        break;
      case Code.Unauthenticated:
        console.error("Authentication required");
        break;
      case Code.PermissionDenied:
        console.error("Permission denied");
        break;
      case Code.Unavailable:
        console.error("Service unavailable - retry later");
        break;
      default:
        console.error(`RPC error [${error.code}]: ${error.message}`);
    }

    // Access error metadata
    if (error.metadata) {
      console.error("Error metadata:", error.metadata);
    }
  } else {
    // Unknown error - re-throw
    throw error;
  }
}
```

### ValidationError

Client-side validation errors thrown **before** making the RPC call:

- `message` - Human-readable error description
- `field` - The field that failed validation (optional)
- `code` - Machine-readable error code (optional)

### ConnectError

Server-side errors from the Connect RPC protocol:

- `code` - gRPC status code (use `Code` enum for matching)
- `message` - Error message from the server
- `metadata` - Additional error context (headers)
- `rawMessage` - Original error message

**Common Connect error codes:**

- `InvalidArgument` - Server rejected request parameters
- `NotFound` - Requested resource doesn't exist
- `DeadlineExceeded` - Request timeout
- `Unauthenticated` - Authentication required
- `PermissionDenied` - Insufficient permissions
- `Unavailable` - Service temporarily unavailable (retry)
- `Internal` - Server internal error

## TypeScript Best Practices

### Type-Safe Enums

The SDK exports TypeScript enums for all protobuf enumerations, providing autocomplete and type safety:

```typescript
import {
  RecommendationPriority,
  RecommendationCategory,
  RecommendationActionType,
  RecommendationFilterBuilder,
  FocusServiceCategory,
  PluginCapability,
  type GetPluginInfoResponse
} from "@rshade/finfocus-client";

// Type-safe enum values with IDE autocomplete
const filter = new RecommendationFilterBuilder()
  .withPriority(RecommendationPriority.HIGH)  // Type-safe
  .withCategory(RecommendationCategory.COST)
  .withActionType(RecommendationActionType.RIGHTSIZE)
  .build();

// Service category classification
const category = FocusServiceCategory.COMPUTE;  // 1
const categoryName = FocusServiceCategory[category];  // "COMPUTE"

// Check plugin capabilities (info comes from client.getPluginInfo())
function hasRecommendations(info: GetPluginInfoResponse): boolean {
  return info.capabilities.includes(PluginCapability.RECOMMENDATIONS);
}
```

**Available enums:**

- `FocusServiceCategory` - COMPUTE, STORAGE, NETWORK, DATABASE, etc.
- `FocusChargeCategory` - USAGE, PURCHASE, CREDIT, TAX, REFUND, ADJUSTMENT
- `FocusPricingCategory` - STANDARD, COMMITTED, DYNAMIC, OTHER
- `FocusChargeClass` - REGULAR, CORRECTION
- `FocusChargeFrequency` - ONE_TIME, RECURRING, USAGE_BASED
- `RecommendationPriority` - CRITICAL, HIGH, MEDIUM, LOW
- `RecommendationCategory` - COST_OPTIMIZATION, PERFORMANCE, SECURITY, etc.
- `RecommendationActionType` - RESIZE, TERMINATE, MIGRATE, SCHEDULE, etc.
- `PluginCapability` - Feature flags for plugin capabilities
- `GrowthType` - NONE, LINEAR, EXPONENTIAL (for cost projections)
- `FieldSupportStatus` - SUPPORTED, UNSUPPORTED, CONDITIONAL, DYNAMIC

### Type Inference

Let TypeScript infer types from the `create` helper:

```typescript
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { create } from "@rshade/finfocus-client";
import { GetActualCostRequestSchema } from "@rshade/finfocus-client";

// Type is inferred as GetActualCostRequest
const request = create(GetActualCostRequestSchema, {
  resourceId: "i-1234567890abcdef0",
  start: timestampFromDate(new Date("2024-01-01T00:00:00Z")),
  end: timestampFromDate(new Date("2024-02-01T00:00:00Z"))
});
```

### Null Safety

Message fields and `optional` scalars are TypeScript optional properties; they are `undefined` when the
plugin did not set them:

```typescript
import { timestampDate } from "@bufbuild/protobuf/wkt";
import type { GetActualCostResponse } from "@rshade/finfocus-client";

function logResults(response: GetActualCostResponse) {
  for (const result of response.results) {
    // Check optional fields
    if (result.expiresAt !== undefined) {
      console.log(`Cache until: ${timestampDate(result.expiresAt).toISOString()}`);
    }

    // Use optional chaining
    console.log(`Billing account: ${result.focusRecord?.billingAccountId ?? "not supplied"}`);
  }
}
```

## Transport Configuration

### Browser Transport (Default)

The default transport uses `fetch` API and works in all modern browsers:

```typescript
import { CostSourceClient } from "@rshade/finfocus-client";

const client = new CostSourceClient({
  baseUrl: "https://plugin.example.com"
});
```

### Node.js Transport

For server-side Node.js environments, use the Node.js HTTP transport from `finfocus-middleware`:

```typescript
import { CostSourceClient } from "@rshade/finfocus-client";
import { createNodeTransport } from "finfocus-middleware";
import * as https from "https";

const transport = createNodeTransport({
  baseUrl: "https://plugin.example.com",
  timeout: 30000,  // 30 second deadline

  // HTTP/1.1 request options, e.g. a keep-alive agent for connection pooling
  nodeOptions: {
    agent: new https.Agent({ keepAlive: true, maxSockets: 50 })
  }
});

const client = new CostSourceClient({ baseUrl: "https://plugin.example.com", transport });
```

Set `httpVersion: "2"` to use HTTP/2 instead; `nodeOptions` applies to HTTP/1.1 only.

**Node transport features:**

- HTTP/1.1 (default) or HTTP/2
- Connection pooling and keep-alive through `nodeOptions.agent`
- Per-call deadline via `timeout`, surfaced as `Code.DeadlineExceeded`
- Works in AWS Lambda, Google Cloud Functions, etc.
- No dependency on browser `fetch` API

### Per-request credentials and trace ids

`createNodeTransport` installs a call-header interceptor after any interceptors you pass.
Inside `withCallHeaders`, that interceptor adds `x-finfocus-credential-<name>` and
`x-finfocus-trace-id` when those headers are not already set. It does not log the values.
String and JSON forms of a credential set only report how many entries are present.

```typescript
import { CostSourceClient } from "@rshade/finfocus-client";
import { createCredentials, createNodeTransport, withCallHeaders } from "finfocus-middleware";

const transport = createNodeTransport({ baseUrl: "http://127.0.0.1:8080" });
const client = new CostSourceClient({ baseUrl: "http://127.0.0.1:8080", transport });
const credentials = createCredentials({ token: "test-secret-value" });

await withCallHeaders(
  { credentials, traceId: "abcdef1234567890abcdef1234567890" },
  () => client.name(),
);
```

A name starts with a letter and contains only letters, digits, `_`, and `-`. Matching ignores
ASCII case. A value is non-empty and uses only bytes 0x20 through 0x7E. One set holds at most
16 entries, a name of 64 characters, a value of 4096 characters, and 16384 value characters in
total. An empty set is rejected. A present trace id is 32 lowercase hexadecimal characters and
is not all zeros. The empty id sends no trace header. Errors do not include the id or the secret.

A Fetch `Headers` object has already combined repeated names into one value, so a second
credential header is not a separate entry and a second trace id cannot be told from the first.
Node's `req.headers` joins a repeated name with `", "` and has the same limit. Pass a list of
raw `[name, value]` tuples, or Node's `headersDistinct`, to `readCallHeaders` when a repeated
credential must be rejected or the first trace value must win on its own. The first trace pair
wins even when that value is unusable; a later pair is not substituted.

`applyCallHeaders` refuses a credential value that Fetch would trim or collapse, and leaves
that header unset. `credentialHeaders` still returns the original value, including spaces.

### Custom Transport

Pass any Connect `Transport`. To add auth headers, logging, or retries, build one with interceptors:

```typescript
import type { Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { CostSourceClient } from "@rshade/finfocus-client";

// Adds an auth header to every call
const auth: Interceptor = (next) => async (req) => {
  req.header.set("authorization", "Bearer example-token");
  return next(req);
};

const customTransport = createConnectTransport({
  baseUrl: "https://plugin.example.com",
  interceptors: [auth]
});

const client = new CostSourceClient({ baseUrl: "https://plugin.example.com", transport: customTransport });
```

## Testing

### Unit Testing with Vitest

```typescript
import { describe, it, expect } from "vitest";
import { timestampDate, timestampFromDate } from "@bufbuild/protobuf/wkt";
import { CostSourceClient, ValidationError, create } from "@rshade/finfocus-client";
import { GetActualCostRequestSchema } from "@rshade/finfocus-client";

describe("CostSourceClient", () => {
  it("validates required fields", async () => {
    const client = new CostSourceClient({ baseUrl: "http://test" });

    // Missing required resourceId should throw ValidationError
    await expect(
      client.getActualCost({} as any)
    ).rejects.toThrow(ValidationError);
  });

  it("creates valid requests with create helper", () => {
    const start = new Date("2024-01-01T00:00:00Z");
    const request = create(GetActualCostRequestSchema, {
      resourceId: "i-1234567890abcdef0",
      start: timestampFromDate(start),
      end: timestampFromDate(new Date("2024-02-01T00:00:00Z"))
    });

    expect(request.resourceId).toBe("i-1234567890abcdef0");
    expect(request.start && timestampDate(request.start)).toEqual(start);
  });
});
```

### Mocking with MSW (Mock Service Worker)

```typescript
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { describe, it, expect, beforeAll, afterAll, afterEach } from "vitest";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { CostSourceClient, create, GetActualCostRequestSchema } from "@rshade/finfocus-client";

// Mock server
const server = setupServer(
  http.post("https://plugin.example.com/finfocus.v1.CostSourceService/GetActualCost", () => {
    return HttpResponse.json({
      results: [{ cost: 150.25, usageAmount: 1, usageUnit: "hour", source: "mock" }],
      totalCount: 1
    });
  })
);

beforeAll(() => server.listen());
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("CostSourceClient Integration", () => {
  it("fetches actual costs", async () => {
    const client = new CostSourceClient({
      baseUrl: "https://plugin.example.com"
    });

    const response = await client.getActualCost(create(GetActualCostRequestSchema, {
      resourceId: "i-1234567890abcdef0",
      start: timestampFromDate(new Date("2024-01-01T00:00:00Z")),
      end: timestampFromDate(new Date("2024-02-01T00:00:00Z"))
    }));

    expect(response.results[0]?.cost).toBe(150.25);
    expect(response.totalCount).toBe(1);
  });
});
```

### Testing Pagination

```typescript
import { describe, it, expect } from "vitest";
import { CostSourceClient, recommendationsIterator, create } from "@rshade/finfocus-client";
import { GetRecommendationsRequestSchema } from "@rshade/finfocus-client";

describe("Pagination", () => {
  it("iterates through all pages", async () => {
    const client = new CostSourceClient({ baseUrl: "http://test" });
    const request = create(GetRecommendationsRequestSchema, {});

    const recommendations = [];
    for await (const rec of recommendationsIterator(client, request)) {
      recommendations.push(rec);
    }

    expect(recommendations.length).toBeGreaterThan(0);
  });

  it("resumes from page token", async () => {
    const client = new CostSourceClient({ baseUrl: "http://test" });

    // Get first page
    const page1 = await client.getRecommendations();
    const token = page1.nextPageToken;

    // Resume from token
    const request = create(GetRecommendationsRequestSchema, {
      pageToken: token
    });

    const recommendations = [];
    for await (const rec of recommendationsIterator(client, request)) {
      recommendations.push(rec);
    }

    expect(recommendations.length).toBeGreaterThan(0);
  });
});
```

### Testing Error Handling

```typescript
import { describe, it, expect, beforeAll, afterAll, afterEach } from "vitest";
import {
  CostSourceClient,
  create,
  DismissRecommendationRequestSchema,
  ValidationError,
} from "@rshade/finfocus-client";
import { ConnectError, Code } from "@connectrpc/connect";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";

const server = setupServer(
  http.post("*/DismissRecommendation", () => {
    return HttpResponse.json(
      { code: "invalid_argument", message: "Recommendation not found" },
      { status: 400 }
    );
  })
);

beforeAll(() => server.listen());
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("Error Handling", () => {
  it("throws ValidationError for missing required fields", async () => {
    const client = new CostSourceClient({ baseUrl: "http://test" });

    await expect(
      client.dismissRecommendation(create(DismissRecommendationRequestSchema, { recommendationId: "" }))
    ).rejects.toThrow(ValidationError);
  });

  it("handles ConnectError from server", async () => {
    const client = new CostSourceClient({ baseUrl: "http://test" });

    try {
      await client.dismissRecommendation(
        create(DismissRecommendationRequestSchema, { recommendationId: "rec-123" })
      );
      expect.fail("Should have thrown ConnectError");
    } catch (error) {
      expect(error).toBeInstanceOf(ConnectError);
      if (error instanceof ConnectError) {
        expect(error.code).toBe(Code.InvalidArgument);
      }
    }
  });
});
```

## API Reference

### Client Methods

#### `name(): Promise<NameResponse>`

Get the plugin name.

#### `supports(req: SupportsRequest): Promise<SupportsResponse>`

Check if a resource type is supported.

#### `getActualCost(req: GetActualCostRequest): Promise<GetActualCostResponse>`

Fetch actual historical costs for a resource.

**Validation**: Requires `resourceId` or `arn`.

**Resource descriptor**: set `resource` (field 11) to send the same `ResourceDescriptor` that
`getProjectedCost` takes, including `attributes`, so a list-price plugin prices actual cost from the
same inputs. Unset means none was sent, and plugins fall back to `tags`, `resourceId`, and `arn`.
`tags` stay the resource's cloud tags; plugins read pricing dimensions from `resource`, not from
`tags`. Send the same `resource` on every page of one query.

```typescript
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import {
  actualCostIterator,
  type ActualCostResult,
  CostSourceClient,
  create,
  GetActualCostRequestSchema,
  ResourceDescriptorBuilder,
} from "@rshade/finfocus-client";

async function actualCostWithResource(client: CostSourceClient): Promise<ActualCostResult[]> {
  const resource = new ResourceDescriptorBuilder()
    .withProvider("azure")
    .withResourceType("azure-native:compute:VirtualMachineScaleSet")
    .withSku("Standard_D2s_v3")
    .withRegion("eastus")
    .withAttributes({ sku: { capacity: 3 } })
    .build();

  const request = create(GetActualCostRequestSchema, {
    resourceId: "vmss-1",
    start: timestampFromDate(new Date("2026-09-01T00:00:00Z")),
    end: timestampFromDate(new Date("2026-10-01T00:00:00Z")),
    tags: { team: "platform" },
    resource,
  });

  // actualCostIterator clones the request for each page, so every page carries the same resource
  const results: ActualCostResult[] = [];
  for await (const result of actualCostIterator(client, request)) {
    results.push(result);
  }
  return results;
}
```

#### `getProjectedCost(req: GetProjectedCostRequest): Promise<GetProjectedCostResponse>`

Get projected future costs for a resource configuration.

**Validation**: Requires `resource`.

#### `getPricingSpec(req?: GetPricingSpecRequest): Promise<GetPricingSpecResponse>`

Retrieve the plugin's pricing specification (JSON schema).

#### `estimateCost(req: EstimateCostRequest): Promise<EstimateCostResponse>`

Estimate costs for hypothetical resource configurations.

#### `getRecommendations(req?: GetRecommendationsRequest): Promise<GetRecommendationsResponse>`

Fetch cost optimization recommendations with optional filtering and pagination.

#### `dismissRecommendation(req: DismissRecommendationRequest): Promise<DismissRecommendationResponse>`

Dismiss a recommendation with a reason.

**Validation**: Requires `recommendationId`.

#### `getRecommendationHistory(req: GetRecommendationHistoryRequest): Promise<GetRecommendationHistoryResponse>`

Retrieve plugin-maintained lifecycle events, including reasons, timestamps, and actor information.
The events supplement local history and have no guaranteed order. An empty event list means no
recorded history; plugins without server-side history return `Unimplemented`.

**Validation**: Requires `recommendationId`.

#### `getBudgets(req?: GetBudgetsRequest): Promise<GetBudgetsResponse>`

Retrieve budget information and status.

#### `getPluginInfo(req?: GetPluginInfoRequest): Promise<GetPluginInfoResponse>`

Get plugin metadata (name, version, spec version, providers, capabilities).

#### `dryRun(req?: DryRunRequest): Promise<DryRunResponse>`

Query plugin field mapping capabilities without fetching cost data.

## Framework Integration

The framework adapters mount a REST gateway that proxies JSON requests to a FinFocus plugin through the clients you
supply. Each RPC is served at `POST /finfocus.v1.<Service>/<Method>`, for example
`POST /finfocus.v1.CostSourceService/GetActualCost`. Bodies use the proto3 JSON mapping: `Timestamp` fields are
RFC 3339 strings and 64-bit integers are strings. Plugin errors map to the matching HTTP status with a body of
`{ "error": "...", "code": "not_found" }`. Messages for `internal`, `unknown`, `unavailable`, and `data_loss`
errors are replaced with a generic one (the original is logged with `console.error`). Request bodies over 1 MiB get
`413`, and a body not fully received within 30 seconds gets `408`; both close the connection.

> **Security:** The gateway has no authentication of its own. Mount it behind your own authentication and
> authorization.

### Express

```typescript
import express from "express";
import { CostSourceClient } from "@rshade/finfocus-client";
import { createExpressRouter } from "finfocus-framework-plugins";

const app = express();
const costSourceClient = new CostSourceClient({ baseUrl: "https://plugin.example.com" });

// Works with or without express.json(); other paths fall through to later routes.
app.use(createExpressRouter({ costSourceClient }));

app.listen(3000);
```

### Fastify

```typescript
import Fastify from "fastify";
import { CostSourceClient } from "@rshade/finfocus-client";
import { createFastifyPlugin } from "finfocus-framework-plugins";

const fastify = Fastify();
const costSourceClient = new CostSourceClient({ baseUrl: "https://plugin.example.com" });

await fastify.register(createFastifyPlugin({ costSourceClient }));

await fastify.listen({ port: 3000 });
```

### NestJS

Requires `@nestjs/platform-express`.

```typescript
import { Module } from "@nestjs/common";
import { CostSourceClient } from "@rshade/finfocus-client";
import { FinFocusModule } from "finfocus-framework-plugins";

@Module({
  imports: [
    FinFocusModule.register({
      costSourceClient: new CostSourceClient({ baseUrl: "https://plugin.example.com" })
    })
  ]
})
export class AppModule {}
```

Use `FinFocusModule.registerAsync({ useFactory, inject })` when the clients depend on other providers.

## Serving Plugins (`servePlugin`)

`finfocus-middleware` provides `servePlugin` to author FinFocus plugins in TypeScript/Node.js that
speak gRPC (cleartext HTTP/2), gRPC-Web, and Connect on a single loopback TCP port. It mirrors Go
`pluginsdk.Serve`:

- Resolves the TCP port in order: explicit `port` > `--port` flag > `FINFOCUS_PLUGIN_PORT` (with
  legacy `PULUMICOST_PLUGIN_PORT` fallback) > ephemeral `0`. The generic `PORT` env var is ignored
  to avoid multi-plugin conflicts.
- Writes the FinFocus startup handshake `PORT=<n>\n` to stdout (or a custom `handshakeWriter`).
- Registers `grpc.health.v1.Health/Check` reporting overall server health,
  `finfocus.v1.CostSourceService`, and any additional `healthServices` as `SERVING` (with optional
  custom `healthCheck` callback).
- Serves `GetPluginInfo` from `pluginInfo` unless `costSource.getPluginInfo` is provided (handler
  takes precedence). If neither is set, `GetPluginInfo` returns `Code.Unimplemented`.
- Handles graceful shutdown on `handle.close()`, `AbortSignal`, `SIGINT`, and `SIGTERM`.

```typescript
import {
  create,
  GetProjectedCostResponseSchema,
  NameResponseSchema,
  PluginCapability,
  SupportsResponseSchema,
} from "@rshade/finfocus-client";
import { servePlugin } from "finfocus-middleware";

async function main(): Promise<void> {
  await servePlugin({
    pluginInfo: {
      name: "my-ts-plugin",
      version: "0.1.0",
      specVersion: "0.8.6",
      providers: ["aws"],
      capabilities: [PluginCapability.PROJECTED_COSTS],
    },
    costSource: {
      name: () => create(NameResponseSchema, { name: "my-ts-plugin" }),
      supports: () => create(SupportsResponseSchema, { supported: true }),
      getProjectedCost: () =>
        create(GetProjectedCostResponseSchema, {
          unitPrice: 0.0416,
          currency: "USD",
          costPerMonth: 30.37,
        }),
    },
  });
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
```

See [examples/plugins/ts-minimal/plugin.ts](../../examples/plugins/ts-minimal/plugin.ts) for a
runnable example verified black-box by the Go TCP binary conformance runner
(`TestTypeScriptServePluginBlackBoxConformance` in `sdk/go/testing`).

## License

MIT

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for development setup and contribution guidelines.

## Support

- Documentation: <https://github.com/rshade/finfocus-spec>
- Issues: <https://github.com/rshade/finfocus-spec/issues>
- Discussions: <https://github.com/rshade/finfocus-spec/discussions>

## Cost parsing

```typescript
import { create } from "@bufbuild/protobuf";
import { CostParseClient, ParseRequestSchema, parseParseLimits } from "@rshade/finfocus-client";

const parser = new CostParseClient({ baseUrl: "http://localhost:8080" });
const limits = parseParseLimits({
  parse_formats: "cfn", parse_input_modes: "content,path", parse_max_input_bytes: "1048576",
});
if (limits?.inputModes.includes("content")) {
  await parser.parse(create(ParseRequestSchema, {
    format: "cfn",
    input: { case: "files", value: { files: [{ path: "input.yaml", content: new Uint8Array([0, 255, 65]) }] } },
  }));
}
if (limits?.inputModes.includes("path")) {
  await parser.parse(create(ParseRequestSchema, {
    format: "cfn", input: { case: "rootPath", value: "/host/exposed/root" },
  }));
}
```

Use valid input bytes for the provider's format; the sample bytes demonstrate binary transport.
The client honors an injected transport or uses the existing JSON Connect default. ParseLimits.maxInputBytes
is bigint and preserves positive int64 precision. Protobuf JSON maps the sample bytes to AP9B and expiresAt
to RFC 3339 with subsecond precision.

RESTGateway requires `costSourceClient` and accepts an optional client for every other
finfocus.v1 service: cost parse, observability, plugin registry, usage, allocation,
supplemental datasets, recommendation scoring, support lifecycle, vulnerabilities,
license entitlements, and policy evaluation. `POST /finfocus.v1.<Service>/<Method>`
returns 404 when that client is omitted or the method is unknown. An empty JSON object
is a valid request body.

Set `forwardCallHeaders: true` to copy a valid incoming credential set and the first trace
header into the call before dispatch. The flag defaults to false, so incoming credential
headers are ignored unless you opt in. Malformed credential headers return HTTP 400 with
code `invalid_argument` and do not call upstream. An unusable first trace value is dropped,
a later trace header is not substituted, and the call still runs. The upstream transport must
be `createNodeTransport`, or another transport that installs `callHeaderInterceptor`, or the
copied context stays in this process. Incoming duplicates that a Fetch `Headers` object or
`req.headers` has already combined need raw `[name, value]` tuples, or `headersDistinct`,
before `readCallHeaders` can see them separately.

Connect and gRPC clients preserve ErrorInfo details; the REST envelope does not. The REST
1 MiB body cap and transport receive ceilings apply independently of raw input bytes; JSON
base64 expands content.

See [cost parsing](../../docs/cost-parse.md) for options, parser-only discovery, partial results, selection and
caching guidance. Vendor parsing belongs to plugins; Terraform and Pulumi ingestion remain core-native.
Plan helpers (`isCanonicalPlanFormat`, `mapPlanChange`, `validPlanSourceId`, `validatePlanResources`) classify
Terraform, OpenTofu, and CloudFormation change tokens. They do not parse plan documents.
See [plan formats](../../docs/plan-formats.md).

## Resource ownership

Use [OwnershipSourceClient](../../docs/ownership-source.md) and `resolveOwnership(request)`
to fetch virtual tags and lineage. The gateway accepts `ownershipSourceClient`.

## SKU prices

Use [SupplementalDatasetClient.skuPrices](../../docs/sku-prices.md) for a complete catalog walk.

## Functional-unit counts

Query [UnitMetricSourceClient.getUnitMetrics](../../docs/unit-metric-source.md) with start and end timestamps.

## Scoped costs

Use [ScopedCostSourceClient.getScopedCost](../../docs/scoped-cost.md) for actuals and forecasts.

Scoped rows accept [unit costs and SCI](../../docs/scoped-cost.md#unit-economics-and-carbon-intensity).
