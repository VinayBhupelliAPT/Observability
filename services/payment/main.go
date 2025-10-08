package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"observability/services/shared"
	"observability/services/shared/telemetry"

	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func main() {
	// Initialize tracing
	if err := telemetry.InitTracing("payment-service", "1.0.0"); err != nil {
		log.Fatalf("Failed to initialize tracing: %v", err)
	}
	defer telemetry.Shutdown(context.Background())

	// Task 2.4: HTTP Auto-Instrumentation
	// Wrap handlers with otelhttp for automatic span creation and context extraction
	http.Handle("/payment/process", otelhttp.NewHandler(
		http.HandlerFunc(handleProcessPayment),
		"POST /payment/process",
	))

	http.Handle("/health", otelhttp.NewHandler(
		http.HandlerFunc(handleHealth),
		"GET /health",
	))

	// OLD WAY (Task 2.3 - No auto-instrumentation):
	// http.HandleFunc("/payment/process", handleProcessPayment)
	// http.HandleFunc("/health", handleHealth)

	log.Println("Payment Service starting on port 8082...")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatal(err)
	}
}

func handleProcessPayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Manual span for business logic
	tracer := otel.Tracer("payment-service")
	_, span := tracer.Start(r.Context(), "process_transaction")
	defer span.End()

	var req shared.PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Add attributes to span
	span.SetAttributes(
		attribute.String("order_id", req.OrderID),
		attribute.Float64("amount", req.Amount),
	)

	log.Printf("Processing payment for order: %s, amount: $%.2f", req.OrderID, req.Amount)

	// Simulate processing delay (50-200ms)
	processingDelay := time.Duration(50+rng.Intn(150)) * time.Millisecond
	span.AddEvent("payment_processing_started")
	time.Sleep(processingDelay)

	// Simulate 90% success rate
	success := rng.Float64() < 0.9

	resp := shared.PaymentResponse{}

	if success {
		resp.Success = true
		resp.Message = "Payment processed successfully"
		resp.TxnID = uuid.New().String()

		span.SetAttributes(
			attribute.String("transaction_id", resp.TxnID),
			attribute.Bool("success", true),
		)
		span.AddEvent("payment_successful")
		span.SetStatus(codes.Ok, "payment successful")

		log.Printf("Payment successful for order: %s, txn: %s", req.OrderID, resp.TxnID)
	} else {
		resp.Success = false
		resp.Message = "Payment declined"

		span.SetAttributes(
			attribute.Bool("success", false),
		)
		span.AddEvent("payment_declined")
		span.SetStatus(codes.Error, "payment declined")

		log.Printf("Payment declined for order: %s", req.OrderID)
	}

	span.SetAttributes(
		attribute.Int("processing_time_ms", int(processingDelay.Milliseconds())),
	)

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
