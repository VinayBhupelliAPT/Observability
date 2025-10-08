# Quick Reference Guide

A cheat sheet for common commands, patterns, and queries you'll use throughout this project.

## 📦 Go Commands

### Module Management
```bash
# Initialize module
go mod init github.com/yourusername/observability

# Add dependency
go get package-name

# Tidy dependencies (remove unused)
go mod tidy

# Download dependencies
go mod download

# Verify dependencies
go mod verify
```

### Running Services
```bash
# Run a service
go run services/api/main.go

# Build a service
go build -o bin/api services/api/main.go

# Run with live reload (install air first: go install github.com/cosmtrek/air@latest)
air

# Format code
go fmt ./...

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## 🐳 Docker Commands

### Docker Compose
```bash
# Start all services
docker-compose up

# Start in background
docker-compose up -d

# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v

# View logs
docker-compose logs

# Follow logs for specific service
docker-compose logs -f api

# Rebuild services
docker-compose up --build

# Restart specific service
docker-compose restart api

# View running containers
docker-compose ps
```

### Docker Debugging
```bash
# Execute command in container
docker-compose exec api sh

# View container logs
docker logs container-name

# Inspect container
docker inspect container-name

# Remove all stopped containers
docker container prune

# Remove all unused images
docker image prune -a
```

## 🔧 OpenTelemetry Patterns

### Initialize TracerProvider
```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/sdk/trace"
    "go.opentelemetry.io/otel/sdk/resource"
    semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

func initTracer() (*trace.TracerProvider, error) {
    res, err := resource.New(ctx,
        resource.WithAttributes(
            semconv.ServiceName("my-service"),
            semconv.ServiceVersion("1.0.0"),
        ),
    )
    
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),
        trace.WithResource(res),
    )
    
    otel.SetTracerProvider(tp)
    return tp, nil
}
```

### Create Spans
```go
// Get tracer
tracer := otel.Tracer("my-service")

// Create span
ctx, span := tracer.Start(ctx, "operation-name")
defer span.End()

// Add attributes
span.SetAttributes(
    attribute.String("key", "value"),
    attribute.Int("count", 42),
    attribute.Bool("success", true),
)

// Add event
span.AddEvent("milestone")

// Record error
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
}

// Set status
span.SetStatus(codes.Ok, "")
```

### Initialize MeterProvider
```go
import (
    "go.opentelemetry.io/otel/metric"
    "go.opentelemetry.io/otel/sdk/metric"
)

func initMeter() (*metric.MeterProvider, error) {
    mp := metric.NewMeterProvider(
        metric.WithReader(reader),
        metric.WithResource(res),
    )
    
    otel.SetMeterProvider(mp)
    return mp, nil
}
```

### Create Metrics
```go
// Get meter
meter := otel.Meter("my-service")

// Counter (only goes up)
counter, _ := meter.Int64Counter(
    "requests_total",
    metric.WithDescription("Total number of requests"),
    metric.WithUnit("{request}"),
)
counter.Add(ctx, 1, attribute.String("method", "GET"))

// UpDownCounter (gauge - can go up or down)
gauge, _ := meter.Int64UpDownCounter(
    "queue_size",
    metric.WithDescription("Current queue size"),
)
gauge.Add(ctx, 5)   // add items
gauge.Add(ctx, -2)  // remove items

// Histogram (distribution)
histogram, _ := meter.Float64Histogram(
    "request_duration_seconds",
    metric.WithDescription("Request duration"),
    metric.WithUnit("s"),
)
histogram.Record(ctx, 0.256, attribute.String("endpoint", "/orders"))

// Observable Gauge (async)
_, _ = meter.Float64ObservableGauge(
    "cpu_usage",
    metric.WithDescription("Current CPU usage"),
    metric.WithCallback(func(ctx context.Context, o metric.Float64Observer) error {
        o.Observe(getCPUUsage())
        return nil
    }),
)
```

### Context Propagation
```go
// HTTP Server (extract context)
import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

handler := otelhttp.NewHandler(http.HandlerFunc(yourHandler), "operation-name")
http.Handle("/path", handler)

// HTTP Client (inject context)
import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

client := &http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
resp, _ := client.Do(req)
```

## 📊 Prometheus Queries (PromQL)

### Basic Queries
```promql
# Current value
metric_name

# Filter by labels
metric_name{label="value"}

# Multiple label filters
metric_name{label1="value1", label2="value2"}

# Regex match
metric_name{label=~"val.*"}

# Not equal
metric_name{label!="value"}
```

### Rate and Increase
```promql
# Per-second rate over 5 minutes
rate(requests_total[5m])

# Total increase over 5 minutes
increase(requests_total[5m])

# Rate for counters with resets
irate(requests_total[5m])
```

### Aggregation
```promql
# Sum
sum(metric_name)

# Sum by label
sum(metric_name) by (label)

# Average
avg(metric_name)

# Min/Max
min(metric_name)
max(metric_name)

# Count
count(metric_name)

# Top K
topk(5, metric_name)
```

### Histogram Queries
```promql
# 95th percentile
histogram_quantile(0.95, rate(request_duration_bucket[5m]))

# Multiple quantiles
histogram_quantile(0.50, rate(request_duration_bucket[5m]))  # p50
histogram_quantile(0.95, rate(request_duration_bucket[5m]))  # p95
histogram_quantile(0.99, rate(request_duration_bucket[5m]))  # p99

# Average from histogram
rate(request_duration_sum[5m]) / rate(request_duration_count[5m])
```

### Useful Patterns
```promql
# Error rate
sum(rate(requests_total{status=~"5.."}[5m])) / sum(rate(requests_total[5m]))

# Success rate
sum(rate(requests_total{status="200"}[5m])) / sum(rate(requests_total[5m]))

# Requests per second
sum(rate(requests_total[5m]))

# Memory usage
process_resident_memory_bytes / 1024 / 1024  # Convert to MB
```

## 📝 Loki Queries (LogQL)

### Stream Selectors
```logql
# All logs from service
{service="api"}

# Multiple labels
{service="api", environment="prod"}

# Regex match
{service=~"api|inventory"}

# Not equal
{service!="payment"}
```

### Line Filters
```logql
# Contains
{service="api"} |= "error"

# Doesn't contain
{service="api"} != "debug"

# Regex match
{service="api"} |~ "error|fail|exception"

# Case-insensitive
{service="api"} |~ "(?i)error"
```

### Parsing and Filtering
```logql
# Parse JSON logs
{service="api"} | json

# Parse and filter
{service="api"} | json | level="error"

# Parse specific fields
{service="api"} | json | level="error" | user_id!=""

# Pattern parsing
{service="api"} | pattern `<timestamp> <level> <message>`

# Logfmt parsing
{service="api"} | logfmt
```

### Aggregations
```logql
# Count over time
count_over_time({service="api"}[5m])

# Rate
rate({service="api"}[5m])

# Bytes over time
bytes_over_time({service="api"}[5m])

# Sum by label
sum(rate({service=~"api|inventory"}[5m])) by (service)

# Top K
topk(10, sum by (msg) (count_over_time({level="error"}[1h])))
```

### Filtering by Trace
```logql
# Find logs for specific trace
{service="api"} | json | trace_id="abc123def456"

# Find errors with traces
{service="api"} | json | level="error" | trace_id!=""
```

## 📈 Grafana Dashboard Tips

### Time Range Variables
```
$__interval      # Auto interval
$__rate_interval # Interval for rate
$__timeFilter    # Time range filter
```

### Common Panel Queries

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

**Latency Heatmap:**
```promql
sum(increase(http_request_duration_seconds_bucket[5m])) by (le)
```

**Active Services:**
```promql
up
```

## 🔍 Debugging Commands

### Check if Prometheus is scraping
```bash
curl http://localhost:9090/api/v1/targets
```

### Query Prometheus directly
```bash
curl 'http://localhost:9090/api/v1/query?query=up'
```

### Check service metrics endpoint
```bash
curl http://localhost:8080/metrics
```

### Test OpenTelemetry Collector
```bash
# Check health
curl http://localhost:13133/

# Check metrics
curl http://localhost:8889/metrics
```

### Query Loki directly
```bash
curl -G -s "http://localhost:3100/loki/api/v1/query" \
  --data-urlencode 'query={service="api"}' | jq
```

### Check Tempo
```bash
# Search traces
curl "http://localhost:3200/api/search?tags=service.name%3Dapi"
```

## 🧪 Testing Patterns

### Load Testing with curl
```bash
# Simple load test
for i in {1..100}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":2,"amount":999.99}'
done
```

### Using hey (install: go install github.com/rakyll/hey@latest)
```bash
# 1000 requests, 50 concurrent
hey -n 1000 -c 50 -m POST \
  -H "Content-Type: application/json" \
  -d '{"product":"laptop","quantity":2,"amount":999.99}' \
  http://localhost:8080/orders
```

### Using wrk
```bash
wrk -t4 -c100 -d30s http://localhost:8080/orders
```

## 🌍 Environment Variables

Common environment variables you'll use:

```bash
# OpenTelemetry
export OTEL_SERVICE_NAME=api-service
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
export OTEL_TRACES_SAMPLER=parentbased_traceidratio
export OTEL_TRACES_SAMPLER_ARG=0.1

# Application
export PORT=8080
export DB_HOST=localhost
export DB_PORT=5432
export LOG_LEVEL=info
```

## 📚 Useful URLs

When running the full stack:

| Service | URL | Purpose |
|---------|-----|---------|
| API Service | http://localhost:8080 | Main API |
| API Metrics | http://localhost:8080/metrics | Prometheus metrics |
| Inventory Service | http://localhost:8081 | Inventory API |
| Payment Service | http://localhost:8082 | Payment API |
| Prometheus | http://localhost:9090 | Metrics UI |
| Grafana | http://localhost:3000 | Dashboards (admin/admin) |
| Tempo | http://localhost:3200 | Traces API |
| Loki | http://localhost:3100 | Logs API |
| OTel Collector | http://localhost:13133 | Health check |

## 🎯 Common Troubleshooting

### Issue: Spans not appearing in Tempo
```bash
# Check if collector is receiving traces
curl http://localhost:13133/

# Check collector logs
docker-compose logs otel-collector

# Verify exporter configuration
# Make sure OTLP endpoint is correct in code
```

### Issue: Metrics not showing in Prometheus
```bash
# Check targets
curl http://localhost:9090/api/v1/targets

# Check if service exposes metrics
curl http://localhost:8080/metrics

# Verify prometheus.yml configuration
```

### Issue: Logs not in Loki
```bash
# Check Promtail logs
docker-compose logs promtail

# Check Loki is running
curl http://localhost:3100/ready

# Query Loki directly
curl -G "http://localhost:3100/loki/api/v1/labels"
```

## 💾 Backup and Reset

### Reset all data
```bash
docker-compose down -v
docker-compose up -d
```

### Backup Grafana dashboards
```bash
# Export dashboard JSON from UI
# Save to grafana/dashboards/
```

---

**Keep this file handy as you work through the project!**

For detailed explanations, refer to [TOOL_NOTES.md](./TOOL_NOTES.md)

