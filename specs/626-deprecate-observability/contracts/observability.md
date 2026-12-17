# Migration contract

HealthCheck maps to grpc.health.v1.Health/Check or GET /healthz.
GetMetrics and GetServiceLevelIndicators consumers switch to Prometheus scrapes and queries.
Existing clients keep the v1 methods during migration.
