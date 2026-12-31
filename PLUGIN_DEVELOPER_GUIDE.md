# FinFocus Plugin Developer Guide

This guide provides comprehensive instructions for developing FinFocus plugins using the canonical protocol specification.

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Implementing CostSource gRPC Service](#implementing-costsource-grpc-service)
   - [Service Interface](#service-interface)
   - [Request/Response Messages](#requestresponse-messages)
   - [Implementation Requirements](#implementation-requirements)
4. [Usage Source Plugins](#usage-source-plugins)
5. [Allocator Plugins](#allocator-plugins)
6. [Contract Commitments](#contract-commitments)
7. [Support Lifecycle, License Model, and Source Services](#support-lifecycle-license-model-and-source-services)
   - [Support lifecycle on cost responses](#support-lifecycle-on-cost-responses)
   - [License model on cost responses](#license-model-on-cost-responses)
   - [License recommendations](#license-recommendations)
   - [The three source services](#the-three-source-services)
   - [Coverage maps](#coverage-maps)
8. [Packaging and Manifest Format](#packaging-and-manifest-format)
   - [Plugin Structure](#plugin-structure)
   - [Manifest Configuration](#manifest-configuration)
   - [Distribution](#distribution)
9. [Example: Minimal Plugin Implementation](#example-minimal-plugin-implementation)
   - [Project Setup](#project-setup)
   - [Complete Code Example](#complete-code-example)
   - [Building and Running](#building-and-running)
10. [Testing and Validation](#testing-and-validation)
    - [Unit Testing](#unit-testing)
    - [Integration Testing](#integration-testing)
    - [Schema Validation](#schema-validation)
11. [Best Practices and Common Patterns](#best-practices-and-common-patterns)
    - [Error Handling](#error-handling)
    - [Performance Considerations](#performance-considerations)
    - [Security Guidelines](#security-guidelines)
12. [Troubleshooting](#troubleshooting)
    - [Common Issues](#common-issues)
    - [Debug Techniques](#debug-techniques)
    - [FAQ](#faq)

## Overview

FinFocus plugins implement the `CostSourceService` gRPC interface to provide cost data from
various sources (cloud providers, cost management tools, custom pricing models).
This guide walks through the complete plugin development lifecycle from implementation to distribution.

### Architecture

```text
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   FinFocus    │    │   Your Plugin    │    │   Cost Source   │
│     Core        │◄──►│  (gRPC Server)   │◄──►│  (AWS/GCP/etc)  │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                              │
                              ▼
                       Implements
                    CostSourceService
```

## Prerequisites

Before starting plugin development, ensure you have:

- Go 1.25+ installed
- Protocol Buffers compiler (protoc)
- buf CLI tool (<https://docs.buf.build/installation>)
- Basic understanding of gRPC and protocol buffers
- Access to cost data source (API credentials, database, etc.)

## Implementing CostSource gRPC Service

The `CostSourceService` gRPC interface is the core contract your plugin must implement.
This section covers each RPC method in detail.

### Service Interface

The service defines 9 RPC methods that provide different aspects of cost information:

```protobuf
service CostSourceService {
  rpc Name(NameRequest) returns (NameResponse);
  rpc Supports(SupportsRequest) returns (SupportsResponse);
  rpc GetActualCost(GetActualCostRequest) returns (GetActualCostResponse);
  rpc GetProjectedCost(GetProjectedCostRequest) returns (GetProjectedCostResponse);
  rpc GetPricingSpec(GetPricingSpecRequest) returns (GetPricingSpecResponse);
  rpc EstimateCost(EstimateCostRequest) returns (EstimateCostResponse);
  rpc GetRecommendations(GetRecommendationsRequest) returns (GetRecommendationsResponse);
  rpc DismissRecommendation(DismissRecommendationRequest) returns (DismissRecommendationResponse);
  rpc GetBudgets(GetBudgetsRequest) returns (GetBudgetsResponse);
}
```

### Plugin Capabilities

FinFocus uses a dual-layer discovery mechanism to help the Host determine which features
your plugin supports.

#### 1. Global Capability Discovery (`GetPluginInfo`)

The Host calls `GetPluginInfo` once during initialization to discover which high-level
features your plugin supports across its entire lifecycle.

**Automatic Detection**: Your plugin's global capabilities are automatically determined by which
optional interfaces you implement:

```go
type MyPlugin struct{}

// Base capabilities (always present, whatever the plugin implements):
// - PLUGIN_CAPABILITY_PROJECTED_COSTS
// - PLUGIN_CAPABILITY_ACTUAL_COSTS
// - PLUGIN_CAPABILITY_PRICING_SPEC
// - PLUGIN_CAPABILITY_ESTIMATE_COST

// Optional capabilities (add by implementing interfaces):

// Add PLUGIN_CAPABILITY_RECOMMENDATIONS
func (p *MyPlugin) GetRecommendations(ctx context.Context, req *pbc.GetRecommendationsRequest) (*pbc.GetRecommendationsResponse, error) {
    // Implementation
}
```

**Settings**. Advertise the values the plugin reads with `pluginsdk.WithSettings`, or return
`settings` from `PluginInfoProvider`. The host injects each value into the environment variable
named by `env`. An empty `default_value` means the setting has no default. `secret` is a display
hint. Setting keys, defaults, and secret values stay out of the legacy metadata map. An empty
list means the plugin advertises no settings. A malformed list fails `Serve` before listen. A
provider that returns a malformed list gets `codes.Internal` and the message
`plugin settings are invalid`.

```go
info := pluginsdk.NewPluginInfo("typesafe", "v1.2.0",
    pluginsdk.WithSettings(
        &pbc.PluginSetting{
            Key:      "api_key",
            Type:     pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
            Required: true,
            Secret:   true,
            Env:      "TYPESAFE_API_KEY",
        },
        &pbc.PluginSetting{
            Key:          "timeout",
            Type:         pbc.PluginSettingType_PLUGIN_SETTING_TYPE_DURATION,
            DefaultValue: "30s",
            Env:          "JEV_TIMEOUT",
        },
    ),
)
```

**Supported resources**. List, per cloud, the resource types the plugin prices with
`pluginsdk.WithSupportedResourceTypes` or `pluginsdk.WithSupportedResources`, or return
`supported_resources` from `PluginInfoProvider`. Keys are clouds as a resource descriptor names
them (`aws`, `azure`, `gcp`, `kubernetes`, `custom`) and must also appear in `providers` unless
`providers` is empty or `*`. An entry is compared with the descriptor's `resource_type` exactly as
the host sends it, so list every form your `Supports` accepts. `*` matches any run of characters,
including `/` and `:`; `?` matches one character; matching is case-sensitive and covers the whole
type.

Optional `billing_modes` and `regions` narrow that hint. Billing modes are the manifest names,
matched exactly (`per_hour`, `spot`). Regions are 2 to 30 characters, matched exactly and
case-sensitively. Neither field uses `*` or `?`. Leave a list empty to give no hint for that
dimension. A host that omits the region or the billing mode still asks `Supports`. Set one
dimension with `pluginsdk.WithSupportedBillingModes` or `pluginsdk.WithSupportedRegions`.

The list is a hint. A host skips the plugin only when the list has a key for the resource's cloud
and the type misses, or a non-empty region or billing-mode list excludes the value the host asked
about. Otherwise it calls `Supports`, whose answer is final. Leave a cloud out to give no hint for
it. Do not list a type, region, or billing mode that `Supports` declines for every other dimension,
and do not leave out one it accepts: the host would skip the plugin and the cost would go missing.
The Standard check `RPCCorrectness_SupportedResourcesMatchSupports` catches a hidden type or region
for the sample resource. It judges billing modes only when the suite supplies one. A malformed list
fails `Serve` before listen, a provider that returns one gets `codes.Internal` and the message
`plugin reported invalid supported resources`, and the list never appears in the legacy metadata map.

```go
info := pluginsdk.NewPluginInfo("widget-pricer", "v1.0.0",
    pluginsdk.WithProviders("custom"),
    pluginsdk.WithSupportedResourceTypes("custom", "custom:widget:*", "widget"),
)
```

#### 2. Granular Capability Discovery (`Supports`)

Even if a plugin supports a feature globally (e.g., Recommendations), it may only support
it for specific resource types. The `Supports` RPC allows you to advertise capabilities
on a per-resource basis.

**Automatic Detection**: The SDK automatically populates `SupportsResponse.capabilities_enum`
using the same interface-based introspection used in `GetPluginInfo`.

**Per-capability answers**: A host can also say which capability it is about to call for the resource, so a
plugin can, for example, report actual cost for a resource it cannot price. See
[Answering per capability](#answering-per-capability).

**Implementation Example**:

```go
func (s *server) Supports(ctx context.Context, req *pb.SupportsRequest) (*pb.SupportsResponse, error) {
    // If you return Supported: true, the SDK will automatically append
    // implemented capabilities (like Recommendations) to the response.
    return &pb.SupportsResponse{
        Supported: true,
    }, nil
}
```

A plugin that does not offer all four, for example an actual-cost-only plugin, must declare its
capabilities explicitly with `pluginsdk.WithCapabilities(...)`, which replaces the inferred list. A plugin
that implements `PluginInfoProvider` must instead return the intended list from its own `GetPluginInfo`: a
non-empty list it returns is used as is, and `WithCapabilities` does not override it. See
[Declare Capabilities Explicitly](#declare-capabilities-explicitly).

#### Manual Capability Override

For advanced cases where you want to report different capabilities than those detected
by the SDK (e.g., a capability that is only conditionally available), you can populate
the fields manually in your response.

```go
func (s *server) Supports(ctx context.Context, req *pb.SupportsRequest) (*pb.SupportsResponse, error) {
    res := &pb.SupportsResponse{Supported: true}
    
    // Explicitly set capabilities for this specific resource type
    res.CapabilitiesEnum = []pb.PluginCapability{
        pb.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS,
        // Maybe this specific resource doesn't support recommendations yet
    }
    
    return res, nil
}
```

#### Backward Compatibility

Both `GetPluginInfo` and `Supports` automatically populate the legacy `map<string, bool> capabilities`
field for compatibility with older Host implementations.

### Request/Response Messages

#### Name RPC

Returns the display name of your plugin.

**Request**: `NameRequest` (empty)
**Response**: `NameResponse`

```protobuf
message NameResponse {
  string name = 1; // e.g., "kubecost", "cloudability", "aws-pricing"
}
```

**Implementation Notes**:

- Choose a clear, descriptive name
- Use lowercase with hyphens for consistency
- Should be unique across all plugins

#### Supports RPC

Checks if your plugin can provide cost data for a specific resource type.

**Request**: `SupportsRequest`

```protobuf
message SupportsRequest {
  ResourceDescriptor resource = 1;
  PluginCapability capability = 2; // UNSPECIFIED (the default) means any capability
}
```

**Response**: `SupportsResponse`

```protobuf
message SupportsResponse {
  bool supported = 1;
  string reason = 2; // optional explanation if not supported
}
```

**Implementation Notes**:

- Check `resource.provider`, `resource.resource_type`, and `resource.region`
- Treat `resource.provider` as the cloud (`azure`), not the IaC package (`azure-native`). Read the
  package from the `resource_type` prefix. Older hosts may still send the package name, so accept
  both (see [Provider Is the Cloud, Not the Package](docs/PROPERTY_MAPPING.md#provider-is-the-cloud-not-the-package))
- Return `false` with a descriptive reason for unsupported resources
- Consider SKU-specific support (some plugins may only support certain instance types)

##### Answering per capability

`capability` names the operation the host is about to call for this resource. It lets a plugin give an honest
answer when it supports one operation but not another. A typical case is a plugin that reports actual cost for
a resource type but cannot price its projected cost. Before this field existed, such a plugin had to answer
`true`, which made the host call `GetProjectedCost` and show an error. Answering `false` instead made the host
stop asking it for actual cost too.

The rules:

- `PLUGIN_CAPABILITY_UNSPECIFIED`, the default, means **any capability**. Answer exactly as you did before the
  field existed. Hosts treat an answer to an unspecified request as covering every capability.
- For a specific capability, answer for that operation only. A `false` answer needs a `reason`, as always.
- Keep the answers consistent: if you answer `true` for any specific capability of a resource, also answer `true`
  to the unspecified request for it.
- A plugin built before the field existed ignores it. Hosts receive its "any capability" answer even for a
  capability-specific request.
- The capabilities hosts are expected to send are the resource-scoped ones: `PROJECTED_COSTS`, `ACTUAL_COSTS`,
  `CARBON`, `RECOMMENDATIONS`, `ENERGY`, `WATER`, `PRICING_SPEC`, `ESTIMATE_COST`, `BATCH_COST`, and
  `HISTORICAL_CARBON`. Any other value is still a valid request, and your plugin decides how to answer it.

Read the capability with `pluginsdk.RequestedCapability`. It returns known values unchanged and returns
`PLUGIN_CAPABILITY_UNSPECIFIED` for a value your SDK version does not define, so a newer host keeps getting your
"any capability" answer. It logs that value as a warning the first time it is seen, for up to 64 distinct values.

```go
func (p *MyPlugin) Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
    if !p.knowsType(req.GetResource().GetResourceType()) {
        return &pbc.SupportsResponse{Supported: false, Reason: "unknown resource type"}, nil
    }
    if pluginsdk.RequestedCapability(req) == pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS &&
        !p.canPrice(req.GetResource()) {
        return &pbc.SupportsResponse{Supported: false, Reason: "projected cost is not priced for this type"}, nil
    }
    return &pbc.SupportsResponse{Supported: true}, nil
}
```

Hosts send the capability with `Client.SupportsFor`. `Client.Supports` and `Client.SupportsResourceType` keep
their signatures and send `PLUGIN_CAPABILITY_UNSPECIFIED`:

```go
resp, err := client.SupportsFor(ctx, resource, pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS)
```

The Standard conformance check `RPCCorrectness_SupportsCapability` sends an unspecified request, then one request
for each resource-scoped capability the plugin declares. It never judges the answers, only that each is a valid
response, so a plugin that ignores the field passes.

#### GetActualCost RPC

Retrieves historical cost data for a resource within a time range.

**Request**: `GetActualCostRequest`

```protobuf
message GetActualCostRequest {
  string resource_id = 1;         // flexible ID format per plugin
  google.protobuf.Timestamp start = 2;
  google.protobuf.Timestamp end = 3;
  map<string, string> tags = 4;   // optional filters
  string arn = 5;                 // Canonical Cloud Identifier (AWS ARN, Azure Resource ID, GCP Full Resource Name)
  bool dry_run = 6;               // return field mappings instead of cost data
  int32 page_size = 7;            // results per page (see pagination)
  string page_token = 8;          // opaque continuation token
  string billing_account_id = 9;  // caller-supplied FOCUS billing account id; empty = not supplied
  ResourceDescriptor resource = 11; // same descriptor as GetProjectedCost; unset = host sent none
}
```

**Response**: `GetActualCostResponse`

```protobuf
message GetActualCostResponse {
  repeated ActualCostResult results = 1;
}

message ActualCostResult {
  google.protobuf.Timestamp timestamp = 1;
  double cost = 2;
  double usage_amount = 3;        // optional
  string usage_unit = 4;          // e.g., "hour", "GB"
  string source = 5;              // your plugin name
  CostProvenance provenance = 10; // BILLED, ESTIMATED, or unset (UNSPECIFIED)
}
```

**Implementation Notes**:

- `resource_id` format is plugin-specific (e.g., AWS instance ID, K8s namespace)
- `arn` provides the canonical cloud identifier (e.g., AWS ARN, Azure Resource ID, GCP Full Resource Name)
  - Use `arn` as the primary identifier for cloud API calls when available
  - Fall back to `resource_id` if `arn` is empty
- Return time-series data points within the requested range
- Include usage metrics when available for better cost analysis
- Handle time zone conversion appropriately
- `billing_account_id` is the FOCUS billing account id the caller knows for this resource
  - When it is empty, the caller did not supply one. Do not invent a value, a placeholder, or an id
    derived from other request fields. If you cannot build a valid FOCUS record without it, leave
    `ActualCostResult.focus_record` unset and still return the cost
  - When it is set, any `focus_record` you attach must carry this exact value as its
    `billing_account_id`, even if your own data names a different account
  - It is not a filter, it never changes `cost`, and it is never carried in `tags`. The SDK does not
    trim or reformat it
  - The conformance test `RPCCorrectness_GetActualCostBillingAccount` checks the echo rule
- `resource` describes the resource the same way `GetProjectedCostRequest.resource` does, including
  `attributes` and its host redaction rules
  - Prefer it for pricing dimensions (`provider`, `resource_type`, `sku`, `region`, `attributes`). When it
    is set, do not read those from `tags`: a cloud tag named `region` or `sku` is a label
  - When it is unset, the host sent none. Fall back to `tags`, `resource_id`, and `arn` as before
  - `tags` stay the resource's cloud tags, usable as billing filters, and hosts keep sending them
  - The host sends the same `resource` on every page of one query. `resource_id` stays required
  - `pluginsdk.ValidateActualCostRequest` validates it when set. The conformance test
    `RPCCorrectness_GetActualCostWithResource` (Standard) passes plugins that ignore it
  - See [What Reaches GetActualCost](docs/PROPERTY_MAPPING.md#what-reaches-getactualcost)

**Using the ARN Field**:

```go
func (s *Server) GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error) {
    // Use ARN as primary identifier, fall back to resource_id
    identifier := req.Arn
    if identifier == "" {
        identifier = req.ResourceId
    }
    // Query cost source using identifier...
}
```

**Marking Billed or Estimated Results**:

`ActualCostResult.provenance` says who produced each result's cost, so a host can prefer a bill over an
estimate without knowing plugin names:

| Value | Set it when |
| --- | --- |
| `COST_PROVENANCE_BILLED` | The cost was read from the provider's billing data, even for a billing period that is still open |
| `COST_PROVENANCE_ESTIMATED` | Your plugin computed the cost, for example list price times usage or runtime |
| `COST_PROVENANCE_UNSPECIFIED` | Unset. Every result from a plugin built before this field reads this way |

- The value describes the source of the number, not whether the period is final. Finality is the FOCUS
  billing period status, and cost basis (billed, effective, amortized) stays in the FOCUS record
- Each result carries its own value, so one response may mix them, for example billed days followed by
  an estimate for today
- Hosts rank results for one resource as `BILLED`, then `UNSPECIFIED`, then `ESTIMATED`, and use plugin
  priority only to break ties within a rank. An `ESTIMATED` result lets the host keep asking later
  plugins whatever `fallback_hint` says. Hosts never parse `source` for provenance
- `pluginsdk.ValidateActualCostResponse` rejects a value outside the enum, and the Standard conformance
  check `RPCCorrectness_GetActualCostProvenance` does the same on every page. Whether a `BILLED` number
  really came from a bill cannot be checked; it is your plugin's contract

```go
result := &pbc.ActualCostResult{Timestamp: ts, Cost: cost, Source: "my-plugin"}
pluginsdk.ApplyActualCostResultOptions(result,
    pluginsdk.WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_ESTIMATED),
)
```

**Migration**: a plugin that fills gaps by multiplying a list price by usage or runtime should set
`ESTIMATED` on those results. This alone lets a host prefer an older billing plugin that sets nothing.
A plugin that reads the provider's billing data should set `BILLED`. Plugins that set nothing keep
working unchanged.

**Declaring Which Days a Bill Covers**:

Some billing sources drop per-resource data within days. `GetActualCostResponse.billed_coverage` tells a
host which days your answer covers, so it can keep a bill after the provider drops it. The field is
optional. Leave it unset unless every `BILLED` result you return is one UTC day. For a charge that covers more
than one day, see **Splitting a Charge** below.

| Field | Meaning |
| --- | --- |
| `start`, `end` | The covered UTC days. `end` is exclusive |
| `settled_before` | Covered days before this time have finished posting. Set it to `start` when none has |
| `source_retention` | How long the provider keeps a day. Leave it unset when you don't know |

A settled day is a day from `start` up to, but not including, `settled_before`. When you set the field:

- `start`, `end`, and `settled_before` are UTC midnights, and every `BILLED` result starts at one
- A charge period that a `BILLED` result states in `focus_record` is inside its UTC day
- Every settled day has at least one `BILLED` result. Return cost 0 for a day with no charge
- No settled day has an `ESTIMATED` result. Estimates on other days are fine
- Every page carries the same value, and the rules apply to all pages together
- All pages come from one snapshot of the billing data. `PaginateActualCosts` only slices the results you give
  it, so don't fetch bills again for each page: cache them for the walk, or return `codes.Aborted` when they
  changed, and the host starts again from the first page

```go
day := 24 * time.Hour
today := time.Now().UTC().Truncate(day)
resp := pluginsdk.NewActualCostResponse(
    pluginsdk.WithResults(dailyResults),
    pluginsdk.WithBilledCoverage(&pbc.BilledCoverage{
        Start:           timestamppb.New(today.Add(-14 * day)),
        End:             timestamppb.New(today),
        SettledBefore:   timestamppb.New(today.Add(-2 * day)),
        SourceRetention: durationpb.New(14 * day),
    }),
)
```

`pluginsdk.ValidateActualCostResponse` enforces these rules, except the one on stated charge periods: an answer that
breaks it stays valid, but `pluginsdk.KeepableBilledDays` returns an error and no days to keep. For a page, which it
recognizes by its `next_page_token` or by a `total_count` above its number of results, it doesn't report missing days.
If you page without a `total_count`, the last page looks like a whole answer, so check all pages with
`pluginsdk.ValidateBilledCoveragePages` instead. When you do set `total_count`, it must count this answer's results
exactly. Pages that hold a different number or repeat a token are rejected. Set it when you can: without it, a host
that loses a page can miss some of a day's charges unnoticed. No check can detect pages that mix bills from before and
after a correction, so the snapshot rule is yours to keep.

The Standard conformance check `RPCCorrectness_GetActualCostBilledCoverage` runs the page rules over your
last 14 days and is skipped when you don't set the field.

A host that keeps history keeps a settled billed day as billed, even after the result's `expires_at`. A later
bill replaces it; an estimate never does.

**Splitting a Charge**:

Support fees, licenses, taxes, and shared networking can cover many days or many resources. You can divide such a
charge any way you like. Return each part as its own result, and set `split_charge` on it so that a reader can
tell the part from a direct charge.

For example, a database has $12 of usage on each day from December 1 to 10 and one $100 support fee for the same
days. This function divides the fee evenly by day and puts the rounding remainder on the last day. It needs a
`feeStart` and `feeEnd` that are UTC midnights at least one day apart:

```go
// supportShares divides a fee evenly over the UTC days from feeStart to feeEnd. It returns
// the shares dated inside the requested window.
func supportShares(id string, fee float64, feeStart, feeEnd, from, to time.Time) []*pbc.ActualCostResult {
    days := int(feeEnd.Sub(feeStart).Hours() / 24)
    share := math.Floor(fee*100/float64(days)) / 100

    var results []*pbc.ActualCostResult
    for i := range days {
        date, cost := feeStart.AddDate(0, 0, i), share
        if i == days-1 {
            cost = fee - share*float64(days-1)
        }
        if date.Before(from) || !date.Before(to) {
            continue
        }
        result := &pbc.ActualCostResult{Timestamp: timestamppb.New(date), Cost: cost, Source: "custom"}
        pluginsdk.ApplyActualCostResultOptions(result,
            pluginsdk.WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_BILLED),
            pluginsdk.WithActualCostResultSplitCharge(&pbc.SplitCharge{
                ChargeId:    id, // "support-2026-12": a new id for each period of a recurring fee
                ChargeCost:  fee,
                ChargeStart: timestamppb.New(feeStart),
                ChargeEnd:   timestamppb.New(feeEnd),
                Method:      "even-by-day",
            }))
        results = append(results, result)
    }
    return results
}
```

Each day then has a $12 usage result and a $10 share. The ten days total $220, as the bill does.

| Field | Meaning |
| --- | --- |
| `charge_id` | Identifies the charge. The same on every share and every request, and different for each charge |
| `charge_cost` | The full amount. For information only: hosts never add it to a total |
| `charge_start`, `charge_end` | The period the charge covers. `charge_end` is exclusive. They need not be midnights |
| `method` | Your own label for how you divided the charge |

When you split a charge:

- All its shares, across every day and resource, total `charge_cost`. Three shares of $33.33 don't make $100
- A share has the same amount whatever window, page size, or batch is requested. Divide the whole charge first,
  and then pick the days in the window, as the example does
- Date a share on a UTC day that overlaps the charge's period. A fee that starts at 08:00 UTC can have a share dated
  at midnight of that day
- Never return both the charge and its shares, because that counts the money twice. The split check finds this only
  when the whole charge carries the same `charge_id`. It can't find an unmarked one
- Shares of a predicted charge are `ESTIMATED`
- With `billed_coverage`, a day is not settled while a charge with a share on it can still change. A support fee that
  is a percentage of the month's spend keeps those days open until the fee is final, and `settled_before` holds back
  the resource's other charges on those days too

**When to return a charge whole**: when you can't divide it in a way you can repeat, or when no host needs daily
amounts. The answer stays valid and its total is right. If you also set `billed_coverage`, a host can't store any day
of that answer, because the charge isn't one day's bill.

Check your splits in tests:

- `pluginsdk.ValidateSplitCharges(results)` checks the shares of one answer, or of all its pages joined. Shares that
  total less than the charge pass, because the request may cover only part of it
- `pluginsdk.ValidateCompleteSplitCharges(results)` also fails when they total less. Pass every share of the charge,
  from all days and resources

Don't discard an answer that fails these checks. `ValidateActualCostResponse` doesn't run them, because a host that
loses the answer loses every cost in it.

The Standard conformance check `RPCCorrectness_GetActualCostSplitCharges` checks the shares and daily bills of your
last 14 days, and then asks for the last 7 days alone to see that no share changes. It is skipped when you return
neither shares nor billed coverage.

#### GetProjectedCost RPC

Calculates projected cost for a resource based on current pricing.

**Request**: `GetProjectedCostRequest`

```protobuf
message GetProjectedCostRequest {
  ResourceDescriptor resource = 1;
}
```

**Response**: `GetProjectedCostResponse`

```protobuf
message GetProjectedCostResponse {
  double unit_price = 1;          // price per billing unit
  string currency = 2;            // e.g., "USD"
  double cost_per_month = 3;      // convenience field
  string billing_detail = 4;      // e.g., "on-demand", "reserved"
}
```

**Implementation Notes**:

- Calculate based on current pricing tables
- Read resource inputs from `resource.attributes` first, and fall back to `resource.tags`. `attributes` is
  the structure the user wrote, nested and unflattened; read a path with `pluginsdk.AttributeValue`. `tags`
  carry the same inputs collapsed and lossy, and they are all an older host sends. When a property appears
  in both with different values, `attributes` wins. See
  [Structured Attributes](docs/PROPERTY_MAPPING.md#structured-attributes) and
  [How the Host Hands Properties to a Plugin](docs/PROPERTY_MAPPING.md#how-the-host-hands-properties-to-a-plugin)

  ```go
  var vmSize string
  if v, ok := pluginsdk.AttributeValue(req.GetResource().GetAttributes(), "hardwareProfile.vmSize"); ok {
      vmSize = v.GetStringValue()
  } else {
      vmSize = req.GetResource().GetTags()["hardwareProfile"] // older hosts: collapsed single-key map
  }
  ```

- `cost_per_month` should assume 30.44 days (365.25/12)
- Include billing context in `billing_detail`
- To report component costs (for example, compute plus a root volume), set `cost_breakdown`
  (field 15 on `GetProjectedCostResponse`, field 16 on `EstimateCostResponse`) instead of encoding
  them in `billing_detail` for machines to parse. `billing_detail` can still describe them for
  human readers. An estimate compares the sum with `cost_monthly` and has no dry-run exclusion.
  See [Cost Breakdown Helpers](sdk/go/pluginsdk/README.md#cost-breakdown-helpers-cost_breakdown)
- To report other purchase options for the same resource (on-demand, reservation, savings plan),
  set `price_options` (field 16; field 6 on `EstimateCostResponse`). The list is advisory and is
  never summed into `cost_per_month`. See
  [Price Option Helpers](sdk/go/pluginsdk/README.md#price-option-helpers-price_options)
- To show the same SKU's price in other regions, set `region_prices` (field 17; field 7 on
  `EstimateCostResponse`). It is advisory: `cost_per_month`, `unit_price`, and `currency` stay the
  requested region's price, and the rows are never summed into them. Each row needs a region,
  finite non-negative prices on the same basis as the parent, and an ISO 4217 currency that may
  differ from the parent's. Omit a region you could not price instead of sending a zero row; zero
  is a real price. See [Region Prices](sdk/go/pluginsdk/README.md#region-prices-region_prices)
- For a DYNAMIC spot result, set `on_demand_equivalent_monthly_cost` when the plugin knows the
  same resource's on-demand monthly price (field 18; field 8 on `EstimateCostResponse`). Use the
  same currency and monthly basis as the spot cost. Leave it unset when unknown; a
  present zero is a real price. A present value on any non-DYNAMIC category fails `Validate*`.
  See [On-Demand Equivalent](sdk/go/pluginsdk/README.md#on-demand-equivalent).

#### GetPricingSpec RPC

Returns detailed pricing specification for a resource type.

**Request**: `GetPricingSpecRequest`

```protobuf
message GetPricingSpecRequest {
  ResourceDescriptor resource = 1;
}
```

**Response**: `GetPricingSpecResponse`

```protobuf
message GetPricingSpecResponse {
  PricingSpec spec = 1;
}
```

The `PricingSpec` message contains comprehensive pricing details:

```protobuf
message PricingSpec {
  string provider = 1;
  string resource_type = 2;
  string sku = 3;
  string region = 4;
  string billing_mode = 5;        // per_hour, per_gb_month, etc.
  double rate_per_unit = 6;
  string currency = 7;
  string description = 8;
  repeated UsageMetricHint metric_hints = 9;
  map<string, string> plugin_metadata = 10;
  string source = 11;
}
```

**Implementation Notes**:

- Use standard `billing_mode` values: `per_hour`, `per_gb_month`, `per_request`, `flat`, `per_day`, `per_cpu_hour`
- Provide helpful `metric_hints` for usage calculation
- Include plugin-specific metadata for debugging/auditing

#### EstimateCost RPC

Estimates the monthly cost for a Pulumi resource **before deployment**. This enables "what-if"
cost analysis for configuration comparison and budget planning.

**Request**: `EstimateCostRequest`

```protobuf
message EstimateCostRequest {
  string resource_type = 1;              // Pulumi format: "aws:ec2/instance:Instance"
  google.protobuf.Struct attributes = 2; // Resource config attributes
}
```

**Response**: `EstimateCostResponse`

```protobuf
message EstimateCostResponse {
  string currency = 1;      // ISO 4217 code (e.g., "USD")
  double cost_monthly = 2;  // Estimated monthly cost
}
```

**Implementation Notes**:

- `resource_type` must follow Pulumi format: `provider:module/resource:Type`
- The method must be **idempotent** - identical inputs always produce identical outputs
- Response time should be **<500ms** for standard resource types
- Monthly cost assumes **730 hours/month** for hourly-billed resources
- To split `cost_monthly` into components, set `cost_breakdown` (field 16). It uses the same
  component rules as `GetProjectedCostResponse.cost_breakdown`, compared with `cost_monthly`.
  This response has no dry-run result. See
  [Cost Breakdown Helpers](sdk/go/pluginsdk/README.md#estimate-cost-breakdown)
- Return `InvalidArgument` for invalid resource_type format
- Return `NotFound` for unsupported resource types

**Example resource_type values**:

- `aws:ec2/instance:Instance`
- `azure:compute/virtualMachine:VirtualMachine`
- `gcp:compute/instance:Instance`
- `kubernetes:core/v1:Namespace`

### Choosing Between GetProjectedCost and EstimateCost

These two RPCs serve different use cases. Understanding when to use each is important:

| Aspect            | GetProjectedCost                                   | EstimateCost                                |
| ----------------- | -------------------------------------------------- | ------------------------------------------- |
| **Input**         | `ResourceDescriptor` (provider, type, SKU, region, attributes `Struct`) | Pulumi resource type + attributes `Struct`  |
| **Output**        | Unit price, monthly cost, billing detail           | Monthly cost, optional component breakdown  |
| **Use Case**      | Generic cost projection for any resource           | Pre-deployment "what-if" analysis           |
| **Resource ID**   | Generic format per provider                        | Pulumi format (`aws:ec2/instance:Instance`) |
| **Idempotency**   | Not specified                                      | Guaranteed deterministic                    |
| **Response Time** | Not specified                                      | <500ms target                               |

**Use GetProjectedCost when**:

- You have a generic resource descriptor (provider/type/SKU/region)
- You need unit pricing details and billing context
- You're querying existing or planned resources outside Pulumi

**Use EstimateCost when**:

- You're working with Pulumi resources and have the full configuration
- You want to estimate cost **before** deploying infrastructure
- You need deterministic, cacheable results for cost comparisons
- You're building Pulumi preview cost estimation features

### Cost Diff Pattern: Handling Sparse Properties

The **cost diff feature** introduces a critical calling pattern where `GetProjectedCost` is called **twice per updated resource**:

1. **Baseline call**: Using `OldState.Inputs` (resource properties before the change)
2. **Modified call**: Using `NewState.Inputs` (resource properties after the change)

This pattern enables accurate cost impact analysis by comparing the two projections. However,
`OldState.Inputs` often contains **sparse property sets** because Pulumi stores only the
explicitly declared inputs, not computed or defaulted values.

#### Why Properties Are Sparse

When Pulumi stores old resource state, it captures the **user-declared inputs** rather than
the full computed state. This means:

- **Optional properties** that were computed by the provider are missing
- **Default values** that were applied during previous deployments are not present
- **Nested structures** may be incomplete or flattened differently
- **Tags and metadata** may be partially populated

#### Plugin Contract Requirements

Plugins **MUST** handle sparse property scenarios correctly to avoid producing misleading cost
comparisons:

##### Contract 1: Signal Missing Critical Properties

Do NOT silently return `$0` or apply arbitrary defaults when critical properties are missing. Instead, signal the gap explicitly:

```go
func (p *Plugin) GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (*pbc.GetProjectedCostResponse, error) {
    tags := req.Resource.Tags

    instanceType := tags["instanceType"]
    if instanceType == "" {
        // Critical property missing - signal inability to estimate
        return &pbc.GetProjectedCostResponse{
            CostPerMonth:  0,
            Currency:      "USD",
            BillingDetail: "SPARSE_PROPERTIES:instanceType|Cannot estimate without instance type",
        }, nil
    }

    // Process valid properties...
}
```

##### Contract 2: Document Applied Defaults

When defaulting optional properties, track and communicate which defaults were applied:

```go
func (p *Plugin) GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (*pbc.GetProjectedCostResponse, error) {
    tags := req.Resource.Tags
    var defaultsApplied []string

    // Required property
    instanceType := tags["instanceType"]
    if instanceType == "" {
        return &pbc.GetProjectedCostResponse{
            CostPerMonth:  0,
            Currency:      "USD",
            BillingDetail: "SPARSE_PROPERTIES:instanceType|Cannot estimate",
        }, nil
    }

    // Optional property with documented default
    storageGB := 20 // default
    if s, ok := tags["allocatedStorage"]; ok {
        storageGB = parseSize(s)
    } else {
        defaultsApplied = append(defaultsApplied, "allocatedStorage=20GB")
    }

    // Include defaults in billing detail for transparency
    var billingDetail strings.Builder
    billingDetail.WriteString(fmt.Sprintf("Instance: %s, Storage: %dGB", instanceType, storageGB))
    if len(defaultsApplied) > 0 {
        billingDetail.WriteString(fmt.Sprintf("; defaults applied: %s", strings.Join(defaultsApplied, ", ")))
    }

    cost := calculateCost(instanceType, storageGB)
    return &pbc.GetProjectedCostResponse{
        CostPerMonth:  cost,
        Currency:      "USD",
        BillingDetail: billingDetail.String(),
    }, nil
}
```

##### Contract 3: Distinguish Explicit Zero from Missing

Use the presence/absence of map keys to differentiate between "property explicitly set to zero"
and "property not provided":

```go
// CORRECT: Check for key presence
if requestCount, ok := tags["requestCount"]; ok {
    // User explicitly set requestCount (even if "0")
    count = parseCount(requestCount)
} else {
    // Property missing - this is old state
    return signalSparseProperties("requestCount")
}

// WRONG: Treats explicit zero same as missing
requestCount := tags["requestCount"]
if requestCount == "" {
    // Can't distinguish "" from missing!
}
```

#### Validation Strategy

For sparse property scenarios, use **lenient validation** that allows missing SKU and region. The SDK server
calls neither validator; each caller chooses. A host that applies the strict validator, as the reference host
does, never sends a resource with an empty SKU or region to your plugin, so lenient validation only helps for
callers that opt into it. The Python SDK has the same rule as `validate_projected_request_lenient`:

```go
// Use lenient validation for old-state baseline lookups
err := pluginsdk.ValidateProjectedCostRequestLenient(req)
if err != nil {
    return nil, status.Error(codes.InvalidArgument, err.Error())
}

// Extract properties, checking for empty results
sku := mapping.ExtractAWSSKU(req.Resource.Tags)
if sku == "" {
    // SKU missing - signal sparse properties
    return &pbc.GetProjectedCostResponse{
        CostPerMonth:  0,
        Currency:      "USD",
        BillingDetail: "SPARSE_PROPERTIES:sku|Cannot estimate without SKU",
    }, nil
}
```

#### Note on FallbackHint

`FallbackHint` is a field on `GetActualCostResponse` and `ActualCostData` only — it is **not part of
`GetProjectedCostResponse`**. For `GetProjectedCost`, signal missing or sparse properties via the
`billing_detail` field (e.g., `"SPARSE_PROPERTIES:sku|Cannot estimate without SKU"`) or return a
structured gRPC error with an appropriate status code. See the examples above for recommended patterns.

#### Testing Your Implementation

Test your plugin with realistic sparse property scenarios:

```go
func TestCostDiff_SparseOldState(t *testing.T) {
    plugin := &MyPlugin{}

    // Old state: Only instanceType present (common scenario)
    oldStateReq := &pbc.GetProjectedCostRequest{
        Resource: &pbc.ResourceDescriptor{
            Provider:     "aws",
            ResourceType: "ec2",
            Tags: map[string]string{
                "instanceType": "t3.medium",
                // allocatedStorage missing (was computed)
            },
        },
    }

    // New state: All properties present
    newStateReq := &pbc.GetProjectedCostRequest{
        Resource: &pbc.ResourceDescriptor{
            Provider:     "aws",
            ResourceType: "ec2",
            Tags: map[string]string{
                "instanceType":     "t3.large",
                "allocatedStorage": "100",
            },
        },
    }

    oldResp, err := plugin.GetProjectedCost(ctx, oldStateReq)
    require.NoError(t, err)

    newResp, err := plugin.GetProjectedCost(ctx, newStateReq)
    require.NoError(t, err)

    // Verify defaults are documented
    assert.Contains(t, oldResp.BillingDetail, "defaults applied")

    // Cost diff should reflect actual change
    costDiff := newResp.CostPerMonth - oldResp.CostPerMonth
    assert.Greater(t, costDiff, 0.0) // Larger instance + explicit storage
}
```

### Implementation Requirements

#### Error Handling

- Use standard gRPC status codes
- Provide descriptive error messages
- Handle network timeouts gracefully
- Log errors for debugging

#### Resource Descriptor Validation

```go
func validateResourceDescriptor(rd *ResourceDescriptor) error {
    if rd.Provider == "" {
        return status.Error(codes.InvalidArgument, "provider is required")
    }
    if rd.ResourceType == "" {
        return status.Error(codes.InvalidArgument, "resource_type is required")
    }
    // Add other validations
    return nil
}
```

`pluginsdk.ValidateResourceDescriptor` already bounds every field, including tag values (2048 bytes)
and `attributes` (65536 encoded bytes, `pluginsdk.MaxAttributesBytes`), so call it before your own checks.

#### Authentication

- Support API keys, OAuth tokens, or service account credentials
- Load credentials from environment variables or config files
- Implement credential refresh logic for OAuth
- Per-request credentials are opt-in and do not replace the process environment.
  Implement `PerRequestCredentialConsumer`, read the call with `ExtractCredentials`,
  and do not log the values. Hosts attach them with `WithCredentials` for that call
  only. Missing per-request credentials is not an error.

#### Handling Credentials Safely

- **Fail closed.** When `ExtractCredentials` returns `ErrMalformedCredentials`, return that
  error. Do not fall back to the process environment, which would run the call as the
  wrong identity. Only a nil error with an empty set means the plugin uses its own
  credentials.
- **Filter your own logging.** The SDK redacts credentials only in its own code. Your
  gRPC interceptors and HTTP middleware see every `x-finfocus-credential-*` metadata key or
  header. Skip keys that start with `pluginsdk.CredentialMetadataPrefix` before logging.
  HTTP header names arrive in canonical form, so lowercase them before comparing.
- **Do not log `ResourceDescriptor.attributes` verbatim.** Hosts must redact secrets and
  credential-like keys before sending it, but a plugin's logs should not be where a host's
  mistake surfaces. Log the paths you read, not the whole structure.

```go
creds, err := pluginsdk.ExtractCredentials(ctx)
if err != nil {
    return nil, err // never fall back to environment credentials here
}
```

See "Handling Credentials Safely" in [sdk/go/pluginsdk/README.md](sdk/go/pluginsdk/README.md)
for a metadata-logging interceptor that skips credential keys.

#### Caching

- Cache pricing data to reduce API calls
- Implement TTL-based cache invalidation
- Consider regional pricing differences

#### Logging

- Use structured logging (JSON format recommended)
- Log request/response for debugging
- Include correlation IDs for tracing

#### GetRecommendations RPC

Returns cost optimization recommendations from the underlying cost management service
(AWS Cost Explorer, Kubecost, Azure Advisor, GCP Recommender, etc.). This is an **optional RPC** -
plugins that don't support recommendations should return an empty list.

**Request**: `GetRecommendationsRequest`

```protobuf
message GetRecommendationsRequest {
  RecommendationFilter filter = 1;           // Optional filtering criteria
  string projection_period = 2;              // Savings projection period: "daily", "monthly" (default), "annual"
  int32 page_size = 3;                       // Max recommendations to return (default: 50, max: 1000)
  string page_token = 4;                     // Pagination token from previous response
  repeated string excluded_recommendation_ids = 5;  // Recommendation IDs to exclude from results
  bool include_dismissed = 8;  // When true, also return recommendations this plugin dismissed or snoozed
}
```

**Response**: `GetRecommendationsResponse`

```protobuf
message GetRecommendationsResponse {
  repeated Recommendation recommendations = 1;  // List of recommendations
  RecommendationSummary summary = 2;            // Aggregated statistics
  string next_page_token = 3;                   // Token for next page (empty if last)
}
```

**Implementation Notes**:

- **Optional RPC**: Return an empty list if your plugin doesn't support recommendations
- Recommendations are paginated - use `page_token` to retrieve subsequent pages
- The `summary` field provides statistics for the **current page** only; clients must aggregate across pages
- Response time target: **<10 seconds** for typical recommendation queries
- Support filtering by provider, region, resource type, category, action type, SKU, and tags
- Return `InvalidArgument` for invalid filter criteria or pagination tokens
- Return `Unavailable` when the backend recommendation service is down
- **`include_dismissed`** (field 8, default false): a plugin that stores dismissals or snoozes
  omits those recommendations unless this field is true. `excluded_recommendation_ids` still
  omits its IDs in both cases. A plugin with no dismissal store ignores the field. Apply both
  rules with `pluginsdk.ApplyRecommendationVisibility` before pagination.

**Filter Criteria**:

The `RecommendationFilter` message supports comprehensive filtering with 16 fields organized by priority:

**Core Filter Fields (1-7)**:

| Field           | Type   | Description                                            |
| --------------- | ------ | ------------------------------------------------------ |
| `provider`      | string | Filter by cloud provider (aws, azure, gcp, kubernetes) |
| `region`        | string | Filter by deployment region                            |
| `resource_type` | string | Filter by resource type (e.g., "ec2", "ebs")           |
| `category`      | enum   | Filter by recommendation category                      |
| `action_type`   | enum   | Filter by recommended action type                      |
| `sku`           | string | Filter by SKU/instance type (e.g., "t2.medium", "gp2") |
| `tags`          | map    | Filter by resource metadata/tags                       |

**P0: Must-Have Filter Fields (8-10)**:

| Field                   | Type   | Description                                                   |
| ----------------------- | ------ | ------------------------------------------------------------- |
| `priority`              | enum   | Filter by priority level (LOW, MEDIUM, HIGH, CRITICAL)        |
| `min_estimated_savings` | double | Only return recommendations saving at least this amount       |
| `source`                | string | Filter by source (aws-cost-explorer, kubecost, azure-advisor) |

**P1: Enterprise Scale Filter Fields (11-13)**:

| Field        | Type   | Description                                                  |
| ------------ | ------ | ------------------------------------------------------------ |
| `account_id` | string | Filter by cloud account/subscription/project ID              |
| `sort_by`    | enum   | Sort by: ESTIMATED_SAVINGS, PRIORITY, CREATED_AT, CONFIDENCE |
| `sort_order` | enum   | ASC or DESC (default varies by sort_by)                      |

**P2: Advanced Filter Fields (14-16)**:

| Field                  | Type   | Description                                               |
| ---------------------- | ------ | --------------------------------------------------------- |
| `min_confidence_score` | double | Only return recommendations with confidence >= this value |
| `max_age_days`         | int32  | Only return recommendations created within N days         |
| `resource_id`          | string | Filter for specific resource by ID                        |

**Common Filtering Patterns**:

- **High-impact triage**: `priority=CRITICAL`, `min_estimated_savings=100.0`
- **Instance upgrades**: `sku="t2.medium"`, `action_type=RIGHTSIZE`
- **Multi-account focus**: `account_id="123456789012"`, `sort_by=ESTIMATED_SAVINGS`
- **Automation pipeline**: `min_confidence_score=0.8`, `max_age_days=7`
- **Source-specific review**: `source="kubecost"`, `provider="kubernetes"`

**Recommendation Categories**:

- `COST`: Cost optimization suggestions (rightsizing, termination, etc.)
- `PERFORMANCE`: Performance improvement suggestions
- `SECURITY`: Security posture improvements
- `RELIABILITY`: Reliability and resilience improvements

**Recommendation Action Types**:

| Action Type           | Value | Description                                           |
| --------------------- | ----- | ----------------------------------------------------- |
| `UNSPECIFIED`         | 0     | Default/unknown action type                           |
| `RIGHTSIZE`           | 1     | Resize to a more appropriate SKU/size                 |
| `TERMINATE`           | 2     | Delete unused or idle resources                       |
| `PURCHASE_COMMITMENT` | 3     | Purchase reserved instances or savings plans          |
| `ADJUST_REQUESTS`     | 4     | Adjust resource requests (Kubernetes)                 |
| `MODIFY`              | 5     | Generic configuration modification                    |
| `DELETE_UNUSED`       | 6     | Delete unused/orphaned resources (volumes, snapshots) |
| `MIGRATE`             | 7     | Move workloads to different regions/zones/SKUs        |
| `CONSOLIDATE`         | 8     | Combine multiple resources into fewer, larger ones    |
| `SCHEDULE`            | 9     | Start/stop resources on schedule (dev/test)           |
| `REFACTOR`            | 10    | Architectural changes (e.g., move to serverless)      |
| `OTHER`               | 11    | Provider-specific catch-all                           |

**Backward Compatibility**:

The `RecommendationActionType` enum is designed for forward and backward compatibility:

- **Adding new values**: New enum values (7-11) were added without breaking existing plugins
- **Old plugins**: Continue to work without modification, returning action types 0-6
- **New plugins**: Can use all 12 action types for better categorization
- **Unknown values**: Proto3 preserves unknown enum values as numeric representations
- **Filtering**: Clients can filter by any action type; unrecognized types are handled gracefully

**Example Implementation**:

```go
func (s *Server) GetRecommendations(ctx context.Context, req *pbc.GetRecommendationsRequest) (*pbc.GetRecommendationsResponse, error) {
    // Check if plugin implements recommendations functionality
    if recsProvider, ok := s.plugin.(RecommendationsProvider); ok {
        return recsProvider.GetRecommendations(ctx, req)
    }
    // Optional RPC - return empty list if not supported
    return &pbc.GetRecommendationsResponse{
        Recommendations: []*pbc.Recommendation{},
        Summary: &pbc.RecommendationSummary{
            TotalRecommendations: 0,
        },
    }, nil
}
```

**Example Client Usage**:

```go
// P0: High-impact triage - show critical recommendations saving at least $100/month
req := &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        Priority:            pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_CRITICAL,
        MinEstimatedSavings: 100.0,
        SortBy:              pbc.RecommendationSortBy_RECOMMENDATION_SORT_BY_ESTIMATED_SAVINGS,
        SortOrder:           pbc.SortOrder_SORT_ORDER_DESC,
    },
    ProjectionPeriod: "monthly",
}

// P0: Multi-source environment - focus on Kubecost recommendations
req = &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        Source:   "kubecost",
        Provider: "kubernetes",
        Category: pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
    },
}

// P1: Enterprise multi-account - recommendations for specific AWS account
req = &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        Provider:  "aws",
        AccountId: "123456789012",
        SortBy:    pbc.RecommendationSortBy_RECOMMENDATION_SORT_BY_ESTIMATED_SAVINGS,
        SortOrder: pbc.SortOrder_SORT_ORDER_DESC,
    },
}

// P2: Automation pipeline - high confidence, recent recommendations only
req = &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        MinConfidenceScore: 0.8,  // Only highly confident recommendations
        MaxAgeDays:         7,    // Created in the last week
        ActionType:         pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_RIGHTSIZE,
    },
}

// P2: Specific resource lookup - get recommendations for one instance
req = &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        ResourceId: "i-0abc123def456789",
        Provider:   "aws",
    },
}

// Combined: Instance type upgrades for production with significant savings
req = &pbc.GetRecommendationsRequest{
    Filter: &pbc.RecommendationFilter{
        Provider:            "aws",
        ResourceType:        "ec2",
        Sku:                 "t2.medium",
        Tags:                map[string]string{"env": "production"},
        MinEstimatedSavings: 50.0,
        SortBy:              pbc.RecommendationSortBy_RECOMMENDATION_SORT_BY_PRIORITY,
        SortOrder:           pbc.SortOrder_SORT_ORDER_DESC,
    },
    ProjectionPeriod: "monthly",
}
```

#### Spot Recommendations

A recommendation can say that its recommended target is spot capacity and how risky that is. Two optional
fields on `Recommendation` carry the facts, and they mean the same as the fields of the same name on
`GetProjectedCostResponse`:

| Field                          | Number | Meaning                                                                    |
| ------------------------------ | ------ | -------------------------------------------------------------------------- |
| `pricing_category`             | 20     | Pricing model of the recommended target state. `DYNAMIC` means spot.       |
| `spot_interruption_risk_score` | 21     | Interruption probability of the recommended spot target, 0.0 to 1.0.       |

Rules:

- `UNSPECIFIED` (the default) means the recommendation says nothing about its pricing model.
- A risk of `0.0` means unknown and is valid for every category. A value within 1e-9 of zero counts as `0.0`.
- A non-zero risk requires `pricing_category` `DYNAMIC`, must be finite, and must not exceed 1.0.
- `action_type` is not constrained. Keep using `MODIFY` or `MIGRATE`; there is no spot action type.
- Savings stay in `impact`. Hosts annotate a recommendation with the risk and never reorder by it.
- The category describes the recommended target state, not the current one.

```go
rec := &pbc.Recommendation{
    Id:         "rec-1",
    Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
    ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
    Resource:   &pbc.ResourceRecommendationInfo{Id: "resource-1", Provider: "custom"},
    Impact:     &pbc.RecommendationImpact{EstimatedSavings: 62, Currency: "USD"},

    PricingCategory:           pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC,
    SpotInterruptionRiskScore: 0.12,
}
if err := pluginsdk.ValidateRecommendation(rec); err != nil {
    if errors.Is(err, pluginsdk.ErrRecommendationSpotInvalidCategory) {
        // a non-zero risk was set without DYNAMIC pricing
    }
    return nil, err
}
```

`ValidateRecommendation` returns `ErrRecommendationSpotInvalidValue` for a NaN, infinite, negative (below the
-1e-9 tolerance), or above-one risk and `ErrRecommendationSpotInvalidCategory` for a non-zero risk without
`DYNAMIC`. The Standard conformance check `RPCCorrectness_GetRecommendationsSpot` applies the same rule to
the recommendations it reads, up to 100 pages. It skips plugins that declare capabilities without
`PLUGIN_CAPABILITY_RECOMMENDATIONS`. Plugins that declare no capabilities are checked, and pass if their
first page returns `Unimplemented`. A plugin that declares `PLUGIN_CAPABILITY_RECOMMENDATIONS` and returns
`Unimplemented` fails. The scorer request validator does not apply it: a scorer receives the fields
as sent and handles its own data.

**Upgrading**: the change is additive and ships in a minor release. Plugins that leave both fields unset
stay valid, and hosts that do not know the fields ignore them. A host reads the two typed values instead
of parsing `metadata` keys; a plugin sets them in place of any spot-specific `metadata` convention.

#### Recommendation Impact Metrics

A recommendation can report its sustainability effect next to its money effect. Two lists on
`RecommendationImpact` mirror `current_cost` and `projected_cost`, and use the same `ImpactMetric` message that
projected and actual cost results carry:

| Field                      | Number | Meaning                                                              |
| -------------------------- | ------ | -------------------------------------------------------------------- |
| `current_impact_metrics`   | 9      | The resource's metrics as it is now, over `projection_period`.       |
| `projected_impact_metrics` | 10     | The same metrics after the recommendation is applied, same period.   |

Each entry uses the canonical unit of its kind, matched exactly:

| Kind                             | Unit    |
| -------------------------------- | ------- |
| `METRIC_KIND_CARBON_FOOTPRINT`   | `gCO2e` |
| `METRIC_KIND_ENERGY_CONSUMPTION` | `kWh`   |
| `METRIC_KIND_WATER_USAGE`        | `L`     |

Reading rules:

- An empty list means the metrics are unknown, not zero. A value of `0` is a real zero.
- A kind present in only one list has no comparison. Hosts must not read the missing side as zero.
- The change for a kind is projected minus current; a negative change is a reduction. There is no separate
  delta field.
- The lists are never summed into, or compared with, `estimated_savings` or the cost fields. A recommendation
  may save money and raise emissions, or the reverse.

```go
impact := &pbc.RecommendationImpact{
    EstimatedSavings: 18,
    Currency:         "USD",
    ProjectionPeriod: "monthly",
    CurrentImpactMetrics: []*pbc.ImpactMetric{
        pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200),
        pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION, 14.5),
    },
    ProjectedImpactMetrics: []*pbc.ImpactMetric{
        pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950),
    },
}
if err := pluginsdk.ValidateRecommendationImpact(impact); err != nil {
    if errors.Is(err, pluginsdk.ErrRecommendationImpactMetricInvalidUnit) {
        // an entry used a unit other than its kind's canonical unit
    }
    return nil, err
}
```

`NewImpactMetric` fills in the canonical unit, and `CanonicalImpactMetricUnit` returns it for a kind (`""` for
`UNSPECIFIED`). `ValidateRecommendationImpact`, and so `ValidateRecommendation`, check the lists only when one
is set, and stop at the first failure: the current list before the projected list, entries in order, and each
entry in this order:

| Error                                        | Raised when                                     |
| -------------------------------------------- | ----------------------------------------------- |
| `ErrRecommendationImpactMetricNil`           | An entry is null                                |
| `ErrRecommendationImpactMetricInvalidKind`   | The kind is `UNSPECIFIED` or has no unit        |
| `ErrRecommendationImpactMetricInvalidValue`  | The value is negative, NaN, or infinite         |
| `ErrRecommendationImpactMetricInvalidUnit`   | The unit is not the kind's canonical unit       |
| `ErrRecommendationImpactMetricDuplicateKind` | A kind appears twice in one list                |

Messages start with the list and index, for example `projected_impact_metrics[1]:`. The Standard conformance
check `RPCCorrectness_GetRecommendationsSpot` applies the same rule to every recommendation it reads, so a
plugin that never sets the lists passes unchanged. The scorer request validator does not apply it.

**Upgrading**: the change is additive and ships in a minor release. Plugins that leave both lists empty stay
valid, and hosts that do not know the fields ignore them.

#### DismissRecommendation RPC

Dismisses a recommendation so it stays out of later GetRecommendations responses
unless the request sets `include_dismissed`. `excluded_recommendation_ids` still omits that ID.
This is an **optional RPC** - plugins that don't support dismissals should return `Unimplemented`.
For stateless plugins, use `excluded_recommendation_ids` in GetRecommendationsRequest instead.

**Request**: `DismissRecommendationRequest`

```protobuf
message DismissRecommendationRequest {
  string recommendation_id = 1;           // ID of recommendation to dismiss
  DismissalReason reason = 2;             // Reason for dismissal
  string custom_reason = 3;               // Custom reason text (for DISMISSAL_REASON_OTHER)
  string dismissed_by = 4;                // User/system that dismissed (for audit)
  google.protobuf.Timestamp expires_at = 5; // When dismissal expires (optional)
}
```

**Response**: `DismissRecommendationResponse`

```protobuf
message DismissRecommendationResponse {
  bool success = 1;    // Whether dismissal was successful
  string message = 2;  // Status message or error details
  google.protobuf.Timestamp dismissed_at = 3;  // When the dismissal was recorded
  optional google.protobuf.Timestamp expires_at = 4;  // When the dismissal expires (if set)
}
```

**Dismissal Reasons**:

| Reason                                  | Description                                  |
| --------------------------------------- | -------------------------------------------- |
| `DISMISSAL_REASON_NOT_APPLICABLE`       | Recommendation not applicable to use case    |
| `DISMISSAL_REASON_ALREADY_IMPLEMENTED`  | Already implemented through other means      |
| `DISMISSAL_REASON_BUSINESS_CONSTRAINT`  | Business requirements prevent implementation |
| `DISMISSAL_REASON_TECHNICAL_CONSTRAINT` | Technical constraints prevent implementation |
| `DISMISSAL_REASON_DEFERRED`             | Deferred for later implementation            |
| `DISMISSAL_REASON_INACCURATE`           | Recommendation based on incorrect data       |
| `DISMISSAL_REASON_OTHER`                | Other reason (requires custom_reason)        |

**Implementation Notes**:

- **Optional RPC**: Return `codes.Unimplemented` if your plugin doesn't support dismissals
- Dismissals may be temporary (using `expires_at`) or permanent
- Use `dismissed_by` for audit trails in enterprise environments
- Dismissed recommendations should not appear in subsequent GetRecommendations calls unless
  the request sets `include_dismissed`
- IDs in `excluded_recommendation_ids` stay omitted whether or not `include_dismissed` is set
- Validate that `recommendation_id` exists before dismissing
- Return `NotFound` if the recommendation doesn't exist
- Return `InvalidArgument` if `custom_reason` is empty when reason is `OTHER`

**Example Implementation**:

```go
func (s *Server) DismissRecommendation(ctx context.Context, req *pbc.DismissRecommendationRequest) (*pbc.DismissRecommendationResponse, error) {
    // Check if plugin implements dismissal functionality
    if dismisser, ok := s.plugin.(RecommendationDismisser); ok {
        return dismisser.DismissRecommendation(ctx, req)
    }
    // Optional RPC - return Unimplemented if not supported
    return nil, status.Error(codes.Unimplemented, "plugin does not support DismissRecommendation")
}
```

**Client Usage Examples**:

```go
// Dismiss a recommendation as not applicable
req := &pbc.DismissRecommendationRequest{
    RecommendationId: "rec-abc123",
    Reason:           pbc.DismissalReason_DISMISSAL_REASON_NOT_APPLICABLE,
    DismissedBy:      "user@example.com",
}

// Dismiss with custom reason
req = &pbc.DismissRecommendationRequest{
    RecommendationId: "rec-xyz789",
    Reason:           pbc.DismissalReason_DISMISSAL_REASON_OTHER,
    CustomReason:     "Resource is being migrated next quarter",
    DismissedBy:      "ops-team",
}

// Temporary dismissal (expires in 30 days)
expiresAt := timestamppb.New(time.Now().Add(30 * 24 * time.Hour))
req = &pbc.DismissRecommendationRequest{
    RecommendationId: "rec-def456",
    Reason:           pbc.DismissalReason_DISMISSAL_REASON_DEFERRED,
    DismissedBy:      "finance@example.com",
    ExpiresAt:        expiresAt,
}
```

#### GetBudgets RPC

Returns budget information from cloud cost management services. This is an **optional RPC** -
plugins that don't support budgets should return `Unimplemented`.

**Request**: `GetBudgetsRequest`

```protobuf
message GetBudgetsRequest {
  BudgetFilter filter = 1;        // Optional filtering criteria
  bool include_status = 2;        // Whether to include current spend status
}
```

**Response**: `GetBudgetsResponse`

```protobuf
message GetBudgetsResponse {
  repeated Budget budgets = 1;     // List of budget information
  BudgetSummary summary = 2;       // Aggregated statistics
}
```

**Implementation Notes**:

- **Optional RPC**: Return `codes.Unimplemented` if your plugin doesn't support budgets
- Use `include_status=false` for faster responses when status data isn't needed
- Support provider filtering via `BudgetFilter.providers`
- Budget data should be real-time or near real-time (not cached for hours)
- Response time target: **<5 seconds** for typical budget queries
- Return `InvalidArgument` for invalid filter criteria

**Budget Data Structure**:

```protobuf
message Budget {
  string id = 1;                    // Unique budget identifier
  string name = 2;                  // Human-readable name
  string source = 3;                // Provider identifier ("aws-budgets", "gcp-billing", etc.)
  BudgetAmount amount = 4;          // Spending limit and currency
  BudgetPeriod period = 5;          // Time period (monthly, quarterly, etc.)
  BudgetFilter filter = 6;          // Scope restrictions
  repeated BudgetThreshold thresholds = 7; // Alert thresholds
  BudgetStatus status = 8;          // Current spend status (if requested)
}
```

**Example Implementation**:

```go
func (s *Server) GetBudgets(ctx context.Context, req *pbc.GetBudgetsRequest) (*pbc.GetBudgetsResponse, error) {
    // Check if plugin implements budget functionality
    if budgetsProvider, ok := s.plugin.(BudgetsProvider); ok {
        return budgetsProvider.GetBudgets(ctx, req)
    }
    // Optional RPC - return Unimplemented if not supported
    return nil, status.Error(codes.Unimplemented, "plugin does not support GetBudgets")
}
```

## Usage Source Plugins

A **usage source** reports how much CPU and memory Kubernetes workloads request or consume, backed
by the Kubernetes API, Prometheus, Datadog, or a similar system. It carries no prices. Instead it
serves `UsageSourceService.GetStats` (`proto/finfocus/v1/usage.proto`), which returns usage rows and
the priceable resources (nodes, control planes) that the workloads run on. Hosts price those
resources through ordinary cost-source plugins and join them with the usage rows on the node name.

### The `UsageSourceProvider` Interface

```go
type UsageSourceProvider interface {
    GetStats(ctx context.Context, req *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error)
}
```

Embed `*pluginsdk.BasePlugin` so your struct satisfies the required `Plugin` interface, then
implement `GetStats`. `pluginsdk.Serve` (and `pluginsdk.Run`) detects the interface and registers
`UsageSourceService` over gRPC and Connect, including the Connect health check. Return gRPC status
errors (`InvalidArgument`, `PermissionDenied`, `Unauthenticated`); the SDK keeps the same code and
message on both transports.

### Declare Capabilities Explicitly

Capability auto-discovery infers `PLUGIN_CAPABILITY_USAGE_STATS` from `GetStats`, but it also always
reports the four pricing capabilities that the `Plugin` interface implies. A usage-only plugin must
therefore declare its capabilities explicitly, or hosts cannot tell it apart from a pricing plugin:

```go
info := pluginsdk.NewPluginInfo("k8s-usage", "v1.0.0",
    pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_USAGE_STATS),
)
```

If a usage source starts without explicit `PluginInfo.Capabilities` and does not implement
`PluginInfoProvider`, `Serve` logs one warning at startup.

### Testing a Usage Source

The `sdk/go/testing` package provides `ValidateGetStatsRequest`, `ValidateStatsResponse`, and an
in-memory `UsageSourceHarness`. See [sdk/go/testing/README.md](sdk/go/testing/README.md).

For subject keys, metrics, units, historical versus run-rate mode, and priceable-resource tagging,
see [docs/usage-source.md](docs/usage-source.md).

## Allocator Plugins

An **allocator** divides priced infrastructure across the workloads that use it. It serves
`AllocatorService.Allocate` (`proto/finfocus/v1/allocation.proto`). The host collects usage from a
usage source, prices the priceable resources through cost-source plugins, and sends both to the
allocator together with an opaque, allocator-owned JSON policy. The allocator returns workload
rows, one idle row per priced node, and cluster rows for shared infrastructure.

The specification fixes the contract and its invariants, not the algorithm. See
[docs/allocator.md](docs/allocator.md) for the complete semantics.

### Writing an allocator

```go
type AllocatorProvider interface {
    Allocate(ctx context.Context, req *pbc.AllocateRequest) (*pbc.AllocateResponse, error)
}
```

Embed `*pluginsdk.BasePlugin` so your struct satisfies the required `Plugin` interface, then
implement `Allocate`. `pluginsdk.Serve` (and `pluginsdk.Run`) detects the interface and registers
`AllocatorService` over gRPC and Connect, including the Connect health check. A plugin may serve
`GetStats` and `Allocate` together.

Start `Allocate` with the SDK helpers, in this order. Each returns an error that already carries
`codes.InvalidArgument`, so you can return it unchanged:

```go
type myPolicy struct {
    Version   int `json:"version"`
    NodeSplit struct {
        CPUWeight float64 `json:"cpu_weight"`
    } `json:"node_split"`
}

func (a *myAllocator) Allocate(ctx context.Context, req *pbc.AllocateRequest) (*pbc.AllocateResponse, error) {
    if err := pluginsdk.ValidateAllocateRequest(req); err != nil {
        return nil, err
    }

    policy := myPolicy{Version: 1}
    policy.NodeSplit.CPUWeight = 0.5
    if err := pluginsdk.DecodePolicy(req.GetPolicyJson(), &policy); err != nil {
        return nil, err // names the unknown field's path, such as node_split.cpu
    }
    if policy.Version != 1 {
        return nil, status.Errorf(codes.InvalidArgument, "unsupported policy version %d", policy.Version)
    }

    currency, err := pluginsdk.ResolveCurrency(req.GetPriced())
    if err != nil {
        return nil, err
    }

    effective, _ := json.Marshal(policy)
    digest := sha256.Sum256(effective)
    rows := a.split(req, policy, currency) // your allocation math
    return &pbc.AllocateResponse{
        Rows:                rows,
        EffectivePolicyJson: effective,
        PolicyDigest:        hex.EncodeToString(digest[:]),
    }, nil
}
```

Your rows must satisfy the invariants hosts verify:

- **Conservation.** Row totals sum to the cost of the `priced = true` entries within
  `max(1e-6 × |expected|, 1e-9)`.
- **Portions add up.** `total_cost = cpu_cost + mem_cost`, except on `__cluster__` rows.
- **No negative cost**, even when workloads request more than a node can allocate.
- **Idle rows.** Exactly one `__idle__` row per priced node (`subject["node"]` equals the node's
  `resource.id`), even when idle is zero. Unpriced nodes need none; give their workloads zero-cost
  rows with a note.
- **Cluster rows.** Put a control plane (`tags.kind = "cluster"`) or any other non-node priced
  resource in a `__cluster__` row. Such rows may carry all cost in `total_cost`.
- **One currency.** Every row carries the resolved currency.

Never fall back to defaults on a bad policy, and make sure an empty `policy_json` and `{}` produce
the same effective policy and digest.

The compiled version of this pattern is `ExampleAllocatorProvider` in
`sdk/go/pluginsdk/example_test.go`.

### Declare Capabilities Explicitly

Capability auto-discovery infers `PLUGIN_CAPABILITY_ALLOCATION` from `Allocate`, but it also always
reports the four pricing capabilities that the `Plugin` interface implies. An allocation-only plugin
must therefore declare its capabilities explicitly:

```go
info := pluginsdk.NewPluginInfo("k8s-allocator", "v1.0.0",
    pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_ALLOCATION),
)
```

If an allocator starts without explicit `PluginInfo.Capabilities` and does not implement
`PluginInfoProvider`, `Serve` logs one warning at startup. Legacy hosts see
`supports_allocation=true` in the metadata.

### Testing an Allocator

`plugintesting.RunAllocatorConformance(t, impl)` serves your allocator over an in-memory
`AllocatorHarness` and runs fifteen named subtests. Each allocation scenario checks that the call
succeeds, that `ValidateAllocateResponse` passes, and that `CheckConservation` holds:

| Subtest | What it checks |
| ------- | -------------- |
| `single_node` | One priced node with two workloads |
| `three_nodes` | Three priced nodes with workloads on each |
| `empty_cluster` | No workloads: idle rows carry all node cost |
| `fully_packed_node` | Requests equal allocatable; the idle row is still present |
| `unpriced_node` | Only the priced node needs an idle row |
| `control_plane` | A priced control plane produces at least one `__cluster__` row |
| `over_requested_node` | Requests exceed allocatable; idle stays non-negative |
| `policy_unknown_field` | An unknown top-level key is rejected with `InvalidArgument` naming it |
| `policy_unknown_version` | `version` 2147483647 is rejected with `InvalidArgument` |
| `empty_request` | No rows, a 64-character hex digest, and an object policy with integer `version` |
| `fingerprint_stable` | Identical requests yield identical digests and policies |
| `fingerprint_empty_equals_braces` | Empty `policy_json` and `{}` yield one digest |
| `row_provenance` | A row with `allocated_method_id` also has `allocated_resource_id` |
| `period_echoed` | A request `start` and `end` come back exactly in the response |
| `selector_keeps_invariants` | A non-empty `selector` still satisfies every invariant and conservation |

The assertions are policy-agnostic: the suite derives bad policies from your allocator's own
effective policy, so it works with any schema.

```go
func TestMyAllocatorConformance(t *testing.T) {
    plugintesting.RunAllocatorConformance(t, &myAllocator{BasePlugin: pluginsdk.NewBasePlugin("alloc")})
}
```

Use `plugintesting.NewAllocatorHarness(impl)` directly for your own scenarios. See
[sdk/go/testing/README.md](sdk/go/testing/README.md#allocator-conformance).

## Contract Commitments

A billing plugin that knows its account's reservations, savings plans, or committed use discounts
can deliver them as FOCUS Contract Commitment records through
`SupplementalDatasetService.GetContractCommitments` (`proto/finfocus/v1/supplemental.proto`).
Implement `pluginsdk.ContractCommitmentProvider`; `Serve` registers the service over gRPC and
Connect and infers `PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS`. Build records with
`ContractCommitmentBuilder`, then in the handler validate the request, filter with
`ContractCommitmentMatchesWindow`, and page with `PaginateContractCommitments`. Prove the
implementation with `plugintesting.RunContractCommitmentConformance`. See
[docs/supplemental-datasets.md](docs/supplemental-datasets.md) and the
[pluginsdk README](sdk/go/pluginsdk/README.md#serving-contract-commitments-supplementaldatasetservice).

## Support Lifecycle, License Model, and Source Services

These optional fields and services let a pricing plugin tell a host when a price will change, what a
license arrangement costs, and which licenses and vulnerabilities apply to a resource. Every addition is
optional, advisory, and never summed into the primary cost. A plugin that sets none of them keeps working
unchanged. The full rules are in [docs/support-lifecycle.md](docs/support-lifecycle.md),
[docs/license-model.md](docs/license-model.md), and [docs/vulnerability-source.md](docs/vulnerability-source.md).

### Support lifecycle on cost responses

Set `support_lifecycle` on `GetProjectedCostResponse` (field 19) or `EstimateCostResponse` (field 9). It
lists up to 16 `SupportPhaseWindow` entries in chronological order. Each window has a phase (`STANDARD`,
`EXTENDED`, or `END_OF_LIFE`), optional inclusive `start` and exclusive `end` dates, and an optional
`monthly_cost` for the whole resource in that phase. An unset cost is unknown, and zero is a real price.

Hosts read the lifecycle with `pluginsdk.SupportPhaseAt`, `NextSupportTransition`, `TimeToEndOfLife`, and
`SupportPhaseMismatch`, or the matching TypeScript readers. Each takes the time as an argument and never reads
the clock. Two windows may both be `EXTENDED`, for example the two AWS extended tiers, and list order tells
them apart. Validation rejects a window with an unspecified phase, a negative or non-finite cost, dates that
contradict list order, and a lifecycle on a dry-run response.

### License model on cost responses

Set `license_model` and the two prices on either cost response. `license_included_monthly_cost` and
`bring_your_own_monthly_cost` are optional doubles: unset means not priced, and zero is a real price. Both
prices are whole-resource monthly costs on the same basis as `cost_per_month`. A host can show what switching
would cost by subtracting one price from the other, and it should label that saving as conditional on a
license being available.

Use `LICENSE_MODEL_NONE` for a resource that carries no license fee. Do not use `UNSPECIFIED` for that case,
because `UNSPECIFIED` means the plugin did not say. Never infer the model from the presence of a price.

### License recommendations

A recommendation names the license it assumes in `target_license_model`. The target is valid only on a
`MODIFY` or `MIGRATE` action. Emit one only when the plugin, or a source it trusts, knows the organization
holds that license. Otherwise report the two prices and leave the recommendation out. Place the saving in
`impact`, never in a license field.

```go
rec := pluginsdk.NewLicenseRecommendation(
    "vm-42-byol", pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, 350, "USD",
)
// The helper fills a placeholder resource; set the one the recommendation concerns.
rec.Resource = &pbc.ResourceRecommendationInfo{Id: "vm-42", Provider: "azure"}
if err := pluginsdk.ValidateRecommendation(rec); err != nil {
    return nil, err
}
```

### The three source services

A source is a separate gRPC service that answers for a batch of `ProductLookup` items. Each item is a
resource descriptor with optional `product` and `version` hints taken from the cost response. Results align
one to one with the items, in order. A result holds an answer, a per-item `ResourceError`, or neither. Neither
means the source does not know the product, which is a normal answer. A batch holds 1 to 100 items.

| Source | Interface | Capability | Answers |
| --- | --- | --- | --- |
| Lifecycle | `pluginsdk.SupportLifecycleSourceProvider` | `PLUGIN_CAPABILITY_LIFECYCLE_SOURCE` (21) | Dates and phases only. Costs are never set. |
| Vulnerabilities | `pluginsdk.VulnerabilitySourceProvider` | `PLUGIN_CAPABILITY_VULNERABILITY_SOURCE` (23) | Counts per CVSS v3 band. Each count is optional, so unset is unknown and zero is none known. |
| License entitlements | `pluginsdk.LicenseEntitlementProvider` | `PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS` (22) | Licenses the organization owns, with optional `consumed` and `available`. Paged. |

`Serve` registers each service on gRPC and Connect when the plugin implements its provider, and infers the
matching capability. Inference also adds the four pricing capabilities, so a source-only plugin should set
`PluginInfo.Capabilities` explicitly, or `Serve` logs a warning. Hosts validate every answer before they use
it, with `pluginsdk.ValidateGetSupportLifecyclesResponse`, `ValidateGetVulnerabilitiesResponse`, or
`ValidateGetLicenseEntitlementsResponse`.

Test a source with `plugintesting.RunSupportLifecycleSourceConformance`,
`RunVulnerabilitySourceConformance`, or `RunLicenseEntitlementConformance`. Each runs over an in-memory
connection, and the matching `Mock*Source` types are the reference implementations.

### Coverage maps

A source can advertise which resources it covers so hosts skip it for the rest. Set each map with its option
and the plugin reports it in `GetPluginInfoResponse`:

| Map | Field | Option |
| --- | --- | --- |
| `supported_resources` | 8 | `pluginsdk.WithSupportedResources` (pricing plugin) |
| `supported_lifecycle` | 9 | `pluginsdk.WithSupportedLifecycle` (lifecycle source) |
| `supported_vulnerabilities` | 10 | `pluginsdk.WithSupportedVulnerabilities` (vulnerability source) |

The resource-type format is the same for all three. On `supported_lifecycle` and
`supported_vulnerabilities`, `billing_modes` and `regions` must be empty. On `supported_resources`
those lists are optional exact filters. A host skips a source only when the map has a key for the
resource's provider and no entry matches its resource type (`pluginsdk.AdvertisesLifecycle` and
`AdvertisesVulnerabilities`). A missing map or a missing key means the host asks the source. The license
entitlement service has no coverage map, because it is not resource-scoped.

## Policy Source

A plugin can report which of its own rules each planned resource passes or fails. Implement
`pluginsdk.PolicySourceProvider`, and `Serve` registers `PolicySourceService` and infers
`PLUGIN_CAPABILITY_POLICY_SOURCE` (24). The request holds resource descriptors, not product lookups, and
no price. Never report a pass for a resource you could not evaluate. See
[docs/policy-source.md](docs/policy-source.md) for the contract, a minimal plugin, and testing.

## Cost Event Source

A plugin can expose a stateless, read-only, cursor-polled feed of normalized cost events (budget
thresholds, runaway AI token spikes, cost anomalies, and commitment expiries). Implement
`pluginsdk.CostEventSourceProvider`, and `Serve` registers `CostEventSourceService` and infers
`PLUGIN_CAPABILITY_COST_EVENT_SOURCE` (26). Validate requests with `ValidateListCostEventsRequest`,
filter with `CostEventMatchesFilter`, and paginate with `PaginateCostEvents`. See
[docs/cost-event-source.md](docs/cost-event-source.md) for the contract, a minimal plugin, and testing.

## Packaging and Manifest Format

Plugins must follow a standardized packaging format for consistent deployment and discovery.

### Plugin Structure

A FinFocus plugin follows this directory structure:

```text
my-plugin/
├── finfocus-plugin.yaml    # Plugin manifest (required)
├── bin/                      # Plugin binaries
│   ├── plugin-linux-amd64   # Linux x64 binary
│   ├── plugin-darwin-amd64  # macOS x64 binary
│   └── plugin-windows-amd64 # Windows x64 binary
├── README.md                 # Plugin documentation
├── LICENSE                   # License file
└── examples/                 # Usage examples (optional)
    ├── config.yaml
    └── requests/
        ├── actual-cost-request.json
        └── projected-cost-request.json
```

### Manifest Configuration

The `finfocus-plugin.yaml` file contains plugin metadata and configuration:

```yaml
# Plugin manifest version (required)
manifest_version: "1.0"

# Plugin metadata
name: "my-cost-plugin"
version: "1.0.0"
description: "Cost plugin for Custom Cost Source"
author: "Your Name <you@example.com>"
license: "Apache-2.0"
homepage: "https://github.com/yourorg/my-plugin"

# Plugin capabilities
provider: "custom" # Primary provider this plugin supports
resource_types: # List of supported resource types
  - "vm"
  - "storage"
  - "database"
regions: # Supported regions (empty = all)
  - "us-east-1"
  - "us-west-2"
  - "eu-west-1"

# Runtime configuration
runtime:
  protocol: "grpc" # Currently only "grpc" supported
  executable: "bin/plugin-{{.OS}}-{{.ARCH}}"
  port_range: "5000-6000" # Preferred port range

# Authentication requirements
auth:
  required: true
  methods: # Supported auth methods
    - "api_key"
    - "oauth2"
  env_vars: # Required environment variables
    - "CUSTOM_API_KEY"
    - "CUSTOM_API_ENDPOINT"

# Plugin dependencies (optional)
dependencies:
  min_go_version: "1.25"
  external_tools: []

# Health check configuration
health_check:
  enabled: true
  timeout: "30s"
  endpoint: "/health" # HTTP endpoint for health checks
```

### Manifest Field Reference

#### Required Fields

- **`manifest_version`**: Manifest format version (currently "1.0")
- **`name`**: Unique plugin name (lowercase, hyphens allowed)
- **`version`**: Semantic version (e.g., "1.2.3")
- **`description`**: Brief description of plugin functionality
- **`provider`**: Primary cloud provider or cost source
- **`runtime.protocol`**: Communication protocol ("grpc")
- **`runtime.executable`**: Path to plugin binary with template variables

#### Optional Fields

- **`author`**: Plugin author information
- **`license`**: SPDX license identifier
- **`homepage`**: Plugin homepage URL
- **`resource_types`**: Array of supported resource types
- **`regions`**: Array of supported regions (empty = all regions)
- **`runtime.port_range`**: Preferred port range for gRPC server
- **`auth`**: Authentication configuration
- **`dependencies`**: Runtime dependencies
- **`health_check`**: Health check configuration

#### Template Variables

The `runtime.executable` field supports template variables:

- `{{.OS}}`: Target operating system (linux, darwin, windows)
- `{{.ARCH}}`: Target architecture (amd64, arm64)
- `{{.VERSION}}`: Plugin version

Example: `"bin/plugin-{{.OS}}-{{.ARCH}}-{{.VERSION}}"`

### Binary Naming Convention

Plugin binaries should follow this naming pattern:

```text
plugin-<os>-<arch>[-<version>]
```

Examples:

- `plugin-linux-amd64`
- `plugin-darwin-arm64`
- `plugin-windows-amd64-1.0.0`

### Authentication Configuration

Plugins can specify authentication requirements:

```yaml
auth:
  required: true
  methods:
    - "api_key" # API key authentication
    - "oauth2" # OAuth 2.0 flow
    - "jwt" # JWT token
    - "basic" # Basic authentication
    - "cert" # Client certificate
  env_vars:
    - "API_KEY" # Required environment variables
    - "API_ENDPOINT"
  config_file: # Optional config file path
    path: "~/.config/plugin/config.yaml"
    format: "yaml"
```

### Distribution

#### Package Formats

Plugins can be distributed in multiple formats:

1. **Tarball** (`.tar.gz`)

   ```bash
   tar -czf my-plugin-1.0.0.tar.gz my-plugin/
   ```

2. **ZIP Archive** (`.zip`)

   ```bash
   zip -r my-plugin-1.0.0.zip my-plugin/
   ```

3. **Container Image** (Docker)

   ```dockerfile
   FROM scratch
   COPY plugin-linux-amd64 /plugin
   COPY finfocus-plugin.yaml /finfocus-plugin.yaml
   ENTRYPOINT ["/plugin"]
   ```

#### Registry Publishing

Plugins can be published to registries for easy discovery:

```bash
# Publish to plugin registry
finfocus plugin publish my-plugin-1.0.0.tar.gz

# Install from registry
finfocus plugin install my-cost-plugin@1.0.0
```

### Validation

Validate your plugin package before distribution:

```bash
# Validate manifest syntax
finfocus plugin validate finfocus-plugin.yaml

# Test plugin package
finfocus plugin test my-plugin-1.0.0.tar.gz
```

The validation checks:

- Manifest syntax and required fields
- Binary compatibility and architecture
- Authentication configuration
- Resource type format
- Version format compliance

## Example: Minimal Plugin Implementation

This section provides a complete, working plugin implementation that demonstrates all the concepts covered in this guide.

### Project Setup

Create a new Go project for your plugin:

```bash
mkdir my-cost-plugin
cd my-cost-plugin
go mod init github.com/yourorg/my-cost-plugin

# Add dependencies
go get github.com/rshade/finfocus-spec/sdk/go/proto@latest
go get google.golang.org/grpc@latest
go get google.golang.org/protobuf@latest
```

### Complete Code Example

#### main.go

```go
package main

import (
 "context"
 "flag"
 "fmt"
 "log"
 "net"
 "os"
 "os/signal"
 "syscall"
 "time"

 pb "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
 "github.com/rshade/finfocus-spec/sdk/go/pricing"
 "google.golang.org/grpc"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
 "google.golang.org/protobuf/types/known/timestamppb"
)

var (
 port = flag.Int("port", 50051, "The server port")
)

// server implements the CostSourceService
type server struct {
 pb.UnimplementedCostSourceServiceServer
 name string
}

// Name returns the plugin name
func (s *server) Name(ctx context.Context, req *pb.NameRequest) (*pb.NameResponse, error) {
 log.Println("Name RPC called")
 return &pb.NameResponse{
  Name: s.name,
 }, nil
}

// Supports checks if the plugin supports a resource type
func (s *server) Supports(ctx context.Context, req *pb.SupportsRequest) (*pb.SupportsResponse, error) {
 log.Printf("Supports RPC called for provider=%s, resource_type=%s",
  req.Resource.Provider, req.Resource.ResourceType)

 // This example plugin supports "custom" provider with "vm" and "storage" resources
 if req.Resource.Provider != "custom" {
  return &pb.SupportsResponse{
   Supported: false,
   Reason:    fmt.Sprintf("Provider %s not supported", req.Resource.Provider),
  }, nil
 }

 switch req.Resource.ResourceType {
 case "vm", "storage":
  return &pb.SupportsResponse{
   Supported: true,
  }, nil
 default:
  return &pb.SupportsResponse{
   Supported: false,
   Reason:    fmt.Sprintf("Resource type %s not supported", req.Resource.ResourceType),
  }, nil
 }
}

// GetActualCost retrieves historical cost data
func (s *server) GetActualCost(ctx context.Context, req *pb.GetActualCostRequest) (*pb.GetActualCostResponse, error) {
 log.Printf("GetActualCost RPC called for resource_id=%s", req.ResourceId)

 // Validate request
 if req.ResourceId == "" {
  return nil, status.Error(codes.InvalidArgument, "resource_id is required")
 }
 if req.Start == nil || req.End == nil {
  return nil, status.Error(codes.InvalidArgument, "start and end timestamps are required")
 }

 // Mock cost data - replace with actual data source integration
 results := generateMockActualCostData(req.ResourceId, req.Start.AsTime(), req.End.AsTime())

 return &pb.GetActualCostResponse{
  Results: results,
 }, nil
}

// GetProjectedCost calculates projected costs
func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
 log.Printf("GetProjectedCost RPC called for provider=%s, resource_type=%s, sku=%s",
  req.Resource.Provider, req.Resource.ResourceType, req.Resource.Sku)

 // Validate resource
 if err := validateResourceDescriptor(req.Resource); err != nil {
  return nil, err
 }

 // Calculate projected cost based on resource type
 var unitPrice float64
 var billingDetail string

 switch req.Resource.ResourceType {
 case "vm":
  unitPrice = 0.05 // $0.05 per hour
  billingDetail = "on-demand hourly"
 case "storage":
  unitPrice = 0.10 // $0.10 per GB per month
  billingDetail = "standard storage monthly"
 default:
  return nil, status.Error(codes.InvalidArgument, "unsupported resource type")
 }

 // Calculate cost per month (assume 30.44 days)
 hoursPerMonth := 24 * 30.44
 var costPerMonth float64
 if req.Resource.ResourceType == "vm" {
  costPerMonth = unitPrice * hoursPerMonth
 } else {
  costPerMonth = unitPrice // Already monthly rate
 }

 return &pb.GetProjectedCostResponse{
  UnitPrice:     unitPrice,
  Currency:      "USD",
  CostPerMonth:  costPerMonth,
  BillingDetail: billingDetail,
 }, nil
}

// GetPricingSpec returns detailed pricing specification
func (s *server) GetPricingSpec(ctx context.Context, req *pb.GetPricingSpecRequest) (*pb.GetPricingSpecResponse, error) {
 log.Printf("GetPricingSpec RPC called for provider=%s, resource_type=%s",
  req.Resource.Provider, req.Resource.ResourceType)

 // Validate resource
 if err := validateResourceDescriptor(req.Resource); err != nil {
  return nil, err
 }

 // Build pricing spec based on resource type
 spec := &pb.PricingSpec{
  Provider:     req.Resource.Provider,
  ResourceType: req.Resource.ResourceType,
  Sku:          req.Resource.Sku,
  Region:       req.Resource.Region,
  Currency:     "USD",
  Description:  fmt.Sprintf("Pricing for %s %s", req.Resource.Provider, req.Resource.ResourceType),
  Source:       s.name,
  PluginMetadata: map[string]string{
   "plugin_version": "1.0.0",
   "last_updated":   time.Now().Format(time.RFC3339),
  },
 }

 switch req.Resource.ResourceType {
 case "vm":
  spec.BillingMode = string(pricing.PerHour)
  spec.RatePerUnit = 0.05
  spec.MetricHints = []*pb.UsageMetricHint{
   {
    Metric: "vcpu_hours",
    Unit:   "hour",
   },
  }
 case "storage":
  spec.BillingMode = string(pricing.PerGBMonth)
  spec.RatePerUnit = 0.10
  spec.MetricHints = []*pb.UsageMetricHint{
   {
    Metric: "storage_gb_month",
    Unit:   "GB",
   },
  }
 default:
  return nil, status.Error(codes.InvalidArgument, "unsupported resource type")
 }

 return &pb.GetPricingSpecResponse{
  Spec: spec,
 }, nil
}

// validateResourceDescriptor validates the resource descriptor
func validateResourceDescriptor(rd *pb.ResourceDescriptor) error {
 if rd == nil {
  return status.Error(codes.InvalidArgument, "resource descriptor is required")
 }
 if rd.Provider == "" {
  return status.Error(codes.InvalidArgument, "provider is required")
 }
 if rd.ResourceType == "" {
  return status.Error(codes.InvalidArgument, "resource_type is required")
 }
 return nil
}

// generateMockActualCostData creates sample historical cost data
func generateMockActualCostData(resourceID string, start, end time.Time) []*pb.ActualCostResult {
 var results []*pb.ActualCostResult

 // Generate daily cost data points
 current := start
 for current.Before(end) {
  // Mock cost calculation - replace with actual data source
  baseCost := 2.40 // $2.40 per day base cost
  variance := 0.20 * (0.5 - float64(current.Unix()%1000)/1000) // Add some variance
  dailyCost := baseCost + variance

  results = append(results, &pb.ActualCostResult{
   Timestamp:   timestamppb.New(current),
   Cost:        dailyCost,
   UsageAmount: 24.0, // 24 hours
   UsageUnit:   "hour",
   Source:      "my-cost-plugin",
  })

  current = current.AddDate(0, 0, 1) // Next day
 }

 return results
}

func main() {
 flag.Parse()

 // Create gRPC server
 lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
 if err != nil {
  log.Fatalf("Failed to listen: %v", err)
 }

 s := grpc.NewServer()
 pb.RegisterCostSourceServiceServer(s, &server{
  name: "my-cost-plugin",
 })

 log.Printf("Server listening at %v", lis.Addr())

 // Handle graceful shutdown
 c := make(chan os.Signal, 1)
 signal.Notify(c, os.Interrupt, syscall.SIGTERM)

 go func() {
  <-c
  log.Println("Shutting down gRPC server...")
  s.GracefulStop()
 }()

 // Start server
 if err := s.Serve(lis); err != nil {
  log.Fatalf("Failed to serve: %v", err)
 }
}
```

#### go.mod

```go
module github.com/yourorg/my-cost-plugin

go 1.27

require (
 github.com/rshade/finfocus-spec/sdk/go v0.4.6
 google.golang.org/grpc v1.68.0
 google.golang.org/protobuf v1.36.0
)
```

#### finfocus-plugin.yaml

```yaml
manifest_version: "1.0"

name: "my-cost-plugin"
version: "1.0.0"
description: "Example cost plugin demonstrating FinFocus plugin development"
author: "Your Name <you@example.com>"
license: "Apache-2.0"
homepage: "https://github.com/yourorg/my-cost-plugin"

provider: "custom"
resource_types:
  - "vm"
  - "storage"

runtime:
  protocol: "grpc"
  executable: "bin/plugin-{{.OS}}-{{.ARCH}}"
  port_range: "5000-6000"

auth:
  required: false
  methods: []
  env_vars: []

dependencies:
  min_go_version: "1.25"

health_check:
  enabled: false
```

### Building and Running

#### Building the Plugin

```bash
# Build for current platform
go build -o bin/plugin .

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o bin/plugin-linux-amd64 .
GOOS=darwin GOARCH=amd64 go build -o bin/plugin-darwin-amd64 .
GOOS=windows GOARCH=amd64 go build -o bin/plugin-windows-amd64.exe .
```

#### Running the Plugin

```bash
# Run with default port (50051)
./bin/plugin

# Run with custom port
./bin/plugin -port 8080
```

#### Testing the Plugin

You can test the plugin using grpcurl or any gRPC client:

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Test Name RPC
grpcurl -plaintext -import-path . -proto proto/finfocus/v1/costsource.proto \
  localhost:50051 finfocus.v1.CostSourceService.Name

# Test Supports RPC
grpcurl -plaintext -import-path . -proto proto/finfocus/v1/costsource.proto \
  -d '{"resource": {"provider": "custom", "resource_type": "vm"}}' \
  localhost:50051 finfocus.v1.CostSourceService.Supports

# Test GetProjectedCost RPC
grpcurl -plaintext -import-path . -proto proto/finfocus/v1/costsource.proto \
  -d '{"resource": {"provider": "custom", "resource_type": "vm", "sku": "small", "region": "us-east-1"}}' \
  localhost:50051 finfocus.v1.CostSourceService.GetProjectedCost
```

### Plugin Package Structure

```text
my-cost-plugin-1.0.0/
├── finfocus-plugin.yaml
├── bin/
│   ├── plugin-linux-amd64
│   ├── plugin-darwin-amd64
│   └── plugin-windows-amd64.exe
├── README.md
├── LICENSE
└── examples/
    └── requests/
        ├── supports-request.json
        ├── actual-cost-request.json
        └── projected-cost-request.json
```

### Key Implementation Details

1. **Error Handling**: Uses gRPC status codes for structured error reporting
2. **Validation**: Validates all input parameters before processing
3. **Logging**: Includes structured logging for debugging and monitoring
4. **Mock Data**: Demonstrates how to generate sample cost data (replace with real integration)
5. **Graceful Shutdown**: Handles SIGTERM/SIGINT for clean shutdowns
6. **Resource Support**: Shows how to implement resource type filtering
7. **Pricing Logic**: Demonstrates different billing models (hourly vs monthly)

## Testing and Validation

Comprehensive testing ensures your plugin works correctly and integrates smoothly with the FinFocus ecosystem.

### Unit Testing

Create unit tests for each RPC method to verify functionality and edge cases.

#### test/plugin_test.go

```go
package test

import (
 "context"
 "testing"
 "time"

 pb "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
 "github.com/stretchr/testify/assert"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/status"
 "google.golang.org/protobuf/types/known/timestamppb"
)

// Import your plugin server implementation
// import "github.com/yourorg/my-cost-plugin"

func TestName(t *testing.T) {
 server := &server{name: "test-plugin"}

 resp, err := server.Name(context.Background(), &pb.NameRequest{})

 assert.NoError(t, err)
 assert.NotNil(t, resp)
 assert.Equal(t, "test-plugin", resp.Name)
}

func TestSupports(t *testing.T) {
 server := &server{name: "test-plugin"}

 tests := []struct {
  name       string
  resource   *pb.ResourceDescriptor
  wantSupported bool
  wantReason    string
 }{
  {
   name: "supported vm resource",
   resource: &pb.ResourceDescriptor{
    Provider:     "custom",
    ResourceType: "vm",
   },
   wantSupported: true,
   wantReason:    "",
  },
  {
   name: "unsupported provider",
   resource: &pb.ResourceDescriptor{
    Provider:     "aws",
    ResourceType: "ec2",
   },
   wantSupported: false,
   wantReason:    "Provider aws not supported",
  },
  {
   name: "unsupported resource type",
   resource: &pb.ResourceDescriptor{
    Provider:     "custom",
    ResourceType: "database",
   },
   wantSupported: false,
   wantReason:    "Resource type database not supported",
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   req := &pb.SupportsRequest{Resource: tt.resource}
   resp, err := server.Supports(context.Background(), req)

   assert.NoError(t, err)
   assert.NotNil(t, resp)
   assert.Equal(t, tt.wantSupported, resp.Supported)
   if tt.wantReason != "" {
    assert.Equal(t, tt.wantReason, resp.Reason)
   }
  })
 }
}

func TestGetActualCost(t *testing.T) {
 server := &server{name: "test-plugin"}

 tests := []struct {
  name      string
  request   *pb.GetActualCostRequest
  wantError bool
  errorCode codes.Code
 }{
  {
   name: "valid request",
   request: &pb.GetActualCostRequest{
    ResourceId: "test-resource-123",
    Start:      timestamppb.New(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
    End:        timestamppb.New(time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)),
   },
   wantError: false,
  },
  {
   name: "missing resource id",
   request: &pb.GetActualCostRequest{
    Start: timestamppb.New(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
    End:   timestamppb.New(time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)),
   },
   wantError: true,
   errorCode: codes.InvalidArgument,
  },
  {
   name: "missing timestamps",
   request: &pb.GetActualCostRequest{
    ResourceId: "test-resource-123",
   },
   wantError: true,
   errorCode: codes.InvalidArgument,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   resp, err := server.GetActualCost(context.Background(), tt.request)

   if tt.wantError {
    assert.Error(t, err)
    assert.Nil(t, resp)

    st, ok := status.FromError(err)
    assert.True(t, ok)
    assert.Equal(t, tt.errorCode, st.Code())
   } else {
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.NotEmpty(t, resp.Results)

    // Verify result structure
    for _, result := range resp.Results {
     assert.Greater(t, result.Cost, 0.0)
     assert.NotEmpty(t, result.Source)
     assert.NotNil(t, result.Timestamp)
    }
   }
  })
 }
}

func TestGetProjectedCost(t *testing.T) {
 server := &server{name: "test-plugin"}

 tests := []struct {
  name         string
  resource     *pb.ResourceDescriptor
  wantError    bool
  expectedUnit float64
 }{
  {
   name: "vm resource",
   resource: &pb.ResourceDescriptor{
    Provider:     "custom",
    ResourceType: "vm",
    Sku:          "small",
    Region:       "us-east-1",
   },
   wantError:    false,
   expectedUnit: 0.05,
  },
  {
   name: "storage resource",
   resource: &pb.ResourceDescriptor{
    Provider:     "custom",
    ResourceType: "storage",
    Sku:          "standard",
    Region:       "us-east-1",
   },
   wantError:    false,
   expectedUnit: 0.10,
  },
  {
   name: "unsupported resource",
   resource: &pb.ResourceDescriptor{
    Provider:     "custom",
    ResourceType: "database",
   },
   wantError: true,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   req := &pb.GetProjectedCostRequest{Resource: tt.resource}
   resp, err := server.GetProjectedCost(context.Background(), req)

   if tt.wantError {
    assert.Error(t, err)
    assert.Nil(t, resp)
   } else {
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.Equal(t, tt.expectedUnit, resp.UnitPrice)
    assert.Equal(t, "USD", resp.Currency)
    assert.Greater(t, resp.CostPerMonth, 0.0)
    assert.NotEmpty(t, resp.BillingDetail)
   }
  })
 }
}

func TestGetPricingSpec(t *testing.T) {
 server := &server{name: "test-plugin"}

 req := &pb.GetPricingSpecRequest{
  Resource: &pb.ResourceDescriptor{
   Provider:     "custom",
   ResourceType: "vm",
   Sku:          "small",
   Region:       "us-east-1",
  },
 }

 resp, err := server.GetPricingSpec(context.Background(), req)

 assert.NoError(t, err)
 assert.NotNil(t, resp)
 assert.NotNil(t, resp.Spec)

 spec := resp.Spec
 assert.Equal(t, "custom", spec.Provider)
 assert.Equal(t, "vm", spec.ResourceType)
 assert.Equal(t, "per_hour", spec.BillingMode)
 assert.Equal(t, 0.05, spec.RatePerUnit)
 assert.Equal(t, "USD", spec.Currency)
 assert.NotEmpty(t, spec.Description)
 assert.NotEmpty(t, spec.MetricHints)
 assert.Contains(t, spec.PluginMetadata, "plugin_version")
}

// Benchmark tests
func BenchmarkGetProjectedCost(b *testing.B) {
 server := &server{name: "test-plugin"}
 req := &pb.GetProjectedCostRequest{
  Resource: &pb.ResourceDescriptor{
   Provider:     "custom",
   ResourceType: "vm",
   Sku:          "small",
   Region:       "us-east-1",
  },
 }

 b.ResetTimer()
 for i := 0; i < b.N; i++ {
  _, err := server.GetProjectedCost(context.Background(), req)
  if err != nil {
   b.Fatal(err)
  }
 }
}
```

### Integration Testing

Test your plugin against the actual gRPC protocol using a client.

#### test/integration_test.go

```go
package test

import (
 "context"
 "log"
 "net"
 "testing"
 "time"

 pb "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
 "github.com/stretchr/testify/assert"
 "github.com/stretchr/testify/require"
 "google.golang.org/grpc"
 "google.golang.org/grpc/credentials/insecure"
 "google.golang.org/protobuf/types/known/timestamppb"
)

func TestIntegration(t *testing.T) {
 // Start server
 lis, err := net.Listen("tcp", ":0")
 require.NoError(t, err)

 s := grpc.NewServer()
 pb.RegisterCostSourceServiceServer(s, &server{name: "integration-test-plugin"})

 go func() {
  if err := s.Serve(lis); err != nil {
   log.Printf("Server error: %v", err)
  }
 }()
 defer s.Stop()

 // Connect client
 conn, err := grpc.NewClient(
  lis.Addr().String(),
  grpc.WithTransportCredentials(insecure.NewCredentials()),
 )
 require.NoError(t, err)
 defer conn.Close()

 client := pb.NewCostSourceServiceClient(conn)
 ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
 defer cancel()

 // Test Name RPC
 nameResp, err := client.Name(ctx, &pb.NameRequest{})
 require.NoError(t, err)
 assert.Equal(t, "integration-test-plugin", nameResp.Name)

 // Test Supports RPC
 supportsResp, err := client.Supports(ctx, &pb.SupportsRequest{
  Resource: &pb.ResourceDescriptor{
   Provider:     "custom",
   ResourceType: "vm",
  },
 })
 require.NoError(t, err)
 assert.True(t, supportsResp.Supported)

 // Test GetProjectedCost RPC
 projectedResp, err := client.GetProjectedCost(ctx, &pb.GetProjectedCostRequest{
  Resource: &pb.ResourceDescriptor{
   Provider:     "custom",
   ResourceType: "vm",
   Sku:          "small",
   Region:       "us-east-1",
  },
 })
 require.NoError(t, err)
 assert.Greater(t, projectedResp.UnitPrice, 0.0)
 assert.Equal(t, "USD", projectedResp.Currency)

 // Test GetActualCost RPC
 actualResp, err := client.GetActualCost(ctx, &pb.GetActualCostRequest{
  ResourceId: "test-vm-123",
  Start:      timestamppb.New(time.Now().AddDate(0, -1, 0)),
  End:        timestamppb.New(time.Now()),
 })
 require.NoError(t, err)
 assert.NotEmpty(t, actualResp.Results)

 // Test GetPricingSpec RPC
 specResp, err := client.GetPricingSpec(ctx, &pb.GetPricingSpecRequest{
  Resource: &pb.ResourceDescriptor{
   Provider:     "custom",
   ResourceType: "vm",
  },
 })
 require.NoError(t, err)
 assert.NotNil(t, specResp.Spec)
 assert.Equal(t, "custom", specResp.Spec.Provider)
}
```

### Schema Validation

Validate that your plugin generates valid PricingSpec documents.

#### test/schema_test.go

```go
package test

import (
 "encoding/json"
 "testing"

 "github.com/rshade/finfocus-spec/sdk/go/pricing"
 "github.com/stretchr/testify/assert"
 "github.com/stretchr/testify/require"
)

func TestPricingSpecValidation(t *testing.T) {
 tests := []struct {
  name    string
  spec    map[string]interface{}
  wantErr bool
 }{
  {
   name: "valid vm spec",
   spec: map[string]interface{}{
    "provider":      "custom",
    "resource_type": "vm",
    "billing_mode":  "per_hour",
    "rate_per_unit": 0.05,
    "currency":      "USD",
    "description":   "Test VM pricing",
   },
   wantErr: false,
  },
  {
   name: "missing required fields",
   spec: map[string]interface{}{
    "provider":      "custom",
    "resource_type": "vm",
    // missing billing_mode, rate_per_unit, currency
   },
   wantErr: true,
  },
  {
   name: "invalid billing mode",
   spec: map[string]interface{}{
    "provider":      "custom",
    "resource_type": "vm",
    "billing_mode":  "invalid_mode",
    "rate_per_unit": 0.05,
    "currency":      "USD",
   },
   wantErr: true,
  },
  {
   name: "negative rate",
   spec: map[string]interface{}{
    "provider":      "custom",
    "resource_type": "vm",
    "billing_mode":  "per_hour",
    "rate_per_unit": -0.05,
    "currency":      "USD",
   },
   wantErr: true,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   // Convert to JSON bytes
   data, err := json.Marshal(tt.spec)
   require.NoError(t, err)

   // Validate using the schema
   err = pricing.ValidatePricingSpec(data)

   if tt.wantErr {
    assert.Error(t, err)
   } else {
    assert.NoError(t, err)
   }
  })
 }
}

func TestBillingModeValidation(t *testing.T) {
 validModes := []string{
  "per_hour",
  "per_gb_month",
  "per_request",
  "flat",
  "per_day",
  "per_cpu_hour",
 }

 for _, mode := range validModes {
  t.Run(mode, func(t *testing.T) {
   assert.True(t, pricing.IsValidBillingMode(mode))
  })
 }

 invalidModes := []string{
  "per_second",
  "hourly",
  "",
  "invalid",
 }

 for _, mode := range invalidModes {
  t.Run(mode, func(t *testing.T) {
   assert.False(t, pricing.IsValidBillingMode(mode))
  })
 }
}
```

### Conformance Testing

The conformance suite certifies a plugin at three levels: Basic, Standard, and Advanced. Run it
from a test with `pluginsdk.RunConformance`, or with `pluginsdk.RunBasicConformance` and its
siblings.

The checks that send a resource descriptor all send one **sample resource**. The default is
`aws`/`ec2`/`t3.micro`/`us-east-1`, kept so existing callers see no change. It is not a statement
that conformance targets one provider: a plugin that does not price the default should supply a
resource it does price, or every check that sends one fails on the plugin's (correct) rejection:

```go
func TestConformance(t *testing.T) {
    sample := &pbc.ResourceDescriptor{
        Provider:     "custom",
        ResourceType: "instance",
        Sku:          "standard",
        Region:       "region-1",
    }
    result, err := pluginsdk.RunConformance(NewMyPlugin(), pluginsdk.ConformanceLevelStandard,
        pluginsdk.WithSampleResource(sample))
    if err != nil {
        t.Fatalf("conformance did not run: %v", err)
    }
    pluginsdk.PrintConformanceReport(t, result)
    if !result.Passed() {
        t.Fail()
    }
}
```

Replace the values with a resource your plugin prices. The suite validates the sample with the
resource descriptor contract rules first, and copies it for every check.

The `GetActualCost` checks send the sample in `GetActualCostRequest.resource`, together with
`resource_id` and the time window, so a plugin that prices actual cost from list price receives
its pricing inputs. No check sends an actual-cost request without a resource. See
[sdk/go/testing/README.md](sdk/go/testing/README.md#sample-resource) for the full rules.

Report one name, your install name, from both `Name()` and your plugin info. The name checks are
opt-in: pass `pluginsdk.WithExpectedName("my-plugin")` and the suite fails a `Name()` that differs
from the install name, and plugin info whose name differs from `Name()`. See
[sdk/go/testing/README.md](sdk/go/testing/README.md#plugin-name).

Report one spec version from the manifest and from plugin info. Pass the manifest's
`specification.spec_version` as `pluginsdk.WithManifestSpecVersion` and the suite fails when
`GetPluginInfo` names a different version. One leading `v` does not count as a difference.
`pluginsdk.CheckManifestSpecVersion` checks a manifest loaded in a test against the SDK version
the binary was built with. See
[sdk/go/testing/README.md](sdk/go/testing/README.md#manifest-spec-version).

### Load Testing

Test your plugin under realistic load conditions.

#### test/load_test.go

```go
package test

import (
 "context"
 "sync"
 "testing"
 "time"

 pb "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
 "github.com/stretchr/testify/assert"
)

func TestConcurrentRequests(t *testing.T) {
 server := &server{name: "load-test-plugin"}

 const numGoroutines = 50
 const requestsPerGoroutine = 20

 var wg sync.WaitGroup
 errorChan := make(chan error, numGoroutines*requestsPerGoroutine)

 for i := 0; i < numGoroutines; i++ {
  wg.Add(1)
  go func(workerID int) {
   defer wg.Done()

   for j := 0; j < requestsPerGoroutine; j++ {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    _, err := server.GetProjectedCost(ctx, &pb.GetProjectedCostRequest{
     Resource: &pb.ResourceDescriptor{
      Provider:     "custom",
      ResourceType: "vm",
      Sku:          "small",
      Region:       "us-east-1",
     },
    })

    cancel()

    if err != nil {
     errorChan <- err
    }
   }
  }(i)
 }

 wg.Wait()
 close(errorChan)

 // Check for errors
 var errors []error
 for err := range errorChan {
  errors = append(errors, err)
 }

 assert.Empty(t, errors, "Expected no errors during load test, got: %v", errors)
}
```

### Running Tests

#### Test Commands

```bash
# Run all tests
go test ./test/...

# Run tests with verbose output
go test -v ./test/...

# Run only unit tests
go test ./test/ -run TestName

# Run integration tests
go test ./test/ -run TestIntegration

# Run with coverage
go test -cover ./test/...

# Generate coverage report
go test -coverprofile=coverage.out ./test/...
go tool cover -html=coverage.out -o coverage.html

# Run benchmarks
go test -bench=. ./test/...

# Run load tests
go test ./test/ -run TestConcurrentRequests
```

#### Continuous Integration

Create a CI configuration to run tests automatically:

```yaml
# .github/workflows/test.yml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: "1.25"

      - name: Install dependencies
        run: go mod tidy

      - name: Run tests
        run: go test -race -cover ./test/...

      - name: Run benchmarks
        run: go test -bench=. ./test/...
```

### Test Data Management

#### Creating Test Fixtures

```go
// test/fixtures.go
package test

import (
 "time"
 pb "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
 "google.golang.org/protobuf/types/known/timestamppb"
)

func CreateTestResourceDescriptor() *pb.ResourceDescriptor {
 return &pb.ResourceDescriptor{
  Provider:     "custom",
  ResourceType: "vm",
  Sku:          "small",
  Region:       "us-east-1",
  Tags: map[string]string{
   "environment": "test",
   "team":        "platform",
  },
 }
}

func CreateTestActualCostRequest() *pb.GetActualCostRequest {
 return &pb.GetActualCostRequest{
  ResourceId: "test-vm-123",
  Start:      timestamppb.New(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
  End:        timestamppb.New(time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)),
  Tags: map[string]string{
   "app": "web",
   "env": "production",
  },
 }
}
```

### Testing Best Practices

1. **Test Coverage**: Aim for >90% code coverage
2. **Edge Cases**: Test boundary conditions and error scenarios
3. **Mock Dependencies**: Use mocks for external API calls
4. **Test Isolation**: Each test should be independent
5. **Performance**: Include benchmark and load tests
6. **CI/CD**: Run tests automatically on every commit
7. **Documentation**: Document test scenarios and expectations

## Best Practices and Common Patterns

Following established patterns ensures your plugin integrates well with the FinFocus
ecosystem and provides a consistent experience.

### Error Response Handling

#### Use Standard gRPC Status Codes

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    // Input validation
    if req.Resource == nil {
        return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
    }

    // Authentication/authorization errors
    if !s.isAuthorized(ctx) {
        return nil, status.Error(codes.Unauthenticated, "authentication required")
    }

    // Not found errors
    if !s.resourceExists(req.Resource) {
        return nil, status.Error(codes.NotFound, "resource not found")
    }

    // External service errors
    if !s.isExternalServiceAvailable() {
        return nil, status.Error(codes.Unavailable, "pricing service temporarily unavailable")
    }

    // Rate limiting
    if s.isRateLimited() {
        return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
    }

    // Implementation errors (should be rare in production)
    return nil, status.Error(codes.Internal, "internal server error")
}
```

#### Status Code Guidelines

| Code                 | When to Use             | Example                                 |
| -------------------- | ----------------------- | --------------------------------------- |
| `InvalidArgument`    | Bad request parameters  | Missing required fields, invalid format |
| `Unauthenticated`    | Authentication failed   | Invalid API key, expired token          |
| `PermissionDenied`   | Authorization failed    | Insufficient permissions                |
| `NotFound`           | Resource doesn't exist  | Unknown resource ID                     |
| `AlreadyExists`      | Resource already exists | Duplicate creation attempts             |
| `FailedPrecondition` | System state issue      | Service not initialized                 |
| `ResourceExhausted`  | Rate limiting           | Too many requests                       |
| `Unavailable`        | Temporary failure       | External service down                   |
| `Internal`           | Implementation error    | Unexpected exceptions                   |

### Performance Considerations

#### Caching Strategy

```go
import (
    "sync"
    "time"
)

type CacheEntry struct {
    Data      interface{}
    ExpiresAt time.Time
}

type PricingCache struct {
    mu    sync.RWMutex
    cache map[string]CacheEntry
    ttl   time.Duration
}

func NewPricingCache(ttl time.Duration) *PricingCache {
    return &PricingCache{
        cache: make(map[string]CacheEntry),
        ttl:   ttl,
    }
}

func (c *PricingCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()

    entry, exists := c.cache[key]
    if !exists || time.Now().After(entry.ExpiresAt) {
        return nil, false
    }

    return entry.Data, true
}

func (c *PricingCache) Set(key string, data interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.cache[key] = CacheEntry{
        Data:      data,
        ExpiresAt: time.Now().Add(c.ttl),
    }
}

// Usage in plugin
func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    // Create cache key
    cacheKey := fmt.Sprintf("projected:%s:%s:%s:%s",
        req.Resource.Provider,
        req.Resource.ResourceType,
        req.Resource.Sku,
        req.Resource.Region,
    )

    // Check cache first
    if cached, found := s.cache.Get(cacheKey); found {
        return cached.(*pb.GetProjectedCostResponse), nil
    }

    // Calculate cost
    response, err := s.calculateProjectedCost(req)
    if err != nil {
        return nil, err
    }

    // Cache result
    s.cache.Set(cacheKey, response)

    return response, nil
}
```

#### Connection Pooling

```go
import (
    "net/http"
    "time"
)

type PluginConfig struct {
    APIEndpoint    string
    APIKey         string
    MaxConnections int
    Timeout        time.Duration
}

func NewHTTPClient(config *PluginConfig) *http.Client {
    transport := &http.Transport{
        MaxIdleConns:        config.MaxConnections,
        MaxIdleConnsPerHost: config.MaxConnections,
        IdleConnTimeout:     90 * time.Second,
        DisableCompression:  false,
    }

    return &http.Client{
        Transport: transport,
        Timeout:   config.Timeout,
    }
}
```

#### Request Batching

```go
// Batch multiple resource requests when possible
func (s *server) batchGetPricing(resources []*pb.ResourceDescriptor) ([]*pb.PricingSpec, error) {
    // Group resources by provider/region for efficient API calls
    batches := s.groupResourcesByBatch(resources)

    var allSpecs []*pb.PricingSpec
    for _, batch := range batches {
        specs, err := s.fetchPricingBatch(batch)
        if err != nil {
            return nil, err
        }
        allSpecs = append(allSpecs, specs...)
    }

    return allSpecs, nil
}
```

### Security Guidelines

#### Credential Management

```go
import (
    "os"
    "fmt"
)

type Credentials struct {
    APIKey      string
    APIEndpoint string
}

func LoadCredentials() (*Credentials, error) {
    apiKey := os.Getenv("PLUGIN_API_KEY")
    if apiKey == "" {
        return nil, fmt.Errorf("PLUGIN_API_KEY environment variable is required")
    }

    endpoint := os.Getenv("PLUGIN_API_ENDPOINT")
    if endpoint == "" {
        endpoint = "https://api.example.com" // Default endpoint
    }

    return &Credentials{
        APIKey:      apiKey,
        APIEndpoint: endpoint,
    }, nil
}
```

#### Input Validation

```go
func validateResourceDescriptor(rd *pb.ResourceDescriptor) error {
    if rd == nil {
        return status.Error(codes.InvalidArgument, "resource descriptor is required")
    }

    // Provider validation
    if rd.Provider == "" {
        return status.Error(codes.InvalidArgument, "provider is required")
    }
    if len(rd.Provider) > 50 {
        return status.Error(codes.InvalidArgument, "provider name too long")
    }

    // Resource type validation
    if rd.ResourceType == "" {
        return status.Error(codes.InvalidArgument, "resource_type is required")
    }
    if len(rd.ResourceType) > 100 {
        return status.Error(codes.InvalidArgument, "resource_type name too long")
    }

    // SKU validation (optional field)
    if len(rd.Sku) > 100 {
        return status.Error(codes.InvalidArgument, "sku name too long")
    }

    // Region validation
    if len(rd.Region) > 50 {
        return status.Error(codes.InvalidArgument, "region name too long")
    }

    // Tags validation
    if len(rd.Tags) > 50 {
        return status.Error(codes.InvalidArgument, "too many tags (max 50)")
    }

    for key, value := range rd.Tags {
        if len(key) > 128 || len(value) > 2048 {
            return status.Error(codes.InvalidArgument, "tag key/value too long")
        }
    }

    // Attributes validation (encoded size; matches pluginsdk.MaxAttributesBytes)
    if attrs := rd.GetAttributes(); attrs != nil && proto.Size(attrs) > 64<<10 {
        return status.Error(codes.InvalidArgument, "attributes too large")
    }

    return nil
}
```

#### Rate Limiting

```go
import (
    "golang.org/x/time/rate"
    "context"
)

type RateLimiter struct {
    limiter *rate.Limiter
}

func NewRateLimiter(requestsPerSecond int) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
    }
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
    return rl.limiter.Wait(ctx)
}

// Usage in RPC methods
func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    // Rate limiting
    if err := s.rateLimiter.Wait(ctx); err != nil {
        return nil, status.Error(codes.DeadlineExceeded, "request timeout due to rate limiting")
    }

    // Process request...
}
```

### Configuration Management

#### Configuration Structure

```go
type PluginConfig struct {
    // Server configuration
    Port         int           `yaml:"port" env:"PLUGIN_PORT" default:"50051"`
    Host         string        `yaml:"host" env:"PLUGIN_HOST" default:"localhost"`
    ReadTimeout  time.Duration `yaml:"read_timeout" env:"PLUGIN_READ_TIMEOUT" default:"30s"`
    WriteTimeout time.Duration `yaml:"write_timeout" env:"PLUGIN_WRITE_TIMEOUT" default:"30s"`

    // API configuration
    APIEndpoint string `yaml:"api_endpoint" env:"API_ENDPOINT" required:"true"`
    APIKey      string `yaml:"api_key" env:"API_KEY" required:"true"`
    APITimeout  time.Duration `yaml:"api_timeout" env:"API_TIMEOUT" default:"10s"`

    // Cache configuration
    CacheTTL     time.Duration `yaml:"cache_ttl" env:"CACHE_TTL" default:"5m"`
    CacheSize    int           `yaml:"cache_size" env:"CACHE_SIZE" default:"1000"`

    // Rate limiting
    RateLimit    int `yaml:"rate_limit" env:"RATE_LIMIT" default:"100"`

    // Logging
    LogLevel     string `yaml:"log_level" env:"LOG_LEVEL" default:"info"`
    LogFormat    string `yaml:"log_format" env:"LOG_FORMAT" default:"json"`
}

func LoadConfig() (*PluginConfig, error) {
    config := &PluginConfig{}

    // Load from file, then override with env vars
    if err := loadFromFile("config.yaml", config); err != nil {
        log.Printf("No config file found, using defaults: %v", err)
    }

    if err := loadFromEnv(config); err != nil {
        return nil, fmt.Errorf("failed to load configuration: %w", err)
    }

    return config, nil
}
```

### Logging Best Practices

#### Structured Logging

```go
import (
    "log/slog"
    "os"
)

func setupLogging(config *PluginConfig) *slog.Logger {
    var handler slog.Handler

    opts := &slog.HandlerOptions{
        Level: parseLogLevel(config.LogLevel),
    }

    if config.LogFormat == "json" {
        handler = slog.NewJSONHandler(os.Stdout, opts)
    } else {
        handler = slog.NewTextHandler(os.Stdout, opts)
    }

    return slog.New(handler)
}

func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    logger := s.logger.With(
        "method", "GetProjectedCost",
        "provider", req.Resource.Provider,
        "resource_type", req.Resource.ResourceType,
        "region", req.Resource.Region,
    )

    logger.Info("processing projected cost request")

    start := time.Now()
    defer func() {
        logger.Info("completed projected cost request",
            "duration", time.Since(start),
        )
    }()

    // Process request...
}
```

#### Request Tracing

```go
import (
    "context"
    "github.com/google/uuid"
)

func withTraceID(ctx context.Context) context.Context {
    traceID := uuid.New().String()
    return context.WithValue(ctx, "trace_id", traceID)
}

func getTraceID(ctx context.Context) string {
    if traceID, ok := ctx.Value("trace_id").(string); ok {
        return traceID
    }
    return "unknown"
}

// Middleware for adding trace IDs
func (s *server) traceMiddleware(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
    ctx = withTraceID(ctx)

    s.logger.Info("request started",
        "trace_id", getTraceID(ctx),
        "method", info.FullMethod,
    )

    resp, err := handler(ctx, req)

    if err != nil {
        s.logger.Error("request failed",
            "trace_id", getTraceID(ctx),
            "method", info.FullMethod,
            "error", err,
        )
    }

    return resp, err
}
```

### Resource Mapping Patterns

#### Provider-Specific Mappings

```go
type ResourceMapper struct {
    providerMappings map[string]map[string]string
}

func NewResourceMapper() *ResourceMapper {
    return &ResourceMapper{
        providerMappings: map[string]map[string]string{
            "aws": {
                "ec2":             "virtual-machine",
                "s3":              "object-storage",
                "rds":             "database",
                "elasticache":     "cache",
                "elasticsearch":   "search-engine",
            },
            "azure": {
                "virtual-machines": "virtual-machine",
                "blob-storage":     "object-storage",
                "sql-database":     "database",
            },
            "gcp": {
                "compute-engine":   "virtual-machine",
                "cloud-storage":    "object-storage",
                "cloud-sql":        "database",
            },
        },
    }
}

func (rm *ResourceMapper) MapResourceType(provider, resourceType string) (string, error) {
    providerMap, exists := rm.providerMappings[provider]
    if !exists {
        return "", fmt.Errorf("unsupported provider: %s", provider)
    }

    mappedType, exists := providerMap[resourceType]
    if !exists {
        return "", fmt.Errorf("unsupported resource type: %s for provider: %s", resourceType, provider)
    }

    return mappedType, nil
}
```

### Cost Calculation Patterns

#### Time-Based Pricing

```go
func calculateHourlyToMonthly(hourlyRate float64) float64 {
    // Standard month = 365.25 days / 12 months = 30.4375 days
    const hoursPerMonth = 24 * 365.25 / 12
    return hourlyRate * hoursPerMonth
}

func calculateDailyToMonthly(dailyRate float64) float64 {
    const daysPerMonth = 365.25 / 12
    return dailyRate * daysPerMonth
}

func prorateCostForPeriod(unitPrice float64, billingMode string, hours int) float64 {
    switch billingMode {
    case "per_hour":
        return unitPrice * float64(hours)
    case "per_day":
        days := math.Ceil(float64(hours) / 24)
        return unitPrice * days
    case "per_gb_month":
        months := float64(hours) / (24 * 365.25 / 12)
        return unitPrice * months
    default:
        return unitPrice
    }
}
```

#### Usage-Based Calculations

```go
type UsageCalculator struct {
    baseCost      float64
    usageMetrics  map[string]float64
    billingTiers  []BillingTier
}

type BillingTier struct {
    MinUsage float64
    MaxUsage float64
    Rate     float64
}

func (uc *UsageCalculator) CalculateCost(usage map[string]float64) float64 {
    totalCost := uc.baseCost

    for metric, amount := range usage {
        if rate, exists := uc.usageMetrics[metric]; exists {
            totalCost += uc.calculateTieredCost(amount, rate)
        }
    }

    return totalCost
}

func (uc *UsageCalculator) calculateTieredCost(usage, baseRate float64) float64 {
    cost := 0.0
    remaining := usage

    for _, tier := range uc.billingTiers {
        tierUsage := math.Min(remaining, tier.MaxUsage-tier.MinUsage)
        cost += tierUsage * tier.Rate * baseRate
        remaining -= tierUsage

        if remaining <= 0 {
            break
        }
    }

    return cost
}
```

### Health Checks and Monitoring

#### Health Check Implementation

```go
import (
    "net/http"
    "encoding/json"
)

type HealthStatus struct {
    Status    string            `json:"status"`
    Version   string            `json:"version"`
    Timestamp time.Time         `json:"timestamp"`
    Checks    map[string]string `json:"checks"`
}

func (s *server) setupHealthCheck() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        status := s.checkHealth()

        w.Header().Set("Content-Type", "application/json")
        if status.Status == "healthy" {
            w.WriteHeader(http.StatusOK)
        } else {
            w.WriteHeader(http.StatusServiceUnavailable)
        }

        json.NewEncoder(w).Encode(status)
    })
}

func (s *server) checkHealth() *HealthStatus {
    checks := make(map[string]string)
    overallStatus := "healthy"

    // Check external API connectivity
    if err := s.pingExternalAPI(); err != nil {
        checks["external_api"] = "unhealthy: " + err.Error()
        overallStatus = "unhealthy"
    } else {
        checks["external_api"] = "healthy"
    }

    // Check cache connectivity
    if s.cache != nil {
        checks["cache"] = "healthy"
    } else {
        checks["cache"] = "unhealthy: cache not initialized"
        overallStatus = "unhealthy"
    }

    return &HealthStatus{
        Status:    overallStatus,
        Version:   "1.0.0",
        Timestamp: time.Now(),
        Checks:    checks,
    }
}
```

### Development Best Practices

1. **Code Organization**: Separate concerns into different packages (handlers, services, models)
2. **Interface Design**: Use interfaces for testability and modularity
3. **Error Wrapping**: Use `fmt.Errorf` with `%w` verb to wrap errors
4. **Context Propagation**: Pass context through all function calls
5. **Resource Cleanup**: Use defer statements for cleanup operations
6. **Graceful Shutdown**: Implement proper shutdown handling
7. **Configuration Validation**: Validate configuration on startup
8. **Documentation**: Use godoc comments for public APIs
9. **Version Compatibility**: Follow semantic versioning for plugin releases
10. **Testing**: Maintain high test coverage with unit and integration tests

## Troubleshooting

This section covers common issues encountered during plugin development and their solutions.

### Common Issues

#### Build and Compilation Issues

**Issue**: `package github.com/rshade/finfocus-spec/sdk/go/proto is not in GOROOT`

**Cause**: Missing or incorrect Go module dependencies.

**Solution**:

```bash
# Initialize go module if not done
go mod init your-plugin-name

# Add the dependency
go get github.com/rshade/finfocus-spec/sdk/go/proto@latest

# Clean up dependencies
go mod tidy
```

---

**Issue**: `cannot find package "google.golang.org/grpc"`

**Cause**: Missing gRPC dependencies.

**Solution**:

```bash
go get google.golang.org/grpc@latest
go get google.golang.org/protobuf@latest
```

---

**Issue**: `undefined: pb.UnimplementedCostSourceServiceServer`

**Cause**: Using an older version of the protobuf compiler or missing embedded interface.

**Solution**:

```go
// Ensure your server struct embeds the unimplemented server
type server struct {
    pb.UnimplementedCostSourceServiceServer
    // your fields
}

// Update protoc-gen-go if needed
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

#### Runtime Issues

**Issue**: `transport: Error while dialing dial tcp :50051: connect: connection refused`

**Cause**: gRPC server not starting or binding to wrong port.

**Solution**:

```go
// Check if port is already in use
func isPortAvailable(port int) bool {
    ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
    if err != nil {
        return false
    }
    ln.Close()
    return true
}

// Use dynamic port allocation for testing
lis, err := net.Listen("tcp", ":0") // Let OS choose port
if err != nil {
    log.Fatalf("Failed to listen: %v", err)
}
log.Printf("Server listening on %s", lis.Addr().String())
```

---

**Issue**: `rpc error: code = Unimplemented desc = method Name not implemented`

**Cause**: RPC method not implemented in server struct.

**Solution**:

```go
// Ensure all required methods are implemented
func (s *server) Name(ctx context.Context, req *pb.NameRequest) (*pb.NameResponse, error) {
    return &pb.NameResponse{Name: "your-plugin-name"}, nil
}

func (s *server) Supports(ctx context.Context, req *pb.SupportsRequest) (*pb.SupportsResponse, error) {
    // Implementation required
}

func (s *server) GetActualCost(ctx context.Context, req *pb.GetActualCostRequest) (*pb.GetActualCostResponse, error) {
    // Implementation required
}

func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    // Implementation required
}

func (s *server) GetPricingSpec(ctx context.Context, req *pb.GetPricingSpecRequest) (*pb.GetPricingSpecResponse, error) {
    // Implementation required
}

func (s *server) EstimateCost(ctx context.Context, req *pb.EstimateCostRequest) (*pb.EstimateCostResponse, error) {
    // Implementation required - see "Choosing Between GetProjectedCost and EstimateCost" section
}
```

---

**Issue**: `context deadline exceeded`

**Cause**: Operations taking too long or external API timeouts.

**Solution**:

```go
// Set appropriate timeouts
func (s *server) GetActualCost(ctx context.Context, req *pb.GetActualCostRequest) (*pb.GetActualCostResponse, error) {
    // Check if context is already cancelled
    select {
    case <-ctx.Done():
        return nil, status.Error(codes.Canceled, "request cancelled")
    default:
    }

    // Create timeout for external API calls
    apiCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    // Use apiCtx for external calls
    data, err := s.fetchFromExternalAPI(apiCtx, req)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            return nil, status.Error(codes.DeadlineExceeded, "external API timeout")
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

    return data, nil
}
```

#### Authentication Issues

**Issue**: `rpc error: code = Unauthenticated desc = authentication required`

**Cause**: Missing or invalid API credentials.

**Solution**:

```bash
# Set required environment variables
export PLUGIN_API_KEY="your-api-key"
export PLUGIN_API_ENDPOINT="https://api.example.com"

# Verify credentials are loaded
echo $PLUGIN_API_KEY
```

```go
// Add credential validation on startup
func validateCredentials() error {
    if os.Getenv("PLUGIN_API_KEY") == "" {
        return fmt.Errorf("PLUGIN_API_KEY environment variable is required")
    }

    // Test API connectivity
    resp, err := http.Get(os.Getenv("PLUGIN_API_ENDPOINT") + "/health")
    if err != nil {
        return fmt.Errorf("cannot reach API endpoint: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode == 401 {
        return fmt.Errorf("invalid API credentials")
    }

    return nil
}
```

#### Data Format Issues

**Issue**: `json: cannot unmarshal string into Go value of type float64`

**Cause**: Type mismatch between API response and expected data types.

**Solution**:

```go
// Handle flexible JSON parsing
type APIResponse struct {
    Cost interface{} `json:"cost"` // Can be string or number
}

func parseFlexibleFloat(v interface{}) (float64, error) {
    switch val := v.(type) {
    case float64:
        return val, nil
    case string:
        return strconv.ParseFloat(val, 64)
    case int:
        return float64(val), nil
    default:
        return 0, fmt.Errorf("cannot convert %T to float64", v)
    }
}
```

---

**Issue**: Invalid timestamp formats

**Cause**: Different timestamp formats from external APIs.

**Solution**:

```go
func parseFlexibleTime(timeStr string) (*timestamppb.Timestamp, error) {
    formats := []string{
        time.RFC3339,
        "2006-01-02T15:04:05Z",
        "2006-01-02 15:04:05",
        "2006-01-02",
    }

    for _, format := range formats {
        if t, err := time.Parse(format, timeStr); err == nil {
            return timestamppb.New(t), nil
        }
    }

    return nil, fmt.Errorf("unable to parse time: %s", timeStr)
}
```

### Debug Techniques

#### Enabling Debug Logging

```go
import (
    "log/slog"
    "os"
)

func setupDebugLogging() *slog.Logger {
    level := slog.LevelInfo
    if os.Getenv("DEBUG") == "true" {
        level = slog.LevelDebug
    }

    opts := &slog.HandlerOptions{
        Level: level,
        AddSource: true, // Include source code locations
    }

    handler := slog.NewJSONHandler(os.Stdout, opts)
    return slog.New(handler)
}

// Usage in RPC methods
func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    s.logger.Debug("GetProjectedCost called",
        "provider", req.Resource.Provider,
        "resource_type", req.Resource.ResourceType,
        "sku", req.Resource.Sku,
        "region", req.Resource.Region,
    )

    // Your implementation

    s.logger.Debug("GetProjectedCost response",
        "unit_price", response.UnitPrice,
        "currency", response.Currency,
    )

    return response, nil
}
```

#### Testing with grpcurl

```bash
# Test server is running
grpcurl -plaintext localhost:50051 list

# Test Name RPC
grpcurl -plaintext localhost:50051 finfocus.v1.CostSourceService.Name

# Test with request data
grpcurl -plaintext \
    -d '{"resource": {"provider": "aws", "resource_type": "ec2", "sku": "t3.micro", "region": "us-east-1"}}' \
    localhost:50051 \
    finfocus.v1.CostSourceService.GetProjectedCost

# Test with file input
echo '{"resource": {"provider": "aws", "resource_type": "ec2"}}' > request.json
grpcurl -plaintext -d @ localhost:50051 finfocus.v1.CostSourceService.Supports < request.json
```

#### Using gRPC Health Checks

```go
import (
    "google.golang.org/grpc/health"
    "google.golang.org/grpc/health/grpc_health_v1"
)

func (s *server) setupHealthCheck() {
    healthServer := health.NewServer()
    healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
    grpc_health_v1.RegisterHealthServer(s.grpcServer, healthServer)
}

// Test health check
// grpcurl -plaintext localhost:50051 grpc.health.v1.Health.Check
```

#### Memory and Performance Profiling

```go
import (
    _ "net/http/pprof"
    "net/http"
)

func (s *server) setupProfiling() {
    go func() {
        log.Println("Starting profiling server on :6060")
        http.ListenAndServe("localhost:6060", nil)
    }()
}

// Access profiling data:
// go tool pprof http://localhost:6060/debug/pprof/profile
// go tool pprof http://localhost:6060/debug/pprof/heap
```

### FAQ

#### Q: How do I handle different currency conversions?

**A**: Store base currency rates and convert as needed:

```go
type CurrencyConverter struct {
    baseCurrency string
    rates       map[string]float64
}

func (cc *CurrencyConverter) Convert(amount float64, from, to string) float64 {
    if from == to {
        return amount
    }

    // Convert to base currency first, then to target
    baseAmount := amount / cc.rates[from]
    return baseAmount * cc.rates[to]
}
```

#### Q: Should I cache pricing data, and for how long?

**A**: Yes, cache pricing data to reduce API calls. Recommended TTLs:

- Static pricing (AWS public pricing): 24 hours
- Dynamic pricing (spot prices): 5-15 minutes
- Usage data: 1-5 minutes

```go
type CacheConfig struct {
    StaticPricingTTL  time.Duration // 24 hours
    DynamicPricingTTL time.Duration // 5 minutes
    UsageDataTTL      time.Duration // 1 minute
}
```

#### Q: How do I handle rate limiting from external APIs?

**A**: Implement exponential backoff and circuit breakers:

```go
func (s *server) makeAPICallWithRetry(ctx context.Context, req interface{}) (interface{}, error) {
    backoff := time.Second
    maxRetries := 3

    for i := 0; i < maxRetries; i++ {
        resp, err := s.makeAPICall(ctx, req)
        if err == nil {
            return resp, nil
        }

        // Check if it's a rate limit error
        if isRateLimitError(err) {
            time.Sleep(backoff)
            backoff *= 2 // Exponential backoff
            continue
        }

        return nil, err
    }

    return nil, status.Error(codes.ResourceExhausted, "max retries exceeded")
}
```

#### Q: What's the best way to handle missing data?

**A**: Return appropriate gRPC status codes:

```go
func (s *server) GetActualCost(ctx context.Context, req *pb.GetActualCostRequest) (*pb.GetActualCostResponse, error) {
    data, err := s.fetchCostData(req.ResourceId)
    if err != nil {
        if isNotFoundError(err) {
            return nil, status.Error(codes.NotFound, "resource not found")
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

    if len(data) == 0 {
        // Return empty results, not an error
        return &pb.GetActualCostResponse{Results: []*pb.ActualCostResult{}}, nil
    }

    return &pb.GetActualCostResponse{Results: data}, nil
}
```

#### Q: How do I test my plugin with FinFocus?

**A**: Use the integration testing approach:

1. Start your plugin server
2. Use FinFocus CLI to connect to your plugin
3. Run test queries against your plugin

```bash
# Start your plugin
./my-plugin -port 50051

# Test with FinFocus (example commands)
finfocus plugin add my-plugin localhost:50051
finfocus cost get --provider custom --resource-type vm --sku small
```

#### Q: What metrics should I monitor in production?

**A**: Key metrics to track:

```go
type Metrics struct {
    RequestCount    prometheus.Counter
    RequestDuration prometheus.Histogram
    ErrorRate       prometheus.Counter
    CacheHitRate    prometheus.Gauge
    APILatency      prometheus.Histogram
}

// Instrument your RPC methods
func (s *server) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
    start := time.Now()
    s.metrics.RequestCount.Inc()

    defer func() {
        s.metrics.RequestDuration.Observe(time.Since(start).Seconds())
    }()

    // Your implementation
}
```

### Recommendation Action Types Reference

This reference section details the available recommendation action types, including recent
additions (7-11), and provides guidance on migration and compatibility.

#### Complete Action Types Table

| Action Type           | Value | Description                                        | Example Usage                         |
| --------------------- | ----- | -------------------------------------------------- | ------------------------------------- |
| `UNSPECIFIED`         | 0     | Default/unknown action type                        | Initial state, error cases            |
| `RIGHTSIZE`           | 1     | Resize to a more appropriate SKU/size              | Change AWS t3.large to t3.medium      |
| `TERMINATE`           | 2     | Delete unused or idle resources                    | Delete idle EC2 instance              |
| `PURCHASE_COMMITMENT` | 3     | Purchase reserved instances or savings plans       | Buy 1yr All Upfront RI                |
| `ADJUST_REQUESTS`     | 4     | Adjust resource requests (Kubernetes)              | Reduce CPU request from 1000m to 500m |
| `MODIFY`              | 5     | Generic configuration modification                 | Enable GP3 on EBS volume              |
| `DELETE_UNUSED`       | 6     | Delete unused/orphaned resources                   | Delete unattached EBS volume          |
| `MIGRATE`             | 7     | Move workloads to different regions/zones/SKUs     | Move from us-east-1 to us-east-2      |
| `CONSOLIDATE`         | 8     | Combine multiple resources into fewer, larger ones | Merge 3 small node pools into 1 large |
| `SCHEDULE`            | 9     | Start/stop resources on schedule                   | Stop dev instances at night           |
| `REFACTOR`            | 10    | Architectural changes                              | Move from EC2 to Lambda               |
| `OTHER`               | 11    | Provider-specific catch-all                        | Custom action not fitting above       |

#### Migration Guide

Plugins should update their logic to use specific action types (7-11) instead of generic `MODIFY` or `OTHER` where applicable.

#### Example: Migrating from MODIFY to SCHEDULE

_Before:_

```go
// Old: Using generic MODIFY for scheduling
rec.ActionType = pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY
rec.Description = "Schedule this instance to stop at night"
```

_After:_

```go
// New: Using specific SCHEDULE type
rec.ActionType = pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_SCHEDULE
rec.Description = "Schedule this instance to stop at night"
```

#### Backward Compatibility

- **Guarantees**: New action types (7-11) are added as new enum values. Existing values (0-6)
  remain unchanged, ensuring binary compatibility with existing clients and plugins.
- **Edge Cases**:
  - **Old Client, New Plugin**: An old client reading a new action type (e.g., 7) will see the
    numeric value. Clients should handle unknown enum values gracefully (typically treating them
    as `UNSPECIFIED` or displaying the raw value).
  - **New Client, Old Plugin**: Fully compatible.

### Getting Help

If you encounter issues not covered in this guide:

1. **Check Logs**: Enable debug logging and examine error messages
2. **Review Examples**: Compare your implementation with the working examples
3. **Test Isolation**: Create minimal test cases to isolate the problem
4. **Community Support**: Reach out to the FinFocus community
5. **GitHub Issues**: Report bugs or request features in the spec repository

### Useful Commands Reference

```bash
# Development workflow
go mod tidy                    # Clean dependencies
go build .                     # Build plugin
go test -v ./...              # Run tests
go test -race ./...           # Race condition detection

# gRPC testing
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 ServiceName.MethodName

# Debugging
go run -race .                # Run with race detection
dlv debug                     # Debug with Delve
go tool pprof                 # Performance profiling

# Build for production
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o plugin .
```
