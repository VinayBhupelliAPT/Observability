# Observability Stack - Complete Monitoring & Tracing System

A production-ready observability stack demonstrating the complete integration of **metrics**, **traces**, and **logs** using **OpenTelemetry Auto-Instrumentation**, Prometheus, Tempo, Loki, and Grafana.

## 🎉 **NEW: Auto-Instrumentation via eBPF**

This project now uses **OpenTelemetry Auto-Instrumentation** to provide **zero-code observability**! 

✅ **No OpenTelemetry imports in code**  
✅ **Automatic trace propagation**  
✅ **Automatic HTTP & database instrumentation**  
✅ **Simpler codebase**

**📖 Learn more:** [AUTO_INSTRUMENTATION.md](AUTO_INSTRUMENTATION.md)

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.23+ (if running locally)
- 8GB RAM recommended
- Ports available: 3000, 8080, 8081, 8082, 9090, 3100, 3200, 4317

### Start the Stack (Recommended)

```bash
# Build and start all services
docker-compose up --build

# Or run in background
docker-compose up --build -d

# View logs
docker-compose logs -f

# Stop everything
docker-compose down

# Stop and remove volumes (clean slate)
docker-compose down -v
```

### Access the Services

| Service | URL | Description |
|---------|-----|-------------|
| **Grafana** | http://localhost:3000 | Visualization & Dashboards |
| **Prometheus** | http://localhost:9090 | Metrics Database |
| **API Service** | http://localhost:8080 | Order Management API |
| **Inventory Service** | http://localhost:8081 | Inventory Management |
| **Payment Service** | http://localhost:8082 | Payment Processing |
| **Tempo** | http://localhost:3200 | Distributed Tracing |
| **Loki** | http://localhost:3100 | Log Aggregation |

### Create Your First Order

```bash
curl -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{"product":"laptop","quantity":2,"amount":1999.98}'
```

### View in Grafana

1. Open http://localhost:3000 (auto-login enabled)
2. Go to **Explore**
3. Select **Prometheus** → Query: `http_requests_total`
4. Enable **"Show exemplars"** → See clickable dots
5. Run Query
6. Click dot → Jump to trace in Tempo
7. Go to **Drilldown** → **Logs** → **api-service** → **Show logs** → Click log → **Trace ID** → **Tempo link**

**🎉 You just navigated from metrics → traces → logs in seconds!**

---

## 📋 Table of Contents

- [Architecture](#architecture)
- [Services Overview](#services-overview)
- [API Endpoints](#api-endpoints)
- [Observability Features](#observability-features)
- [Data Flow](#data-flow)
- [Exemplars & Correlation](#exemplars--correlation)
- [Testing Scenarios](#testing-scenarios)
- [Grafana Dashboards](#grafana-dashboards)
- [Troubleshooting](#troubleshooting)
- [Project Structure](#project-structure)
- [Configuration Files](#configuration-files)
- [Learning Path](#learning-path)

---

## 🏗 Architecture

### System Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                           Grafana                                 │
│              (Unified Visualization & Correlation)                │
│  Metrics (Prometheus) ←→ Traces (Tempo) ←→ Logs (Loki)          │
└──────────────────────────────────────────────────────────────────┘
                               ↑
                    ┌──────────┴───────────┐
                    │  OTel Collector      │
                    │  (Telemetry Hub)     │
                    └──────────┬───────────┘
                               ↑
                    ┌──────────┴───────────┐
                    │   OpenTelemetry      │
                    │   (Instrumented)     │
                    └──────────┬───────────┘
                               ↑
        ┌──────────────────────┼──────────────────────┐
        │                      │                       │
   ┌────▼────┐          ┌──────▼──────┐        ┌──────▼──────┐
   │   API   │─────────→│  Inventory  │        │   Payment   │
   │ Service │          │   Service   │        │   Service   │
   │  :8080  │←─────────│    :8081    │        │    :8082    │
   └─────────┘          └─────────────┘        └─────────────┘
        │
        ↓
   ┌─────────┐
   │PostgreSQL│
   │   DB    │
   └─────────┘
```

### Telemetry Flow

```
Services → OTLP (gRPC) → OTel Collector → {
    Metrics  → Prometheus (Remote Write with Exemplars)
    Traces   → Tempo (OTLP)
    Logs     → Stdout → Promtail → Loki
}
```

### Correlation Flow

```
Prometheus ←──exemplars──→ Tempo ←──tracesToLogs──→ Loki
    ↑                         ↑                         ↓
    │                         │                    derivedFields
    └─────────────────────────┴─────────────────────────┘
              (Complete 3-pillar correlation)
```

---

## 🔧 Services Overview

### 1. API Service (Port 8080)
**Main entry point** for the order processing system.

**Responsibilities:**
- Receives order requests via HTTP
- Validates order data
- Calls inventory service to check stock
- Calls payment service to process payment
- Stores orders in PostgreSQL
- Emits metrics, traces, and structured logs

### 2. Inventory Service (Port 8081)
**Manages product inventory** (in-memory for demo).

**Responsibilities:**
- Checks product availability
- Reserves inventory for orders
- Reports stock levels via metrics
- Simulates stock management

**Initial Stock:**
- laptop: 10
- mouse: 50
- keyboard: 30
- monitor: 15
- headphones: 25

**⚠️ Known Bug - Stock Never Decrements:**
For testing purposes, note that the current implementation has a critical bug where stock is never actually decremented after successful orders. The API service only checks inventory but never calls the reserve endpoint, so stock levels remain unchanged regardless of successful orders. This means:
- All inventory checks will pass (stock always appears available)
- Orders are marked as "completed" but no actual stock is reserved
- Perfect for testing observability features without running out of stock
- Stock levels will always remain at initial values

### 3. Payment Service (Port 8082)
**Processes payments** (simulated with 90% success rate).

**Responsibilities:**
- Validates payment requests
- Simulates payment processing (50-200ms delay)
- Returns success/failure randomly (90% success)
- Tracks payment metrics

### 4. PostgreSQL Database
**Persistent storage** for orders.

**Schema:**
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

---

## 🌐 API Endpoints

### API Service (http://localhost:8080)

#### Create Order
```bash
POST /orders
Content-Type: application/json

{
  "product": "laptop",
  "quantity": 1,
  "amount": 999.99
}

Response: 201 Created
{
  "id": "uuid-here",
  "product": "laptop",
  "quantity": 1,
  "amount": 999.99,
  "status": "completed"
}
```

#### List Orders
```bash
GET /orders

Response: 200 OK
[
  {
    "id": "uuid-1",
    "product": "laptop",
    "quantity": 1,
    "amount": 999.99,
    "status": "completed"
  }
]
```

#### Get Order by ID
```bash
GET /orders/{id}

Response: 200 OK
{
  "id": "uuid-here",
  "product": "laptop",
  "quantity": 1,
  "amount": 999.99,
  "status": "completed"
}
```

#### Health Check
```bash
GET /health

Response: 200 OK
```

### Inventory Service (http://localhost:8081)

#### Check Inventory
```bash
POST /inventory/check
Content-Type: application/json

{
  "product": "laptop",
  "quantity": 1
}

Response: 200 OK
{
  "available": true,
  "message": "Stock available"
}
```

#### Reserve Inventory
```bash
POST /inventory/reserve
Content-Type: application/json

{
  "product": "laptop",
  "quantity": 1
}

Response: 200 OK
{
  "available": true,
  "message": "Inventory reserved"
}
```

#### Health Check
```bash
GET /health
```

### Payment Service (http://localhost:8082)

#### Process Payment
```bash
POST /payment/process
Content-Type: application/json

{
  "order_id": "uuid-here",
  "amount": 999.99
}

Response: 200 OK
{
  "success": true,
  "message": "Payment processed successfully",
  "transaction_id": "txn-uuid-here"
}
```

#### Health Check
```bash
GET /health
```

---

## 📊 Observability Features

### 1. Metrics (Prometheus)

**Custom Metrics:**
- `http_requests_total` - Total HTTP requests with exemplars
- `orders_total{status}` - Orders by status (completed/failed)
- `inventory_checks_total{result}` - Inventory checks
- `inventory_stock_level{product}` - Current stock levels (gauge)
- `payments_total{status}` - Payments by status
- `http_request_duration_milliseconds` - Request latency
- `order_amount_dollars` - Order value distribution
- `db_query_duration_seconds` - Database query performance

**Access Prometheus:** http://localhost:9090

**Example Queries:**
```promql
# Request rate
rate(http_requests_total[1m])

# New orders in last 5 minutes
increase(orders_total[5m])

# 95th percentile latency
histogram_quantile(0.95, rate(http_request_duration_milliseconds_bucket[5m]))

# Current stock levels
inventory_stock_level
```

### 2. Distributed Tracing (Tempo)

**Features:**
- End-to-end request tracing across services
- Automatic HTTP instrumentation
- Manual business logic spans
- Trace context propagation via HTTP headers
- W3C Trace Context standard

**Trace Flow:**
```
API Service (create_order)
  ├─ validate_order
  ├─ check_inventory_service → Inventory Service (check_stock)
  ├─ process_payment_service → Payment Service (process_transaction)
  └─ save_order_to_db
```

**Access Tempo:** http://localhost:3200/api/search
- Tempo’s search API by default searches a recent time window

**Search traces in Grafana:**
- Go to Explore → Tempo
- Search by TraceID or service name

### 3. Structured Logging (Loki)

**Log Format:** JSON with trace correlation
```json
{
  "level": "info",
  "timestamp": "2024-01-10T10:30:45Z",
  "trace_id": "abc123...",
  "span_id": "def456...",
  "service": "api-service",
  "message": "Order created",
  "order_id": "uuid",
  "product": "laptop"
}
```

**Log Levels:**
- `DEBUG` - Detailed diagnostic info
- `INFO` - General informational messages
- `WARN` - Warning messages (e.g., insufficient inventory)
- `ERROR` - Error conditions

**Access Loki:** http://localhost:3100
- If visiting http://localhost:3100 in your browser gives 404 page not found, it’s not necessarily an error — it just means Loki’s root path (/) doesn’t serve an HTML page or default route.

**Example LogQL Queries:**
```logql
# All API logs
{service="api"}

# Error logs across all services
{} | json | level="error"

# Logs for specific trace
{} | json | trace_id="abc123..."

# Orders with specific product
{service="api"} | json | product="laptop"
```

---

## 🔗 Exemplars & Correlation

### What are Exemplars?

Exemplars link **metric spikes to specific traces**, enabling instant root cause analysis.

**Example Flow:**
```
1. See error rate spike in Prometheus graph
   ↓
2. Click exemplar dot on the spike
   ↓
3. Jump directly to the failing trace in Tempo
   ↓
4. Click "Logs for this span"
   ↓
5. See exact error in Loki logs
   ↓
6. Root cause found in < 1 minute!
```

### View Exemplars in Grafana

1. Go to **Explore** → Select **Prometheus**
2. Query: `http_requests_total`
3. Run Query
4. Enable **"Show exemplars"** toggle
5. Generate traffic (see test scenarios below)
6. Look for **diamond/dot markers** on graph
7. Click dot → Jump to trace!

### Verify Exemplars API

```bash
# Check if exemplars are being stored
curl 'http://localhost:9090/api/v1/query_exemplars?query=http_requests_total' | jq .
```

**Expected Response:**
```json
{
  "status": "success",
  "data": [{
    "seriesLabels": {
      "endpoint": "/orders",
      "method": "POST"
    },
    "exemplars": [{
      "labels": {
        "span_id": "916acc6c1e4488cf",
        "trace_id": "2acbbdc1f09e5058c66da9446b6ee24f"
      },
      "value": "1",
      "timestamp": 1760092582.374
    }]
  }]
}
```

### Complete Correlation Matrix

| From | To | How | Click Action |
|------|----|----|--------------|
| **Metrics** | **Traces** | Exemplar dots | Click dot on graph → Jump to trace |
| **Traces** | **Logs** | "Logs for span" | Click button → See trace logs |
| **Logs** | **Traces** | Derived field | Click trace_id → Open trace |
| **Traces** | **Metrics** | Service graph | View metrics for service |

---

## 🧪 Testing Scenarios

### Scenario 1: Basic Order Flow

```bash
# Single successful order
curl -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{"product":"laptop","quantity":1,"amount":999.99}'
```

**What to observe:**
- Trace shows: API → Inventory → Payment → Database
- Metrics increment: `orders_total{status="completed"}`
- Logs show: Order created, inventory check, payment success

### Scenario 2: Insufficient Inventory

```bash
# Try to order more than available
curl -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{"product":"laptop","quantity":100,"amount":99999}'
```

**What to observe:**
- Trace shows early termination at inventory check
- Metrics: `orders_total{status="failed"}`
- Logs: "Insufficient inventory" warning
- Payment service not called (trace stops before payment)

### Scenario 3: Payment Failure (Random ~10%)

```bash
# Run multiple times to hit payment failure
for i in {1..10}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done
```

**What to observe:**
- ~1-2 orders fail at payment
- Trace shows payment service returning failure
- Metrics: `payments_total{status="declined"}`
- Logs: "Payment declined" warning

### Scenario 4: Generate Exemplar Dots (Best for Grafana)

```bash
# Batch with time gaps for better visualization
for i in {1..7}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 10  # 10 second gap creates visible spikes
done
```

**View in Grafana:**
1. Explore → Prometheus
2. Query: `rate(http_requests_total[1m])`
3. Enable exemplars
4. See clear dots on each spike
5. Click any dot → Jump to that specific request's trace

### Scenario 5: Load Testing

```bash
# Simulate traffic pattern
# Batch 1: 7 orders
for i in {1..7}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done

# Wait 2 minutes (simulate no requests)
sleep 120

# Batch 2: 5 orders
for i in {1..5}; do
  curl -X POST http://localhost:8080/orders \
    -H 'Content-Type: application/json' \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done
```

**What to observe:**
- Clear traffic patterns in metrics
- Gap in the middle (no requests)
- Latency distribution in histograms
- Service map shows all dependencies

---

## 📈 Grafana Dashboards

### Explore Metrics (http://localhost:3000/explore)

**Prometheus Datasource:**
```promql
# HTTP request rate by endpoint
sum(rate(http_requests_total[1m])) by (endpoint)

# Order success rate
sum(rate(orders_total{status="completed"}[5m])) 
/ 
sum(rate(orders_total[5m])) * 100

# 99th percentile latency
histogram_quantile(0.99, rate(http_request_duration_milliseconds_bucket[5m]))

# Current inventory levels
inventory_stock_level

# Payment success vs failures
sum(rate(payments_total[1m])) by (status)
```

### Explore Traces (Tempo)

1. Select **Tempo** datasource
2. Search options:
   - By **TraceID** (from logs or exemplars)
   - By **Service** (api-service, inventory-service, payment-service)
   - By **Duration** (e.g., > 100ms)
3. Click trace → See full span waterfall
4. Click **"Logs for this span"** → Jump to Loki

### Explore Logs (Loki)

**LogQL Queries:**
```logql
# All logs from API service
{service="api"}

# Error logs only
{} | json | level="error"

# Specific trace logs
{} | json | trace_id="your-trace-id-here"

# Orders for laptop
{service="api"} | json | product="laptop"

# Payment declined events
{service="payment"} |= "declined"
```

### Create Custom Dashboard

1. Go to **Dashboards** → **New Dashboard**
2. **Add Panel** → Select visualization
3. **Example Panels:**

**Panel 1: Orders Rate**
- Type: Time series
- Query: `rate(orders_total[1m])`
- Legend: `{{status}}`

**Panel 2: Success Rate Gauge**
- Type: Gauge
- Query: `sum(rate(orders_total{status="completed"}[5m])) / sum(rate(orders_total[5m])) * 100`
- Thresholds: Red <80%, Yellow 80-95%, Green >95%

**Panel 3: Inventory Levels**
- Type: Bar gauge
- Query: `inventory_stock_level`
- Legend: `{{product}}`

---

## 🔍 Troubleshooting

### Services Not Starting

**Check logs:**
```bash
docker-compose logs postgres
docker-compose logs api-service
docker-compose logs otel-collector
```

**Common issues:**
- Port conflicts → Change ports in docker-compose.yml
- PostgreSQL not ready → Wait 10 seconds, check health
- Build failures → Run `docker-compose build --no-cache`

### No Metrics Showing

**Verify Prometheus scraping:**
```bash
# Check if Prometheus can reach services
curl http://localhost:9090/api/v1/targets

# Check metrics are being pushed
docker-compose logs otel-collector | grep -i metric
```

**Check OTel Collector:**
```bash
# Should see metric exports
docker-compose logs otel-collector | grep "prometheusremotewrite"
```

### No Traces Appearing

**Verify trace pipeline:**
```bash
# Check Tempo is receiving traces
curl http://localhost:3200/api/search?limit=10

# Check OTel Collector trace export
docker-compose logs otel-collector | grep -i trace
```

### Exemplars Not Showing

**Checklist:**
1. ✅ Generate traffic (exemplars need actual requests)
2. ✅ Wait 15 seconds (metric push interval is 10s)
3. ✅ Use Time series visualization in Grafana
4. ✅ Enable "Show exemplars" toggle
5. ✅ Check exemplars API:
   ```bash
   curl 'http://localhost:9090/api/v1/query_exemplars?query=http_requests_total'
   ```

**Verify Prometheus flag:**
```bash
docker inspect observability-prometheus --format='{{.Args}}'
# Should include: --web.enable-remote-write-receiver --enable-feature=exemplar-storage
```

### Logs Not Appearing in Loki

**Check Promtail:**
```bash
# Verify Promtail is tailing logs
docker-compose logs promtail

# Check Loki ingestion
curl http://localhost:3100/ready
```

### Correlation Not Working

**Logs → Traces:**
- Ensure logs have `trace_id` field in JSON format
- Check regex in datasources.yml matches your log format

**Traces → Logs:**
- Verify trace_id is propagated through all services
- Check time range (±1 hour around span)

**Metrics → Traces (Exemplars):**
- Verify metrics recorded with span context
- Check Grafana datasource has `exemplarTraceIdDestinations` configured

---

## 📁 Project Structure

```
observability/
├── services/
│   ├── api/
│   │   ├── main.go                 # API service (order management)
│   │   └── Dockerfile
│   ├── inventory/
│   │   ├── main.go                 # Inventory service
│   │   └── Dockerfile
│   ├── payment/
│   │   ├── main.go                 # Payment service
│   │   └── Dockerfile
│   └── shared/
│       ├── db.go                   # Database connection
│       ├── models.go               # Shared data models
│       ├── logging/
│       │   └── logger.go           # Structured logging with trace context
│       └── telemetry/
│           ├── tracing.go          # OpenTelemetry tracing setup
│           └── metrics.go          # OpenTelemetry metrics setup (OTLP)
├── configs/
│   ├── grafana/
│   │   └── datasources.yml         # Grafana datasource config (correlations)
│   ├── prometheus.yml              # Prometheus config (remote write)
│   ├── tempo.yml                   # Tempo config
│   ├── loki.yml                    # Loki config
│   ├── promtail.yml                # Promtail config (log scraping)
│   └── otel-collector-config.yml   # OTel Collector (metrics + traces)
├── docker-compose.yml              # Complete stack definition
├── init.sql                        # PostgreSQL initialization
├── go.mod                          # Go dependencies
├── PLAN.md                         # Complete learning guide (9 phases)
├── EXEMPLARS_AND_CORRELATION.md   # Quick reference for correlations
└── README.md                       # This file
```

---

## ⚙️ Configuration Files

### Key Configuration Highlights

**OTel Collector** (`configs/otel-collector-config.yml`):
- Receives metrics & traces via OTLP (gRPC/HTTP)
- Forwards metrics to Prometheus via remote write (with exemplars)
- Forwards traces to Tempo
- Batches data for efficiency

**Prometheus** (`docker-compose.yml`):
```yaml
command:
  - '--web.enable-remote-write-receiver'    # Accept metrics via remote write
  - '--enable-feature=exemplar-storage'      # Store exemplars for correlation
  - '--storage.tsdb.retention.time=15d'      # Keep data for 15 days
```

**Grafana Datasources** (`configs/grafana/datasources.yml`):
- **Prometheus**: `exemplarTraceIdDestinations` for metrics → traces
- **Tempo**: `tracesToLogs` for traces → logs
- **Loki**: `derivedFields` for logs → traces

**Service Environment** (all services):
```yaml
environment:
  - OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317
  - OTEL_METRICS_EXEMPLAR_FILTER=with_sampled_trace
```

---

## 📚 Learning Path

This project follows a comprehensive 9-phase learning journey documented in **PLAN.md**:

1. **Phase 1**: Basic application setup (Go services + PostgreSQL)
2. **Phase 2**: OpenTelemetry tracing basics (stdout exporter)
3. **Phase 3**: Metrics with Prometheus (OTLP push + exemplars)
4. **Phase 4**: Distributed tracing with Tempo
5. **Phase 5**: Structured logging with Zap & Loki
6. **Phase 6**: Grafana visualization & complete correlation
7. **Phase 7**: Advanced metrics & summaries
8. **Phase 8**: Performance & best practices
9. **Phase 9**: Real-world scenarios

**Start here:** [PLAN.md](PLAN.md) for step-by-step guidance.

---

## 🎯 Key Takeaways

### What You'll Learn

1. **Complete Observability Stack**
   - Metrics, Traces, Logs (3 pillars)
   - OpenTelemetry instrumentation
   - Production-ready configuration

2. **Metric-Trace Correlation (Exemplars)**
   - Click metric spike → See exact trace
   - Debug in seconds instead of minutes
   - Root cause analysis workflow

3. **Distributed Tracing**
   - End-to-end request tracking
   - Cross-service trace propagation
   - W3C Trace Context standard

4. **Structured Logging**
   - JSON logging with trace context
   - Log aggregation with Loki
   - Correlation with traces

5. **Grafana Mastery**
   - Query metrics (PromQL)
   - Search traces (TraceID)
   - Filter logs (LogQL)
   - Navigate seamlessly between all three

### Architecture Decisions

**Why OTLP Push Instead of Prometheus Scrape?**
- The OTel Prometheus bridge exporter doesn't support exemplars
- OTLP → Collector → Remote Write preserves exemplars
- Enables metric-to-trace correlation (the killer feature)

**Why OpenTelemetry?**
- Vendor-neutral standard
- Single instrumentation for metrics + traces
- Future-proof (industry standard)
- Rich ecosystem

**Why This Stack?**
- **Prometheus**: Industry standard for metrics
- **Tempo**: Cost-effective trace storage (no indexing)
- **Loki**: Like Prometheus but for logs
- **Grafana**: Unified visualization platform
- **OTel Collector**: Vendor-agnostic telemetry pipeline

---

## 🔗 Useful Links

**Access Points:**
- Grafana: http://localhost:3000
- Prometheus: http://localhost:9090
- API Service: http://localhost:8080
- Tempo API: http://localhost:3200/api/search
- Loki API: http://localhost:3100

**Prometheus Queries:**
- Targets: http://localhost:9090/targets
- Metrics: http://localhost:9090/metrics
- Exemplars: http://localhost:9090/api/v1/query_exemplars?query=http_requests_total
- Graph: http://localhost:9090/graph?g0.expr=http_requests_total&g0.show_exemplars=1

**Grafana:**
- Explore: http://localhost:3000/explore
- Datasources: http://localhost:3000/connections/datasources
- Dashboards: http://localhost:3000/dashboards

---

## 🤝 Contributing

This is a learning project. Feel free to:
- Experiment with the code
- Add new services
- Create custom dashboards
- Implement additional metrics
- Try different tracing scenarios

---

## 📄 License

This project is created for educational purposes.

---

## 🙏 Acknowledgments

Built with:
- [OpenTelemetry](https://opentelemetry.io/)
- [Prometheus](https://prometheus.io/)
- [Grafana](https://grafana.com/)
- [Tempo](https://grafana.com/oss/tempo/)
- [Loki](https://grafana.com/oss/loki/)
- [Go](https://golang.org/)

---

## 📞 Support

**Issues?**
1. Check [Troubleshooting](#troubleshooting) section
2. Review [PLAN.md](PLAN.md) for detailed setup
3. Check container logs: `docker-compose logs <service-name>`

**Quick Diagnostics:**
```bash
# Check all services are running
docker-compose ps

# View service logs
docker-compose logs -f api-service

# Restart a specific service
docker-compose restart api-service

# Rebuild and restart
docker-compose up --build api-service
```

---

**🚀 Happy Observing! Now you can debug production issues in seconds, not hours!** ✨

