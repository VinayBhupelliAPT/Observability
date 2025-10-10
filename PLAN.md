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
- **Configure text map propagator for trace context propagation** (CRITICAL!)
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

// 5. Set global propagator (CRITICAL for distributed tracing!)
// Without this, trace context won't propagate between services
otel.SetTextMapPropagator(
    propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},  // W3C Trace Context (traceparent header)
        propagation.Baggage{},       // W3C Baggage (for metadata)
    ),
)
```

**Why stdout exporter first?**
- See traces immediately in console
- No infrastructure needed (no Tempo yet)
- Easy to understand what's happening
- Great for learning and debugging

**⚠️ CRITICAL: Text Map Propagator**
- **Must be set** for distributed tracing to work
- Without it: Each service gets a different TraceID (broken tracing!)
- With it: All services in a request share the same TraceID
- Injects/extracts `traceparent` HTTP header automatically
- W3C Trace Context standard format: `00-{trace-id}-{parent-span-id}-{flags}`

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
- Header format: `traceparent: 00-{trace-id}-{parent-span-id}-{flags}`
- Example: `traceparent: 00-4a8f2b3c1d5e6f7a...-1234567890abcdef-01`
- Ensures all spans belong to the same trace
- **Requires global propagator to be set** (done in Task 2.2)

**How It Works:**

1. **Setup (Task 2.2):**
```go
// In tracing.go - enables propagation globally
otel.SetTextMapPropagator(
    propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},  // W3C standard
        propagation.Baggage{},
    ),
)
```

2. **HTTP Server** (receiving requests):
```go
// Wrap handler with otelhttp - auto-extracts traceparent header
handler := otelhttp.NewHandler(
    http.HandlerFunc(createOrder),
    "POST /orders",  // Operation name
)
http.Handle("/orders", handler)
```

3. **HTTP Client** (making requests):
```go
// Create client with otelhttp transport - auto-injects traceparent header
client := &http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}

// Make request with context (propagation happens automatically!)
req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
resp, _ := client.Do(req)
```

**Why use otelhttp?**
- Automatically creates spans for every HTTP request
- **Propagates context between services via traceparent header**
- Captures HTTP metadata (status code, method, URL)
- Works seamlessly with the global propagator
- Less code to write!

**⚠️ Common Issue:**
- If you see different TraceIDs in different services → propagator not set!
- Solution: Ensure `otel.SetTextMapPropagator()` is called in Task 2.2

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
- ✅ **Global text map propagator configured (critical for distributed tracing!)**
- ✅ Manual spans for key operations
- ✅ HTTP auto-instrumentation for all requests
- ✅ Trace context propagation between services (same TraceID across all services)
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
| **Propagator** | Propagates trace context | W3C Trace Context (traceparent header) |
| **Resource** | Service metadata | service.name, service.version |
| **Context** | Carries trace info | Passed through function calls |
| **Attributes** | Metadata on spans | order.id, product, amount |
| **traceparent** | HTTP header for propagation | `00-{trace-id}-{span-id}-{flags}` |

---

## Phase 3: Metrics with Prometheus (Week 3)

### Goal
Implement **custom metrics** (counters, gauges, histograms) and export to Prometheus. Learn how to measure and track application performance and business metrics.

### Key Concepts You'll Learn

**What are Metrics?**
- Numerical measurements over time
- Answer questions like "how many?" and "how long?"
- Examples: total requests, current inventory, request duration
- Aggregated data (unlike traces which track individual requests)

**What is a Meter?**
- Creates metrics (counters, gauges, histograms)
- Like Tracer for traces, Meter for metrics
- Get from MeterProvider

**What is MeterProvider?**
- Factory that creates Meters
- Configured once at application startup
- Handles exporting metrics to backends (Prometheus)
- Similar to TracerProvider but for metrics

**What is Prometheus?**
- Time-series database for metrics
- Scrapes metrics from `/metrics` endpoint
- Powerful query language (PromQL)
- Built for monitoring and alerting

**Why Metrics After Tracing?**
- Traces show WHAT happened (detailed flow)
- Metrics show HOW MANY and HOW LONG (aggregated data)
- Together: Complete observability!

---

### Metric Types Explained

#### 1. **Counter** (Only Goes Up)
- Counts events that happen
- Never decreases (except on restart)
- **Cumulative total** - always adds up (50 → 150 → 175...)
- Examples: total requests, total errors, total orders
- Use for: "How many X happened?"

**⚠️ IMPORTANT - How to Read Counters:**
- Counter value itself is **cumulative** (total since start)
- To get "requests in last N minutes", use PromQL functions:
  - `increase(metric[5m])` - How many NEW requests in last 5 minutes
  - `rate(metric[5m])` - Requests per second (average over 5 minutes)

**Example:**
- 9:00 AM: 50 requests → Counter = **50**
- 9:05 AM: 100 MORE requests → Counter = **150** (cumulative)
- 9:10 AM: 25 MORE requests → Counter = **175** (cumulative)

**To see "100 requests at 9:05 AM":**
```promql
increase(orders_total[5m])  # Returns 100 (new requests in that window)
```

#### 2. **Gauge** (Goes Up and Down)
- Current value of something
- Can increase or decrease
- Examples: current inventory, active connections, memory usage
- Use for: "What is the current value of X?"

#### 3. **Histogram** (Distribution of Values)
- Tracks distribution of values in buckets
- Automatically provides: count, sum, percentiles
- Examples: request duration, response size, order amount
- Use for: "How long does X take?" or "What's the distribution of X?"

---

### Tasks

#### Task 3.1: Install Prometheus Dependencies

```bash
# Prometheus exporter for OpenTelemetry
go get go.opentelemetry.io/otel/exporters/prometheus

# Prometheus client (for additional functionality)
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp

# Metric API
go get go.opentelemetry.io/otel/metric
```

**What Each Package Does:**

| Package | Purpose | Why We Need It |
|---------|---------|----------------|
| `go.opentelemetry.io/otel/exporters/prometheus` | Prometheus exporter | Exposes metrics in Prometheus format |
| `go.opentelemetry.io/otel/metric` | Metric API | Provides `Meter`, `Counter`, `Histogram`, etc. |
| `github.com/prometheus/client_golang/prometheus` | Prometheus client | Additional Prometheus functionality |
| `github.com/prometheus/client_golang/prometheus/promhttp` | HTTP handler | Serves `/metrics` endpoint |

---

#### Task 3.2: Setup Prometheus Exporter

**File**: `services/shared/telemetry/metrics.go`

**Functionality:**
- Initialize MeterProvider with Prometheus exporter
- Expose `/metrics` endpoint on each service
- Configure metric readers
- Keep tracing (don't replace, add to it!)

**What is MeterProvider?**
- One per application (like TracerProvider)
- Configured with:
  - **Exporter**: Prometheus exporter (serves /metrics endpoint)
  - **Reader**: Pulls metrics from instruments
  - **Resource**: Service metadata (name, version)

**Code Structure:**
```go
// 1. Create Prometheus exporter
exporter, err := prometheus.New()

// 2. Create MeterProvider
meterProvider := metric.NewMeterProvider(
    metric.WithReader(exporter),        // Prometheus pulls metrics
    metric.WithResource(resource),      // Service metadata
)

// 3. Set as global provider
otel.SetMeterProvider(meterProvider)

// 4. Expose /metrics endpoint
http.Handle("/metrics", promhttp.Handler())
```

**Why Prometheus exporter?**
- Prometheus scrapes `/metrics` endpoint
- Metrics exposed in Prometheus format
- No push needed - Prometheus pulls
- Standard monitoring approach

**Key Difference from Tracing:**
- **Tracing**: Push traces to collector (stdout now, OTLP later)
- **Metrics**: Prometheus pulls from `/metrics` endpoint

**📊 Go Runtime Metrics:**

By default, `promhttp.Handler()` includes Go runtime metrics:
- `go_gc_duration_seconds` - Garbage collection pause duration
- `go_goroutines` - Number of goroutines
- `go_memstats_*` - Memory statistics (heap, stack, allocations)
- `process_*` - Process-level metrics (CPU, memory)

**To disable Go runtime metrics** (for cleaner learning experience):

```go
// Option 1: Use InitMetricsWithConfig (disable Go metrics)
telemetry.InitMetricsWithConfig("api-service", "1.0.0", true)  // true = disable

// Option 2: Use default InitMetrics (includes Go metrics)
telemetry.InitMetrics("api-service", "1.0.0")  // false = keep
```

**When to disable:**
- ✅ During learning (focus on your custom metrics only)
- ✅ When Go metrics add noise to output

**When to keep:**
- ✅ In production (monitor GC, memory, goroutines)
- ✅ For performance debugging

---

#### Task 3.3: Implement Counter Metrics

**Updates**: All services

**What is a Counter?**
- Monotonically increasing (only goes up)
- Resets to 0 on restart
- Perfect for counting events
- Examples: requests served, errors occurred, items sold

**Metrics to Add:**

| Metric Name | Type | Service | Labels | Purpose |
|-------------|------|---------|--------|---------|
| `orders_total` | Counter | API | `status` (completed/failed) | Total orders created |
| `inventory_checks_total` | Counter | Inventory | `result` (available/unavailable) | Total inventory checks |
| `payments_total` | Counter | Payment | `status` (success/declined) | Total payments processed |
| `http_requests_total` | Counter | All | `method`, `endpoint`, `status_code` | Total HTTP requests |

**Code Pattern:**
```go
// 1. Get meter (once, at startup or package level)
meter := otel.Meter("api-service")

// 2. Create counter instrument
ordersCounter, _ := meter.Int64Counter(
    "orders_total",
    metric.WithDescription("Total number of orders created"),
    metric.WithUnit("{order}"),
)

// 3. Increment counter (in your handler)
ordersCounter.Add(ctx, 1, 
    attribute.String("status", "completed"),
    attribute.String("product", order.Product),
)
```

**Where to Add:**
- API Service: Increment when order created
- Inventory Service: Increment on each check
- Payment Service: Increment on each payment attempt
- All Services: Increment on each HTTP request (in middleware)

**What You'll See in Prometheus:**
```promql
# Total orders (cumulative - keeps increasing: 50, 150, 175...)
orders_total

# Orders by status (cumulative)
orders_total{status="completed"}
orders_total{status="failed"}

# ⭐ How to get "requests in a time window" (NOT cumulative):
# New orders in last 5 minutes (100, 25, etc. - actual new ones!)
increase(orders_total[5m])

# Orders per second (average over 5 minutes)
rate(orders_total[5m])

# Total new orders in last 1 minute
increase(orders_total[1m])
```

---

#### Task 3.4: Implement Gauge Metrics

**Updates**: `services/inventory/main.go`

**What is a Gauge?**
- Current value that can go up or down
- Like a thermometer or speedometer
- Examples: current temperature, active users, items in stock
- Use UpDownCounter in OpenTelemetry

**Metrics to Add:**

| Metric Name | Type | Service | Labels | Purpose |
|-------------|------|---------|--------|---------|
| `inventory_stock_level` | Gauge | Inventory | `product` | Current stock per product |
| `active_requests` | Gauge | All | - | Currently processing requests |
| `order_queue_size` | Gauge | API | - | Orders waiting to process |

**Code Pattern:**
```go
// 1. Create gauge (UpDownCounter in OTel)
stockGauge, _ := meter.Int64UpDownCounter(
    "inventory_stock_level",
    metric.WithDescription("Current inventory stock level"),
    metric.WithUnit("{item}"),
)

// 2. Decrease gauge (when item sold)
stockGauge.Add(ctx, -5, 
    attribute.String("product", "laptop"),
)

// 3. Increase gauge (when restocked)
stockGauge.Add(ctx, 10, 
    attribute.String("product", "laptop"),
)
```

**Alternative: Observable Gauge (Async):**
```go
// Reports current value when Prometheus scrapes
_, _ = meter.Int64ObservableGauge(
    "inventory_stock_level",
    metric.WithInt64Callback(func(ctx context.Context, o metric.Int64Observer) error {
        for product, stock := range inventory.stock {
            o.Observe(int64(stock), attribute.String("product", product))
        }
        return nil
    }),
)
```

**When to Use:**
- Synchronous (UpDownCounter): When value changes in your code
- Asynchronous (ObservableGauge): When reporting current state on demand

**What You'll See in Prometheus:**
```promql
# Current stock levels
inventory_stock_level

# Stock for specific product
inventory_stock_level{product="laptop"}

# Products with low stock
inventory_stock_level < 5
```

---

#### Task 3.5: Implement Histogram Metrics

**Updates**: All services

**What is a Histogram?**
- Records distribution of values
- Automatically creates buckets
- Provides: count, sum, percentiles (p50, p95, p99)
- Examples: request latency, response size, order value

**Metrics to Add:**

| Metric Name | Type | Service | Labels | Purpose |
|-------------|------|---------|--------|---------|
| `http_request_duration_seconds` | Histogram | All | `method`, `endpoint` | Request latency |
| `payment_processing_duration_seconds` | Histogram | Payment | `status` | Payment processing time |
| `order_amount_dollars` | Histogram | API | - | Order value distribution |
| `db_query_duration_seconds` | Histogram | API | `query_type` | Database query time |

**Code Pattern:**
```go
// 1. Create histogram
requestDuration, _ := meter.Float64Histogram(
    "http_request_duration_seconds",
    metric.WithDescription("HTTP request duration in seconds"),
    metric.WithUnit("s"),
)

// 2. Measure duration
start := time.Now()

// ... your operation ...

duration := time.Since(start).Seconds()

// 3. Record value
requestDuration.Record(ctx, duration,
    attribute.String("method", "POST"),
    attribute.String("endpoint", "/orders"),
    attribute.Int("status_code", 201),
)
```

**Custom Buckets (Optional):**
```go
// Default buckets: [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]
// Custom buckets for specific needs:
histogram, _ := meter.Float64Histogram(
    "order_amount_dollars",
    metric.WithDescription("Distribution of order amounts"),
    // Note: Buckets configured in Prometheus, not in code for OTel
)
```

**✅ IMPROVEMENT: Use Milliseconds for Better Granularity**

**Problem**: When measuring request duration in seconds, most web requests (under 5 seconds) end up in the same bucket, losing detail.

**Solution**: Use milliseconds instead for better granularity:

```go
// Better approach - milliseconds
requestDuration, _ := meter.Float64Histogram(
    "http_request_duration_milliseconds",  // Changed name
    metric.WithDescription("HTTP request duration in milliseconds"),
    metric.WithUnit("ms"),                 // Changed unit
)

// Record in milliseconds
duration := time.Since(start).Seconds() * 1000  // Convert to ms
requestDuration.Record(ctx, duration, ...)
```

**Benefits**:
- Better granularity: 5ms, 10ms, 50ms, 100ms, 500ms buckets
- Easier to spot performance issues
- Standard practice for web request monitoring
- Buckets go up to 10,000ms (10 seconds) so covers longer requests too

**What You'll See in Prometheus:**
```promql
# Average request duration
rate(http_request_duration_seconds_sum[5m]) / rate(http_request_duration_seconds_count[5m])

# 95th percentile (p95)
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# 99th percentile (p99)
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

# Requests slower than 1 second
http_request_duration_seconds_bucket{le="1.0"}
```

---

#### Task 3.6: Understanding Exemplars & Metric-Trace Correlation ⚠️ ARCHITECTURE CHANGE

> **📝 Note**: This section documents an important architecture change made to enable exemplars. The initial plan used Prometheus scraping, but we switched to OTLP push → OTel Collector → Prometheus remote write to properly support metric-trace correlation.

**What are Exemplars?**

Exemplars are **example data points** attached to metric measurements that link metrics to traces. They answer: "Which specific trace caused this metric value?"

**Why Exemplars Matter:**

```
Without Exemplars:
📊 Metric spike: "Error rate = 25%" 
❓ Question: "Which requests failed?"
🤷 No way to drill down

With Exemplars:
📊 Metric spike: "Error rate = 25%"
👆 Click exemplar dot on graph
🔍 Jump to trace: "Order abc-123 failed in payment service"
✅ Root cause found in seconds!
```

**Exemplar Support by Metric Type:**

| Metric Type | Exemplar Support | Why |
|-------------|------------------|-----|
| **Counter** | ✅ Yes | Links increment to trace |
| **Histogram** | ✅ Yes | Links bucket entry to trace |
| **Gauge** | ❌ No | No single operation to link |
| **Observable Gauge** | ❌ No | Async, no context |

**How Exemplars Work - The Full Flow:**

```
1. HTTP Request arrives
   ↓
2. Create span: ctx, span := tracer.Start(r.Context(), "operation")
   ↓ (ctx now contains trace_id + span_id)
3. Record metric WITH THAT CONTEXT:
   counter.Add(ctx, 1, ...)  ← THE KEY: use ctx from span!
   ↓
4. OTLP Exporter attaches exemplar:
   metric_value: 1
   exemplar: {
     trace_id: "abc123...",
     span_id: "def456...",
     timestamp: 1234567890
   }
   ↓
5. OTel Collector forwards with exemplar preserved
   ↓
6. Prometheus stores metric + exemplar via remote write
   ↓
7. Grafana queries /api/v1/query_exemplars
   ↓
8. Shows clickable dots on time series graph
   ↓
9. Click dot → Jump directly to that trace in Tempo!
```

**Architecture Change: Why We Switched Approaches**

**❌ Original Plan (Doesn't Support Exemplars):**

```
┌──────────┐     Prometheus      ┌────────────┐
│ Services │───→ Bridge Exporter │ Prometheus │
└──────────┘     /metrics (pull)  └────────────┘
                      ↑
              NO exemplar support
```

**Problem Discovered**: 
- The OTel Prometheus bridge exporter (`go.opentelemetry.io/otel/exporters/prometheus`) **does not emit exemplars** in the metrics exposition format
- Even when recording metrics with span context, exemplars are lost
- This is a known limitation of the bridge exporter

**✅ Updated Architecture (Full Exemplar Support):**

```
┌──────────┐   OTLP    ┌────────────────┐  Remote Write  ┌────────────┐
│ Services │──────────→│ OTel Collector │───────────────→│ Prometheus │
└──────────┘   (push)  └────────────────┘  (with exempl) └────────────┘
                              ↓                                  ↓
                       Preserves exemplars              Stores exemplars
                       in OTLP protocol                 in TSDB
                                                              ↓
                                                         ┌─────────┐
                                                         │ Grafana │
                                                         └─────────┘
                                                        Shows dots, links
                                                        to Tempo traces
```

**Why This Works:**
1. **OTLP Protocol**: Natively supports exemplars (unlike text exposition)
2. **OTel Collector**: Preserves exemplars when routing metrics
3. **Remote Write**: Prometheus remote write protocol supports exemplars
4. **Grafana Integration**: Can query exemplars and link to Tempo

**Code Changes Required:**

**Before (Bridge Exporter - Task 3.2):**
```go
// services/shared/telemetry/metrics.go
import "go.opentelemetry.io/otel/exporters/prometheus"

func InitMetrics(serviceName, serviceVersion string) error {
    // Create Prometheus exporter (bridge)
    exporter, _ := prometheus.New()
    
    // MeterProvider with reader (pull model)
    MeterProvider = metric.NewMeterProvider(
        metric.WithReader(exporter),  // Prometheus pulls from /metrics
        metric.WithResource(resource),
    )
    
    otel.SetMeterProvider(MeterProvider)
    return nil
}

// In each service main.go
http.Handle("/metrics", promhttp.Handler())  // Expose endpoint for scraping
```

**After (OTLP Exporter - With Exemplars):**
```go
// services/shared/telemetry/metrics.go
import (
    "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
    "time"
)

func InitMetrics(serviceName, serviceVersion string) error {
    // Get OTel Collector endpoint
    endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
    if endpoint == "" {
        endpoint = "localhost:4317"
    }
    
    // Create OTLP metric exporter (push model)
    exporter, _ := otlpmetricgrpc.New(
        ctx,
        otlpmetricgrpc.WithEndpoint(endpoint),
        otlpmetricgrpc.WithInsecure(),
    )
    
    // MeterProvider with periodic reader (push model)
    MeterProvider = metric.NewMeterProvider(
        metric.WithReader(metric.NewPeriodicReader(exporter,
            metric.WithInterval(10*time.Second),  // Push every 10s
        )),
        metric.WithResource(resource),
    )
    
    otel.SetMeterProvider(MeterProvider)
    return nil
}

// NO /metrics endpoint needed - metrics pushed to collector
```

**OTel Collector Configuration:**

**File**: `configs/otel-collector-config.yml`

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: "0.0.0.0:4317"
      http:
        endpoint: "0.0.0.0:4318"

processors:
  batch:
    timeout: 10s
    send_batch_size: 100

exporters:
  # Send traces to Tempo
  otlp:
    endpoint: tempo:4317
    tls:
      insecure: true
  
  # Send metrics to Prometheus with exemplars
  prometheusremotewrite:
    endpoint: http://prometheus:9090/api/v1/write
    tls:
      insecure: true
  
  debug:
    verbosity: normal

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch]
      exporters: [otlp, debug]
    
    # NEW: Metrics pipeline
    metrics:
      receivers: [otlp]
      processors: [batch]
      exporters: [prometheusremotewrite, debug]
```

**Prometheus Configuration Changes:**

**File**: `docker-compose.yml`

```yaml
prometheus:
  image: prom/prometheus:latest
  container_name: observability-prometheus
  ports:
    - "9090:9090"
  volumes:
    - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
    - prometheus-data:/prometheus
  command:
    - '--config.file=/etc/prometheus/prometheus.yml'
    - '--storage.tsdb.path=/prometheus'
    - '--web.enable-remote-write-receiver'    # CRITICAL: Accept metrics via remote write
    - '--enable-feature=exemplar-storage'      # CRITICAL: Store exemplars
    - '--storage.tsdb.retention.time=15d'      # Keep data for 15 days
```

**⚠️ Important**: The flag is `--web.enable-remote-write-receiver` (NOT `--enable-feature=remote-write-receiver`)

**File**: `configs/prometheus.yml`

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

# No scrape configs for application metrics (they're pushed via remote write)
scrape_configs:
  # Only scrape Prometheus itself for self-monitoring
  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]
```

**Service Environment Variables:**

```yaml
# docker-compose.yml - For each service
environment:
  - OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317
  - OTEL_METRICS_EXEMPLAR_FILTER=with_sampled_trace  # Only attach when trace is sampled
```

**Recording Metrics with Span Context - THE CRITICAL PART:**

```go
// ✅ CORRECT: Record with span context
func createOrder(w http.ResponseWriter, r *http.Request) {
    // Start span - THIS CREATES THE TRACE CONTEXT
    tracer := otel.Tracer("api-service")
    ctx, span := tracer.Start(r.Context(), "create_order")
    defer span.End()
    
    // Record counter with SAME context that has trace_id/span_id
    httpRequestCounter.Add(ctx, 1,  // ← ctx is the key!
        metric.WithAttributes(
            attribute.String("method", r.Method),
            attribute.String("endpoint", "/orders"),
        ),
    )
    
    // Record histogram with context
    orderAmount.Record(ctx, order.Amount,  // ← ctx contains trace info!
        metric.WithAttributes(
            attribute.String("product", order.Product),
        ),
    )
    
    // All metrics recorded within this function use ctx
    ordersCounter.Add(ctx, 1,
        metric.WithAttributes(
            attribute.String("status", "completed"),
        ),
    )
}

// ❌ WRONG: Record without span context
func badExample(w http.ResponseWriter, r *http.Request) {
    // No trace context!
    httpRequestCounter.Add(context.Background(), 1, ...)  // Won't have trace_id
    
    // Or using r.Context() before creating span
    httpRequestCounter.Add(r.Context(), 1, ...)  // May not have your business span
}
```

**Pattern for HTTP Handlers:**

```go
// OPTION 1: Increment AFTER starting manual span (targets business span)
func handleOrders(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodPost:
        createOrder(w, r)  // Will create span and record metrics
    }
}

func createOrder(w http.ResponseWriter, r *http.Request) {
    ctx, span := tracer.Start(r.Context(), "create_order")
    defer span.End()
    
    // Record with business span context
    httpRequestCounter.Add(ctx, 1, ...)
    
    // ... rest of logic ...
}

// OPTION 2: Use HTTP server span from otelhttp (simpler)
func handleOrders(w http.ResponseWriter, r *http.Request) {
    // r.Context() already has server span from otelhttp.NewHandler()
    httpRequestCounter.Add(r.Context(), 1, ...)
    
    // Then create business span
    ctx, span := tracer.Start(r.Context(), "create_order")
    defer span.End()
}
```

**Verification Steps:**

**1. Check Metrics are Flowing to Prometheus:**
```bash
curl 'http://localhost:9090/api/v1/query?query=http_requests_total'
```

Expected: See metric data

**2. Check for Exemplars:**
```bash
curl 'http://localhost:9090/api/v1/query_exemplars?query=http_requests_total' | jq .
```

Expected output:
```json
{
  "status": "success",
  "data": [{
    "seriesLabels": {
      "__name__": "http_requests_total",
      "endpoint": "/orders",
      "method": "POST"
    },
    "exemplars": [{
      "labels": {
        "span_id": "6ea4cbdab1ad30f9",
        "trace_id": "85e5fb4af1982d8e4fe73ad45d277537"
      },
      "value": "1",
      "timestamp": 1760089313.721
    }]
  }]
}
```

**3. View in Grafana (Phase 6):**
   - Go to Explore → Select Prometheus
   - Query: `rate(http_requests_total[1m])`
   - Panel type: Time series
   - Enable "Show exemplars" toggle in panel settings
   - See **diamond/dot markers** on the graph
   - Hover over dot → See trace info
   - Click dot → **Jump directly to trace in Tempo**

**Why Exemplars Don't Show in Metrics Text Output:**

```bash
curl http://localhost:8080/metrics
# You WON'T see trace_id here - that's expected!
```

Exemplars are **NOT visible** in the Prometheus text exposition format. They're stored internally in Prometheus TSDB and accessed via the exemplars API endpoint (`/api/v1/query_exemplars`). Grafana uses this API to overlay exemplar dots on time series graphs.

**Grafana Data Source Configuration for Exemplars:**

**File**: `configs/grafana/datasources.yml`

```yaml
datasources:
  - name: Prometheus
    uid: prometheus
    type: prometheus
    url: http://prometheus:9090
    isDefault: true
    jsonData:
      timeInterval: "15s"
      # Link exemplars to Tempo traces
      exemplarTraceIdDestinations:
        - datasourceUid: tempo
          name: trace_id
    editable: true
  
  - name: Tempo
    uid: tempo
    type: tempo
    url: http://tempo:3200
    # ... tempo config ...
```

**Summary of All Changes:**

| Component | Before (Phase 3 Original) | After (With Exemplars) | Why Changed |
|-----------|--------------------------|------------------------|-------------|
| **Metrics Export** | Prometheus bridge | OTLP gRPC | Bridge doesn't support exemplars |
| **Export Model** | Pull (scrape) | Push (OTLP) | OTLP preserves exemplars |
| **Metrics Endpoint** | /metrics exposed | No endpoint | Push to collector instead |
| **Prometheus Ingestion** | Scrape configs | Remote write | Remote write supports exemplars |
| **Prometheus Flag** | (none) | --web.enable-remote-write-receiver | Required for remote write |
| **OTel Collector** | Traces only | Traces + Metrics | Route metrics to Prometheus |
| **Service Dependencies** | prometheus exporter | otlpmetricgrpc | Different export protocol |

**Dependencies Changed:**

```bash
# Task 3.1 - REMOVE (if already added)
go get go.opentelemetry.io/otel/exporters/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp

# Task 3.1 - ADD INSTEAD
go get go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc
```

**When to Apply These Changes:**

- **During Task 3.2**: When setting up metrics initialization
- **Before Task 3.6**: Before configuring Prometheus
- **Applies to**: All three services (api, inventory, payment)

**Key Takeaways:**

1. ✅ **Exemplars link metrics → traces** (click metric spike → see trace)
2. ✅ **Only Counters and Histograms** support exemplars (not Gauges)
3. ✅ **Must record with span context**: `counter.Add(ctx, 1, ...)`
4. ✅ **OTel Prometheus bridge doesn't support exemplars** (limitation)
5. ✅ **Solution**: OTLP → Collector → Remote Write → Prometheus
6. ✅ **Grafana shows exemplars** as clickable dots on time series
7. ✅ **Critical for observability**: Jump from aggregate metrics to specific traces
8. ✅ **Enables root cause analysis**: "25% errors" → "these 3 traces failed"

**Real-World Example:**

```
Scenario: Order success rate drops from 95% → 70%

Without Exemplars:
1. See metric drop in dashboard
2. Guess which orders failed
3. Search logs blindly
4. Take 30+ minutes to debug

With Exemplars:
1. See metric drop in dashboard
2. Click exemplar dot on graph
3. Jump to failed trace
4. See "Payment service timeout"
5. Debug complete in 2 minutes! ✨
```

---

#### Task 3.7: Add Prometheus to Docker Compose

**Updates**: `docker-compose.yml`

**Additions:**
```yaml
prometheus:
  image: prom/prometheus:latest
  container_name: observability-prometheus
  ports:
    - "9090:9090"
  volumes:
    - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
    - prometheus-data:/prometheus
  command:
    - '--config.file=/etc/prometheus/prometheus.yml'
    - '--storage.tsdb.path=/prometheus'
  networks:
    - observability-network

volumes:
  prometheus-data:
```

**New File**: `configs/prometheus.yml`

```yaml
# Global configuration
global:
  scrape_interval: 15s      # How often to scrape targets
  evaluation_interval: 15s  # How often to evaluate rules

# Scrape configurations
scrape_configs:
  # API Service
  - job_name: 'api-service'
    static_configs:
      - targets: ['host.docker.internal:8080']  # For Docker Desktop
        labels:
          service: 'api'
          environment: 'dev'
    metrics_path: '/metrics'  # Where to scrape

  # Inventory Service
  - job_name: 'inventory-service'
    static_configs:
      - targets: ['host.docker.internal:8081']
        labels:
          service: 'inventory'
          environment: 'dev'
    metrics_path: '/metrics'

  # Payment Service
  - job_name: 'payment-service'
    static_configs:
      - targets: ['host.docker.internal:8082']
        labels:
          service: 'payment'
          environment: 'dev'
    metrics_path: '/metrics'
```

**Important Notes:**
- `host.docker.internal` - Allows Prometheus (in Docker) to reach services on host
- Alternative: Run services in Docker too, then use service names
- `scrape_interval: 15s` - Prometheus scrapes every 15 seconds
- `metrics_path: /metrics` - Standard Prometheus endpoint

**Folder Structure:**
```
observability/
├── configs/
│   └── prometheus.yml       # Prometheus configuration
├── docker-compose.yml       # Updated with Prometheus
└── services/                # Your services
```

---

#### Task 3.7: Expose /metrics Endpoint in Services

**Updates**: All services' `main.go`

**Add to Each Service:**
```go
import (
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
    // Initialize metrics (after telemetry.InitMetrics())
    
    // Expose Prometheus metrics endpoint
    http.Handle("/metrics", promhttp.Handler())
    
    // ... rest of your handlers
}
```

**What This Does:**
- Exposes metrics at `http://localhost:8080/metrics` (for each service)
- Prometheus scrapes this endpoint
- Returns metrics in Prometheus text format

**Example Output at /metrics:**
```
# HELP orders_total Total number of orders created
# TYPE orders_total counter
orders_total{status="completed"} 42
orders_total{status="failed"} 3

# HELP inventory_stock_level Current inventory stock level
# TYPE inventory_stock_level gauge
inventory_stock_level{product="laptop"} 8
inventory_stock_level{product="mouse"} 45

# HELP http_request_duration_seconds HTTP request duration
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{endpoint="/orders",le="0.005"} 10
http_request_duration_seconds_bucket{endpoint="/orders",le="0.01"} 25
http_request_duration_seconds_bucket{endpoint="/orders",le="0.1"} 90
http_request_duration_seconds_sum{endpoint="/orders"} 12.5
http_request_duration_seconds_count{endpoint="/orders"} 100
```

---

#### Task 3.8: Test Metrics Collection

**Actions:**

**1. Start Prometheus:**
```bash
docker-compose up -d prometheus
```

**2. Start All Services:**
```bash
# Services expose /metrics endpoint
go run services/api/main.go
go run services/inventory/main.go
go run services/payment/main.go
```

**3. Generate Some Metrics:**
```bash
# Create several orders
for i in {1..10}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product": "laptop", "quantity": 1, "amount": 999.99}'
done
```

**4. View Metrics Directly:**
```bash
# Check what metrics are exposed
curl http://localhost:8080/metrics
curl http://localhost:8081/metrics
curl http://localhost:8082/metrics
```

**5. Access Prometheus UI:**
- Open: http://localhost:9090
- Go to Status → Targets (verify services are UP)
- Go to Graph tab

**6. Run Queries:**

```promql
# Total orders (cumulative - always increasing)
orders_total

# ⭐ New orders in last 5 minutes (actual new requests in window)
increase(orders_total[5m])

# Orders per second (average rate)
rate(orders_total[1m])

# Current inventory (gauge - actual current value)
inventory_stock_level

# Request duration p95
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Total requests by endpoint (cumulative)
sum(http_requests_total) by (endpoint)

# ⭐ Requests in last 1 minute by endpoint (actual new requests)
sum(increase(http_requests_total[1m])) by (endpoint)

# Error rate (percentage)
sum(rate(http_requests_total{status_code=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))
```

---

### What to Observe

#### In Prometheus UI:

**1. Targets Page (Status → Targets):**
```
api-service        UP    Last scrape: 2.5s ago
inventory-service  UP    Last scrape: 1.8s ago
payment-service    UP    Last scrape: 3.1s ago
```

**2. Graph Page:**
- Time series of your metrics
- Visualize trends over time
- See spikes and patterns

**3. Example Queries to Try:**

| Query | What It Shows |
|-------|---------------|
| `orders_total` | Total orders (cumulative, always increasing) |
| `increase(orders_total[5m])` | **NEW orders in last 5 minutes** ⭐ |
| `rate(orders_total[5m])` | Orders per second (5min average) |
| `inventory_stock_level{product="laptop"}` | Laptop stock level (current value) |
| `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))` | 99th percentile latency |
| `sum(http_requests_total) by (status_code)` | Total requests by status (cumulative) |
| `sum(increase(http_requests_total[1m])) by (endpoint)` | **Requests in last 1 min by endpoint** ⭐ |

---

### Deliverable

By end of Phase 3, you'll have:
- ✅ MeterProvider initialized in all services
- ✅ Counter metrics for events (orders, requests, payments)
- ✅ Gauge metrics for current state (inventory levels)
- ✅ Histogram metrics for distributions (latency, amounts)
- ✅ `/metrics` endpoint exposing metrics
- ✅ Prometheus scraping and storing metrics
- ✅ Ability to query metrics with PromQL
- ✅ Understanding of metric types and when to use them

**Next Phase:** Add Tempo for distributed tracing storage (replace stdout)

---

### Quick Reference - Phase 3 Concepts

| Concept | What It Is | Example |
|---------|-----------|---------|
| **Metric** | Numerical measurement over time | Request count, latency, stock level |
| **Counter** | Cumulative (50→150→175). Use `increase()` for delta | Counter: 50, 150, 175... `increase()[5m]`: 100, 25... |
| **Gauge** | Can go up or down | Stock: 10, 5, 15, 8... |
| **Histogram** | Distribution in buckets | Latency: 10ms, 50ms, 200ms, 1s |
| **Meter** | Creates metrics | `meter.Int64Counter("orders_total")` |
| **MeterProvider** | Creates meters | Configured once at startup |
| **Prometheus** | Metrics database | Scrapes `/metrics` endpoint |
| **PromQL** | Query language | `rate(orders_total[5m])` |
| **Scrape** | Prometheus pulls metrics | Every 15 seconds by default |
| **Label** | Dimension of metric | `status="completed"` |

---

### Key Differences: Traces vs Metrics

| Aspect | Traces (Phase 2) | Metrics (Phase 3) |
|--------|-----------------|-------------------|
| **What** | Individual request flow | Aggregated numbers |
| **Cardinality** | High (one per request) | Low (summarized) |
| **Storage** | Expensive (lots of data) | Cheap (aggregated) |
| **Use Case** | Debug specific request | Monitor overall health |
| **Example** | "Why is order X slow?" | "What's average latency?" |
| **Tool** | Tempo/Jaeger | Prometheus |
| **Query** | TraceID lookup | PromQL aggregations |

**Together:** Complete observability! Metrics find problems, traces debug them. 🎯

---

## Phase 4: Distributed Tracing with Tempo (Week 4)

### Goal
Store and query distributed traces using Tempo, replacing stdout exporter with production-ready trace storage.

### What You'll Learn

**Key Concepts:**
- **Tempo**: Grafana's distributed tracing backend (stores traces)
- **OTLP**: OpenTelemetry Protocol (standard way to send telemetry data)
- **OpenTelemetry Collector**: Vendor-agnostic telemetry pipeline
- **Trace Storage**: Moving from console output to persistent storage
- **Trace Querying**: Finding specific traces by TraceID

**Architecture:**
```
Your Services → OTLP Exporter → OpenTelemetry Collector → Tempo → Grafana (Phase 6)
     ↓              ↓                    ↓                  ↓
   Traces      gRPC/HTTP          Receives & Routes    Stores Traces
```

---

### Understanding the Components

**1. Why Replace Stdout Exporter?**

| Stdout Exporter (Phase 2) | OTLP Exporter (Phase 4) |
|---------------------------|-------------------------|
| ✅ Great for learning/debugging | ✅ Production-ready |
| ❌ Prints to console | ✅ Sends to backend |
| ❌ No persistence | ✅ Persistent storage |
| ❌ No querying | ✅ Query by TraceID |
| ❌ Lost after restart | ✅ Historical data |

**2. What is OTLP (OpenTelemetry Protocol)?**

- Industry-standard protocol for sending telemetry data
- Supports gRPC (fast, binary) and HTTP (universal)
- Works with any OTLP-compatible backend (Tempo, Jaeger, etc.)
- Used for traces, metrics, and logs

**3. What is OpenTelemetry Collector?**

Think of it as a **"telemetry router"**:
- **Receives** telemetry from services (via OTLP)
- **Processes** data (sampling, filtering, batching)
- **Exports** to multiple backends (Tempo, Prometheus, etc.)

**Why use a Collector instead of direct export?**
- Decouples services from backends (change Tempo → Jaeger without code changes)
- Centralized configuration
- Reduces load on services (buffering, batching)
- Can send same data to multiple backends

**4. What is Tempo?**

- **Distributed tracing backend** created by Grafana Labs
- Stores traces persistently (local filesystem or S3/GCS)
- Integrates with Grafana for visualization
- Cost-effective (object storage friendly)
- TraceID-based lookup (fast queries)

---

### Tasks

#### Task 4.1: Install OTLP Exporter Package

**Action:**
```bash
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc
```

**What this package does:**
- Exports traces using OTLP protocol over gRPC
- Replaces `stdouttrace` exporter from Phase 2
- Connects to OpenTelemetry Collector (port 4317)

**Import path:**
```go
import "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
```

---

#### Task 4.2: Update Trace Exporter to OTLP

**Updates**: `services/shared/telemetry/tracing.go`

**What We're Changing:**

| Before (Phase 2) | After (Phase 4) |
|-----------------|----------------|
| `stdouttrace.New()` | `otlptracegrpc.New()` |
| Prints to console | Sends to Collector via gRPC |
| No configuration needed | Requires Collector endpoint |

**Code Pattern:**

```go
import (
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func InitTracing(serviceName, serviceVersion string) error {
    // Create OTLP exporter (sends to Collector via gRPC)
    exporter, err := otlptracegrpc.New(
        context.Background(),
        otlptracegrpc.WithEndpoint("localhost:4317"),  // Collector gRPC endpoint
        otlptracegrpc.WithInsecure(),                   // No TLS for local dev
    )
    if err != nil {
        return fmt.Errorf("failed to create OTLP exporter: %w", err)
    }

    // Create resource (same as Phase 2)
    resource, err := resource.New(
        context.Background(),
        resource.WithAttributes(
            semconv.ServiceName(serviceName),
            semconv.ServiceVersion(serviceVersion),
        ),
    )
    
    // Create TracerProvider with OTLP exporter
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),  // Batch spans for efficiency
        trace.WithResource(resource),
        trace.WithSampler(trace.AlwaysSample()),  // Sample all traces (for learning)
    )
    
    otel.SetTracerProvider(tp)
    
    // IMPORTANT: Still need propagator for distributed tracing
    otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ))
    
    return nil
}
```

**Key Configuration Options:**

- **`WithEndpoint()`**: Where to send traces (Collector address)
- **`WithInsecure()`**: No TLS encryption (development only!)
- **`WithBatcher()`**: Batches spans before sending (more efficient than sending one-by-one)
- **`AlwaysSample()`**: Captures 100% of traces (for learning; use probabilistic in production)

**Production vs Development:**

```go
// Development (local)
otlptracegrpc.WithEndpoint("localhost:4317")
otlptracegrpc.WithInsecure()

// Production
otlptracegrpc.WithEndpoint("otel-collector.company.com:4317")
otlptracegrpc.WithTLSCredentials(credentials.NewClientTLSFromCert(...))
```

---

#### Task 4.3: Verify Custom Spans (Already Implemented!)

**Status**: ✅ Already completed in Phase 2!

Your services already have:
- Manual spans for business logic (`validate_order`, `check_stock`, `process_transaction`)
- HTTP auto-instrumentation (`otelhttp.NewHandler`, `otelhttp.NewTransport`)
- Span attributes, events, and error handling
- Context propagation between services

**No code changes needed** - these spans will now go to Tempo instead of stdout!

**What happens:**
```
Before (Phase 2):
Service → Span → Stdout Exporter → Console (JSON)

After (Phase 4):
Service → Span → OTLP Exporter → Collector → Tempo → Storage
```

**Review your existing spans:**

| Service | Span Names | Already Implemented? |
|---------|-----------|---------------------|
| API | `POST /orders`, `validate_order`, `save_order_to_db`, `check_inventory_service`, `process_payment_service` | ✅ Yes |
| Inventory | `POST /inventory/check`, `POST /inventory/reserve`, `check_stock`, `reserve_stock` | ✅ Yes |
| Payment | `POST /payment/process`, `process_transaction` | ✅ Yes |

---

#### Task 4.4: Add OpenTelemetry Collector

**Updates**: `docker-compose.yml`

**Add Collector Service:**
```yaml
otel-collector:
  image: otel/opentelemetry-collector-contrib:latest
  container_name: observability-otel-collector
  command: ["--config=/etc/otel-collector-config.yml"]
  volumes:
    - ./configs/otel-collector-config.yml:/etc/otel-collector-config.yml
  ports:
    - "4317:4317"   # OTLP gRPC receiver (services on host send here)
    - "4318:4318"   # OTLP HTTP receiver (alternative)
    - "8888:8888"   # Collector metrics (for monitoring the collector itself)
  networks:
    - observability-network
  depends_on:
    - tempo
```

**Important Port Configuration:**
- **Collector exposes 4317 to host** → Your services use `localhost:4317`
- **Tempo does NOT expose 4317 to host** → Only Collector uses `tempo:4317` via Docker network

**New File**: `configs/otel-collector-config.yml`

```yaml
# OpenTelemetry Collector Configuration
# This collector receives traces from services and sends to Tempo

receivers:
  # OTLP receiver - accepts traces from services
  otlp:
    protocols:
      grpc:
        endpoint: "0.0.0.0:4317"  # Services send traces here
      http:
        endpoint: "0.0.0.0:4318"  # Alternative HTTP endpoint

processors:
  # Batch processor - groups spans for efficiency
  batch:
    timeout: 10s
    send_batch_size: 100

  # Memory limiter - prevent OOM
  memory_limiter:
    check_interval: 1s
    limit_mib: 512

exporters:
  # Export traces to Tempo
  otlp:
    endpoint: tempo:4317
    tls:
      insecure: true  # No TLS for local Docker network

  # Debug: Print traces to collector logs (optional, for learning)
  logging:
    loglevel: debug

service:
  pipelines:
    traces:
      receivers: [otlp]                          # Receive from services
      processors: [memory_limiter, batch]        # Process spans
      exporters: [otlp, logging]                 # Send to Tempo + console
```

**Configuration Breakdown:**

| Section | Purpose | Key Settings |
|---------|---------|--------------|
| **receivers** | How telemetry enters the Collector | `otlp` on ports 4317 (gRPC) and 4318 (HTTP) |
| **processors** | Transform/filter data | `batch` (efficiency), `memory_limiter` (safety) |
| **exporters** | Where to send data | `otlp` (to Tempo), `logging` (debug) |
| **service.pipelines** | Connect receivers → processors → exporters | Defines data flow |

**Data Flow:**
```
Your Service (port 8080)
     ↓
OTLP Exporter (in Go code)
     ↓
Collector Receiver (port 4317)
     ↓
Processors (batch, memory_limiter)
     ↓
Exporters (Tempo, logging)
     ↓
Tempo Storage
```

---

#### Task 4.5: Add Tempo to Docker Compose

**Updates**: `docker-compose.yml`

**Add Tempo Service:**
```yaml
tempo:
  image: grafana/tempo:latest
  container_name: observability-tempo
  command: ["-config.file=/etc/tempo.yml"]
  volumes:
    - ./configs/tempo.yml:/etc/tempo.yml
    - tempo-data:/var/tempo
  ports:
    - "3200:3200"   # Tempo HTTP (query API) - exposed to host
    # Note: 4317 NOT exposed to host - only accessible via Docker network
  networks:
    - observability-network

volumes:
  tempo-data:
    name: tempo-data
```

**Why Tempo's 4317 is NOT Exposed:**
- Services (on host) → `localhost:4317` → **Collector**
- Collector (in Docker) → `tempo:4317` → **Tempo** (internal network)
- This prevents services from bypassing the Collector
- Collector can batch, process, and route traces efficiently

**New File**: `configs/tempo.yml`

```yaml
# Tempo Configuration
# Simple local storage for learning

server:
  http_listen_port: 3200  # Query API endpoint

distributor:
  receivers:
    otlp:
      protocols:
        grpc:
          endpoint: "0.0.0.0:4317"  # Receive from Collector

ingester:
  trace_idle_period: 10s       # How long to wait before flushing
  max_block_bytes: 1_000_000   # Maximum block size
  max_block_duration: 5m       # Maximum block duration

compactor:
  compaction:
    block_retention: 1h        # Keep traces for 1 hour (for learning)

storage:
  trace:
    backend: local                    # Use local filesystem
    local:
      path: /var/tempo/traces         # Where to store traces
    wal:
      path: /var/tempo/wal            # Write-ahead log
    pool:
      max_workers: 100
      queue_depth: 10000
```

**Configuration Breakdown:**

| Component | Purpose | Configuration |
|-----------|---------|---------------|
| **server** | HTTP API for queries | Port 3200 |
| **distributor** | Receives traces from Collector | OTLP on port 4317 (internal only) |
| **ingester** | Writes traces to storage | Flush after 10s of inactivity |
| **compactor** | Merges and cleans up traces | Keep traces for 1 hour |
| **storage** | Where traces are stored | Local filesystem at `/var/tempo/traces` |

**Storage Options:**

| Backend | Use Case | Configuration |
|---------|----------|---------------|
| **local** | Development, learning | Path on disk |
| **s3** | Production (AWS) | Bucket name, credentials |
| **gcs** | Production (Google Cloud) | Bucket name, credentials |
| **azure** | Production (Azure) | Container name, credentials |

---

#### Task 4.6: Update Service Configurations

**Updates**: All service `main.go` files

**Change telemetry initialization:**

```go
// Before (Phase 2 - stdout)
if err := telemetry.InitTracing("api-service", "1.0.0"); err != nil {
    log.Fatalf("Failed to initialize tracing: %v", err)
}

// After (Phase 4 - OTLP to Collector)
// Same call! Just update the InitTracing() implementation in tracing.go
if err := telemetry.InitTracing("api-service", "1.0.0"); err != nil {
    log.Fatalf("Failed to initialize tracing: %v", err)
}
```

**No changes needed in service code** - only in `telemetry/tracing.go`!

**Why?** Abstraction! Your services don't care where traces go (stdout, Tempo, Jaeger) - that's configured in the telemetry package.

---

#### Task 4.7: Test Distributed Tracing End-to-End

**Step 1: Start Infrastructure**
```bash
docker-compose up -d tempo otel-collector
```

**Step 2: Verify Services Running**
```bash
docker ps | grep -E "tempo|otel-collector"

# Should see:
# observability-tempo
# observability-otel-collector
```

**Step 3: Start Your Services**
```bash
# Terminal 1
go run services/api/main.go

# Terminal 2
go run services/inventory/main.go

# Terminal 3
go run services/payment/main.go
```

**Step 4: Create an Order (Generate Trace)**
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "product": "laptop",
    "quantity": 1,
    "amount": 999.99
  }'
```

**Step 5: Check Collector Logs (Debug)**
```bash
docker logs observability-otel-collector | tail -20

# Look for:
# "Trace received"
# "Exporting trace to tempo"
```

**Step 6: Query Tempo API (Find Trace)**

First, get the TraceID from your service logs:
```bash
# From API service output, find line like:
# TraceID: abc123def456...
```

Then query Tempo:
```bash
# Search for traces
curl http://localhost:3200/api/search

# Get specific trace by TraceID
curl http://localhost:3200/api/traces/<TRACE_ID>
```

**What You'll See:**

```json
{
  "batches": [
    {
      "resource": {
        "attributes": [
          {"key": "service.name", "value": {"stringValue": "api-service"}},
          {"key": "service.version", "value": {"stringValue": "1.0.0"}}
        ]
      },
      "scopeSpans": [
        {
          "scope": {"name": "api-service"},
          "spans": [
            {
              "traceId": "abc123...",
              "spanId": "def456...",
              "name": "POST /orders",
              "kind": "SPAN_KIND_SERVER",
              "startTimeUnixNano": "1696800000000000000",
              "endTimeUnixNano": "1696800001000000000",
              "attributes": [
                {"key": "http.method", "value": {"stringValue": "POST"}},
                {"key": "http.route", "value": {"stringValue": "/orders"}}
              ]
            }
          ]
        }
      ]
    }
  ]
}
```

**Step 7: Verify Multi-Service Trace**

Check that one trace spans all three services:
```bash
curl http://localhost:3200/api/traces/<TRACE_ID> | jq '.batches[].resource.attributes[] | select(.key=="service.name")'

# Should see:
# "api-service"
# "inventory-service"
# "payment-service"
```

---

### Testing Checklist

**Verify Each Component:**

```bash
# 1. Tempo is running and healthy
curl http://localhost:3200/ready
# Expected: {"ready": "true"}

# 2. Collector is receiving traces
docker logs observability-otel-collector 2>&1 | grep -i "trace"

# 3. Services can connect to Collector
# Check service startup logs for:
# "✅ Tracing initialized successfully"
# "Connected to OTLP endpoint: localhost:4317"

# 4. Create test traces
for i in {1..5}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 2
done

# 5. Query traces in Tempo
curl http://localhost:3200/api/search?tags=service.name=api-service
```

---

### Troubleshooting

| Problem | Cause | Solution |
|---------|-------|----------|
| Services can't connect to Collector | Collector not running or 4317 not exposed | Verify Collector exposes `4317:4317` in docker-compose |
| Collector logs show "connection refused" | Tempo not running | `docker-compose up -d tempo` |
| No traces in Tempo | Services still using stdout exporter | Update `telemetry/tracing.go` to use OTLP |
| `dial tcp: connection refused` | Wrong endpoint in code | Check `otlptracegrpc.WithEndpoint("localhost:4317")` |
| Traces missing spans from other services | Context not propagating | Verify `otel.SetTextMapPropagator()` is set |
| Services bypass Collector | Tempo's 4317 exposed to host | Remove `4317:4317` from Tempo, only keep on Collector |

---

### Deliverable

By end of Phase 4, you'll have:
- ✅ OTLP exporter replacing stdout exporter
- ✅ OpenTelemetry Collector receiving traces from services
- ✅ Tempo storing traces persistently
- ✅ Ability to query traces by TraceID
- ✅ Complete distributed traces spanning all services
- ✅ Foundation for Grafana integration (Phase 6)

**What Changed from Phase 2:**
```
Phase 2: Service → Stdout → Console (JSON)
Phase 4: Service → OTLP → Collector → Tempo → Storage → Query API
```

**Next Phase:** Add Loki for log aggregation

---

### Quick Reference - Phase 4 Concepts

| Concept | What It Is | Example |
|---------|-----------|---------|
| **OTLP** | OpenTelemetry Protocol | Standard for sending traces/metrics/logs |
| **OTLP Exporter** | Sends data via OTLP | `otlptracegrpc.New()` |
| **Collector** | Telemetry router/processor | Receives from services, sends to backends |
| **Tempo** | Trace storage backend | Stores traces, queryable by TraceID |
| **Receiver** | Collector input | OTLP receiver on port 4317 |
| **Exporter** | Collector output | OTLP exporter to Tempo |
| **Processor** | Transforms data in Collector | Batch, memory_limiter, sampling |
| **Pipeline** | Data flow in Collector | receivers → processors → exporters |
| **TraceID Lookup** | Query specific trace | `GET /api/traces/{traceID}` |
| **Distributor** | Tempo component that receives traces | OTLP on port 4317 |
| **Ingester** | Writes traces to storage | Buffers before flush |
| **Compactor** | Merges and cleans old traces | Retention policies |

---

### Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                    Your Services (Host)                          │
│  ┌─────────┐      ┌────────────┐      ┌─────────┐              │
│  │   API   │─────→│ Inventory  │      │ Payment │              │
│  │  :8080  │      │   :8081    │←────→│  :8082  │              │
│  └────┬────┘      └──────┬─────┘      └────┬────┘              │
│       │                  │                  │                    │
│       └──────────────────┼──────────────────┘                    │
└───────────────────────────┼──────────────────────────────────────┘
                            │
                            │ localhost:4317 (OTLP)
                            ↓
                ┌───────────────────────────┐
                │   OpenTelemetry Collector │
                │   Port 4317 (host-exposed)│  ← Services connect here
                │   • Receives traces       │
                │   • Batches spans         │
                │   • Processes data        │
                └─────────────┬─────────────┘
                              │
                              │ tempo:4317 (internal Docker network)
                              ↓
                ┌─────────────────────────────┐
                │         Tempo               │
                │   Port 3200 (query API)     │  ← Exposed to host
                │   Port 4317 (internal only) │  ← NOT exposed to host
                │   • Stores traces           │
                │   • Queryable by TraceID    │
                └──────────────┬──────────────┘
                               │
                         ┌─────▼─────┐
                         │  Storage  │  ← /var/tempo/traces
                         │  (local)  │     (or S3/GCS in prod)
                         └───────────┘
```

**Port Flow:**
- Services → `localhost:4317` → Collector (exposed port)
- Collector → `tempo:4317` → Tempo (internal Docker network)
- You → `localhost:3200` → Tempo Query API (exposed port)

---

## Phase 5: Structured Logging with Zap & Loki (Week 5)

### Goal
Implement structured JSON logging with Zap, correlate logs with traces, and ship logs to Loki for aggregation and querying.

### What You'll Learn

**Key Concepts:**
- **Structured Logging**: Logs as structured data (JSON) instead of plain text
- **Zap**: High-performance structured logging library for Go
- **Log Correlation**: Linking logs to traces via TraceID and SpanID
- **Loki**: Log aggregation system by Grafana Labs (like Prometheus but for logs)
- **Promtail**: Agent that ships logs from services to Loki

**Why Structured Logging?**
- Machine-readable (JSON format)
- Easy to search and filter
- Consistent structure across services
- Can extract fields for analysis

**Architecture:**
```
Your Services → Zap Logger (JSON) → Stdout → Promtail → Loki → Grafana
     ↓                                                      ↓
  Contains                                           Queryable with
  TraceID/SpanID                                     LogQL
```

---

### Understanding the Components

**1. Why Zap?**

| Feature | Standard log | Zap |
|---------|-------------|-----|
| **Format** | Plain text | Structured JSON |
| **Performance** | Slow | Fast (zero allocation) |
| **Searchability** | Grep only | Field-based queries |
| **Trace correlation** | Manual | Built-in fields |

**2. What is Structured Logging?**

**Before (Unstructured):**
```
2024-01-01 10:00:00 Order order-123 created for product laptop with amount 999.99
```
Hard to parse, search, or analyze!

**After (Structured with Zap):**
```json
{
  "time": "2024-01-01T10:00:00Z",
  "level": "info",
  "msg": "Order created",
  "service": "api-service",
  "trace_id": "abc123...",
  "span_id": "def456...",
  "order_id": "order-123",
  "product": "laptop",
  "amount": 999.99
}
```
Easy to search: `{service="api-service"} | json | order_id="order-123"`

**3. What is Log Correlation?**

Every log entry includes `trace_id` and `span_id` from OpenTelemetry:
- Click on metric spike → See traces
- Click on trace → See logs for that trace
- All three pillars connected!

**4. What is Loki?**

- **Log aggregation system** by Grafana Labs
- Similar to Prometheus but for logs
- Indexes metadata (labels), not log content (cost-effective)
- Integrates seamlessly with Grafana
- Query language: **LogQL** (similar to PromQL)

---

### Tasks

#### Task 5.1: Install Logging Dependencies

**Action:**
```bash
# Zap structured logger
go get go.uber.org/zap

# We'll add Loki client later (Task 5.6)
```

**What Zap provides:**
- `Logger` - Main logging interface
- `SugaredLogger` - More convenient, slightly slower
- JSON encoder for structured output
- Multiple log levels (Debug, Info, Warn, Error, Fatal)
- Field types for type-safe logging

**Import path:**
```go
import "go.uber.org/zap"
```

---

#### Task 5.2: Setup Structured Logging

**File**: `services/shared/logging/logger.go`

**What We're Building:**
- Initialize Zap logger with JSON encoding
- Add service name as a default field
- Helper function to extract trace info from context
- Export logger for use in services

**Code Pattern:**

```go
package logging

import (
    "context"
    "go.opentelemetry.io/otel/trace"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

// InitLogger initializes the global Zap logger
func InitLogger(serviceName string) error {
    // Create production config (JSON output)
    config := zap.NewProductionConfig()
    
    // Configure encoding
    config.EncoderConfig.TimeKey = "time"
    config.EncoderConfig.LevelKey = "level"
    config.EncoderConfig.MessageKey = "msg"
    config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    
    // Build logger
    logger, err := config.Build()
    if err != nil {
        return err
    }
    
    // Add default fields (service name)
    Logger = logger.With(
        zap.String("service", serviceName),
    )
    
    return nil
}

// WithTrace extracts trace context and returns logger with trace fields
func WithTrace(ctx context.Context) *zap.Logger {
    span := trace.SpanFromContext(ctx)
    if !span.SpanContext().IsValid() {
        return Logger
    }
    
    return Logger.With(
        zap.String("trace_id", span.SpanContext().TraceID().String()),
        zap.String("span_id", span.SpanContext().SpanID().String()),
    )
}

// Shutdown flushes any buffered log entries
func Shutdown() error {
    if Logger != nil {
        return Logger.Sync()
    }
    return nil
}
```

**Key Functions:**
- `InitLogger()` - Call once at service startup
- `WithTrace(ctx)` - Adds trace info to log entries
- `Shutdown()` - Flush logs before exit

**Configuration Options:**

| Config | Purpose | Value |
|--------|---------|-------|
| `EncoderConfig.TimeKey` | JSON key for timestamp | "time" |
| `EncoderConfig.LevelKey` | JSON key for log level | "level" |
| `EncoderConfig.MessageKey` | JSON key for message | "msg" |
| `EncoderConfig.EncodeTime` | Time format | ISO8601 |
| `With()` | Add default fields | service name |

---

#### Task 5.3: Initialize Logging in Services

**Updates**: All service `main.go` files

**Add to each service:**

```go
import (
    "github.com/yourusername/observability/services/shared/logging"
)

func main() {
    // Initialize logger (before anything else)
    if err := logging.InitLogger("api-service"); err != nil {
        log.Fatalf("Failed to initialize logger: %v", err)
    }
    defer logging.Shutdown()
    
    // Initialize telemetry (tracing, metrics)
    // ... rest of your code
    
    logging.Logger.Info("Service started",
        zap.String("version", "1.0.0"),
        zap.Int("port", 8080),
    )
}
```

**What happens:**
- Logs now output as JSON
- Every log has `service` field
- Structured format ready for Loki

**Example Output:**
```json
{"time":"2024-01-01T10:00:00Z","level":"info","msg":"Service started","service":"api-service","version":"1.0.0","port":8080}
```

---

#### Task 5.4: Add Comprehensive Logging Throughout Services

**Updates**: All services' `main.go` and handlers

**Logging Strategy:**

| When to Log | Level | Example |
|-------------|-------|---------|
| Service lifecycle | Info | "Service started", "Shutting down" |
| Request received | Info | "HTTP request received" |
| Business events | Info | "Order created", "Payment processed" |
| Validation failures | Warn | "Invalid request data" |
| External call failures | Error | "Inventory service unavailable" |
| Critical errors | Error | "Database connection lost" |

**Code Examples by Service:**

**API Service - Order Creation:**
```go
func handleOrders(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Log request received (with trace)
    logging.WithTrace(ctx).Info("Order request received",
        zap.String("method", r.Method),
        zap.String("endpoint", "/orders"),
        zap.String("remote_addr", r.RemoteAddr),
    )
    
    // ... decode request ...
    
    // Log validation
    if req.Quantity <= 0 || req.Amount <= 0 {
        logging.WithTrace(ctx).Warn("Invalid order data",
            zap.Int("quantity", req.Quantity),
            zap.Float64("amount", req.Amount),
        )
        http.Error(w, "Invalid order data", http.StatusBadRequest)
        return
    }
    
    // Log order creation
    order := shared.Order{
        ID: uuid.New().String(),
        // ...
    }
    
    logging.WithTrace(ctx).Info("Order created",
        zap.String("order_id", order.ID),
        zap.String("product", order.Product),
        zap.Int("quantity", order.Quantity),
        zap.Float64("amount", order.Amount),
    )
    
    // Log inventory check
    inventoryAvailable, err := checkInventory(ctx, order.Product, order.Quantity)
    if err != nil {
        logging.WithTrace(ctx).Error("Inventory check failed",
            zap.String("order_id", order.ID),
            zap.Error(err),
        )
        // ... handle error
    }
    
    if !inventoryAvailable {
        logging.WithTrace(ctx).Warn("Insufficient inventory",
            zap.String("order_id", order.ID),
            zap.String("product", order.Product),
            zap.Int("quantity", order.Quantity),
        )
        // ... handle insufficient inventory
    }
    
    // Log successful completion
    logging.WithTrace(ctx).Info("Order completed successfully",
        zap.String("order_id", order.ID),
        zap.String("status", "completed"),
        zap.Duration("processing_time", time.Since(start)),
    )
}
```

**Inventory Service:**
```go
func handleCheckInventory(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    logging.WithTrace(ctx).Info("Inventory check request",
        zap.String("endpoint", "/inventory/check"),
    )
    
    // ... decode request ...
    
    available := inventory.stock[req.Product] >= req.Quantity
    
    logging.WithTrace(ctx).Info("Inventory checked",
        zap.String("product", req.Product),
        zap.Int("requested", req.Quantity),
        zap.Int("available", inventory.stock[req.Product]),
        zap.Bool("sufficient", available),
    )
    
    // ... send response
}
```

**Payment Service:**
```go
func handleProcessPayment(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    logging.WithTrace(ctx).Info("Payment processing started",
        zap.String("order_id", req.OrderID),
        zap.Float64("amount", req.Amount),
    )
    
    // Simulate processing
    success := rng.Float64() < 0.9
    
    if success {
        logging.WithTrace(ctx).Info("Payment approved",
            zap.String("order_id", req.OrderID),
            zap.Float64("amount", req.Amount),
        )
    } else {
        logging.WithTrace(ctx).Warn("Payment declined",
            zap.String("order_id", req.OrderID),
            zap.Float64("amount", req.Amount),
            zap.String("reason", "Insufficient funds"),
        )
    }
}
```

**Database Operations (API Service):**
```go
func saveOrder(ctx context.Context, order shared.Order) error {
    logging.WithTrace(ctx).Info("Saving order to database",
        zap.String("order_id", order.ID),
    )
    
    _, err := shared.DB.Exec(`INSERT INTO orders ...`, ...)
    
    if err != nil {
        logging.WithTrace(ctx).Error("Failed to save order",
            zap.String("order_id", order.ID),
            zap.Error(err),
        )
        return err
    }
    
    logging.WithTrace(ctx).Info("Order saved successfully",
        zap.String("order_id", order.ID),
    )
    return nil
}
```

**Error Handling Pattern:**
```go
if err != nil {
    logging.WithTrace(ctx).Error("Operation failed",
        zap.Error(err),                    // Error message
        zap.String("operation", "check_inventory"),
        zap.String("order_id", orderID),
        zap.Stack("stack"),                 // Stack trace
    )
}
```

**Best Practices:**
- ✅ Always use `WithTrace(ctx)` to include trace info
- ✅ Add relevant context fields (order_id, product, amount)
- ✅ Use appropriate log levels
- ✅ Include errors with `zap.Error(err)`
- ✅ Add stack traces for critical errors with `zap.Stack()`
- ❌ Don't log sensitive data (passwords, credit cards)
- ❌ Don't log at trace level in loops (performance)

---

#### Task 5.5: Test Structured Logging

**Actions:**

**1. Start All Services:**
```bash
# Terminal 1
go run services/api/main.go

# Terminal 2
go run services/inventory/main.go

# Terminal 3
go run services/payment/main.go
```

**2. Create Test Orders:**
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product":"laptop","quantity":1,"amount":999.99}'
```

**3. Observe JSON Logs:**

You should see structured logs like:
```json
{"time":"2024-01-01T10:00:00Z","level":"info","msg":"Order request received","service":"api-service","trace_id":"abc123...","span_id":"def456...","method":"POST","endpoint":"/orders"}

{"time":"2024-01-01T10:00:00.100Z","level":"info","msg":"Order created","service":"api-service","trace_id":"abc123...","span_id":"def456...","order_id":"uuid-123","product":"laptop","quantity":1,"amount":999.99}

{"time":"2024-01-01T10:00:00.150Z","level":"info","msg":"Inventory checked","service":"inventory-service","trace_id":"abc123...","span_id":"xyz789...","product":"laptop","requested":1,"available":10,"sufficient":true}

{"time":"2024-01-01T10:00:00.200Z","level":"info","msg":"Payment approved","service":"payment-service","trace_id":"abc123...","span_id":"pqr321...","order_id":"uuid-123","amount":999.99}
```

**4. Key Observations:**
- ✅ Same `trace_id` across all services for one request
- ✅ Different `span_id` for each operation
- ✅ Structured fields easy to search
- ✅ JSON format ready for Loki ingestion

---

#### Task 5.6: Add Loki to Docker Compose

**Updates**: `docker-compose.yml`

**Add Loki Service:**
```yaml
loki:
  image: grafana/loki:latest
  container_name: observability-loki
  ports:
    - "3100:3100"
  volumes:
    - ./configs/loki.yml:/etc/loki/local-config.yaml
    - loki-data:/loki
  command: -config.file=/etc/loki/local-config.yaml
  networks:
    - observability-network

volumes:
  loki-data:
```

**New File**: `configs/loki.yml`

```yaml
auth_enabled: false

server:
  http_listen_port: 3100

common:
  path_prefix: /loki
  storage:
    filesystem:
      chunks_directory: /loki/chunks
      rules_directory: /loki/rules
  replication_factor: 1
  ring:
    kvstore:
      store: inmemory

schema_config:
  configs:
    - from: 2024-01-01
      store: boltdb-shipper
      object_store: filesystem
      schema: v11
      index:
        prefix: index_
        period: 24h

limits_config:
  retention_period: 168h  # Keep logs for 7 days
```

---

#### Task 5.7: Add Promtail for Log Collection

**Updates**: `docker-compose.yml`

**Add Promtail Service:**
```yaml
promtail:
  image: grafana/promtail:latest
  container_name: observability-promtail
  volumes:
    - ./configs/promtail.yml:/etc/promtail/config.yml
    - /var/lib/docker/containers:/var/lib/docker/containers:ro
    - /var/run/docker.sock:/var/run/docker.sock
  command: -config.file=/etc/promtail/config.yml
  networks:
    - observability-network
  depends_on:
    - loki
```

**New File**: `configs/promtail.yml`

```yaml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: containers
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
        refresh_interval: 5s
    
    relabel_configs:
      # Extract container name
      - source_labels: ['__meta_docker_container_name']
        regex: '/(.*)'
        target_label: 'container'
      
      # Extract container ID
      - source_labels: ['__meta_docker_container_id']
        target_label: 'container_id'
    
    # Parse JSON logs
    pipeline_stages:
      - json:
          expressions:
            level: level
            msg: msg
            service: service
            trace_id: trace_id
            span_id: span_id
      
      - labels:
          level:
          service:
```

**What Promtail Does:**
- Scrapes logs from Docker containers
- Parses JSON structured logs
- Extracts fields as labels (service, level, trace_id)
- Ships logs to Loki

---

#### Task 5.8: Containerize Services (for Automatic Log Collection)

**Problem**: Promtail scrapes Docker container logs, but if your services run on the host (via `go run`), Promtail can't access their logs.

**Solution**: Run services in Docker containers so Promtail can automatically collect logs.

**Files to Create:**

1. **`services/api/Dockerfile`**:
```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY services/ ./services/
COPY init.sql ./
RUN go build -o api-service ./services/api/main.go
EXPOSE 8080
CMD ["./api-service"]
```

2. **`services/inventory/Dockerfile`** (similar structure)
3. **`services/payment/Dockerfile`** (similar structure)

**Updates**: `docker-compose.yml`

Add services section:
```yaml
api-service:
  build:
    context: .
    dockerfile: services/api/Dockerfile
  container_name: observability-api
  ports:
    - "8080:8080"
  environment:
    - OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317
    - DB_HOST=postgres
    - DB_PORT=5432
    - INVENTORY_SERVICE_URL=http://inventory-service:8081
    - PAYMENT_SERVICE_URL=http://payment-service:8082
```

**Code Updates for Environment Variables:**

1. **`services/shared/telemetry/tracing.go`**:
```go
// Use environment variable for collector endpoint
endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
if endpoint == "" {
    endpoint = "localhost:4317" // Default for host
}
```

2. **`services/shared/db.go`**:
```go
// Use environment variables for database config
host := os.Getenv("DB_HOST")
if host == "" {
    host = "localhost" // Default
}
```

3. **`services/api/main.go`**:
```go
// Use environment variables for service URLs
func getInventoryServiceURL() string {
    url := os.Getenv("INVENTORY_SERVICE_URL")
    if url == "" {
        return "http://localhost:8081" // Default
    }
    return url
}
```

**Update Prometheus Config** (`configs/prometheus.yml`):
```yaml
scrape_configs:
  - job_name: "api-service"
    static_configs:
      - targets: ["api-service:8080"]  # Use container name
```

**Why This Works:**
- Services run inside Docker containers
- Container stdout/stderr → Docker logs
- Promtail scrapes Docker logs automatically
- Logs appear in Loki immediately!

---

#### Task 5.9: Test Complete Logging Stack

**Step 1: Build and Start All Services**
```bash
# Build and start everything (will take a few minutes first time)
docker-compose up -d --build

# Check all containers are running
docker-compose ps
```

**Step 2: Verify Services**
```bash
# Should see all services running
docker ps
```

**Step 3: Generate Logs**
```bash
# Create several orders
for i in {1..10}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done
```

**Step 4: Check Logs in Containers**
```bash
# View API service logs (should be JSON)
docker logs observability-api | tail -20

# Should see structured JSON logs with trace_id
```

**Step 5: Query Loki (logs should appear automatically!)**

```bash
# Check labels (should see service names)
curl -s http://localhost:3100/loki/api/v1/labels | jq

# Get recent logs from api-service
curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={service="api-service"}' \
  | jq

# Get error logs
curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={level="error"}' \
  | jq

# Get logs for specific trace_id (copy from service logs)
curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={trace_id="<YOUR_TRACE_ID>"}' \
  | jq
```

**Step 6: LogQL Queries (in Grafana later)**

```logql
# All logs from api-service
{service="api-service"}

# Error logs from all services
{level="error"}

# Logs for specific trace
{trace_id="abc123..."}

# Logs containing "payment declined"
{service="payment-service"} |= "declined"

# Count errors per service
sum by (service) (count_over_time({level="error"}[5m]))
```

**Troubleshooting:**

| Problem | Solution |
|---------|----------|
| No logs in Loki | Check `docker logs observability-promtail` for errors |
| Build fails | Run `go mod tidy` then rebuild |
| Services can't connect | Verify all containers in same network |
| Old host services still running | Stop them: `pkill -f "go run"` |

---

### Deliverable

By end of Phase 5, you'll have:
- ✅ Zap structured logging in all services
- ✅ JSON log output with trace correlation
- ✅ Loki storing logs persistently
- ✅ Promtail collecting logs from containers
- ✅ Ability to query logs by service, level, trace_id
- ✅ Foundation for Grafana log visualization

**What Changed from Standard Logging:**
```
Before: Plain text logs → grep → manual analysis
After:  JSON logs → Loki → LogQL queries → Grafana
```

**Next Phase:** Integrate Grafana to visualize metrics, traces, and logs together

---

### Quick Reference - Phase 5 Concepts

| Concept | What It Is | Example |
|---------|-----------|---------|
| **Structured Logging** | Logs as JSON with fields | `{"level":"info","msg":"Order created","order_id":"123"}` |
| **Zap** | Go logging library | `logger.Info("message", zap.String("key", "value"))` |
| **Log Correlation** | Linking logs to traces | trace_id + span_id in every log |
| **Loki** | Log aggregation system | Like Prometheus but for logs |
| **Promtail** | Log shipper | Collects logs from containers → Loki |
| **LogQL** | Loki query language | `{service="api"} |= "error"` |
| **Label** | Indexed metadata | service, level, container |
| **Field** | Log content | order_id, amount, product |

---

### Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Your Services (Host)                      │
│                                                              │
│  ┌──────────┐     ┌────────────┐     ┌──────────┐          │
│  │   API    │────→│ Inventory  │     │ Payment  │          │
│  │  :8080   │     │   :8081    │←────│  :8082   │          │
│  └────┬─────┘     └──────┬─────┘     └────┬─────┘          │
│       │ Zap Logger       │ Zap Logger      │ Zap Logger     │
│       ├─ JSON to stdout  ├─ JSON to stdout ├─ JSON to stdout│
│       │ with trace_id    │ with trace_id   │ with trace_id  │
└───────┼──────────────────┼─────────────────┼────────────────┘
        ↓                  ↓                 ↓
    ┌───────────────────────────────────────────┐
    │            Docker Logs                     │
    │  (JSON structured logs from containers)   │
    └─────────────────┬─────────────────────────┘
                      │
                      ↓ scrapes
            ┌──────────────────┐
            │    Promtail      │  ← Collects logs
            │     :9080        │  ← Parses JSON
            └─────────┬────────┘  ← Extracts labels
                      │
                      │ HTTP push
                      ↓
            ┌──────────────────┐
            │      Loki        │  ← Stores logs
            │     :3100        │  ← Indexes labels
            └─────────┬────────┘  ← Queryable via LogQL
                      │
                      ↓ query
            ┌──────────────────┐
            │    Grafana       │  ← Visualize (Phase 6)
            │     :3000        │  ← Correlate with traces
            └──────────────────┘
```

**Log Flow:**
1. Service → Zap → JSON to stdout
2. Docker → Captures stdout
3. Promtail → Scrapes Docker logs
4. Loki → Stores and indexes
5. Grafana → Query and visualize (Phase 6)

---

---

## Phase 6: Grafana Visualization & Complete Observability (Week 6)

### Goal
Set up Grafana to visualize metrics, traces, and logs in unified dashboards. Enable powerful drilldowns between all three pillars of observability - click on a metric spike to see traces, click on a trace to see logs, and navigate seamlessly across your entire system.

### What You'll Learn

**Key Concepts:**
- **Grafana**: Open-source visualization platform
- **Data Sources**: Connecting Prometheus, Tempo, and Loki
- **Dashboards**: Organizing visualizations into meaningful views
- **Panels**: Individual visualizations (graphs, tables, logs)
- **Variables**: Dynamic dashboard filters
- **Drilldowns**: Linking between metrics → traces → logs
- **Trace Correlation**: Using TraceID to connect everything

**Why Grafana?**
- Unified view of metrics, traces, and logs
- Powerful query builders
- Beautiful visualizations
- Correlation between all data sources
- Alerting capabilities
- Industry standard

**Architecture:**
```
Prometheus → Grafana ← Tempo ← Loki
     ↓          ↓         ↓       ↓
  Metrics   Dashboards  Traces  Logs
            Drilldowns ← TraceID → Correlation
```

---

### Understanding the Components

**1. What is Grafana?**

**Grafana** is a visualization and analytics platform that:
- Queries multiple data sources (Prometheus, Loki, Tempo)
- Creates beautiful graphs and charts
- Enables drill-downs and correlations
- Provides alerting and notifications
- Powers observability workflows

**2. Data Sources in Grafana**

| Data Source | Type | Queries | Use Case |
|-------------|------|---------|----------|
| **Prometheus** | Metrics | PromQL | Counters, gauges, histograms |
| **Loki** | Logs | LogQL | Structured log search |
| **Tempo** | Traces | TraceID | Distributed tracing |

**3. The Three Pillars Connected**

```
Metrics (Prometheus) → "What is happening?"
   ↓ (High error rate detected)
Traces (Tempo) → "Why is it happening?"
   ↓ (Found slow service in trace)
Logs (Loki) → "What exactly failed?"
```

---

### Tasks

#### Task 6.1: Add Grafana to Docker Compose

**Updates**: `docker-compose.yml`

**Add Grafana Service:**
```yaml
grafana:
  image: grafana/grafana:latest
  container_name: observability-grafana
  ports:
    - "3000:3000"
  environment:
    - GF_AUTH_ANONYMOUS_ENABLED=true
    - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
    - GF_AUTH_DISABLE_LOGIN_FORM=true
  volumes:
    - ./configs/grafana/datasources.yml:/etc/grafana/provisioning/datasources/datasources.yml
    - grafana-data:/var/lib/grafana
  depends_on:
    - prometheus
    - loki
    - tempo

volumes:
  grafana-data:
```

**Why These Settings:**
- **Anonymous access**: No login needed (for learning)
- **Admin role**: Full access to create dashboards
- **Provisioning**: Auto-configure data sources on startup
- **Persistent storage**: Dashboards saved in volume

---

#### Task 6.2: Configure Data Sources

**New File**: `configs/grafana/datasources.yml`

```yaml
apiVersion: 1

datasources:
  # Prometheus - Metrics
  - name: Prometheus
    uid: prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: true
    jsonData:
      timeInterval: "10s"
      # Link exemplars to Tempo traces (for metrics → traces correlation)
      exemplarTraceIdDestinations:
        - datasourceUid: tempo
          name: trace_id
    editable: true
    
  # Tempo - Distributed Tracing
  - name: Tempo
    uid: tempo
    type: tempo
    access: proxy
    url: http://tempo:3200
    jsonData:
      # Traces → Logs correlation
      tracesToLogs:
        datasourceUid: loki
        tags: ["trace_id", "traceId"]
        mappedTags:
          - key: "trace_id"
            value: "trace_id"
        mapTagNamesEnabled: true
        spanStartTimeShift: "-1h"
        spanEndTimeShift: "1h"
        filterByTraceID: true
        filterBySpanID: false
      # Traces → Metrics correlation
      tracesToMetrics:
        datasourceUid: prometheus
      # Service map visualization
      serviceMap:
        datasourceUid: prometheus
      # Node graph visualization
      nodeGraph:
        enabled: true
      # Loki search integration
      lokiSearch:
        datasourceUid: loki
    editable: true
    
  # Loki - Logs
  - name: Loki
    uid: loki
    type: loki
    access: proxy
    url: http://loki:3100
    jsonData:
      maxLines: 1000
      # Logs → Traces correlation (derived field extracts trace_id)
      derivedFields:
        - datasourceUid: tempo
          matcherRegex: '"trace_id":"([0-9a-fA-F]{32})"'
          name: TraceID
          url: "$${__value.raw}"
          urlDisplayLabel: "View Trace"
    editable: true
```

**Configuration Breakdown:**

| Setting | Purpose | Direction | Benefit |
|---------|---------|-----------|---------|
| **exemplarTraceIdDestinations** | Link metric exemplars to traces | Metrics → Traces | Click metric spike → see exact trace |
| **tracesToLogs** | Link traces to logs | Traces → Logs | Click span → see related logs |
| **derivedFields** | Extract trace_id from logs | Logs → Traces | Click log entry → jump to trace |
| **tracesToMetrics** | Link traces to metrics | Traces → Metrics | See metrics for traced service |
| **serviceMap** | Show service dependencies | Traces → Visual | Visualize architecture |
| **nodeGraph** | Visualize trace flow | Traces → Visual | Understand call hierarchy |
| **lokiSearch** | Search logs from Tempo | Traces → Logs | Find logs for specific trace |

**Complete Correlation Matrix:**

```
Prometheus ←→ Tempo ←→ Loki
    ↑            ↑         ↑
Exemplars   tracesToLogs  derivedFields
(metrics→   (traces→      (logs→
 traces)     logs)         traces)
```

**⚠️ Important: Enable Tempo Metrics Generator**

For Service Graphs to work, update `configs/tempo.yml` and `docker-compose.yml`:

**Add to `tempo.yml`:**
```yaml
metrics_generator:
  registry:
    external_labels:
      source: tempo
  storage:
    path: /var/tempo/generator/wal
    remote_write:
      - url: http://prometheus:9090/api/v1/write
        send_exemplars: true
  processor:
    service_graphs:
      dimensions:
        - resource.service.name
```

**Update Prometheus in `docker-compose.yml`:**
```yaml
command:
  - '--config.file=/etc/prometheus/prometheus.yml'
  - '--storage.tsdb.path=/prometheus'
  - '--enable-feature=remote-write-receiver'
  - '--enable-feature=exemplar-storage'
```

**Why?** Without this, Grafana shows "empty ring" error when trying to display Service Graphs. The metrics generator analyzes traces and creates service dependency metrics automatically.

**Restart after changes:**
```bash
docker-compose restart tempo prometheus
```

---

#### Task 6.3: Create Metrics Dashboard

**What We're Building:**
A comprehensive metrics dashboard showing:
- **Counters**: Total orders, requests, payments
- **Gauges**: Current inventory levels
- **Histograms**: Request latency percentiles
- **Rates**: Orders per second, error rates

**Dashboard Structure:**

```
┌─────────────────────────────────────────────────────────┐
│  Orders Dashboard                           [Time Range] │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  📊 Orders Total    📈 Orders/sec    ✅ Success Rate     │
│     (Counter)         (Rate)           (%)               │
│                                                           │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  📉 Request Latency (Histogram)                          │
│     p50, p95, p99 percentiles                            │
│                                                           │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  📦 Inventory Levels (Gauge)                             │
│     Current stock per product                            │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

**Panel Examples:**

**1. Counter Panel - Total Orders:**
```
Panel Type: Stat
Query: sum(orders_total)
Title: "Total Orders"
Description: "Cumulative count of all orders since startup"
```

**2. Rate Panel - Orders per Second:**
```
Panel Type: Time series
Query: rate(orders_total[5m])
Title: "Orders/sec (5min avg)"
Description: "How many NEW orders per second"
Legend: {{status}}
```

**3. Increase Panel - New Orders in Time Window:**
```
Panel Type: Stat
Query: increase(orders_total{status="completed"}[5m])
Title: "New Orders (Last 5m)"
Description: "Count of new completed orders in last 5 minutes"
```

**4. Gauge Panel - Inventory Stock:**
```
Panel Type: Bar gauge
Query: inventory_stock_level
Title: "Current Stock Levels"
Legend: {{product}}
Orientation: Horizontal
```

**5. Histogram Panel - Request Latency:**
```
Panel Type: Time series
Queries:
  - histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[5m]))
  - histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
  - histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))
Title: "Request Latency Percentiles"
Legend: p50, p95, p99
```

**6. Success Rate Panel:**
```
Panel Type: Gauge
Query: 
  sum(rate(orders_total{status="completed"}[5m])) 
  / 
  sum(rate(orders_total[5m])) * 100
Title: "Order Success Rate"
Unit: Percent (0-100)
Thresholds: Red <80%, Yellow 80-95%, Green >95%
```

**Complete PromQL Query Examples:**

```promql
# Counter Queries
# ═══════════════

# Total orders (cumulative)
orders_total

# Orders by status
orders_total{status="completed"}
orders_total{status="failed"}

# Total payments by status
payments_total{status="success"}
payments_total{status="declined"}


# Rate Queries (for Counters)
# ════════════════════════════

# Orders per second (5min average)
rate(orders_total[5m])

# New orders in last 5 minutes
increase(orders_total[5m])

# Error rate
rate(orders_total{status="failed"}[5m])

# Requests per second by endpoint
sum(rate(http_requests_total[5m])) by (endpoint)


# Gauge Queries
# ═════════════

# Current stock levels
inventory_stock_level

# Stock for specific product
inventory_stock_level{product="laptop"}

# Products with low stock (<5)
inventory_stock_level < 5


# Histogram Queries
# ═════════════════

# Average request duration
rate(http_request_duration_seconds_sum[5m]) 
/ 
rate(http_request_duration_seconds_count[5m])

# 50th percentile (median)
histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[5m]))

# 95th percentile
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# 99th percentile (slowest 1%)
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))


# Advanced Queries
# ════════════════

# Success rate percentage
sum(rate(orders_total{status="completed"}[5m])) 
/ 
sum(rate(orders_total[5m])) * 100

# Error percentage
sum(rate(http_requests_total{status_code=~"5.."}[5m])) 
/ 
sum(rate(http_requests_total[5m])) * 100

# Total revenue (order amounts)
sum(rate(order_amount_dollars_sum[5m]))

# Average order value
rate(order_amount_dollars_sum[5m]) 
/ 
rate(order_amount_dollars_count[5m])

# Requests by service
sum(rate(http_requests_total[5m])) by (service)
```

---

#### Task 6.4: Create Traces Dashboard (Explore View)

**What We're Building:**
A trace exploration interface to:
- Search for traces
- View trace details
- See service dependencies
- Analyze span durations
- Find slow requests

**Tempo Query Patterns:**

**1. Search All Traces:**
- Open Grafana → Explore → Select "Tempo"
- Query: Leave empty for recent traces
- Time range: Last 15 minutes

**2. Search by Service:**
```
service.name="api-service"
```

**3. Search by Duration (slow traces):**
```
duration > 100ms
```

**4. Search by Status (errors):**
```
status=error
```

**5. Search by TraceID (specific trace):**
```
<paste-trace-id-here>
```

**Trace View Features:**

```
┌─────────────────────────────────────────────────────┐
│  Trace: be595e5831cf9f3542ce0c893a31c3d7           │
│  Duration: 250ms                                     │
├─────────────────────────────────────────────────────┤
│                                                      │
│  api-service     POST /orders           [200ms]     │
│    ├─ validate_order                    [10ms]      │
│    ├─ inventory-service /check          [50ms]      │
│    │   └─ check_stock                   [45ms]      │
│    ├─ payment-service /process          [80ms]      │
│    │   └─ process_transaction           [75ms]      │
│    └─ save_order_to_db                  [30ms]      │
│                                                      │
│  [View Logs] [Service Map] [Node Graph]             │
└─────────────────────────────────────────────────────┘
```

**Service Map:**
- Visual diagram of how services call each other
- Shows request rates between services
- Highlights slow or failing connections

---

#### Task 6.5: Create Logs Dashboard (Explore View)

**What We're Building:**
A log exploration interface to:
- Search structured logs
- Filter by service, level, trace
- View log volume over time
- Find error logs

**LogQL Query Patterns:**

**1. All Logs from a Service:**
```logql
{service="api-service"}
```

**2. Error Logs Only:**
```logql
{level="error"}
```

**3. Logs for Specific Trace:**
```logql
{trace_id="be595e5831cf9f3542ce0c893a31c3d7"}
```

**4. Logs Containing Text:**
```logql
{service="payment-service"} |= "declined"
```

**5. JSON Field Extraction:**
```logql
{service="api-service"} 
| json 
| order_id="97afcf25-83f3-4a80-913b-16f2310dab0c"
```

**6. Log Volume Over Time:**
```logql
sum(rate({service=~".*"}[5m])) by (service)
```

**7. Error Count by Service:**
```logql
sum(count_over_time({level="error"}[5m])) by (service)
```

**Logs Panel Layout:**

```
┌─────────────────────────────────────────────────────┐
│  🔍 Query: {service="api-service"}                  │
├─────────────────────────────────────────────────────┤
│  📊 Log Volume (last 15m)                           │
│     [Graph showing logs per minute]                 │
├─────────────────────────────────────────────────────┤
│  📝 Log Lines:                                      │
│                                                      │
│  ⏱️ 10:23:42  ℹ️ Order created                       │
│     service: api-service                            │
│     trace_id: be595e...                             │
│     order_id: 97afcf...                             │
│     [View Trace]                                    │
│                                                      │
│  ⏱️ 10:23:42  ✅ Payment approved                    │
│     service: payment-service                        │
│     trace_id: be595e...                             │
│     [View Trace]                                    │
│                                                      │
└─────────────────────────────────────────────────────┘
```

---

#### Task 6.6: Enable Complete Observability Drilldowns

**The Power of Correlation:**

Grafana connects all three pillars via **TraceID**!

**Flow 1: Metrics → Traces → Logs**

```
1. See spike in Prometheus metric
   orders_total{status="failed"} increased!
   
2. Click metric → Filter by time
   → Open Tempo with that time range
   
3. Search traces with status=error
   → Find failing traces
   
4. Click on trace → See span details
   → Identify slow service
   
5. Click "Logs for this trace"
   → Loki opens with trace_id filter
   
6. See exact error message in logs!
```

**Flow 2: Logs → Traces**

```
1. See error log in Loki
   {level="error"} search
   
2. Notice trace_id field in log
   trace_id: "be595e..."
   
3. Click derived field link
   → Opens Tempo with that TraceID
   
4. See full request flow
   → Understand what happened before error
```

**Flow 3: Traces → Logs**

```
1. Viewing trace in Tempo
   
2. Click "Logs for this span"
   → Loki opens with trace_id filter
   
3. See logs from all services
   for that specific request
```

**Configuration for Drilldowns:**

**Already configured in datasources.yml (from Task 6.2):**

```yaml
# Prometheus → Tempo (metrics to traces via exemplars)
exemplarTraceIdDestinations:
  - datasourceUid: tempo
    name: trace_id

# Tempo → Loki (traces to logs)
tracesToLogs:
  datasourceUid: loki
  tags: ["trace_id", "traceId"]
  mappedTags:
    - key: "trace_id"
      value: "trace_id"
  mapTagNamesEnabled: true
  spanStartTimeShift: "-1h"
  spanEndTimeShift: "1h"
  filterByTraceID: true
  filterBySpanID: false

# Loki → Tempo (logs to traces via derived fields)
derivedFields:
  - datasourceUid: tempo
    matcherRegex: '"trace_id":"([0-9a-fA-F]{32})"'
    name: TraceID
    url: "$${__value.raw}"
    urlDisplayLabel: "View Trace"
```

**How Each Correlation Works:**

1. **Metrics → Traces (Exemplars)**:
   - Prometheus stores exemplar with trace_id
   - Grafana queries exemplars API
   - Shows dots on time series
   - Click dot → Opens trace in Tempo

2. **Traces → Logs**:
   - Tempo extracts trace_id from span
   - Builds Loki query: `{} | json | trace_id="abc123"`
   - Time range: ±1 hour around span
   - Click "Logs for this span" → Opens Loki

3. **Logs → Traces**:
   - Regex extracts 32-char hex trace_id from logs
   - Creates clickable link
   - Click link → Opens trace in Tempo

**Flow 4: Metrics → Traces (via Exemplars) ✨ NEW!**

```
1. See spike in metric graph
   rate(http_requests_total[1m])
   
2. Notice diamond/dot markers on graph (exemplars)
   
3. Hover over dot
   → See trace_id, span_id, timestamp
   
4. Click dot
   → Jump DIRECTLY to that specific trace in Tempo!
   
5. No time range guessing
   → Instant root cause analysis
```

**Enabling Exemplars in Grafana:**

**Prerequisites** (from Task 3.6):
- ✅ Services record metrics with span context
- ✅ OTel Collector forwards with exemplars
- ✅ Prometheus has exemplar storage enabled
- ✅ Grafana datasource configured with exemplarTraceIdDestinations

**How to View Exemplars:**

**Method 1: Explore View**
```
1. Go to Explore
2. Select: Prometheus datasource
3. Query: rate(http_requests_total[1m])
4. Visualization: Graph (time series)
5. Click "Options" button
6. Toggle ON: "Show exemplars"
7. Look for diamond/dot markers on the graph
8. Hover → See trace info
9. Click → Jump to trace!
```

**Method 2: Dashboard Panel**
```
1. Create/Edit a dashboard
2. Add Time series panel
3. Query: increase(orders_total[5m])
4. Panel settings → Standard options
5. Enable: "Exemplars"
6. Save panel
7. Dots appear on metric spikes
8. Click to drill down
```

**Best Practices for Exemplars:**

| What | Why |
|------|-----|
| Use Time series visualization | Other types don't show exemplars |
| Use rate() or increase() queries | Better for seeing trends + exemplars |
| Enable "Show exemplars" toggle | Not on by default |
| Generate traffic first | Need actual requests with traces |
| Use counter/histogram metrics | Gauges don't have exemplars |

**Troubleshooting Exemplars:**

**Problem**: No dots showing on graph

**Solutions**:
1. **Check metrics have span context**:
   ```bash
   curl 'http://localhost:9090/api/v1/query_exemplars?query=http_requests_total' | jq .
   ```
   Should show trace_id and span_id

2. **Verify Prometheus flag**:
   ```bash
   docker inspect observability-prometheus --format='{{.Args}}'
   ```
   Should include: `--enable-feature=exemplar-storage`

3. **Check Grafana datasource config**:
   - Settings → Data Sources → Prometheus
   - Look for "Exemplars" section
   - Should have: datasourceUid: tempo, name: trace_id

4. **Ensure traffic exists**:
   ```bash
   # Generate some orders
   for i in {1..5}; do
     curl -X POST http://localhost:8080/orders \
       -H 'Content-Type: application/json' \
       -d '{"product":"laptop","quantity":1,"amount":999.99}'
   done
   ```

5. **Wait for metric push**:
   - Metrics pushed every 10 seconds
   - Wait 15 seconds after generating traffic

**Example Queries That Show Exemplars Well:**

```promql
# HTTP request rate by endpoint
rate(http_requests_total[1m])

# New orders in last 5 minutes
increase(orders_total[5m])

# Payment success vs failure rates
sum(rate(payments_total[1m])) by (status)

# Request latency histogram
histogram_quantile(0.95, rate(http_request_duration_milliseconds_bucket[5m]))
```

**Exemplar Workflow - Full Demo:**

```
Step 1: Create dashboard panel
- Query: rate(orders_total{status="failed"}[5m])
- Type: Time series
- Enable exemplars

Step 2: Generate mixed traffic
# Successful orders
for i in {1..10}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done

# Failed orders (insufficient inventory)
for i in {1..3}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"rare-item","quantity":100,"amount":5000}'
  sleep 1
done

Step 3: View in Grafana
- See spike in failed orders
- Click exemplar dot
- Jump to failed order trace
- See "insufficient inventory" error
- Click "Logs for this span"
- See detailed error message

Time saved: Debug in 30 seconds instead of 30 minutes!
```

**Correlation Summary:**

| From | To | How | Use Case |
|------|----|----|----------|
| **Metrics** | Traces | Exemplar dots | Find trace causing metric spike |
| **Metrics** | Traces | Time range filter | Search traces in time window |
| **Traces** | Logs | "Logs for span" button | See logs for specific request |
| **Logs** | Traces | Derived field (trace_id) | Find trace from log entry |
| **Traces** | Metrics | Service graph | See service dependencies |

**The Complete Drilldown Experience:**

```
🚨 ALERT: Error rate spiked to 25%!

Without Exemplars:
1. See alert
2. Go to logs, search errors
3. Find trace_id in log
4. Search trace by ID
5. Analyze trace
Total time: 5-10 minutes ⏱️

With Exemplars:
1. See alert
2. Click exemplar dot on graph
3. Instantly in failed trace
4. See root cause
Total time: 30 seconds ⚡
```

---

#### Task 6.7: Grafana Walkthrough Guide

**Step-by-Step: Your First Observability Session**

**Setup:**
```bash
# Ensure all services are running
docker-compose ps

# Create some test orders
for i in {1..20}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done
```

**Part 1: Exploring Metrics**

1. **Access Grafana:**
   - Open: http://localhost:3000
   - Should see Grafana home (no login needed)

2. **Go to Explore:**
   - Click "Explore" (compass icon) in left sidebar
   - Select "Prometheus" as data source

3. **Query Total Orders:**
   ```promql
   orders_total
   ```
   - See cumulative orders by status
   - Notice it only goes up!

4. **Query Orders Per Second:**
   ```promql
   rate(orders_total[5m])
   ```
   - See rate of new orders
   - This shows "requests per second"
   - Use for understanding current load

5. **Query New Orders in Window:**
   ```promql
   increase(orders_total{status="completed"}[1m])
   ```
   - See how many NEW orders in last minute
   - Changes with time (not cumulative)
   - Better for "what just happened?"

6. **Query Latency Percentiles:**
   ```promql
   histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
   ```
   - See 95th percentile latency
   - "95% of requests are faster than this"

7. **Query Inventory Levels:**
   ```promql
   inventory_stock_level
   ```
   - See current stock (gauge)
   - Goes up and down

**Part 2: Exploring Traces**

1. **Switch to Tempo:**
   - In Explore, select "Tempo" as data source

2. **View Recent Traces:**
   - Leave query empty
   - Set time range: Last 15 minutes
   - Click "Run query"
   - See list of recent traces

3. **Open a Trace:**
   - Click on any trace
   - See timeline of spans
   - Notice hierarchy (parent → child)

4. **Analyze Span Details:**
   - Click on individual spans
   - See attributes (order_id, product, etc.)
   - See events (payment_declined, etc.)
   - Check duration

5. **View Service Map:**
   - Click "Service Graph" tab
   - See visual connections
   - api → inventory, api → payment

6. **Jump to Logs:**
   - Click "Logs for this trace" button
   - Grafana switches to Loki
   - Shows logs for that trace_id
   - See logs from all services!

**Part 3: Exploring Logs**

1. **Switch to Loki:**
   - In Explore, select "Loki" as data source

2. **Query All API Logs:**
   ```logql
   {service="api-service"}
   ```
   - See stream of JSON logs
   - Expand entries to see fields

3. **Filter by Level:**
   ```logql
   {level="error"}
   ```
   - See only error logs
   - Across all services

4. **Search for Text:**
   ```logql
   {service="payment-service"} |= "declined"
   ```
   - Find specific log messages

5. **Extract JSON Fields:**
   ```logql
   {service="api-service"} | json | order_id != ""
   ```
   - Parse JSON
   - Filter by fields

6. **View Log Volume:**
   - Switch to "Logs volume" visualization
   - See histogram of log rates
   - Useful for finding outages

7. **Click on TraceID:**
   - In log details, find trace_id field
   - Click derived field link
   - Jumps to Tempo with that trace!

**Part 4: Correlation Workflow**

**Scenario: Debugging High Error Rate**

1. **Metrics - Notice Problem:**
   - Prometheus query: `rate(orders_total{status="failed"}[5m])`
   - See spike at 10:30 AM

2. **Traces - Find Cause:**
   - Switch to Tempo
   - Set time range: 10:25-10:35 AM
   - Query: `status=error`
   - Find traces with errors
   - Open trace → See payment service is slow

3. **Logs - Get Details:**
   - Click "Logs for this trace"
   - See error message: "Payment gateway timeout"
   - Now you know the root cause!

4. **Fix and Verify:**
   - Fix the payment service
   - Create test order
   - Check metrics: error rate drops
   - Check traces: latency improved
   - Check logs: no more errors

---

#### Task 6.8: Create Custom Dashboards

**Create Your First Dashboard:**

1. **New Dashboard:**
   - Click "+" → Dashboard
   - Click "Add visualization"

2. **Add Orders Panel:**
   - Select Prometheus
   - Query: `rate(orders_total[5m])`
   - Panel type: Time series
   - Title: "Orders per Second"
   - Legend: {{status}}
   - Save

3. **Add Latency Panel:**
   - Add new panel
   - Query: `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`
   - Title: "P95 Latency"
   - Unit: seconds (s)
   - Save

4. **Add Inventory Panel:**
   - Add new panel
   - Query: `inventory_stock_level`
   - Panel type: Bar gauge
   - Title: "Stock Levels"
   - Orientation: Horizontal
   - Save dashboard

**Dashboard Variables:**

Add dynamic filters:

1. **Add Variable:**
   - Dashboard settings → Variables → New
   - Name: `service`
   - Type: Query
   - Data source: Prometheus
   - Query: `label_values(http_requests_total, service)`
   - Save

2. **Use Variable in Queries:**
   ```promql
   rate(http_requests_total{service="$service"}[5m])
   ```
   - Now you have a dropdown to filter by service!

---

#### Task 6.9: Test Complete Observability Stack

**Comprehensive Test Scenario:**

```bash
# 1. Generate mixed traffic
for i in {1..50}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 0.5
done
```

**In Grafana:**

**Test 1: Metrics**
- Query orders_total → See counter increase
- Query rate(orders_total[1m]) → See rate
- Query increase(orders_total[1m]) → See new orders

**Test 2: Traces**
- Switch to Tempo
- See 50 traces
- Open slowest trace
- Analyze spans

**Test 3: Logs**
- Switch to Loki
- Query {service="api-service"}
- See 50 "Order created" logs
- Each with unique trace_id

**Test 4: Correlation**
- In logs, copy a trace_id
- Click derived field → Jumps to trace
- In trace, click "Logs" → Back to logs
- In trace, see order_id
- In logs, search for that order_id
- Full story!

---

### Deliverable

By end of Phase 6, you'll have:
- ✅ Grafana running with all data sources
- ✅ Prometheus, Loki, Tempo all connected
- ✅ Ability to query metrics, traces, logs
- ✅ Drilldowns working (metrics ↔ traces ↔ logs)
- ✅ **Exemplars enabled** (click metrics → jump to traces) ⭐
- ✅ Custom dashboards for your services
- ✅ Complete observability workflow with instant root cause analysis
- ✅ Power to debug any issue in seconds!

**What You Can Do Now:**
```
See high error rate in metrics
    ↓
Find failing traces
    ↓
View error logs
    ↓
Understand root cause
    ↓
Fix and verify!
```

**Next Phase:** Apply to your workflow engine with confidence!

---

### Quick Reference - Phase 6 Concepts

| Concept | What It Is | Example |
|---------|-----------|---------|
| **Grafana** | Visualization platform | Dashboard with graphs |
| **Data Source** | Where data comes from | Prometheus, Loki, Tempo |
| **Dashboard** | Collection of panels | Orders dashboard |
| **Panel** | Single visualization | Graph, table, gauge |
| **PromQL** | Prometheus query language | `rate(orders_total[5m])` |
| **LogQL** | Loki query language | `{service="api"}` |
| **TraceID** | Unique trace identifier | Links metrics/logs/traces |
| **Exemplar** | Example metric point with trace link | Clickable dot on graph → trace |
| **Drilldown** | Jump between views | Click metric → see trace |
| **Derived Field** | Extracted clickable link | TraceID in logs |
| **Service Map** | Visual service dependencies | Diagram of API → services |

---

### Architecture Diagram - Complete Stack

```
┌──────────────────────────────────────────────────────────┐
│                Your Services (Docker)                     │
│   API :8080  │  Inventory :8081  │  Payment :8082        │
│      ↓              ↓                    ↓                │
│   Metrics        Metrics              Metrics             │
│   Traces         Traces               Traces              │
│   Logs           Logs                 Logs                │
└──────┬──────────────┬────────────────────┬───────────────┘
       │              │                    │
       ↓              ↓                    ↓
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│ Prometheus  │  │    Tempo    │  │    Loki     │
│   :9090     │  │   :3200     │  │   :3100     │
│  (Metrics)  │  │  (Traces)   │  │   (Logs)    │
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       └────────────────┼────────────────┘
                        ↓
                ┌───────────────┐
                │   Grafana     │ :3000
                │               │
                │  Dashboards   │
                │  Explore      │
                │  Drilldowns   │
                └───────────────┘
                        ↑
                   You (Browser)
                   
Click Flow:
  Metric Graph → Filter Time → Tempo Traces
  Trace View → "Logs" Button → Loki Logs  
  Log Entry → TraceID Link → Tempo Trace
```

---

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

