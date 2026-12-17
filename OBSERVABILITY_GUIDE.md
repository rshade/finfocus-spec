# FinFocus Plugin Observability Implementation Guide

This guide provides comprehensive instructions for implementing observability features in FinFocus plugins,
including telemetry, health checks, metrics, and distributed tracing.

## Table of Contents

- [Overview](#overview)
- [Implementation Checklist](#implementation-checklist)
- [Health Checks](#health-checks)
- [Metrics Collection](#metrics-collection)
- [Service Level Indicators (SLIs)](#service-level-indicators-slis)
- [Distributed Tracing](#distributed-tracing)
- [Structured Logging](#structured-logging)
- [Testing Observability](#testing-observability)
- [Dashboard Templates](#dashboard-templates)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Overview

`finfocus.v1.ObservabilityService` and all three RPCs are deprecated. Existing v1 clients can
continue calling servers that implement them while migrating to standard endpoints.

| Legacy RPC | Replacement |
| --- | --- |
| `HealthCheck` | `grpc.health.v1.Health/Check` or HTTP `GET /healthz` |
| `GetMetrics` | Prometheus scrape of `/metrics` |
| `GetServiceLevelIndicators` | PromQL queries or recording rules over the scraped metrics |

## Implementation Checklist

1. Choose a health probe supported by your server transport.
2. Instrument requests and expose the same metrics registry to Prometheus.
3. Confirm probes, dashboards and alerts work before retiring legacy polling.

## Health Checks

In the Go SDK, Connect mode (`Web.Enabled`) registers `grpc.health.v1.Health/Check` for the
core and served optional services. Its static checker reports service registration. The native
gRPC path in `pluginsdk.Serve` registers neither health endpoint. Enable Connect mode to use these
probes while continuing to serve gRPC clients.

Set `Web.EnableHealthEndpoint` in Connect mode to expose HTTP `/healthz`. By default a GET
returns HTTP 200 and `ok`. To check dependencies, implement `pluginsdk.HealthChecker` on the plugin.
This affects only `/healthz`. The `Check(ctx)` method returns nil for HTTP 200 or an error for HTTP 503.
Keep error messages safe to expose because the JSON response includes them.

## Metrics Collection

For native Go gRPC, share a registry between the unary interceptor and a separate HTTP listener.
The following snippet assumes a `pluginsdk.ServeConfig` named `config` and a function returning an error.

```go
metrics := pluginsdk.NewPluginMetrics("my-plugin")
config.UnaryInterceptors = append(config.UnaryInterceptors,
    pluginsdk.MetricsInterceptorWithRegistry(metrics))
server, err := pluginsdk.StartMetricsServer(pluginsdk.MetricsServerConfig{
    Port: 9090, Registry: metrics.Registry,
})
if err != nil {
    return err
}
```

Call `server.Shutdown(ctx)` during shutdown and check its error. Restrict access to the metrics port.
Connect mode requires separate instrumentation because it bypasses native gRPC interceptors.

### Standard Metrics

The Go interceptor exports `finfocus_plugin_requests_total` by `grpc_method`, `grpc_code` and
`plugin_name`, and `finfocus_plugin_request_duration_seconds` by method and plugin.
See the [SDK PromQL examples](sdk/go/pluginsdk/README.md#example-promql-queries).

### Advanced Metrics

Optional application metrics include the following examples.

| Metric Name                         | Type  | Description                 | Labels                   |
| ----------------------------------- | ----- | --------------------------- | ------------------------ |
| `finfocus_cache_hit_rate_percent` | Gauge | Cache effectiveness         | `provider`, `cache_type` |
| `finfocus_active_connections`     | Gauge | Active external connections | `service`                |
| `finfocus_memory_usage_bytes`     | Gauge | Memory consumption          | `component`              |

### Metric Implementation Best Practices

Use the names and labels exported by your instrumentation. The `pricing.StandardMetrics` and
`pricing.StandardLabels` conventions for custom metrics differ from the Go interceptor series.
For example, the interceptor uses `grpc_method` and `plugin_name`. Avoid request IDs and other
unbounded label values.

## Service Level Indicators (SLIs)

### Core SLIs

| SLI Name         | Description               | Target | Unit                |
| ---------------- | ------------------------- | ------ | ------------------- |
| `availability`   | Service uptime percentage | 99.9%  | percentage          |
| `error_rate`     | Error rate percentage     | <0.1%  | percentage          |
| `latency_p95`    | 95th percentile latency   | <1s    | seconds             |
| `latency_p99`    | 99th percentile latency   | <2s    | seconds             |
| `throughput`     | Requests per second       | >100   | requests_per_second |
| `data_freshness` | Cost data age             | <24h   | hours               |

### SLI Calculation Examples

The targets above are examples. For the fraction of requests that returned a non-OK gRPC code
over five minutes, use this query when traffic is present. The fallback handles a missing error series.

```promql
(sum(rate(finfocus_plugin_requests_total{grpc_code!="OK"}[5m])) or vector(0))
/ sum(rate(finfocus_plugin_requests_total[5m]))
```

## Distributed Tracing

### OpenTelemetry Integration

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

func (p *Plugin) GetActualCost(ctx context.Context, req *pb.GetActualCostRequest) (*pb.GetActualCostResponse, error) {
    tracer := otel.Tracer("finfocus-plugin")
    ctx, span := tracer.Start(ctx, "GetActualCost")
    defer span.End()

    // Add span attributes
    span.SetAttributes(
        attribute.String("provider", req.Resource.Provider),
        attribute.String("resource_type", req.Resource.ResourceType),
        attribute.String("region", req.Resource.Region),
    )

    // Process request
    result, err := p.processActualCostRequest(ctx, req)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return nil, err
    }

    // Add telemetry metadata to response
    if result.Telemetry == nil {
        result.Telemetry = &pb.TelemetryMetadata{}
    }

    result.Telemetry.TraceId = span.SpanContext().TraceID().String()
    result.Telemetry.SpanId = span.SpanContext().SpanID().String()
    result.Telemetry.ProcessingTimeMs = time.Since(startTime).Milliseconds()

    return result, nil
}
```

### Trace Context Propagation

```go
// Extract trace context from incoming gRPC metadata
func extractTraceContext(ctx context.Context) context.Context {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return ctx
    }

    return otel.GetTextMapPropagator().Extract(ctx, &metadataCarrier{md: md})
}

// Inject trace context into outgoing requests
func injectTraceContext(ctx context.Context) context.Context {
    md := metadata.New(nil)
    otel.GetTextMapPropagator().Inject(ctx, &metadataCarrier{md: md})
    return metadata.NewOutgoingContext(ctx, md)
}
```

## Structured Logging

### Log Entry Format

```go
type LogEntry struct {
    Timestamp    time.Time         `json:"timestamp"`
    Level        string            `json:"level"`
    Message      string            `json:"message"`
    Component    string            `json:"component"`
    TraceID      string            `json:"trace_id,omitempty"`
    SpanID       string            `json:"span_id,omitempty"`
    Fields       map[string]string `json:"fields,omitempty"`
    ErrorDetails *ErrorDetails     `json:"error_details,omitempty"`
}
```

### Logging Implementation

```go
func (p *Plugin) logWithContext(ctx context.Context, level pricing.LogLevel, component, message string, fields map[string]string) {
    entry := &pb.LogEntry{
        Timestamp: timestamppb.Now(),
        Level:     string(level),
        Message:   message,
        Component: component,
        Fields:    fields,
    }

    // Extract trace context
    span := trace.SpanFromContext(ctx)
    if span.SpanContext().IsValid() {
        entry.TraceId = span.SpanContext().TraceID().String()
        entry.SpanId = span.SpanContext().SpanID().String()
    }

    // Validate and emit log
    if suite := pricing.ValidateLogEntry(entry.Level, entry.Message, entry.Component, entry.TraceId, entry.SpanId, entry.Fields); !suite.IsValid() {
        // Handle validation errors
        return
    }

    p.logger.Log(entry)
}

// Usage example
p.logWithContext(ctx, pricing.LogLevelInfo, "cost-service", "Processing cost query", map[string]string{
    "method":        "GetActualCost",
    "provider":      req.Resource.Provider,
    "resource_type": req.Resource.ResourceType,
    "request_id":    requestID,
})
```

## Testing Observability

Exercise both healthy and failing dependency checks. Verify that the HTTP probe returns 200 and
503 respectively. After a successful and a failed native gRPC request, scrape `/metrics` and check
the counter labels for both status codes. Confirm your dashboards use the same registry and labels.

## Dashboard Templates

### Prometheus/Grafana Dashboard

```json
{
  "dashboard": {
    "title": "FinFocus Plugin Observability",
    "panels": [
      {
        "title": "Request Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(finfocus_plugin_requests_total[5m])",
            "legendFormat": "{{grpc_method}} - {{plugin_name}} - {{grpc_code}}"
          }
        ]
      },
      {
        "title": "Error Rate",
        "type": "singlestat",
        "targets": [
          {
            "expr": "(sum(rate(finfocus_plugin_requests_total{grpc_code!=\"OK\"}[5m])) or vector(0)) / sum(rate(finfocus_plugin_requests_total[5m])) * 100"
          }
        ]
      },
      {
        "title": "P95 latency by method and plugin",
        "type": "timeseries",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, sum by (le, grpc_method, plugin_name) (rate(finfocus_plugin_request_duration_seconds_bucket[5m])))"
          }
        ]
      }
    ]
  }
}
```

### CloudWatch Dashboard

```yaml
Resources:
  FinFocusDashboard:
    Type: AWS::CloudWatch::Dashboard
    Properties:
      DashboardName: FinFocus-Plugin-Observability
      DashboardBody: !Sub |
        {
          "widgets": [
            {
              "type": "metric",
              "properties": {
                "metrics": [
                  ["AWS/ApplicationELB", "RequestCount"],
                  ["AWS/ApplicationELB", "HTTPCode_Target_2XX_Count"],
                  ["AWS/ApplicationELB", "HTTPCode_Target_4XX_Count"],
                  ["AWS/ApplicationELB", "HTTPCode_Target_5XX_Count"]
                ],
                "period": 300,
                "stat": "Sum",
                "region": "us-east-1",
                "title": "Request Metrics"
              }
            }
          ]
        }
```

## Best Practices

### 1. Metric Naming and Labeling

- Use consistent metric naming: `finfocus_<component>_<metric>_<unit>`
- Apply standard labels: `method`, `provider`, `resource_type`, `region`
- Avoid high-cardinality labels (e.g., user IDs, request IDs)
- Validate metric names and label values

### 2. Error Handling and Logging

- Use structured logging with consistent fields
- Include trace context in all log entries
- Classify errors by category: `network`, `auth`, `data`, `validation`
- Provide actionable error messages

### 3. Performance Considerations

- Minimize observability overhead (<5% of request time)
- Use sampling for high-volume traces
- Batch metric updates where possible
- Cache health check results for short periods

### 4. Security

- Sanitize sensitive data from logs and metrics
- Don't include credentials or PII in telemetry
- Use correlation IDs instead of user identifiers
- Implement proper access controls for observability endpoints

## Troubleshooting

### Common Issues

1. **High Cardinality Metrics**
   - **Problem**: Too many unique label combinations
   - **Solution**: Reduce label diversity, use sampling

2. **Missing Trace Context**
   - **Problem**: Traces not connected across services
   - **Solution**: Ensure proper context propagation

3. **Slow Health Checks**
   - **Problem**: Health checks timing out
   - **Solution**: Use shorter timeouts, cache results

4. **Log Volume Issues**
   - **Problem**: Excessive logging impacting performance
   - **Solution**: Adjust log levels, use sampling

### Debugging Steps

1. **Verify Observability Endpoints**

   ```bash
   # Connect mode with the HTTP health endpoint enabled
   curl -fsS http://localhost:8080/healthz

   # Separate Prometheus listener after plugin traffic
   curl -fsS http://localhost:9090/metrics
   ```

2. **Validate custom metric names in Go**

   ```go
   // Validate metric implementation
   if err := pricing.ValidateMetricNameStrict(metricName); err != nil {
       log.Printf("Invalid metric name: %v", err)
   }
   ```

3. **Trace Validation**

   ```go
   // Verify trace context
   suite := pricing.ValidateObservabilityMetadata(traceID, spanID, requestID, processingTime, qualityScore)
   if !suite.IsValid() {
       log.Printf("Invalid telemetry: %v", suite.Errors)
   }
   ```

### Performance Monitoring

Monitor observability overhead:

```go
// Measure observability impact
start := time.Now()
// ... business logic ...
businessDuration := time.Since(start)

observabilityStart := time.Now()
// ... observability collection ...
observabilityDuration := time.Since(observabilityStart)

overhead := float64(observabilityDuration) / float64(businessDuration) * 100
if overhead > 5.0 {
    log.Printf("High observability overhead: %.2f%%", overhead)
}
```
