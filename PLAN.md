# Observability & Monitoring Learning Plan

## Sample Project: Order Processing System

A microservices-based order processing system with:
- **API Service**: Handles HTTP requests for creating and viewing orders (stores in PostgreSQL)
- **Inventory Service**: Manages product inventory (in-memory for simplicity)
- **Payment Service**: Processes payments (simulated with random success/failure)
- **Database**: PostgreSQL for order persistence (simple integration)

This project will demonstrate all observability concepts with real-world scenarios.

---

## Phase 1: Project Setup & Basic Application (Week 1)

### Goal
Create a working Go application without any observability components.

### Tasks

#### Task 1.1: Project Structure Setup
Create the following folder structure:
```
observability/
├── services/
│   ├── api/              # API gateway service
│   ├── inventory/        # Inventory management service
│   ├── payment/          # Payment processing service
│   └── shared/           # Shared code (models, utils)
├── docker-compose.yml    # Docker compose for all services
├── .env                  # Environment variables
├── go.mod                # Go modules
└── README.md
```

**Action Items:**
- Initialize Go module: `go mod init github.com/yourusername/observability`
- Create folder structure
- Create basic README

#### Task 1.2: Build API Service
**File**: `services/api/main.go`

**Functionality:**
- HTTP server on port 8080
- Endpoints:
  - `POST /orders` - Create new order
  - `GET /orders/:id` - Get order by ID
  - `GET /health` - Health check
- Calls inventory and payment services via HTTP

**Dependencies:**
```bash
go get github.com/gin-gonic/gin
go get github.com/google/uuid
```

#### Task 1.3: Build Inventory Service
**File**: `services/inventory/main.go`

**Functionality:**
- HTTP server on port 8081
- Endpoints:
  - `POST /inventory/check` - Check if items are in stock
  - `POST /inventory/reserve` - Reserve items
  - `GET /health` - Health check
- Maintains in-memory inventory map

#### Task 1.4: Build Payment Service
**File**: `services/payment/main.go`

**Functionality:**
- HTTP server on port 8082
- Endpoints:
  - `POST /payment/process` - Process payment
  - `GET /health` - Health check
- Simulates payment processing (90% success rate with random delay)

#### Task 1.5: Create Shared Models
**File**: `services/shared/models.go`

**Includes:**
- Order struct
- InventoryRequest/Response structs
- PaymentRequest/Response structs
- Error types

#### Task 1.6: Setup PostgreSQL and Database Integration
**Files**: 
- `docker-compose.yml` - PostgreSQL container
- `init.sql` - Database initialization script
- `services/shared/db.go` - Simple database connection helper
- `services/api/main.go` - Updated to use PostgreSQL

**Functionality:**
- PostgreSQL container with orders table
- Simple CRUD operations for orders
- API service stores all orders in database
- Can query orders by ID or list all orders

**Dependencies:**
```bash
go get github.com/lib/pq
```

**Endpoints:**
- `POST /orders` - Create order (saves to DB)
- `GET /orders` - List all orders (from DB)
- `GET /orders/:id` - Get specific order (from DB)
- `GET /health` - Health check (includes DB ping)

**Database Schema:**
```sql
CREATE TABLE orders (
    id VARCHAR(255) PRIMARY KEY,
    product VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Run Instructions:**
1. Start PostgreSQL: `docker-compose up -d`
2. Wait for DB to be ready (check with `docker-compose logs postgres`)
3. Run services: `go run services/api/main.go` (etc.)

**Deliverable:** Working application with PostgreSQL persistence for orders

---

## Phase 2: Introduction to OpenTelemetry - Tracing Basics (Week 2)

### Goal
Understand OpenTelemetry SDK and add **basic tracing** to services. We'll start with tracing only (not metrics yet) to keep things simple and see traces printed to console.

### Key Concepts You'll Learn

**What is OpenTelemetry?**
- A framework to collect telemetry data (traces, metrics, logs)
- Vendor-agnostic (works with any backend like Prometheus, Tempo, etc.)
- Provides APIs to instrument your code

**What is a Tracer?**
- Creates "spans" (units of work) in your application
- Tracks timing, errors, and metadata for operations

**What is TracerProvider?**
- Factory that creates Tracers
- Configured once at application startup
- Handles exporting traces to backends (or console for now)

**What is an Exporter?**
- Sends telemetry data to a destination
- `stdout` exporter = prints to console (great for learning!)
- Later we'll use OTLP exporter to send to Tempo

**Why Start with Tracing?**
- See the flow of requests through your services
- Understand parent-child relationships between operations
- Visual and easy to understand
- Foundation for adding metrics and logs later

---

### Tasks

#### Task 2.1: Install OpenTelemetry Packages

```bash
# Core OpenTelemetry API and SDK
go get go.opentelemetry.io/otel
go get go.opentelemetry.io/otel/sdk

# Trace-specific packages
go get go.opentelemetry.io/otel/sdk/trace
go get go.opentelemetry.io/otel/exporters/stdout/stdouttrace

# HTTP instrumentation for net/http
go get go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp

# Semantic conventions (standard attribute names)
go get go.opentelemetry.io/otel/semconv/v1.21.0
```

**What Each Package Does:**

| Package | Purpose | Why We Need It |
|---------|---------|----------------|
| `go.opentelemetry.io/otel` | Core API | Provides `otel.Tracer()`, `otel.SetTracerProvider()` |
| `go.opentelemetry.io/otel/sdk` | SDK implementation | Implements the API, handles batching, sampling |
| `go.opentelemetry.io/otel/sdk/trace` | Trace SDK | Creates TracerProvider, manages spans |
| `go.opentelemetry.io/otel/exporters/stdout/stdouttrace` | Console exporter | Prints traces to console (for learning) |
| `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` | HTTP auto-instrumentation | Automatically creates spans for HTTP requests |
| `go.opentelemetry.io/otel/semconv/v1.21.0` | Semantic conventions | Standard names for attributes (service.name, http.method, etc.) |

---

#### Task 2.2: Create OpenTelemetry Tracing Initialization

**File**: `services/shared/telemetry/tracing.go`

**Functionality:**
- Initialize TracerProvider (the factory for creating traces)
- Use stdout exporter to print traces to console
- Add resource attributes (service name, version)
- Provide shutdown function for graceful cleanup

**What is TracerProvider?**
- One per application (singleton pattern)
- Configured with:
  - **Exporter**: Where to send traces (stdout for now)
  - **Resource**: Metadata about your service (name, version, environment)
  - **Sampler**: Which traces to record (all for now, sampling later)
  - **BatchProcessor**: Batches spans before exporting (efficient)

**Code Structure:**
```go
// 1. Create exporter (stdout = console output)
exporter := stdouttrace.New()

// 2. Create resource (service metadata)
resource := resource.NewWithAttributes(
    semconv.ServiceName("api-service"),
    semconv.ServiceVersion("1.0.0"),
)

// 3. Create TracerProvider
tracerProvider := trace.NewTracerProvider(
    trace.WithBatcher(exporter),  // Export in batches
    trace.WithResource(resource),  // Add service info
)

// 4. Set as global provider
otel.SetTracerProvider(tracerProvider)
```

**Why stdout exporter first?**
- See traces immediately in console
- No infrastructure needed (no Tempo yet)
- Easy to understand what's happening
- Great for learning and debugging

---

#### Task 2.3: Add Manual Spans in API Service

**Updates**: `services/api/main.go`

**Changes:**
1. Initialize tracing on startup
2. Create manual spans for key operations
3. Add span attributes (metadata)
4. Observe trace output in console

**What is a Span?**
- Represents a single operation (e.g., "create order", "check inventory")
- Has:
  - Name: What operation is happening
  - Start/end time: How long it took
  - Attributes: Metadata (order ID, product, amount)
  - Parent: Which span called this one
  - TraceID: Links all spans in one request

**Code Pattern for Manual Spans:**
```go
// Get tracer
tracer := otel.Tracer("api-service")

// Create span
ctx, span := tracer.Start(ctx, "create_order")
defer span.End()  // Always end the span!

// Add attributes (metadata)
span.SetAttributes(
    attribute.String("order.id", orderID),
    attribute.String("product", product),
    attribute.Float64("amount", amount),
)

// If error occurs
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
}
```

**Spans to Add in API Service:**
- `create_order` - Overall order creation
- `validate_order` - Validation step
- `save_order_to_db` - Database save
- Each will show in console with timing

---

#### Task 2.4: Add HTTP Auto-Instrumentation

**Updates**: All services

**Functionality:**
- Use `otelhttp` to automatically create spans for HTTP requests
- Propagate trace context between services via HTTP headers
- See complete traces across API → Inventory → Payment

**What is Context Propagation?**
- Passes TraceID and SpanID between services via HTTP headers
- Header: `traceparent: 00-{trace-id}-{span-id}-01`
- Ensures all spans belong to the same trace

**Code Pattern:**

For HTTP **Server** (receiving requests):
```go
// Wrap handler with otelhttp
handler := otelhttp.NewHandler(
    http.HandlerFunc(createOrder),
    "POST /orders",  // Operation name
)
http.Handle("/orders", handler)
```

For HTTP **Client** (making requests):
```go
// Create client with otelhttp transport
client := &http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}

// Make request (context propagates automatically!)
req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
resp, _ := client.Do(req)
```

**Why use otelhttp?**
- Automatically creates spans for every HTTP request
- Propagates context between services
- Captures HTTP metadata (status code, method, URL)
- Less code to write!

---

#### Task 2.5: Test Basic Tracing

**Actions:**
1. Start all services
2. Create an order
3. Look at console output
4. Understand trace structure

**Expected Console Output:**
```json
{
  "Name": "POST /orders",
  "SpanContext": {
    "TraceID": "abc123...",
    "SpanID": "def456...",
  },
  "Parent": {
    "SpanID": "000000..."
  },
  "StartTime": "2024-01-01T10:00:00Z",
  "EndTime": "2024-01-01T10:00:01Z",
  "Attributes": [
    {"Key": "http.method", "Value": "POST"},
    {"Key": "http.status_code", "Value": 200},
    {"Key": "order.id", "Value": "uuid-here"}
  ],
  "Status": {
    "Code": "Ok"
  }
}
```

**What to Observe:**
- Each operation creates a span
- TraceID is the same across all spans in one request
- Parent-child relationships (which span called which)
- Timing information (how long each operation took)
- Attributes show metadata

**Trace Flow Example:**
```
TraceID: abc123
├─ Span: "POST /orders" (API Service)
   ├─ Span: "validate_order"
   ├─ Span: "POST /inventory/check" (API → Inventory)
   │  └─ Span: "check_stock" (Inventory Service)
   ├─ Span: "POST /payment/process" (API → Payment)
   │  └─ Span: "process_transaction" (Payment Service)
   └─ Span: "save_order_to_db"
```

---

### Why We're NOT Adding Metrics in Phase 2

**Focus on Learning:**
- Tracing is easier to understand first
- See visual flow of requests
- One concept at a time

**Metrics Come Later (Phase 3):**
- Different type of telemetry
- Uses MeterProvider (not TracerProvider)
- Different exporters and patterns

**What is MeterProvider?** (You'll learn in Phase 3)
- Factory for creating Meters
- Meters create metrics (counters, gauges, histograms)
- Similar to TracerProvider but for metrics

---

### Deliverable

By end of Phase 2, you'll have:
- ✅ TracerProvider initialized in all services
- ✅ Manual spans for key operations
- ✅ HTTP auto-instrumentation for all requests
- ✅ Trace context propagation between services
- ✅ Complete traces printed to console
- ✅ Understanding of spans, traces, and context propagation

**Next Phase:** Add Prometheus and implement metrics (counters, gauges, histograms)

---

### Quick Reference - Phase 2 Concepts

| Concept | What It Is | Example |
|---------|-----------|---------|
| **Trace** | Complete journey of a request | Creating an order from start to finish |
| **Span** | Single unit of work | "check_inventory" operation |
| **TraceID** | Unique ID for entire trace | Links all spans together |
| **SpanID** | Unique ID for one span | Identifies this specific operation |
| **Parent SpanID** | Which span called this one | Shows hierarchy |
| **Tracer** | Creates spans | `tracer.Start(ctx, "operation")` |
| **TracerProvider** | Creates tracers | Configured once at startup |
| **Exporter** | Sends traces somewhere | stdout (console), OTLP (Tempo later) |
| **Resource** | Service metadata | service.name, service.version |
| **Context** | Carries trace info | Passed through function calls |
| **Attributes** | Metadata on spans | order.id, product, amount |

---

## Phase 3: Metrics with Prometheus (Week 3)

### Goal
Implement custom metrics and export to Prometheus.

### Tasks

#### Task 3.1: Install Prometheus Dependencies
```bash
go get go.opentelemetry.io/otel/exporters/prometheus
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp
```

#### Task 3.2: Setup Prometheus Exporter
**File**: `services/shared/telemetry/metrics.go`

**Functionality:**
- Replace stdout exporter with Prometheus exporter
- Expose `/metrics` endpoint on each service
- Configure metric readers

#### Task 3.3: Implement Counter Metrics
**Updates**: All services

**Metrics to Add:**
- `orders_total` - Total orders created (Counter)
- `inventory_checks_total` - Total inventory checks (Counter)
- `payments_total` - Total payments with status label (Counter)
- `http_requests_total` - Total HTTP requests (Counter)

**Code Pattern:**
```go
meter := otel.Meter("service-name")
counter, _ := meter.Int64Counter("metric_name")
counter.Add(ctx, 1, attribute.String("status", "success"))
```

#### Task 3.4: Implement Gauge Metrics
**Updates**: `services/inventory/main.go`

**Metrics to Add:**
- `inventory_stock_level` - Current stock level per product (Gauge)
- `active_requests` - Number of active requests (Gauge)

**Code Pattern:**
```go
gauge, _ := meter.Int64UpDownCounter("inventory_stock_level")
gauge.Add(ctx, -5, attribute.String("product", "laptop"))
```

#### Task 3.5: Implement Histogram Metrics
**Updates**: All services

**Metrics to Add:**
- `http_request_duration_seconds` - HTTP request duration (Histogram)
- `payment_processing_duration_seconds` - Payment processing time (Histogram)
- `order_amount_dollars` - Order amount distribution (Histogram)

**Code Pattern:**
```go
histogram, _ := meter.Float64Histogram(
    "http_request_duration_seconds",
    metric.WithUnit("s"),
)
start := time.Now()
// ... operation ...
duration := time.Since(start).Seconds()
histogram.Record(ctx, duration, attribute.String("endpoint", "/orders"))
```

#### Task 3.6: Add Prometheus to Docker Compose
**Updates**: `docker-compose.yml`

**Additions:**
- Prometheus container (port 9090)
- Volume mount for prometheus.yml

**New File**: `prometheus.yml`
```yaml
scrape_configs:
  - job_name: 'api-service'
    static_configs:
      - targets: ['api:8080']
  - job_name: 'inventory-service'
    static_configs:
      - targets: ['inventory:8081']
  - job_name: 'payment-service'
    static_configs:
      - targets: ['payment:8082']
```

#### Task 3.7: Test Metrics Collection
**Actions:**
- Access Prometheus UI at http://localhost:9090
- Query metrics: `orders_total`, `inventory_stock_level`
- View metric graphs
- Test different metric types

**Deliverable:** Prometheus collecting and displaying metrics from all services

---

## Phase 4: Distributed Tracing with Tempo (Week 4)

### Goal
Implement distributed tracing across services using Tempo.

### Tasks

#### Task 4.1: Install OTLP Exporter
```bash
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc
```

#### Task 4.2: Setup OTLP Trace Exporter
**Updates**: `services/shared/telemetry/tracing.go`

**Functionality:**
- Configure OTLP gRPC exporter
- Export traces to OpenTelemetry Collector
- Configure sampling (always on for learning)
- Add resource attributes (service.name, service.version)

#### Task 4.3: Add Custom Spans
**Updates**: All services

**Span Examples:**
- In API Service: "validate_order", "create_order_in_db"
- In Inventory Service: "check_stock", "reserve_items"
- In Payment Service: "validate_payment", "process_transaction"

**Code Pattern:**
```go
tracer := otel.Tracer("service-name")
ctx, span := tracer.Start(ctx, "operation-name")
defer span.End()

// Add attributes
span.SetAttributes(
    attribute.String("order.id", orderID),
    attribute.Float64("order.amount", amount),
)

// Add events
span.AddEvent("validation_complete")

// Record errors
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
}
```

#### Task 4.4: Propagate Context Between Services
**Updates**: HTTP client calls in services

**Functionality:**
- Use `otelhttp` instrumentation for HTTP clients
- Ensure trace context is propagated via HTTP headers
- Test end-to-end trace from API → Inventory → Payment

#### Task 4.5: Add OpenTelemetry Collector
**Updates**: `docker-compose.yml`

**Additions:**
- OpenTelemetry Collector container (ports 4317, 4318)

**New File**: `otel-collector-config.yml`
```yaml
receivers:
  otlp:
    protocols:
      grpc:
      http:

exporters:
  prometheus:
    endpoint: "0.0.0.0:8889"
  otlp:
    endpoint: tempo:4317
    tls:
      insecure: true

service:
  pipelines:
    traces:
      receivers: [otlp]
      exporters: [otlp]
    metrics:
      receivers: [otlp]
      exporters: [prometheus]
```

#### Task 4.6: Add Tempo to Docker Compose
**Updates**: `docker-compose.yml`

**Additions:**
- Tempo container (ports 3200, 4317)

**New File**: `tempo.yml`
```yaml
server:
  http_listen_port: 3200

distributor:
  receivers:
    otlp:
      protocols:
        grpc:

storage:
  trace:
    backend: local
    local:
      path: /tmp/tempo/traces
```

#### Task 4.7: Test Distributed Tracing
**Actions:**
- Create orders through API
- View traces in Tempo (via Grafana later)
- Verify trace spans across all services
- Understand parent-child span relationships

**Deliverable:** Complete distributed traces flowing through Collector to Tempo

---

## Phase 5: Logging with Loki (Week 5)

### Goal
Implement structured logging and ship to Loki.

### Tasks

#### Task 5.1: Install Logging Dependencies
```bash
go get go.uber.org/zap
go get github.com/grafana/loki-client-go/loki
```

#### Task 5.2: Setup Structured Logging
**File**: `services/shared/logging/logger.go`

**Functionality:**
- Initialize Zap logger (structured JSON logging)
- Add fields: timestamp, level, service name, trace_id, span_id
- Configure log levels (DEBUG, INFO, WARN, ERROR)
- Helper functions for common log patterns

#### Task 5.3: Correlate Logs with Traces
**Updates**: Logger initialization

**Functionality:**
- Extract TraceID and SpanID from context
- Automatically add to log fields
- Pattern:
```go
func LogWithTrace(ctx context.Context, msg string) {
    span := trace.SpanFromContext(ctx)
    logger.Info(msg,
        zap.String("trace_id", span.SpanContext().TraceID().String()),
        zap.String("span_id", span.SpanContext().SpanID().String()),
    )
}
```

#### Task 5.4: Add Comprehensive Logging
**Updates**: All services

**Log Examples:**
- Request received
- Processing steps
- Errors with stack traces
- Business events (order created, payment processed)
- Performance warnings

#### Task 5.5: Add Promtail for Log Collection
**Updates**: `docker-compose.yml`

**Additions:**
- Promtail container

**New File**: `promtail-config.yml`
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
      - source_labels: ['__meta_docker_container_name']
        target_label: 'container'
```

#### Task 5.6: Add Loki to Docker Compose
**Updates**: `docker-compose.yml`

**Additions:**
- Loki container (port 3100)

**New File**: `loki-config.yml`
```yaml
auth_enabled: false

server:
  http_listen_port: 3100

common:
  path_prefix: /tmp/loki
  storage:
    filesystem:
      chunks_directory: /tmp/loki/chunks
      rules_directory: /tmp/loki/rules

schema_config:
  configs:
    - from: 2020-10-24
      store: boltdb-shipper
      object_store: filesystem
      schema: v11
      index:
        prefix: index_
        period: 24h
```

#### Task 5.7: Test Log Collection
**Actions:**
- Generate various log levels
- Verify logs in Loki (use LogCLI or Grafana)
- Test log queries by service, level, trace_id

**Deliverable:** All service logs flowing to Loki with trace correlation

---

## Phase 6: Grafana Visualization (Week 6)

### Goal
Create comprehensive dashboards and enable observability drilldowns.

### Tasks

#### Task 6.1: Add Grafana to Docker Compose
**Updates**: `docker-compose.yml`

**Additions:**
- Grafana container (port 3000)
- Volume for dashboards and datasources

**New File**: `grafana/datasources.yml`
```yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    
  - name: Tempo
    type: tempo
    access: proxy
    url: http://tempo:3200
    
  - name: Loki
    type: loki
    access: proxy
    url: http://loki:3100
    jsonData:
      derivedFields:
        - datasourceUid: tempo
          matcherRegex: "trace_id=(\\w+)"
          name: TraceID
          url: "$${__value.raw}"
```

#### Task 6.2: Create Metrics Dashboard
**File**: `grafana/dashboards/metrics.json`

**Panels:**
1. **Order Metrics:**
   - Total orders (Counter)
   - Orders per minute (Rate)
   - Order success rate

2. **Latency Metrics:**
   - Request duration (p50, p95, p99)
   - Heatmap of request latencies

3. **Inventory Metrics:**
   - Stock levels per product (Gauge)
   - Inventory check rate

4. **Payment Metrics:**
   - Payment success rate
   - Payment processing duration

5. **System Metrics:**
   - Request rate per service
   - Error rate

**PromQL Queries:**
- `rate(orders_total[5m])`
- `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`

#### Task 6.3: Create Tracing Dashboard
**File**: `grafana/dashboards/traces.json`

**Features:**
- Service dependency graph
- Trace search panel
- Span duration breakdown
- Error traces filter

#### Task 6.4: Create Logs Dashboard
**File**: `grafana/dashboards/logs.json`

**Panels:**
- Log volume over time
- Logs by level (ERROR, WARN, INFO)
- Recent error logs
- Log search with filters

**LogQL Queries:**
- `{container="api"} |= "error"`
- `rate({container=~"api|inventory|payment"}[5m])`

#### Task 6.5: Setup Dashboard Drilldowns
**Configuration:**
- Click on metric → See related traces
- Click on trace → See related logs
- Click on log entry → See trace details
- All linked via TraceID

**Example Links:**
- Metrics panel → Tempo query with time range
- Tempo trace view → Loki logs filtered by trace_id
- Loki logs → Tempo trace view

#### Task 6.6: Create Alerting Rules
**File**: `grafana/alerts.yml`

**Alert Examples:**
- High error rate (>5%)
- Payment success rate below 80%
- Request latency p95 > 500ms
- Low inventory for any product

#### Task 6.7: Test Complete Observability
**Actions:**
1. Access Grafana at http://localhost:3000
2. View all dashboards
3. Generate load (create orders)
4. Click through drilldowns:
   - Metrics → Traces → Logs
5. Search for specific trace
6. Filter logs by trace ID
7. Trigger alerts

**Deliverable:** Full observability stack with dashboards and drilldowns

---

## Phase 7: Advanced Metrics & Summaries (Week 7)

### Goal
Implement advanced metric types and patterns.

### Tasks

#### Task 7.1: Implement Summary Metrics
**Note:** OpenTelemetry doesn't have native summaries, but we can use histograms with custom aggregations

**Metrics:**
- Request size distribution
- Response size distribution

#### Task 7.2: Add Business Metrics
**Custom Metrics:**
- Revenue per minute
- Average order value
- Top selling products
- Customer segments

#### Task 7.3: Implement Exemplars
**Functionality:**
- Link metric data points to traces
- Enable clicking on metrics to see example traces
- Configure in Prometheus and Grafana

#### Task 7.4: Add Service Level Indicators (SLIs)
**Metrics:**
- Availability (% of successful requests)
- Latency (% of requests < 200ms)
- Error budget tracking

**Deliverable:** Advanced metrics with business insights

---

## Phase 8: Performance & Best Practices (Week 8)

### Goal
Optimize observability setup and learn best practices.

### Tasks

#### Task 8.1: Implement Sampling
**Updates**: Tracing configuration

**Strategies:**
- Probabilistic sampling (sample 10% of traces)
- Rate limiting sampling
- Always sample errors

#### Task 8.2: Optimize Metric Cardinality
**Best Practices:**
- Limit label values
- Avoid high-cardinality labels (user IDs, emails)
- Use appropriate metric types

#### Task 8.3: Add Context Propagation Headers
**Implementation:**
- W3C Trace Context headers
- Baggage for cross-cutting concerns
- Custom propagators if needed

#### Task 8.4: Implement Health Checks
**Endpoints:**
- `/health` - Basic health
- `/health/live` - Liveness probe
- `/health/ready` - Readiness probe (check dependencies)

#### Task 8.5: Add Load Testing
**File**: `scripts/load-test.sh`

**Tool:** Use `hey` or `wrk`
```bash
hey -n 10000 -c 100 -m POST http://localhost:8080/orders
```

**Action:**
- Generate load
- Observe dashboards
- Identify bottlenecks
- Tune configurations

#### Task 8.6: Documentation
**Files to Create:**
- `docs/METRICS.md` - All metrics and their meanings
- `docs/TRACES.md` - Tracing strategy and span naming
- `docs/LOGS.md` - Log levels and formats
- `docs/RUNBOOK.md` - How to use dashboards

**Deliverable:** Production-ready observability setup

---

## Phase 9: Real-World Scenarios (Week 9)

### Goal
Simulate and debug real-world issues using observability.

### Tasks

#### Task 9.1: Simulate Slow Service
**Scenario:**
- Add artificial delay in inventory service
- Observe in traces which service is slow
- Check latency metrics
- View related logs

#### Task 9.2: Simulate Service Failure
**Scenario:**
- Make payment service fail 50% of time
- Track error rate in metrics
- Find failing traces
- Correlate with error logs

#### Task 9.3: Simulate High Load
**Scenario:**
- Generate 1000 req/sec
- Observe resource metrics
- Check if sampling is working
- Verify data is not lost

#### Task 9.4: Debug with Drilldowns
**Exercise:**
1. Notice high error rate in metrics
2. Drill down to traces with errors
3. Find specific failing trace
4. View logs for that trace
5. Identify root cause

#### Task 9.5: Capacity Planning
**Analysis:**
- Use metrics to predict when to scale
- Calculate request rates and trends
- Storage requirements for traces/logs

**Deliverable:** Hands-on experience debugging with observability

---

## Phase 10: Apply to Workflow Engine (Week 10)

### Goal
Apply all learnings to your actual workflow engine.

### Tasks

#### Task 10.1: Design Observability Strategy
**Planning:**
- Identify key metrics for workflows
- Define trace spans for workflow steps
- Plan log structure

#### Task 10.2: Instrument Workflow Engine
**Metrics to Add:**
- Workflows started/completed
- Workflow duration by type
- Step execution times
- Failure rates by step

**Traces:**
- Workflow execution trace
- Each step as a span
- Transitions as events

**Logs:**
- Workflow state changes
- Step inputs/outputs
- Errors with context

#### Task 10.3: Create Workflow Dashboards
**Dashboards:**
- Workflow overview (active, completed, failed)
- Performance by workflow type
- Error analysis
- SLA tracking

#### Task 10.4: Setup Alerting
**Alerts:**
- Workflow failures
- Long-running workflows
- Step timeout warnings

**Deliverable:** Fully observable workflow engine

---

## Success Criteria

By the end of this plan, you will:

✅ Understand OpenTelemetry SDK and instrumentation
✅ Implement all metric types (Counter, Gauge, Histogram)
✅ Create distributed traces across microservices
✅ Implement structured logging with trace correlation
✅ Setup Prometheus, Tempo, Loki, and Grafana
✅ Build comprehensive dashboards with drilldowns
✅ Debug issues using observability data
✅ Apply observability to production systems

---

## Estimated Timeline

- **Weeks 1-2:** Foundation (App + Basic OpenTelemetry)
- **Weeks 3-4:** Metrics and Tracing
- **Weeks 5-6:** Logging and Visualization
- **Weeks 7-8:** Advanced Topics and Optimization
- **Weeks 9-10:** Real-world Practice and Application

---

## Next Steps

1. Review this plan and tool notes
2. Start with Phase 1, Task 1.1
3. Ask questions as you implement each task
4. Test thoroughly at each phase
5. Keep notes of learnings

**When you're ready to start implementing, ask for detailed code for any specific task!**

