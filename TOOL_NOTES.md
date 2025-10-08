# Observability Tools - Learning Notes

## Table of Contents
1. [OpenTelemetry](#opentelemetry)
2. [Prometheus](#prometheus)
3. [Tempo](#tempo)
4. [Loki](#loki)
5. [Grafana](#grafana)
6. [OpenTelemetry Collector](#opentelemetry-collector)

---

## OpenTelemetry

### What is OpenTelemetry?

OpenTelemetry (OTel) is an **open-source observability framework** that provides:
- APIs for instrumenting applications
- SDKs for collecting telemetry data
- Standard protocols for exporting data

Think of it as the **data collection layer** in your observability stack.

### Core Concepts

#### 1. **Signals**
OpenTelemetry works with three types of telemetry signals:
- **Traces**: Track requests across services
- **Metrics**: Numerical measurements over time
- **Logs**: Text records of events

#### 2. **Instrumentation**
Two types:
- **Automatic**: Libraries that auto-instrument frameworks (e.g., HTTP, database)
- **Manual**: Code you write to add custom spans, metrics, and logs

#### 3. **Components**

**TracerProvider**
- Factory for creating Tracers
- Configured with exporters and processors
- One per application

**MeterProvider**
- Factory for creating Meters
- Configured with metric readers and exporters
- One per application

**Tracer**
- Creates Spans
- Get from TracerProvider
- Named by instrumentation scope

**Meter**
- Creates Instruments (metrics)
- Get from MeterProvider
- Named by instrumentation scope

### Go SDK Structure

```go
// Initialize SDK
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/sdk/trace"
    "go.opentelemetry.io/otel/sdk/metric"
)

// Setup TracerProvider
tp := trace.NewTracerProvider(
    trace.WithBatcher(exporter),
    trace.WithResource(resource),
)
otel.SetTracerProvider(tp)

// Setup MeterProvider
mp := metric.NewMeterProvider(
    metric.WithReader(reader),
    metric.WithResource(resource),
)
otel.SetMeterProvider(mp)

// Get Tracer
tracer := otel.Tracer("my-service")

// Get Meter
meter := otel.Meter("my-service")
```

### Key Packages for Go

```bash
# Core SDK
go.opentelemetry.io/otel
go.opentelemetry.io/otel/sdk

# Exporters
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc  # Traces to Collector
go.opentelemetry.io/otel/exporters/prometheus                     # Metrics to Prometheus
go.opentelemetry.io/otel/exporters/stdout                         # Debug to console

# Instrumentation
go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp    # HTTP
go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin  # Gin
```

### Resource Attributes

Resources describe your service:
```go
resource.NewWithAttributes(
    semconv.SchemaURL,
    semconv.ServiceName("api-service"),
    semconv.ServiceVersion("1.0.0"),
    attribute.String("environment", "production"),
)
```

### Best Practices

✅ **DO:**
- Initialize OTel SDK at application startup
- Use semantic conventions for attribute names
- Always shutdown providers gracefully
- Propagate context everywhere
- Use structured attributes, not string formatting

❌ **DON'T:**
- Create multiple providers
- Ignore context in function calls
- Add high-cardinality attributes (user IDs, etc.)
- Block on export operations

---

## Prometheus

### What is Prometheus?

Prometheus is a **metrics storage and query engine**:
- Time-series database
- Pull-based metric collection (scraping)
- Powerful query language (PromQL)
- Built-in alerting

Think of it as the **metrics database** in your stack.

### Core Concepts

#### 1. **Metric Types**

**Counter**
- Only goes up (resets to 0 on restart)
- Examples: total requests, total errors
- Use for: counting events
```go
counter, _ := meter.Int64Counter("requests_total")
counter.Add(ctx, 1)
```

**Gauge**
- Can go up or down
- Examples: current memory, queue length, temperature
- Use for: current state
```go
gauge, _ := meter.Int64UpDownCounter("queue_length")
gauge.Add(ctx, 5)  // Add to queue
gauge.Add(ctx, -2) // Remove from queue
```

**Histogram**
- Distribution of values in buckets
- Examples: request duration, response size
- Automatically provides: count, sum, buckets
```go
histogram, _ := meter.Float64Histogram(
    "request_duration_seconds",
    metric.WithUnit("s"),
)
histogram.Record(ctx, 0.250) // 250ms
```

**Summary** (Note: Not in OTel, use Histogram instead)
- Similar to histogram but calculates quantiles on client
- Generally avoid in favor of histograms

#### 2. **Labels/Attributes**

Add dimensions to metrics:
```go
counter.Add(ctx, 1,
    attribute.String("method", "GET"),
    attribute.String("status", "200"),
    attribute.String("endpoint", "/orders"),
)
```

**Cardinality Warning:** Each unique label combination creates a new time series!
- ✅ Good: `method`, `status`, `endpoint` (limited values)
- ❌ Bad: `user_id`, `email`, `trace_id` (unlimited values)

#### 3. **PromQL (Query Language)**

Basic queries:
```promql
# Current value
http_requests_total

# Filter by labels
http_requests_total{method="GET", status="200"}

# Rate over time
rate(http_requests_total[5m])

# Quantiles from histogram
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Aggregation
sum(rate(http_requests_total[5m])) by (service)
```

### Prometheus Configuration

**prometheus.yml**
```yaml
global:
  scrape_interval: 15s      # How often to scrape
  evaluation_interval: 15s  # How often to evaluate rules

scrape_configs:
  - job_name: 'my-service'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'  # Where to scrape
```

### Metric Naming Conventions

Pattern: `<namespace>_<subsystem>_<name>_<unit>`

Examples:
- `http_requests_total` (counter)
- `http_request_duration_seconds` (histogram)
- `process_cpu_seconds_total` (counter)
- `node_memory_bytes` (gauge)

Rules:
- Use underscores, not camelCase
- Counters end with `_total`
- Include unit in name (`_seconds`, `_bytes`)

### Best Practices

✅ **DO:**
- Expose `/metrics` endpoint for Prometheus to scrape
- Use appropriate metric types
- Keep label cardinality low
- Use consistent naming conventions
- Set up recording rules for expensive queries

❌ **DON'T:**
- Use metrics for logging (use logs!)
- Create metrics dynamically
- Use high-cardinality labels
- Store metrics with same name but different types

---

## Tempo

### What is Tempo?

Tempo is a **distributed tracing backend** by Grafana:
- Stores traces efficiently
- Designed for scale and cost-effectiveness
- Minimal storage requirements
- Integrates seamlessly with Grafana

Think of it as the **trace database** in your stack.

### Core Concepts

#### 1. **Traces and Spans**

**Trace**
- End-to-end journey of a request
- Has unique TraceID
- Made up of multiple spans

**Span**
- Single unit of work
- Has SpanID and parent SpanID
- Contains timing and metadata

Example trace:
```
Trace: Order Processing (TraceID: abc123)
├─ Span: HTTP POST /orders (100ms)
   ├─ Span: Validate Order (10ms)
   ├─ Span: Check Inventory (30ms)
   │  └─ Span: Database Query (20ms)
   └─ Span: Process Payment (50ms)
      └─ Span: Call Payment Gateway (40ms)
```

#### 2. **Trace Context**

Context propagation across services:
- **TraceID**: Unique ID for entire trace
- **SpanID**: ID of current span
- **TraceFlags**: Sampling decision
- **TraceState**: Additional vendor data

Propagated via HTTP headers:
```
traceparent: 00-abc123def456-111222333-01
```

#### 3. **Span Attributes**

Add metadata to spans:
```go
span.SetAttributes(
    attribute.String("http.method", "POST"),
    attribute.Int("http.status_code", 200),
    attribute.String("order.id", orderID),
)
```

Standard attributes: https://opentelemetry.io/docs/specs/semconv/

#### 4. **Span Events**

Mark points in time:
```go
span.AddEvent("Order validated",
    trace.WithAttributes(
        attribute.Int("item_count", 3),
    ),
)
```

#### 5. **Span Status**

Indicate success or failure:
```go
// Success (default)
span.SetStatus(codes.Ok, "")

// Error
span.SetStatus(codes.Error, "payment failed")
span.RecordError(err)
```

### Creating Spans in Go

```go
// Get tracer
tracer := otel.Tracer("my-service")

// Create span
ctx, span := tracer.Start(ctx, "operation-name")
defer span.End()

// Add attributes
span.SetAttributes(
    attribute.String("key", "value"),
)

// Add event
span.AddEvent("milestone-reached")

// Handle errors
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
    return err
}
```

### Tempo Configuration

**tempo.yml**
```yaml
server:
  http_listen_port: 3200

distributor:
  receivers:
    otlp:
      protocols:
        grpc:
          endpoint: 0.0.0.0:4317

storage:
  trace:
    backend: local
    wal:
      path: /tmp/tempo/wal
    local:
      path: /tmp/tempo/blocks
```

### Sampling

To reduce data volume:

**Always On** (development)
```go
trace.WithSampler(trace.AlwaysSample())
```

**Probability** (production)
```go
trace.WithSampler(trace.TraceIDRatioBased(0.1)) // 10%
```

**Parent-based**
```go
trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(0.1)))
```

### Best Practices

✅ **DO:**
- Use semantic naming for spans
- Propagate context through all functions
- Add meaningful attributes
- Sample in production
- Record errors on spans

❌ **DON'T:**
- Create spans without ending them
- Add high-cardinality attributes
- Log detailed data in spans (use logs!)
- Create too many spans (causes overhead)

---

## Loki

### What is Loki?

Loki is a **log aggregation system** by Grafana:
- Inspired by Prometheus
- Indexes only metadata (labels), not content
- Cost-effective log storage
- Integrates with Grafana

Think of it as the **log database** in your stack.

### Core Concepts

#### 1. **Log Streams**

Logs are organized by labels:
```
{service="api", environment="prod", level="error"}
{service="inventory", environment="prod", level="info"}
```

Each unique label set = one stream

#### 2. **Labels vs. Content**

**Labels** (indexed):
- Service name
- Environment
- Log level
- Container name

**Content** (not indexed):
- Actual log message
- Request IDs
- User IDs
- Error details

**Rule:** If you need to filter on it frequently, make it a label. Otherwise, put it in content.

#### 3. **LogQL (Query Language)**

Similar to PromQL:

**Stream Selector:**
```logql
{service="api"}
{service="api", level="error"}
```

**Line Filter:**
```logql
{service="api"} |= "error"          # Contains
{service="api"} != "debug"          # Doesn't contain
{service="api"} |~ "error|fail"     # Regex match
```

**Label Parser:**
```logql
{service="api"} | json | level="error"
```

**Aggregation:**
```logql
rate({service="api"}[5m])
count_over_time({service="api"}[5m])
```

### Structured Logging in Go

Using Zap:
```go
import "go.uber.org/zap"

logger, _ := zap.NewProduction()
defer logger.Sync()

logger.Info("order created",
    zap.String("order_id", orderID),
    zap.Float64("amount", 99.99),
    zap.String("trace_id", traceID),
)

// Output:
// {"level":"info","msg":"order created","order_id":"123","amount":99.99,"trace_id":"abc"}
```

### Log Levels

Standard levels (least to most severe):
1. **DEBUG**: Detailed diagnostic info
2. **INFO**: General informational messages
3. **WARN**: Warning messages
4. **ERROR**: Error events
5. **FATAL**: Critical errors causing shutdown

### Promtail (Log Shipper)

Promtail collects logs and sends to Loki:

**promtail-config.yml**
```yaml
server:
  http_listen_port: 9080

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: containers
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
    
    relabel_configs:
      # Container name as label
      - source_labels: ['__meta_docker_container_name']
        target_label: 'container'
      
      # Service name
      - source_labels: ['__meta_docker_container_label_com_docker_compose_service']
        target_label: 'service'
```

### Trace Correlation

Link logs to traces:
```go
func LogWithTrace(ctx context.Context, msg string) {
    span := trace.SpanFromContext(ctx)
    traceID := span.SpanContext().TraceID().String()
    spanID := span.SpanContext().SpanID().String()
    
    logger.Info(msg,
        zap.String("trace_id", traceID),
        zap.String("span_id", spanID),
    )
}
```

Then query in Loki:
```logql
{service="api"} | json | trace_id="abc123def456"
```

### Best Practices

✅ **DO:**
- Use structured logging (JSON)
- Include trace IDs in logs
- Keep label cardinality low
- Use consistent log formats
- Set appropriate log levels

❌ **DON'T:**
- Use unique labels (user_id, request_id)
- Log sensitive data
- Log at DEBUG level in production
- Create too many different log streams

---

## Grafana

### What is Grafana?

Grafana is a **visualization and analytics platform**:
- Creates dashboards
- Queries multiple data sources
- Sets up alerts
- Enables exploration

Think of it as the **visualization layer** for all your data.

### Core Concepts

#### 1. **Data Sources**

Grafana connects to:
- Prometheus (metrics)
- Tempo (traces)
- Loki (logs)
- Many others (MySQL, PostgreSQL, etc.)

Configuration:
```yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    url: http://prometheus:9090
    access: proxy
    isDefault: true
```

#### 2. **Dashboards**

Collections of panels:
- Each panel queries a data source
- Visualizes data as graph, table, stat, etc.
- Arranged in rows
- Can have variables

#### 3. **Panels**

Individual visualizations:
- **Time Series**: Line graphs
- **Bar Chart**: Bar graphs
- **Stat**: Single number
- **Gauge**: Progress indicator
- **Table**: Tabular data
- **Heatmap**: Density visualization
- **Logs**: Log viewer
- **Trace**: Trace viewer

#### 4. **Variables**

Make dashboards dynamic:
```
$service: api, inventory, payment
$environment: dev, staging, prod
$interval: 1m, 5m, 15m
```

Use in queries:
```promql
rate(http_requests_total{service="$service"}[$interval])
```

#### 5. **Transformations**

Modify query results:
- Filter by value
- Merge queries
- Calculate differences
- Rename fields

### Useful PromQL for Dashboards

**Request Rate:**
```promql
sum(rate(http_requests_total[5m])) by (service)
```

**Error Rate:**
```promql
sum(rate(http_requests_total{status=~"5.."}[5m])) 
/ 
sum(rate(http_requests_total[5m]))
```

**Latency Percentiles:**
```promql
histogram_quantile(0.95, 
  sum(rate(http_request_duration_seconds_bucket[5m])) by (le)
)
```

**Memory Usage:**
```promql
process_resident_memory_bytes
```

### Useful LogQL for Dashboards

**Error Logs:**
```logql
{service=~"$service"} | json | level="error"
```

**Log Rate:**
```logql
rate({service=~"$service"}[5m])
```

**Top Error Messages:**
```logql
topk(10, 
  sum by (msg) (count_over_time({level="error"}[1h]))
)
```

### Drilldowns

Link between data types:

**1. Metrics → Traces**
- Click on metric spike
- Open traces from that time range
- Filter by service/operation

**2. Traces → Logs**
- Click on span
- View logs with same trace_id
- See detailed context

**3. Logs → Traces**
- Click on trace_id in log
- Open trace view
- See full request flow

Configuration in datasource:
```yaml
datasources:
  - name: Loki
    type: loki
    url: http://loki:3100
    jsonData:
      derivedFields:
        - datasourceUid: tempo
          matcherRegex: "trace_id=(\\w+)"
          name: TraceID
          url: "$${__value.raw}"
```

### Alerting

Create alert rules:

**Example:** High Error Rate
- **Condition**: `error_rate > 0.05` (5%)
- **Duration**: `for 5m`
- **Actions**: 
  - Send to Slack
  - Create incident
  - Page on-call

### Best Practices

✅ **DO:**
- Organize dashboards by audience (Dev, Ops, Business)
- Use variables for flexibility
- Set up meaningful alerts
- Document panels with descriptions
- Use consistent naming

❌ **DON'T:**
- Create too many dashboards
- Use complex queries that slow down UI
- Alert on everything (alert fatigue)
- Forget to set time ranges

---

## OpenTelemetry Collector

### What is OpenTelemetry Collector?

The Collector is a **vendor-agnostic telemetry receiver, processor, and exporter**:
- Receives telemetry from apps
- Processes and transforms data
- Exports to backends
- Decouples apps from backends

Think of it as a **data pipeline** between your app and storage.

### Architecture

```
Application (OTel SDK)
    ↓
Collector (receive, process, export)
    ↓
Backends (Prometheus, Tempo, Loki)
```

### Components

#### 1. **Receivers**
Accept telemetry data:
- OTLP (OpenTelemetry Protocol)
- Prometheus
- Jaeger
- Zipkin

#### 2. **Processors**
Transform data:
- Batch
- Filter
- Attributes (add/remove)
- Sampling

#### 3. **Exporters**
Send data to backends:
- OTLP
- Prometheus
- Jaeger
- Logging (stdout)

### Configuration

**otel-collector-config.yml**
```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
    timeout: 10s
    send_batch_size: 1024
  
  attributes:
    actions:
      - key: environment
        value: production
        action: insert

exporters:
  prometheus:
    endpoint: "0.0.0.0:8889"
  
  otlp/tempo:
    endpoint: tempo:4317
    tls:
      insecure: true
  
  logging:
    loglevel: info

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch, attributes]
      exporters: [otlp/tempo, logging]
    
    metrics:
      receivers: [otlp]
      processors: [batch]
      exporters: [prometheus]
```

### Why Use Collector?

**Benefits:**
1. **Decoupling**: Change backends without changing app code
2. **Performance**: Offload processing from apps
3. **Enrichment**: Add environment tags centrally
4. **Sampling**: Reduce data volume
5. **Multiple Exports**: Send to multiple backends

### Deployment Patterns

**Agent Pattern:**
- Collector runs alongside app
- Collects from local app
- Forwards to central collector

**Gateway Pattern:**
- Central collector
- All apps send to it
- Processes and exports

### Best Practices

✅ **DO:**
- Use batching to reduce network calls
- Set resource limits
- Monitor collector health
- Use sampling for high-volume traces

❌ **DON'T:**
- Run without resource limits
- Skip batching (causes overhead)
- Use complex processing pipelines

---

## Putting It All Together

### The Complete Flow

```
1. Application Code (Go)
   ↓
   - Creates traces (OTel SDK)
   - Records metrics (OTel SDK)
   - Writes logs (Zap)
   ↓
2. OpenTelemetry Collector
   ↓
   - Receives via OTLP
   - Processes (batch, enrich)
   - Exports to backends
   ↓
3. Storage Backends
   - Prometheus (metrics)
   - Tempo (traces)
   - Loki (logs)
   ↓
4. Grafana
   - Queries all backends
   - Displays in dashboards
   - Enables drilldowns
```

### The Observability Loop

1. **Instrument**: Add OTel to code
2. **Collect**: Gather telemetry via Collector
3. **Store**: Save in purpose-built backends
4. **Visualize**: Create Grafana dashboards
5. **Alert**: Notify on issues
6. **Debug**: Use traces + logs to find root cause
7. **Improve**: Optimize based on insights
8. **Repeat**: Continuously monitor

---

## Learning Resources

### Official Documentation
- OpenTelemetry: https://opentelemetry.io/docs/
- Prometheus: https://prometheus.io/docs/
- Tempo: https://grafana.com/docs/tempo/
- Loki: https://grafana.com/docs/loki/
- Grafana: https://grafana.com/docs/grafana/

### Go Specific
- OTel Go: https://opentelemetry.io/docs/languages/go/
- OTel Go Examples: https://github.com/open-telemetry/opentelemetry-go/tree/main/example

### Best Practices
- Google SRE Book: https://sre.google/books/
- Semantic Conventions: https://opentelemetry.io/docs/specs/semconv/

---

## Quick Reference Cheat Sheet

### Common Go Patterns

**Initialize OTel:**
```go
tp, _ := trace.NewTracerProvider(...)
otel.SetTracerProvider(tp)
defer tp.Shutdown(ctx)
```

**Create Span:**
```go
ctx, span := tracer.Start(ctx, "op-name")
defer span.End()
```

**Record Metric:**
```go
counter.Add(ctx, 1, attribute.String("key", "val"))
```

**Log with Trace:**
```go
traceID := trace.SpanFromContext(ctx).SpanContext().TraceID()
logger.Info("msg", zap.String("trace_id", traceID.String()))
```

### Common Queries

**PromQL:**
```promql
rate(metric[5m])                    # Rate
histogram_quantile(0.95, ...)       # P95
sum(...) by (label)                 # Group by
```

**LogQL:**
```logql
{service="api"} |= "error"          # Contains
{service="api"} | json | level="error"  # Parse and filter
rate({service="api"}[5m])           # Rate
```

---

Ready to build your observability system! 🚀

