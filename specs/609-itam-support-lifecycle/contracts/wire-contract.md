# Wire Contract

Additive changes only. Tags are the next free ones on `origin/main` (`fea80a1`) and are re-checked at
implementation time. Comments in the real proto carry the rules in `data-model.md`.

## enums.proto

```proto
enum SupportPhase {
  SUPPORT_PHASE_UNSPECIFIED = 0;
  SUPPORT_PHASE_STANDARD = 1;
  SUPPORT_PHASE_EXTENDED = 2;
  SUPPORT_PHASE_END_OF_LIFE = 3;
}

enum LicenseModel {
  LICENSE_MODEL_UNSPECIFIED = 0;
  LICENSE_MODEL_INCLUDED = 1;
  LICENSE_MODEL_BRING_YOUR_OWN = 2;
  LICENSE_MODEL_NONE = 3;
}

enum LicenseMetric {
  LICENSE_METRIC_UNSPECIFIED = 0;
  LICENSE_METRIC_CORE = 1;
  LICENSE_METRIC_PROCESSOR = 2;
  LICENSE_METRIC_USER = 3;
  LICENSE_METRIC_DEVICE = 4;
  LICENSE_METRIC_OTHER = 5;
}

// PluginCapability gains:
//   PLUGIN_CAPABILITY_LIFECYCLE_SOURCE = 21;
//   PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS = 22;
//   PLUGIN_CAPABILITY_VULNERABILITY_SOURCE = 23;
```

## costsource.proto

```proto
message SupportPhaseWindow {
  SupportPhase phase = 1;
  google.protobuf.Timestamp start = 2;
  google.protobuf.Timestamp end = 3;
  optional double monthly_cost = 4;
}

message SupportLifecycle {
  string product = 1;
  string version = 2;
  SupportPhase current_phase = 3;
  repeated SupportPhaseWindow phases = 4;
  google.protobuf.Timestamp as_of = 5;  // optional
}

message VulnerabilitySummary {
  optional int32 critical = 1;
  optional int32 high = 2;
  optional int32 medium = 3;
  optional int32 low = 4;
  google.protobuf.Timestamp as_of = 5;
}

message ProductLookup {
  ResourceDescriptor resource = 1;
  string product = 2;
  string version = 3;
}

// GetProjectedCostResponse, next free tags 19 to 25:
//   SupportLifecycle support_lifecycle = 19;
//   LicenseModel license_model = 20;
//   optional double license_included_monthly_cost = 21;
//   optional double bring_your_own_monthly_cost = 22;
//   string license_product = 23;
//   string license_edition = 24;
//   string license_publisher = 25;
// EstimateCostResponse: the same seven at 9 to 15.
// Recommendation: LicenseModel target_license_model = 22;
// ResourceRecommendationInfo: SupportLifecycle support_lifecycle = 9;
//                             VulnerabilitySummary vulnerabilities = 10;
```

## support_lifecycle.proto

```proto
service SupportLifecycleSourceService {
  rpc GetSupportLifecycles(GetSupportLifecyclesRequest) returns (GetSupportLifecyclesResponse);
}
message GetSupportLifecyclesRequest { repeated ProductLookup items = 1; }
message SupportLifecycleResult {
  oneof result {
    SupportLifecycle lifecycle = 1;
    ResourceError error = 2;  // from costsource.proto
  }
}
message GetSupportLifecyclesResponse { repeated SupportLifecycleResult results = 1; }
```

Error semantics: `INVALID_ARGUMENT` for an empty batch, more than 100 items, or an invalid item. An unknown
product is a result with neither field set; a failed lookup is a result holding a `ResourceError`. A window with
`monthly_cost` set is invalid.

## vulnerability.proto

```proto
service VulnerabilitySourceService {
  rpc GetVulnerabilities(GetVulnerabilitiesRequest) returns (GetVulnerabilitiesResponse);
}
message GetVulnerabilitiesRequest { repeated ProductLookup items = 1; }
message VulnerabilityResult {
  oneof result {
    VulnerabilitySummary summary = 1;
    ResourceError error = 2;
  }
}
message GetVulnerabilitiesResponse { repeated VulnerabilityResult results = 1; }
```

Same error semantics. An unknown product is a result with neither field set.

## license_entitlement.proto (new)

```proto
message LicenseEntitlement {
  string publisher = 1;
  string product = 2;
  string edition = 3;
  LicenseMetric metric = 4;
  double owned = 5;
  optional double consumed = 6;
  optional double available = 7;
  string agreement_id = 8;  // optional, at most 128 bytes
}
message GetLicenseEntitlementsRequest {
  string publisher = 1;
  string product = 2;
  string edition = 3;
  google.protobuf.Timestamp as_of = 4;
  int32 page_size = 5;
  string page_token = 6;
}
message GetLicenseEntitlementsResponse {
  repeated LicenseEntitlement entitlements = 1;
  string next_page_token = 2;
  int32 total_count = 3;
}
service LicenseEntitlementSourceService {
  rpc GetLicenseEntitlements(GetLicenseEntitlementsRequest) returns (GetLicenseEntitlementsResponse);
}
```

Paging rules are those of the supplemental RPCs (shared helpers): page size 0 means 50, above 1000 clamps, a negative
size is `INVALID_ARGUMENT`, and `total_count` is exact.

## Compatibility

No renumbering, no `reserved`, no removed field. `buf breaking` against `main` passes. A plugin built before
this change sends none of the new fields and none of the new services.

## costsource.proto: plugin info coverage

```proto
// GetPluginInfoResponse gains, beside supported_resources (8, prices):
map<string, ProviderResources> supported_lifecycle = 9;
map<string, ProviderResources> supported_vulnerabilities = 10;
```

Same entry rules as `supported_resources` (1-256 characters, 1-1024 unique entries per key, `billing_modes` and
`regions` empty), without the rule that keys be among `providers`.
