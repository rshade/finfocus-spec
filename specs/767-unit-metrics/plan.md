# Implementation plan

- Add `proto/finfocus/v1/unit_metric.proto` and `PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE = 29` in
  `proto/finfocus/v1/enums.proto`.
- Regenerate Go, TypeScript, and Python protobuf bindings.
- Add zero-allocation validators, `MockUnitMetricSource`, and conformance runner in
  `sdk/go/testing`, then re-export provider/client/validators in `sdk/go/pluginsdk`.
- Add `UnitMetricSourceClient` and `RESTGateway` route in `sdk/typescript`.
- Register `unit_metric` in `sdk/python` services, client, validation bridge, and tests.
- Update registry schemas, docs, and run full validation across Go, TypeScript, and Python.
