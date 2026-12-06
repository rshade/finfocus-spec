# Wire Contract: Anomaly Details

Additions to `proto/finfocus/v1/costsource.proto`. Field numbers verified on `origin/main` (R1).

```proto
message AnomalyAction {
  google.protobuf.Timestamp window_start = 1;
  google.protobuf.Timestamp window_end = 2;
  google.protobuf.Timestamp detected_at = 3;
  optional double expected_cost = 4;
  optional double observed_cost = 5;
  optional double deviation = 6;
  string deviation_unit = 7;
  string detection_method = 8;
  string anomaly_type = 9;
  string metric = 10;
  map<string, string> dimensions = 11;
}
```

`Recommendation.action_detail` gains `AnomalyAction anomaly = 23;`. The field comments are those of the
issue, with "REQUIRED" on `window_start` and the units rule on `deviation`.

The comments on `RECOMMENDATION_CATEGORY_ANOMALY` and `RECOMMENDATION_ACTION_TYPE_INVESTIGATE` name the arm.

## Compatibility

- Additive: one message, one oneof arm. No renumbering, no `reserved`, no RPC, no capability.
- `buf breaking` against an archive of `origin/main` passes. A reader that does not know field 23 skips it.
- `make generate` changes only `costsource.pb.go` and the TypeScript `costsource_pb.ts`. Any change under
  `pbcconnect` means the wrong plugin ran.
