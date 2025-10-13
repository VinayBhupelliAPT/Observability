package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"observability/services/shared"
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
	log.Println("Starting Inventory service (auto-instrumented)")

	// Setup HTTP handlers - no manual instrumentation needed!
	// Auto-instrumentation will automatically trace HTTP requests
	http.HandleFunc("/inventory/check", handleCheckInventory)
	http.HandleFunc("/inventory/reserve", handleReserveInventory)
	http.HandleFunc("/health", handleHealth)

	log.Println("Inventory Service ready on :8081 (auto-instrumented via eBPF)")

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleCheckInventory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req shared.InventoryCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	inventory.mu.RLock()
	currentStock, exists := inventory.stock[req.Product]
	inventory.mu.RUnlock()

	resp := shared.InventoryCheckResponse{}

	if !exists {
		resp.Available = false
		resp.Message = "Product not found"
		log.Printf("Product not found: %s", req.Product)
	} else if currentStock < req.Quantity {
		resp.Available = false
		resp.Message = "Insufficient stock"
		log.Printf("Inventory check - %s: requested %d, available %d (insufficient)",
			req.Product, req.Quantity, currentStock)
	} else {
		resp.Available = true
		resp.Message = "Stock available"
		log.Printf("Inventory check - %s: requested %d, available %d (OK)",
			req.Product, req.Quantity, currentStock)
	}

	respondJSON(w, http.StatusOK, resp)
}

func handleReserveInventory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req shared.InventoryCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	inventory.mu.Lock()
	defer inventory.mu.Unlock()

	currentStock, exists := inventory.stock[req.Product]
	resp := shared.InventoryCheckResponse{}

	if !exists {
		resp.Available = false
		resp.Message = "Product not found"
		respondJSON(w, http.StatusOK, resp)
		return
	}

	if currentStock < req.Quantity {
		resp.Available = false
		resp.Message = "Insufficient stock"
		respondJSON(w, http.StatusOK, resp)
		return
	}

	// Reserve (reduce) inventory
	inventory.stock[req.Product] = currentStock - req.Quantity
	resp.Available = true
	resp.Message = "Inventory reserved"

	log.Printf("Reserved %d units of %s. Remaining: %d",
		req.Quantity, req.Product, inventory.stock[req.Product])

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
