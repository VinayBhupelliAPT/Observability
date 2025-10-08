package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"observability/services/shared"
	"observability/services/shared/telemetry"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
)

// In-memory inventory storage
type InventoryStore struct {
	mu    sync.RWMutex
	stock map[string]int
}

var inventory *InventoryStore

// Metrics instruments
var (
	// Counters (Task 3.3)
	inventoryChecksCounter metric.Int64Counter

	// Gauges (Task 3.4)
	stockLevelGauge metric.Int64ObservableGauge

	// Histograms (Task 3.5)
	requestDuration metric.Float64Histogram
)

func init() {
	// Initialize with some stock
	inventory = &InventoryStore{
		stock: map[string]int{
			"laptop":     10,
			"mouse":      50,
			"keyboard":   30,
			"monitor":    15,
			"headphones": 25,
		},
	}
}

func main() {
	// Initialize tracing
	if err := telemetry.InitTracing("inventory-service", "1.0.0"); err != nil {
		log.Fatalf("Failed to initialize tracing: %v", err)
	}
	defer telemetry.Shutdown(context.Background())

	// Initialize metrics
	if err := telemetry.InitMetrics("inventory-service", "1.0.0"); err != nil {
		log.Fatalf("Failed to initialize metrics: %v", err)
	}
	defer telemetry.ShutdownMetrics(context.Background())

	// Create metric instruments
	initMetrics()

	// Task 2.4: HTTP Auto-Instrumentation
	// Wrap handlers with otelhttp for automatic span creation and context extraction
	http.Handle("/inventory/check", otelhttp.NewHandler(
		http.HandlerFunc(handleCheckInventory),
		"POST /inventory/check",
	))

	http.Handle("/inventory/reserve", otelhttp.NewHandler(
		http.HandlerFunc(handleReserveInventory),
		"POST /inventory/reserve",
	))

	http.Handle("/health", otelhttp.NewHandler(
		http.HandlerFunc(handleHealth),
		"GET /health",
	))

	// Prometheus metrics endpoint
	http.Handle("/metrics", promhttp.Handler())

	// OLD WAY (Task 2.3 - No auto-instrumentation):
	// http.HandleFunc("/inventory/check", handleCheckInventory)
	// http.HandleFunc("/inventory/reserve", handleReserveInventory)
	// http.HandleFunc("/health", handleHealth)

	log.Println("Inventory Service starting on port 8081...")
	log.Println("📊 Metrics available at http://localhost:8081/metrics")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}

// initMetrics creates all metric instruments
func initMetrics() {
	meter := otel.Meter("inventory-service")

	// Task 3.3: Counter Metrics
	var err error
	inventoryChecksCounter, err = meter.Int64Counter(
		"inventory_checks_total",
		metric.WithDescription("Total number of inventory checks"),
		metric.WithUnit("{check}"),
	)
	if err != nil {
		log.Printf("Failed to create inventory checks counter: %v", err)
	}

	// Task 3.4: Gauge Metrics (Observable - reports current stock on scrape)
	stockLevelGauge, err = meter.Int64ObservableGauge(
		"inventory_stock_level",
		metric.WithDescription("Current inventory stock level per product"),
		metric.WithUnit("{item}"),
		metric.WithInt64Callback(func(ctx context.Context, o metric.Int64Observer) error {
			inventory.mu.RLock()
			defer inventory.mu.RUnlock()
			for product, stock := range inventory.stock {
				o.Observe(int64(stock), metric.WithAttributes(
					attribute.String("product", product),
				))
			}
			return nil
		}),
	)
	if err != nil {
		log.Printf("Failed to create stock level gauge: %v", err)
	}

	// Task 3.5: Histogram Metrics
	requestDuration, err = meter.Float64Histogram(
		"http_request_duration_seconds",
		metric.WithDescription("HTTP request duration in seconds"),
		metric.WithUnit("s"),
	)
	if err != nil {
		log.Printf("Failed to create request duration histogram: %v", err)
	}

	log.Println("✅ Metrics instruments created successfully")
}

func handleCheckInventory(w http.ResponseWriter, r *http.Request) {
	// Task 3.5: Measure request duration
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		requestDuration.Record(r.Context(), duration,
			metric.WithAttributes(
				attribute.String("method", r.Method),
				attribute.String("endpoint", "/inventory/check"),
			),
		)
	}()

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Manual span for business logic
	tracer := otel.Tracer("inventory-service")
	_, span := tracer.Start(r.Context(), "check_stock")
	defer span.End()

	var req shared.InventoryCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Add attributes to span
	span.SetAttributes(
		attribute.String("product", req.Product),
		attribute.Int("quantity", req.Quantity),
	)

	inventory.mu.RLock()
	currentStock, exists := inventory.stock[req.Product]
	inventory.mu.RUnlock()

	span.SetAttributes(
		attribute.Int("current_stock", currentStock),
		attribute.Bool("exists", exists),
	)

	resp := shared.InventoryCheckResponse{}

	if !exists {
		resp.Available = false
		resp.Message = "Product not found"
		span.SetStatus(codes.Error, "product not found")
		log.Printf("Product not found: %s", req.Product)
		// Task 3.3: Count inventory check
		inventoryChecksCounter.Add(r.Context(), 1,
			metric.WithAttributes(
				attribute.String("product", req.Product),
				attribute.String("result", "unavailable"),
			),
		)
	} else if currentStock < req.Quantity {
		resp.Available = false
		resp.Message = "Insufficient stock"
		span.SetStatus(codes.Error, "insufficient stock")
		span.AddEvent("insufficient_stock")
		log.Printf("Insufficient stock for %s: requested %d, available %d", req.Product, req.Quantity, currentStock)
		// Task 3.3: Count inventory check
		inventoryChecksCounter.Add(r.Context(), 1,
			metric.WithAttributes(
				attribute.String("product", req.Product),
				attribute.String("result", "unavailable"),
			),
		)
	} else {
		resp.Available = true
		resp.Message = "Stock available"
		span.SetStatus(codes.Ok, "stock available")
		span.AddEvent("stock_available")
		log.Printf("Stock check OK for %s: requested %d, available %d", req.Product, req.Quantity, currentStock)
		// Task 3.3: Count inventory check
		inventoryChecksCounter.Add(r.Context(), 1,
			metric.WithAttributes(
				attribute.String("product", req.Product),
				attribute.String("result", "available"),
			),
		)
	}

	span.SetAttributes(
		attribute.Bool("available", resp.Available),
	)

	respondJSON(w, http.StatusOK, resp)
}

func handleReserveInventory(w http.ResponseWriter, r *http.Request) {
	// Task 3.5: Measure request duration
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		requestDuration.Record(r.Context(), duration,
			metric.WithAttributes(
				attribute.String("method", r.Method),
				attribute.String("endpoint", "/inventory/reserve"),
			),
		)
	}()

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Manual span for business logic
	tracer := otel.Tracer("inventory-service")
	_, span := tracer.Start(r.Context(), "reserve_items")
	defer span.End()

	var req shared.InventoryCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.String("product", req.Product),
		attribute.Int("quantity", req.Quantity),
	)

	inventory.mu.Lock()
	defer inventory.mu.Unlock()

	currentStock, exists := inventory.stock[req.Product]
	resp := shared.InventoryCheckResponse{}

	if !exists {
		resp.Available = false
		resp.Message = "Product not found"
		span.SetStatus(codes.Error, "product not found")
		respondJSON(w, http.StatusOK, resp)
		return
	}

	if currentStock < req.Quantity {
		resp.Available = false
		resp.Message = "Insufficient stock"
		span.SetStatus(codes.Error, "insufficient stock")
		span.SetAttributes(
			attribute.Int("current_stock", currentStock),
		)
		respondJSON(w, http.StatusOK, resp)
		return
	}

	// Reserve (reduce) inventory
	inventory.stock[req.Product] = currentStock - req.Quantity
	resp.Available = true
	resp.Message = "Inventory reserved"

	span.SetAttributes(
		attribute.Int("reserved", req.Quantity),
		attribute.Int("remaining", inventory.stock[req.Product]),
	)
	span.AddEvent("inventory_reserved")
	span.SetStatus(codes.Ok, "inventory reserved")

	log.Printf("Reserved %d units of %s. Remaining: %d", req.Quantity, req.Product, inventory.stock[req.Product])

	respondJSON(w, http.StatusOK, resp)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
