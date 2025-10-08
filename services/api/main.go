package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"observability/services/shared"
	"observability/services/shared/telemetry"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
)

const (
	inventoryServiceURL = "http://localhost:8081"
	paymentServiceURL   = "http://localhost:8082"
)

// CreateOrderRequest represents the incoming order request
type CreateOrderRequest struct {
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Amount   float64 `json:"amount"`
}

// Metrics instruments
var (
	// Counters (Task 3.3)
	ordersCounter      metric.Int64Counter
	httpRequestCounter metric.Int64Counter

	// Histograms (Task 3.5)
	requestDuration metric.Float64Histogram
	orderAmount     metric.Float64Histogram
	dbQueryDuration metric.Float64Histogram
)

func main() {
	// Initialize tracing FIRST
	if err := telemetry.InitTracing("api-service", "1.0.0"); err != nil {
		log.Fatalf("Failed to initialize tracing: %v", err)
	}
	defer telemetry.Shutdown(context.Background())

	// Initialize metrics
	if err := telemetry.InitMetrics("api-service", "1.0.0"); err != nil {
		log.Fatalf("Failed to initialize metrics: %v", err)
	}
	defer telemetry.ShutdownMetrics(context.Background())

	// Create metric instruments
	initMetrics()

	// Initialize database connection
	if err := shared.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer shared.CloseDB()

	// Task 2.4: HTTP Auto-Instrumentation
	// Wrap handlers with otelhttp for automatic span creation
	http.Handle("/orders", otelhttp.NewHandler(
		http.HandlerFunc(handleOrders),
		"POST/GET /orders", // Operation name in traces
	))

	http.Handle("/orders/", otelhttp.NewHandler(
		http.HandlerFunc(handleGetOrder),
		"GET /orders/:id",
	))

	http.Handle("/health", otelhttp.NewHandler(
		http.HandlerFunc(handleHealth),
		"GET /health",
	))

	// Prometheus metrics endpoint
	// This exposes metrics in Prometheus format for scraping
	http.Handle("/metrics", promhttp.Handler())

	log.Println("API Service starting on port 8080...")
	log.Println("📊 Metrics available at http://localhost:8080/metrics")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// initMetrics creates all metric instruments
func initMetrics() {
	meter := otel.Meter("api-service")

	// Task 3.3: Counter Metrics
	var err error
	ordersCounter, err = meter.Int64Counter(
		"orders_total",
		metric.WithDescription("Total number of orders created"),
		metric.WithUnit("{order}"),
	)
	if err != nil {
		log.Printf("Failed to create orders counter: %v", err)
	}

	httpRequestCounter, err = meter.Int64Counter(
		"http_requests_total",
		metric.WithDescription("Total number of HTTP requests"),
		metric.WithUnit("{request}"),
	)
	if err != nil {
		log.Printf("Failed to create HTTP request counter: %v", err)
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

	orderAmount, err = meter.Float64Histogram(
		"order_amount_dollars",
		metric.WithDescription("Distribution of order amounts in dollars"),
		metric.WithUnit("$"),
	)
	if err != nil {
		log.Printf("Failed to create order amount histogram: %v", err)
	}

	dbQueryDuration, err = meter.Float64Histogram(
		"db_query_duration_seconds",
		metric.WithDescription("Database query duration in seconds"),
		metric.WithUnit("s"),
	)
	if err != nil {
		log.Printf("Failed to create DB query duration histogram: %v", err)
	}

	log.Println("✅ Metrics instruments created successfully")
}

func handleOrders(w http.ResponseWriter, r *http.Request) {
	// Task 3.5: Measure request duration
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		requestDuration.Record(r.Context(), duration,
			metric.WithAttributes(
				attribute.String("method", r.Method),
				attribute.String("endpoint", "/orders"),
			),
		)
	}()

	// Task 3.3: Count HTTP requests
	httpRequestCounter.Add(r.Context(), 1,
		metric.WithAttributes(
			attribute.String("method", r.Method),
			attribute.String("endpoint", "/orders"),
		),
	)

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
	// Task 2.3: Manual Spans (for business logic, not HTTP)
	// Get tracer
	tracer := otel.Tracer("api-service")

	// Create root span for this operation
	ctx, span := tracer.Start(r.Context(), "create_order")
	defer span.End()

	// Note: HTTP span is created automatically by otelhttp.NewHandler() above
	// We only create manual spans for business logic here

	// Parse request
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to parse request")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request (create a span for validation)
	ctx, validateSpan := tracer.Start(ctx, "validate_order")
	if req.Product == "" || req.Quantity <= 0 || req.Amount <= 0 {
		validateSpan.SetStatus(codes.Error, "invalid order data")
		validateSpan.End()
		span.SetStatus(codes.Error, "validation failed")
		http.Error(w, "Invalid order data", http.StatusBadRequest)
		return
	}
	validateSpan.SetStatus(codes.Ok, "validation successful")
	validateSpan.End()

	// Create order
	order := shared.Order{
		ID:       uuid.New().String(),
		Product:  req.Product,
		Quantity: req.Quantity,
		Amount:   req.Amount,
		Status:   "pending",
	}

	// Add attributes to the span
	span.SetAttributes(
		attribute.String("order.id", order.ID),
		attribute.String("order.product", order.Product),
		attribute.Int("order.quantity", order.Quantity),
		attribute.Float64("order.amount", order.Amount),
	)

	log.Printf("Creating order: %s for product: %s, quantity: %d", order.ID, order.Product, order.Quantity)

	// Check inventory (pass context!)
	inventoryAvailable, err := checkInventory(ctx, order.Product, order.Quantity)
	if err != nil {
		log.Printf("Error checking inventory: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "inventory check failed")
		order.Status = "failed"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusInternalServerError, order)
		return
	}

	if !inventoryAvailable {
		log.Printf("Insufficient inventory for order: %s", order.ID)
		order.Status = "failed - insufficient inventory"
		span.AddEvent("insufficient_inventory")
		span.SetStatus(codes.Error, "insufficient inventory")
		saveOrder(ctx, order)
		// Task 3.3: Count failed order
		ordersCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("status", "failed"),
				attribute.String("product", order.Product),
			),
		)
		respondJSON(w, http.StatusOK, order)
		return
	}

	// Process payment (pass context!)
	paymentSuccess, err := processPayment(ctx, order.ID, order.Amount)
	if err != nil {
		log.Printf("Error processing payment: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "payment processing failed")
		order.Status = "failed"
		saveOrder(ctx, order)
		respondJSON(w, http.StatusInternalServerError, order)
		return
	}

	if !paymentSuccess {
		log.Printf("Payment failed for order: %s", order.ID)
		order.Status = "failed - payment declined"
		span.AddEvent("payment_declined")
		span.SetStatus(codes.Error, "payment declined")
		saveOrder(ctx, order)
		// Task 3.3: Count failed order
		ordersCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("status", "failed"),
				attribute.String("product", order.Product),
			),
		)
		respondJSON(w, http.StatusOK, order)
		return
	}

	// Order successful
	order.Status = "completed"
	log.Printf("Order completed successfully: %s", order.ID)

	// Save to database (pass context!)
	if err := saveOrder(ctx, order); err != nil {
		log.Printf("Error saving order: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to save order")
		// Task 3.3: Count failed order
		ordersCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("status", "failed"),
				attribute.String("product", order.Product),
			),
		)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to save order"})
		return
	}

	// Task 3.3: Count successful order
	ordersCounter.Add(ctx, 1,
		metric.WithAttributes(
			attribute.String("status", "completed"),
			attribute.String("product", order.Product),
		),
	)

	// Task 3.5: Record order amount distribution
	orderAmount.Record(ctx, order.Amount,
		metric.WithAttributes(
			attribute.String("product", order.Product),
		),
	)

	// Success!
	span.AddEvent("order_completed")
	span.SetStatus(codes.Ok, "order completed successfully")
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
		var createdAt interface{} // We'll ignore timestamp for now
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
	// Create span for database operation
	tracer := otel.Tracer("api-service")
	_, span := tracer.Start(ctx, "save_order_to_db")
	defer span.End()

	// Task 3.5: Measure database query duration
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		dbQueryDuration.Record(ctx, duration,
			metric.WithAttributes(
				attribute.String("query_type", "insert"),
				attribute.String("table", "orders"),
			),
		)
	}()

	span.SetAttributes(
		attribute.String("order.id", order.ID),
		attribute.String("order.status", order.Status),
	)

	_, err := shared.DB.Exec(`
		INSERT INTO orders (id, product, quantity, amount, status) 
		VALUES ($1, $2, $3, $4, $5)
	`, order.ID, order.Product, order.Quantity, order.Amount, order.Status)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "database insert failed")
		return err
	}

	span.SetStatus(codes.Ok, "order saved successfully")
	log.Printf("Order saved to database: %s", order.ID)
	return nil
}

// checkInventory calls the inventory service to check stock availability
func checkInventory(ctx context.Context, product string, quantity int) (bool, error) {
	// Create span for this operation
	tracer := otel.Tracer("api-service")
	_, span := tracer.Start(ctx, "check_inventory_service")
	defer span.End()

	span.SetAttributes(
		attribute.String("inventory.product", product),
		attribute.Int("inventory.quantity", quantity),
	)

	reqBody := shared.InventoryCheckRequest{
		Product:  product,
		Quantity: quantity,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to marshal request")
		return false, err
	}

	// Task 2.4: HTTP Auto-Instrumentation for Client
	// Create HTTP client with otelhttp transport (propagates trace context!)
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	// Create request with context (IMPORTANT for propagation!)
	req, err := http.NewRequestWithContext(ctx, "POST",
		inventoryServiceURL+"/inventory/check",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		span.RecordError(err)
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Make request - trace context automatically propagated via HTTP headers
	resp, err := client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "http request failed")
		return false, err
	}
	defer resp.Body.Close()

	// OLD WAY (Task 2.3 - Manual, no context propagation):
	// resp, err := http.Post(
	// 	inventoryServiceURL+"/inventory/check",
	// 	"application/json",
	// 	bytes.NewBuffer(jsonData),
	// )

	var inventoryResp shared.InventoryCheckResponse
	if err := json.NewDecoder(resp.Body).Decode(&inventoryResp); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to decode response")
		return false, err
	}

	span.SetAttributes(
		attribute.Bool("inventory.available", inventoryResp.Available),
	)

	if inventoryResp.Available {
		span.SetStatus(codes.Ok, "inventory available")
	} else {
		span.SetStatus(codes.Error, "inventory not available")
	}

	return inventoryResp.Available, nil
}

// processPayment calls the payment service to process payment
func processPayment(ctx context.Context, orderID string, amount float64) (bool, error) {
	// Create span for this operation
	tracer := otel.Tracer("api-service")
	_, span := tracer.Start(ctx, "process_payment_service")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.order_id", orderID),
		attribute.Float64("payment.amount", amount),
	)

	reqBody := shared.PaymentRequest{
		OrderID: orderID,
		Amount:  amount,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to marshal request")
		return false, err
	}

	// Task 2.4: HTTP Auto-Instrumentation for Client
	// Create HTTP client with otelhttp transport (propagates trace context!)
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	// Create request with context (IMPORTANT for propagation!)
	req, err := http.NewRequestWithContext(ctx, "POST",
		paymentServiceURL+"/payment/process",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		span.RecordError(err)
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Make request - trace context automatically propagated via HTTP headers
	resp, err := client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "http request failed")
		return false, err
	}
	defer resp.Body.Close()

	// OLD WAY (Task 2.3 - Manual, no context propagation):
	// resp, err := http.Post(
	// 	paymentServiceURL+"/payment/process",
	// 	"application/json",
	// 	bytes.NewBuffer(jsonData),
	// )

	var paymentResp shared.PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&paymentResp); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to decode response")
		return false, err
	}

	span.SetAttributes(
		attribute.Bool("payment.success", paymentResp.Success),
	)

	if paymentResp.Success {
		span.SetStatus(codes.Ok, "payment successful")
	} else {
		span.SetStatus(codes.Error, "payment failed")
	}

	return paymentResp.Success, nil
}

// respondJSON is a helper to send JSON responses
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
