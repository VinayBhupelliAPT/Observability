package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"observability/services/shared"
	"observability/services/shared/telemetry"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// In-memory inventory storage
type InventoryStore struct {
	mu    sync.RWMutex
	stock map[string]int
}

var inventory *InventoryStore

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

	// OLD WAY (Task 2.3 - No auto-instrumentation):
	// http.HandleFunc("/inventory/check", handleCheckInventory)
	// http.HandleFunc("/inventory/reserve", handleReserveInventory)
	// http.HandleFunc("/health", handleHealth)

	log.Println("Inventory Service starting on port 8081...")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}

func handleCheckInventory(w http.ResponseWriter, r *http.Request) {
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
	} else if currentStock < req.Quantity {
		resp.Available = false
		resp.Message = "Insufficient stock"
		span.SetStatus(codes.Error, "insufficient stock")
		span.AddEvent("insufficient_stock")
		log.Printf("Insufficient stock for %s: requested %d, available %d", req.Product, req.Quantity, currentStock)
	} else {
		resp.Available = true
		resp.Message = "Stock available"
		span.SetStatus(codes.Ok, "stock available")
		span.AddEvent("stock_available")
		log.Printf("Stock check OK for %s: requested %d, available %d", req.Product, req.Quantity, currentStock)
	}

	span.SetAttributes(
		attribute.Bool("available", resp.Available),
	)

	respondJSON(w, http.StatusOK, resp)
}

func handleReserveInventory(w http.ResponseWriter, r *http.Request) {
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
