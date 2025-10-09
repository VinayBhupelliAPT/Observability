# Quick Start Guide - Observability Stack

## 🚀 Start Everything

```bash
docker-compose up -d --build
```

Wait ~30 seconds for all services to start.

---

## 🔍 Access Points

| Service | URL | Purpose |
|---------|-----|---------|
| **Grafana** | http://localhost:3000 | **Start here!** Visualization |
| Prometheus | http://localhost:9090 | Metrics |
| Tempo | http://localhost:3200 | Traces |
| Loki | http://localhost:3100 | Logs |
| API | http://localhost:8080 | Create orders |

---

## 🧪 Generate Test Data

```bash
# Create 20 orders
for i in {1..20}; do
  curl -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"product":"laptop","quantity":1,"amount":999.99}'
  sleep 1
done
```

---

## 📊 View in Grafana

### Step 1: Open Grafana
**URL:** http://localhost:3000 (no login needed)

### Step 2: View Metrics
1. Click **"Explore"** (compass icon)
2. Select **"Prometheus"**
3. Try these queries:
   ```promql
   rate(orders_total[5m])
   inventory_stock_level
   histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
   ```

### Step 3: View Traces
1. In Explore, select **"Tempo"**
2. Leave query empty
3. Click **"Run query"**
4. Click any trace to see details

### Step 4: View Logs
1. In Explore, select **"Loki"**
2. Query:
   ```logql
   {service="api-service"}
   {level="error"}
   ```

### Step 5: Try Drilldowns
1. In Loki logs, find a `trace_id` (blue/clickable)
2. Click it → Jumps to Tempo with that trace!
3. In Tempo trace, click "Logs" → Jumps back to Loki!

---

## 📚 Documentation

- **`GRAFANA_WALKTHROUGH.md`** - Complete guide with examples
- **`GRAFANA_TEMPO_FIX.md`** - Details on the Tempo metrics generator fix
- **`PLAN.md`** - Full learning plan (all phases)
- **`README.md`** - Project overview

---

## 🛠️ Useful Commands

```bash
# View all containers
docker-compose ps

# View logs
docker logs observability-api --tail 50
docker logs observability-tempo --tail 50
docker logs observability-grafana --tail 50

# Restart a service
docker-compose restart tempo

# Stop everything
docker-compose down

# Start everything
docker-compose up -d

# Rebuild and start
docker-compose up -d --build

# Test the stack
./test-complete-stack.sh
```

---

## 🎯 Common Queries

### Prometheus (Metrics)
```promql
# Counters
orders_total                          # Total orders
rate(orders_total[5m])                # Orders per second
increase(orders_total[5m])            # New orders in 5min

# Gauges
inventory_stock_level                 # Current stock

# Histograms
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))  # P95 latency

# Success rate
sum(rate(orders_total{status="completed"}[5m])) / sum(rate(orders_total[5m])) * 100
```

### Tempo (Traces)
```
# Leave empty for all traces
service.name="api-service"
duration > 100ms
status=error
```

### Loki (Logs)
```logql
{service="api-service"}                              # All API logs
{level="error"}                                      # Errors only
{trace_id="be595e5831cf9f3542ce0c893a31c3d7"}       # Specific trace
{service="payment-service"} |= "declined"            # Text search
```

---

## ⚡ Quick Tips

1. **No login** - Grafana is configured for anonymous access
2. **Drilldowns work** - Click trace_id in logs to see trace
3. **Metrics from traces** - Tempo generates metrics automatically
4. **Service graphs** - May take 2-3 minutes to populate
5. **Context everywhere** - trace_id links metrics, traces, logs

---

## 🔧 Troubleshooting

### "empty ring" error in Grafana?
✅ **Fixed!** We added metrics generator to Tempo.
- Read `GRAFANA_TEMPO_FIX.md` for details

### No logs in Loki?
- Services must be in Docker (they are!)
- Check: `curl -s http://localhost:3100/loki/api/v1/labels | jq`

### No metrics in Prometheus?
- Check services: `docker-compose ps`
- Check Prometheus targets: http://localhost:9090/targets

### Traces not showing?
- Wait 30 seconds after creating orders
- Check Tempo: `curl -s http://localhost:3200/api/search?limit=5`

---

## 🎓 Learning Path

Follow this order for best learning:

1. **Create test data** (orders)
2. **View metrics** in Prometheus
3. **Understand** counters, gauges, histograms
4. **View traces** in Tempo
5. **Understand** spans, service dependencies
6. **View logs** in Loki
7. **Understand** structured logging
8. **Try drilldowns** - link everything together!
9. **Create dashboards** - organize your views
10. **Apply to your project** - you now know how!

---

**🎉 You're ready to explore! Open http://localhost:3000 🎉**

