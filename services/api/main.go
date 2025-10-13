package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"observability/services/shared"

	"github.com/google/uuid"
)

// Service URLs - use environment variables or defaults
func getInventoryServiceURL() string {
	url := os.Getenv("INVENTORY_SERVICE_URL")
	if url == "" {
		return "http://localhost:8081" // Default for running on host
	}
	return url
}

func getPaymentServiceURL() string {
	url := os.Getenv("PAYMENT_SERVICE_URL")
	if url == "" {
		return "http://localhost:8082" // Default for running on host
	}
	return url
}

// CreateOrderRequest represents the incoming order request
type CreateOrderRequest struct {
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Amount   float64 `json:"amount"`
}

func main() {
	log.Println("Starting API service (auto-instrumented)")

	// Initialize database connection
	if err := shared.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer shared.CloseDB()

	// Setup HTTP handlers - no manual instrumentation needed!
	// Auto-instrumentation will automatically trace HTTP requests
	http.HandleFunc("/orders", handleOrders)
	http.HandleFunc("/orders/", handleGetOrder)
	http.HandleFunc("/health", handleHealth)

	log.Println("API Service ready on :8080 (auto-instrumented via eBPF)")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		createOrder(w, r)
	case http.MethodGet:
		listOrders(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Product == "" || req.Quantity <= 0 || req.Amount <= 0 {
		log.Printf("Invalid order data: %+v", req)
		http.Error(w, "Invalid order data", http.StatusBadRequest)
		return
	}

	// Create order
	order := shared.Order{
		ID:       uuid.New().String(),
		Product:  req.Product,
		Quantity: req.Quantity,
		Amount:   req.Amount,
		Status:   "pending",
	}

	log.Printf("Order created: %s - %s (qty: %d, amount: $%.2f)",
		order.ID, order.Product, order.Quantity, order.Amount)

	// Check inventory
	inventoryAvailable, err := checkInventory(ctx, order.Product, order.Quantity)
	if err != nil {
		log.Printf("Inventory check failed for order %s: %v", order.ID, err)
		order.Status = "failed"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusInternalServerError, order)
		return
	}

	if !inventoryAvailable {
		log.Printf("Insufficient inventory for order %s: %s (qty: %d)",
			order.ID, order.Product, order.Quantity)
		order.Status = "failed - insufficient inventory"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusOK, order)
		return
	}

	// Process payment
	paymentSuccess, err := processPayment(ctx, order.ID, order.Amount)
	if err != nil {
		log.Printf("Payment processing failed for order %s: %v", order.ID, err)
		order.Status = "failed"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusInternalServerError, order)
		return
	}

	if !paymentSuccess {
		log.Printf("Payment declined for order %s (amount: $%.2f)", order.ID, order.Amount)
		order.Status = "failed - payment declined"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusOK, order)
		return
	}

	// Order successful
	order.Status = "completed"

	// Save to database
	if err := saveOrder(ctx, order); err != nil {
		log.Printf("Failed to save order %s: %v", order.ID, err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to save order"})
		return
	}

	log.Printf("Order %s completed successfully", order.ID)

	// Success!
	respondJSON(w, http.StatusCreated, order)
}

func listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := shared.DB.Query(`
		SELECT id, product, quantity, amount, status, created_at 
		FROM orders 
		ORDER BY created_at DESC 
		LIMIT 100
	`)
	if err != nil {
		log.Printf("Error querying orders: %v", err)
		http.Error(w, "Failed to retrieve orders", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var orders []shared.Order
	for rows.Next() {
		var order shared.Order
		var createdAt interface{}
		if err := rows.Scan(&order.ID, &order.Product, &order.Quantity, &order.Amount, &order.Status, &createdAt); err != nil {
			log.Printf("Error scanning order: %v", err)
			continue
		}
		orders = append(orders, order)
	}

	respondJSON(w, http.StatusOK, orders)
}

func handleGetOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract order ID from path
	orderID := strings.TrimPrefix(r.URL.Path, "/orders/")
	if orderID == "" {
		http.Error(w, "Order ID required", http.StatusBadRequest)
		return
	}

	// Query database
	var order shared.Order
	var createdAt interface{}
	err := shared.DB.QueryRow(`
		SELECT id, product, quantity, amount, status, created_at 
		FROM orders 
		WHERE id = $1
	`, orderID).Scan(&order.ID, &order.Product, &order.Quantity, &order.Amount, &order.Status, &createdAt)

	if err != nil {
		log.Printf("Order not found: %s, error: %v", orderID, err)
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, order)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	// Check database connection
	if err := shared.DB.Ping(); err != nil {
		http.Error(w, "Database connection failed", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// saveOrder saves an order to the database
func saveOrder(ctx context.Context, order shared.Order) error {
	_, err := shared.DB.ExecContext(ctx, `
		INSERT INTO orders (id, product, quantity, amount, status) 
		VALUES ($1, $2, $3, $4, $5)
	`, order.ID, order.Product, order.Quantity, order.Amount, order.Status)

	if err != nil {
		return err
	}

	log.Printf("Order saved to database: %s", order.ID)
	return nil
}

// checkInventory calls the inventory service to check stock availability
func checkInventory(ctx context.Context, product string, quantity int) (bool, error) {
	reqBody := shared.InventoryCheckRequest{
		Product:  product,
		Quantity: quantity,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return false, err
	}

	// Create HTTP request - auto-instrumentation will handle trace propagation!
	req, err := http.NewRequestWithContext(ctx, "POST",
		getInventoryServiceURL()+"/inventory/check",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Make request - traces automatically propagated by auto-instrumentation
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var inventoryResp shared.InventoryCheckResponse
	if err := json.NewDecoder(resp.Body).Decode(&inventoryResp); err != nil {
		return false, err
	}

	return inventoryResp.Available, nil
}

// processPayment calls the payment service to process payment
func processPayment(ctx context.Context, orderID string, amount float64) (bool, error) {
	reqBody := shared.PaymentRequest{
		OrderID: orderID,
		Amount:  amount,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return false, err
	}

	// Create HTTP request - auto-instrumentation will handle trace propagation!
	req, err := http.NewRequestWithContext(ctx, "POST",
		getPaymentServiceURL()+"/payment/process",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Make request - traces automatically propagated by auto-instrumentation
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var paymentResp shared.PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&paymentResp); err != nil {
		return false, err
	}

	return paymentResp.Success, nil
}

// respondJSON is a helper to send JSON responses
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
