# Contract: JSON gateway routes

`POST /finfocus.v1.<Service>/<Method>` with a proto3 JSON body. An empty object is valid. The cost source client is
required. Every other client is optional.

## Services

| Service | Methods added or already routed | Client field |
| --- | --- | --- |
| CostSourceService | existing cost methods | `costSourceClient` (required) |
| CostParseService | `Parse` | `costParseClient` |
| ObservabilityService | existing observability methods | `observabilityClient` |
| PluginRegistryService | existing registry methods | `registryClient` |
| UsageSourceService | `GetStats` | `usageSourceClient` |
| AllocatorService | `Allocate` | `allocatorClient` |
| SupplementalDatasetService | `GetContractCommitments`, `GetBillingPeriods`, `GetInvoiceDetails` | `supplementalDatasetClient` |
| RecommendationScorerService | `ScoreRecommendations` | `recommendationScorerClient` |
| SupportLifecycleSourceService | `GetSupportLifecycles` | `supportLifecycleSourceClient` |
| VulnerabilitySourceService | `GetVulnerabilities` | `vulnerabilitySourceClient` |
| LicenseEntitlementSourceService | `GetLicenseEntitlements` | `licenseEntitlementSourceClient` |
| PolicySourceService | `EvaluatePolicies` | `policySourceClient` |

The URL method is the protobuf PascalCase name. The client method is the camelCase local name.

## Status

| Condition | HTTP | Body |
| --- | --- | --- |
| Client configured and method exists | The upstream status | Proto3 JSON response |
| Client omitted, method unknown, or path is not an RPC | 404 | Existing not-found body |
| Method other than POST | 405 | Existing method-not-allowed body |
| Forwarding on and credential headers are malformed | 400 | `{ "error": "per-request credentials are malformed", "code": "invalid_argument" }` |

A 404 for one service does not call a different configured service. Body size, the 30 second read deadline, and
replacement of server-side upstream messages stay as they are.

## Forwarding

`forwardCallHeaders` defaults to false.

| Flag | Incoming headers | Result |
| --- | --- | --- |
| false | Any credential or trace headers | Ignored. The call runs with no call-header context. |
| true | Valid set and a valid first trace value | Both are the context for dispatch. |
| true | Malformed credential headers | HTTP 400 above. Upstream is not called. The secret is not in the body or the error log. |
| true | Unusable trace id, no credential problem | Trace id omitted. Upstream still runs. |

The context is sent upstream only when that client's transport installs the call-header interceptor.
`createNodeTransport` does. The gateway reads the Node incoming header map so a repeated credential value stays visible.

## Compatibility

A config object that sets only `costSourceClient` remains valid. New fields are optional.
