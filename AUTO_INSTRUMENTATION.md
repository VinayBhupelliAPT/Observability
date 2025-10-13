# OpenTelemetry Auto-Instrumentation Setup

## Overview

This project has been migrated from **manual instrumentation** to **automatic instrumentation** using the [opentelemetry-go-instrumentation](https://github.com/open-telemetry/opentelemetry-go-instrumentation) library.

Auto-instrumentation uses **eBPF (Extended Berkeley Packet Filter)** to inject observability code into running Go applications **without modifying the source code**. This means:

✅ **No OpenTelemetry code in your application**  
✅ **Automatic trace propagation across HTTP calls**  
✅ **Automatic instrumentation of HTTP servers, clients, and database calls**  
✅ **Reduced code complexity and maintenance**  
✅ **No dependency on OpenTelemetry SDK packages**

## What Changed?

### Before (Manual Instrumentation)
- Explicitly imported `go.opentelemetry.io/otel` packages
- Manually initialized tracer and meter providers
- Wrapped HTTP handlers with `otelhttp.NewHandler()`
- Created manual spans with `tracer.Start()`
- Created metrics instruments (counters, histograms, gauges)
- Used context propagation manually

### After (Auto-Instrumentation)
- **Zero OpenTelemetry imports** in application code
- Use standard `net/http` without wrappers
- No manual span creation - **automatic**
- No manual metrics creation - **automatic**
- Trace context propagation - **automatic**
- Only standard Go libraries (except business dependencies like `uuid` and `lib/pq`)

## How It Works

### Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Your Application                      │
│  (api-service, inventory-service, payment-service)      │
│                                                          │
│  - Standard Go code                                      │
│  - No OTel imports                                       │
│  - Uses standard net/http                                │
└─────────────────────────────────────────────────────────┘
                           │
                           │ eBPF instrumentation
                           ↓
┌─────────────────────────────────────────────────────────┐
│        Auto-Instrumentation Container (Sidecar)         │
│                                                          │
│  - Runs with privileged access                          │
│  - Shares /proc with host                               │
│  - Shares /app volume with application                  │
│  - Uses eBPF to inject instrumentation                  │
└─────────────────────────────────────────────────────────┘
                           │
                           │ OTLP (HTTP)
                           ↓
┌─────────────────────────────────────────────────────────┐
│              OpenTelemetry Collector                     │
│                                                          │
│  - Receives traces and metrics via OTLP                 │
│  - Forwards to Tempo (traces) and Prometheus (metrics) │
└─────────────────────────────────────────────────────────┘
```

### eBPF Magic

eBPF allows the auto-instrumentation container to:

1. **Monitor process execution** via `/proc` filesystem
2. **Inject tracing hooks** at function entry/exit points
3. **Capture HTTP requests/responses** automatically
4. **Extract and propagate trace context** via HTTP headers
5. **Generate spans and metrics** without code changes

## Docker Compose Configuration

Each service has two containers:

### 1. Application Container
```yaml
api-service:
  build: ...
  volumes:
    - api-app:/app          # Shared volume with auto-instrumentation
  pid: "host"               # Share PID namespace
```

### 2. Auto-Instrumentation Sidecar
```yaml
api-auto-instrumentation:
  image: ghcr.io/open-telemetry/opentelemetry-go-instrumentation/autoinstrumentation-go:latest
  privileged: true           # Required for eBPF
  pid: "host"                # Share PID namespace
  environment:
    - OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318  # HTTP endpoint
    - OTEL_GO_AUTO_TARGET_EXE=/app/api-service                # Target binary
    - OTEL_SERVICE_NAME=api-service                           # Service name
    - OTEL_PROPAGATORS=tracecontext,baggage                   # W3C standards
  volumes:
    - api-app:/app           # Access to application binary
    - /proc:/host/proc       # Access to process information
```

### Key Environment Variables

| Variable | Purpose | Example |
|----------|---------|---------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Where to send traces/metrics | `http://otel-collector:4318` |
| `OTEL_GO_AUTO_TARGET_EXE` | Path to the Go binary to instrument | `/app/api-service` |
| `OTEL_SERVICE_NAME` | Name of the service in traces | `api-service` |
| `OTEL_PROPAGATORS` | Trace context propagation standards | `tracecontext,baggage` |
| `OTEL_METRICS_EXPORTER` | Metrics export protocol | `otlp` |
| `OTEL_TRACES_EXPORTER` | Traces export protocol | `otlp` |

## Running on macOS

### Why Docker is Required

Auto-instrumentation uses **eBPF**, which is a **Linux kernel feature**. Since macOS doesn't have a Linux kernel, you **must** use Docker to run the services.

Docker Desktop for Mac runs a lightweight Linux VM, which provides the Linux kernel needed for eBPF.

### Steps to Run

1. **Start all services:**
   ```bash
   docker compose up -d
   ```

2. **Verify services are running:**
   ```bash
   docker compose ps
   ```

   You should see:
   - `observability-api` (application)
   - `observability-api-auto` (auto-instrumentation sidecar)
   - `observability-inventory` (application)
   - `observability-inventory-auto` (auto-instrumentation sidecar)
   - `observability-payment` (application)
   - `observability-payment-auto` (auto-instrumentation sidecar)
   - Plus infrastructure: postgres, otel-collector, tempo, prometheus, loki, grafana

3. **Check auto-instrumentation logs:**
   ```bash
   docker compose logs api-auto-instrumentation
   docker compose logs inventory-auto-instrumentation
   docker compose logs payment-auto-instrumentation
   ```

   You should see messages like:
   ```
   OpenTelemetry Go Automatic Instrumentation
   Target executable: /app/api-service
   Service name: api-service
   Successfully attached to process
   ```

4. **Test the API:**
   ```bash
   curl -X POST http://localhost:8080/orders \
     -H "Content-Type: application/json" \
     -d '{
       "product": "laptop",
       "quantity": 2,
       "amount": 1999.99
     }'
   ```

5. **View traces in Grafana:**
   - Open http://localhost:3000
   - Go to **Explore** → **Tempo**
   - Run a query to see distributed traces
   - You'll see spans for:
     - HTTP server request (api-service)
     - HTTP client call to inventory-service
     - HTTP server request (inventory-service)
     - HTTP client call to payment-service
     - HTTP server request (payment-service)
     - Database queries

6. **View metrics in Grafana:**
   - Open http://localhost:3000
   - Go to **Explore** → **Prometheus**
   - Query metrics like:
     - `http_server_duration_milliseconds`
     - `http_client_duration_milliseconds`
     - `db_client_operation_duration_milliseconds`

## What Gets Automatically Instrumented?

The auto-instrumentation library automatically captures:

### 🌐 HTTP Server
- Request method, path, status code
- Request duration
- Request/response headers
- Trace context extraction

### 🔗 HTTP Client
- Request method, URL
- Response status code
- Request duration
- Trace context injection (propagation!)

### 🗄️ Database (PostgreSQL)
- SQL queries
- Query duration
- Database name, table names
- Connection pool metrics

### 📊 Metrics (Automatic)
- HTTP server request duration (histogram)
- HTTP client request duration (histogram)
- Database operation duration (histogram)
- Error rates (counters)

## Trace Propagation

One of the biggest benefits of auto-instrumentation is **automatic trace propagation**:

### Before (Manual)
```go
// Had to use otelhttp.NewTransport
client := &http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}

// Had to use NewRequestWithContext
req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
resp, _ := client.Do(req)
```

### After (Auto)
```go
// Just standard Go!
req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
resp, _ := http.DefaultClient.Do(req)
// Trace context is automatically propagated via W3C Trace Context headers!
```

The auto-instrumentation:
1. Extracts `traceparent` header from incoming requests
2. Passes trace context through the application
3. Injects `traceparent` header into outgoing requests
4. Creates a distributed trace across all services

## Troubleshooting

### Auto-instrumentation container keeps restarting

**Problem:** The auto-instrumentation sidecar exits or restarts repeatedly.

**Solution:**
- Ensure the application container is running first
- Check that `pid: "host"` is set on both containers
- Verify the binary path in `OTEL_GO_AUTO_TARGET_EXE` is correct

```bash
# Check if binary exists in the volume
docker compose exec api-service ls -la /app/api-service
```

### No traces appearing in Tempo

**Problem:** Services are running but no traces show up.

**Solution:**
1. Check auto-instrumentation logs:
   ```bash
   docker compose logs api-auto-instrumentation
   ```

2. Verify OTLP endpoint is reachable:
   ```bash
   docker compose exec api-auto-instrumentation ping otel-collector
   ```

3. Check OTel Collector logs:
   ```bash
   docker compose logs otel-collector
   ```

4. Ensure you're using **HTTP endpoint (port 4318)** not gRPC (port 4317):
   ```yaml
   OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318  # ✅ Correct
   ```

### Permission denied errors

**Problem:** Auto-instrumentation fails with permission errors.

**Solution:**
- Ensure `privileged: true` is set on the auto-instrumentation containers
- Verify Docker has permission to access `/proc` on your Mac

### Service can't connect to database

**Problem:** API service can't connect to PostgreSQL.

**Solution:**
- Wait for postgres healthcheck to pass
- Verify `depends_on` is configured correctly:
  ```yaml
  depends_on:
    postgres:
      condition: service_healthy
  ```

## Benefits of Auto-Instrumentation

### ✅ Pros
1. **Zero code changes** - No OTel imports or initialization
2. **Automatic instrumentation** - HTTP, database, etc.
3. **Reduced dependencies** - Smaller go.mod
4. **Easier maintenance** - No manual span/metric management
5. **Consistent instrumentation** - Same behavior across all services

### ⚠️ Considerations
1. **Linux only** - Requires eBPF (Linux kernel feature)
2. **Requires Docker** - Can't run natively on macOS/Windows
3. **Privileged containers** - Needs elevated permissions for eBPF
4. **Limited customization** - Can't add custom spans/attributes easily
5. **Newer technology** - Less mature than manual SDK

## When to Use Manual vs Auto-Instrumentation

### Use Auto-Instrumentation When:
- You want quick, zero-code observability
- You primarily use HTTP and SQL
- You're okay with standard instrumentation
- You deploy on Linux (Kubernetes, cloud VMs)
- You want to minimize code maintenance

### Use Manual Instrumentation When:
- You need custom spans with business context
- You need custom metrics (business KPIs)
- You have complex, non-HTTP workflows
- You need to run natively on macOS/Windows
- You want full control over instrumentation

## Resources

- [OpenTelemetry Go Auto-Instrumentation GitHub](https://github.com/open-telemetry/opentelemetry-go-instrumentation)
- [Getting Started Guide](https://github.com/open-telemetry/opentelemetry-go-instrumentation/blob/main/docs/getting-started.md)
- [Docker Image](https://github.com/open-telemetry/opentelemetry-go-instrumentation/pkgs/container/opentelemetry-go-instrumentation%2Fautoinstrumentation-go)
- [OpenTelemetry Specification](https://opentelemetry.io/docs/specs/otel/)
- [W3C Trace Context](https://www.w3.org/TR/trace-context/)

## Next Steps

1. **Explore Grafana Dashboards:**
   - Create custom dashboards for your metrics
   - Set up alerts for error rates, latency

2. **Monitor Performance:**
   - Compare auto-instrumentation overhead vs manual
   - Tune sampling rates if needed

3. **Add Custom Logs:**
   - While traces/metrics are automatic, you can still add structured logging
   - Consider using JSON logging for better parsing in Loki

4. **Deploy to Production:**
   - Test on a Linux environment (Kubernetes, EC2, etc.)
   - Configure sampling rates for production
   - Set up retention policies in Tempo and Prometheus

---

**Congratulations!** 🎉 You've successfully migrated to auto-instrumentation and eliminated all manual OpenTelemetry code from your application.

