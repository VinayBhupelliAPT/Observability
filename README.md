# Observability Learning Project 🔍

A comprehensive, hands-on project to learn observability and monitoring by building a sample Go microservices application integrated with OpenTelemetry, Prometheus, Tempo, Loki, and Grafana.

---

## 🎯 Project Overview

This project demonstrates complete observability with **three pillars**:
- **Metrics** (Prometheus) - What is happening?
- **Traces** (Tempo) - Why is it happening?
- **Logs** (Loki) - What exactly failed?

All unified in **Grafana** with powerful drilldowns between them!

---

## 🏗️ Architecture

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
```

---

## 🚀 Quick Start

### Prerequisites
- Go 1.23+
- Docker & Docker Compose
- curl, jq (for testing)

### Start Everything
```bash
# Clone the repo
git clone <your-repo>
cd observability

# Start all services
docker-compose up -d --build

# Wait for services to start (~30 seconds)
docker-compose ps

# Test the stack
./test-complete-stack.sh
```

### Access Grafana
**Open: http://localhost:3000**

No login needed! Follow the walkthrough:
```bash
# Open this guide in your browser or editor
open GRAFANA_WALKTHROUGH.md
```

---

## 📊 Services

| Service | Port | Purpose |
|---------|------|---------|
| **API Service** | 8080 | Order creation endpoint |
| **Inventory Service** | 8081 | Stock management |
| **Payment Service** | 8082 | Payment processing |
| **PostgreSQL** | 5432 | Data persistence |
| **Prometheus** | 9090 | Metrics storage |
| **Tempo** | 3200 | Trace storage |
| **Loki** | 3100 | Log aggregation |
| **Grafana** | 3000 | Visualization (Start here!) |
| **OpenTelemetry Collector** | 4317 | Telemetry pipeline |
| **Promtail** | - | Log collection agent |

---

## 🧪 Testing

### Create Test Orders
```bash
# Create a single order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product":"laptop","quantity":1,"amount":999.99}'

# Generate load (50 orders)
for i in {1..50}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 0.5
done
```

### View Results in Grafana

**Metrics (Prometheus):**
```promql
# Total orders
orders_total

# Orders per second
rate(orders_total[5m])

# P95 latency
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Inventory levels
inventory_stock_level
```

**Traces (Tempo):**
- Open Grafana → Explore → Select "Tempo"
- View recent traces
- Click on any trace to see spans
- Click "Logs for this span" to jump to logs

**Logs (Loki):**
```logql
# All API logs
{service="api-service"}

# Error logs
{level="error"}

# Logs for specific trace
{trace_id="<paste-trace-id-here>"}
```

---

## 📚 Documentation

### For Learning:
- **`PLAN.md`** - Complete phase-by-phase learning plan
  - Phase 1: Basic microservices
  - Phase 2: Distributed tracing (OpenTelemetry)
  - Phase 3: Metrics (Prometheus)
  - Phase 4: Trace storage (Tempo)
  - Phase 5: Structured logging (Loki)
  - Phase 6: Visualization (Grafana)

### For Usage:
- **`GRAFANA_WALKTHROUGH.md`** - Step-by-step Grafana guide
  - Exploring metrics (Counters, Gauges, Histograms)
  - Exploring traces (Spans, Service maps)
  - Exploring logs (Structured search)
  - Drilldowns (Linking everything)
  - Dashboard creation

### For Reference:
- **`PHASE6_COMPLETE.md`** - Phase 6 implementation summary
- **`test-complete-stack.sh`** - Automated stack testing

---

## 🎓 What You'll Learn

### OpenTelemetry
- ✅ Distributed tracing with spans
- ✅ Context propagation across services
- ✅ Trace correlation with logs
- ✅ Auto-instrumentation vs manual spans
- ✅ OTLP exporter

### Prometheus
- ✅ Counter, Gauge, Histogram metrics
- ✅ PromQL queries (rate, increase, histogram_quantile)
- ✅ Percentile analysis (P50, P95, P99)
- ✅ Label-based time series

### Tempo
- ✅ Trace storage and search
- ✅ Service maps
- ✅ Span analysis
- ✅ TraceID-based correlation

### Loki
- ✅ Structured logging with JSON
- ✅ LogQL queries
- ✅ Label indexing
- ✅ Log correlation with traces

### Grafana
- ✅ Multiple data source integration
- ✅ Explore interface
- ✅ Dashboard creation
- ✅ Drilldowns (metrics → traces → logs)
- ✅ Derived fields for linking

---

## 🔍 Key Concepts

### The Three Pillars of Observability

**1. Metrics (Prometheus)**
```promql
orders_total                    # Counter (always up)
inventory_stock_level           # Gauge (up/down)
http_request_duration_seconds   # Histogram (distribution)
```

**2. Traces (Tempo)**
```
TraceID: abc123
├─ Span: POST /orders (api)        [200ms]
   ├─ Span: validate_order          [10ms]
   ├─ Span: check_stock (inventory) [50ms]
   ├─ Span: process_payment         [80ms]
   └─ Span: save_to_db              [30ms]
```

**3. Logs (Loki)**
```json
{
  "level": "info",
  "msg": "Order created",
  "service": "api-service",
  "trace_id": "abc123",
  "order_id": "xyz789"
}
```

### Drilldowns: The Power of Correlation

```
High error rate in metrics (Prometheus)
    ↓ (Click time range)
Find failing traces (Tempo)
    ↓ (Click "Logs for this span")
View error details (Loki)
    ↓ (Root cause found!)
Fix → Deploy → Verify in Grafana
```

---

## 🛠️ Project Structure

```
observability/
├── configs/
│   ├── grafana/
│   │   └── datasources.yml          # Grafana data sources
│   ├── loki.yml                      # Loki configuration
│   ├── otel-collector-config.yml    # OpenTelemetry Collector
│   ├── prometheus.yml                # Prometheus scrape config
│   ├── promtail.yml                  # Promtail log collection
│   └── tempo.yml                     # Tempo trace storage
├── services/
│   ├── api/
│   │   ├── main.go                   # API service (orders)
│   │   └── Dockerfile
│   ├── inventory/
│   │   ├── main.go                   # Inventory service
│   │   └── Dockerfile
│   ├── payment/
│   │   ├── main.go                   # Payment service
│   │   └── Dockerfile
│   └── shared/
│       ├── db.go                     # Database connection
│       ├── telemetry/
│       │   ├── tracing.go            # OpenTelemetry tracing
│       │   └── metrics.go            # OpenTelemetry metrics
│       └── logging/
│           └── logger.go             # Structured logging (Zap)
├── docker-compose.yml                # All services orchestration
├── go.mod & go.sum                   # Go dependencies
├── init.sql                          # Database schema
├── PLAN.md                           # Learning plan (phases)
├── GRAFANA_WALKTHROUGH.md            # User guide
├── PHASE6_COMPLETE.md                # Implementation summary
├── test-complete-stack.sh            # Testing script
└── README.md                         # This file
```

---

## 🎯 Common Workflows

### Debugging High Error Rate

**1. See the problem (Metrics):**
```promql
rate(orders_total{status="failed"}[5m])
```
→ Error rate spiking at 10:30 AM

**2. Find the cause (Traces):**
- Switch to Tempo
- Time range: 10:25-10:35 AM
- Query: `status=error`
- Open failing trace → Payment service taking 500ms

**3. Get details (Logs):**
- Click "Logs for this trace"
- See error: "Payment gateway timeout"

**4. Fix and verify:**
- Fix payment service timeout
- Check metrics: error rate drops
- Check traces: latency improves
- Check logs: no more errors

---

### Analyzing Slow Requests

**1. Identify slow requests (Metrics):**
```promql
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))
```
→ P99 latency is 2 seconds (too high!)

**2. Find slow traces (Tempo):**
```
duration > 1s
```
→ See traces taking 2+ seconds

**3. Analyze spans:**
- Open slow trace
- See which span takes longest
- Example: Database query taking 1.8s

**4. View logs for context:**
- Click "Logs for this span"
- See slow query SQL
- Optimize query → Deploy → Verify

---

## 📈 Example Queries

### Prometheus (PromQL)

```promql
# Counters
orders_total                                    # Total orders
rate(orders_total[5m])                          # Orders per second
increase(orders_total{status="completed"}[5m])  # New orders in 5min

# Gauges
inventory_stock_level                           # Current stock
inventory_stock_level < 5                       # Low stock alert

# Histograms
histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[5m]))  # P50
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))  # P95
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))  # P99

# Advanced
sum(rate(orders_total{status="completed"}[5m])) / sum(rate(orders_total[5m])) * 100  # Success %
```

### Loki (LogQL)

```logql
# Basic queries
{service="api-service"}                              # All API logs
{level="error"}                                      # Error logs only
{trace_id="be595e5831cf9f3542ce0c893a31c3d7"}       # Logs for trace

# Text search
{service="payment-service"} |= "declined"            # Contains "declined"
{service="payment-service"} != "success"             # Doesn't contain "success"

# JSON extraction
{service="api-service"} | json | order_id != ""      # Has order_id field

# Aggregations
sum(rate({service=~".*"}[5m])) by (service)          # Log volume by service
sum(count_over_time({level="error"}[5m])) by (service)  # Error count
```

### Tempo (Trace Search)

```
(empty)                              # All recent traces
service.name="api-service"           # From specific service
duration > 100ms                     # Slow traces
status=error                         # Failed traces
<trace-id>                           # Specific trace
```

---

## 🎉 Success!

You now have a **production-ready observability stack**!

### What you can do:
✅ Create orders via API
✅ View metrics in Prometheus/Grafana
✅ Trace requests across services in Tempo
✅ Search structured logs in Loki
✅ Click between metrics → traces → logs
✅ Build custom dashboards
✅ Debug any issue with complete context

### Next steps:
1. **Open Grafana:** http://localhost:3000
2. **Follow the walkthrough:** `GRAFANA_WALKTHROUGH.md`
3. **Experiment:** Create orders, view metrics, explore traces
4. **Apply to your project:** Copy patterns to your workflow engine

---

## 📖 Resources

- **OpenTelemetry:** https://opentelemetry.io/
- **Prometheus:** https://prometheus.io/
- **Grafana Tempo:** https://grafana.com/oss/tempo/
- **Grafana Loki:** https://grafana.com/oss/loki/
- **Grafana:** https://grafana.com/

---

## 🙏 Learning Journey

This project was built phase-by-phase to learn observability from scratch:

**Phase 1:** Basic microservices (API, Inventory, Payment) with PostgreSQL
**Phase 2:** Distributed tracing with OpenTelemetry
**Phase 3:** Metrics collection with Prometheus
**Phase 4:** Trace storage with Tempo & OpenTelemetry Collector
**Phase 5:** Structured logging with Zap, Loki, and Promtail
**Phase 6:** Unified visualization with Grafana

Each phase builds on the previous, teaching concepts incrementally.

---

**Happy Observing! 🔍📊📈**
