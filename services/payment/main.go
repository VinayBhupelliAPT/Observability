package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"observability/services/shared"
	"observability/services/shared/logging"
	"observability/services/shared/telemetry"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/zap"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// Metrics instruments
var (
	// Counters (Task 3.3)
	paymentsCounter metric.Int64Counter

	// Histograms (Task 3.5)
	paymentProcessingDuration metric.Float64Histogram
	requestDuration           metric.Float64Histogram
)

func main() {
	// Initialize logging FIRST
	if err := logging.InitLogger("payment-service"); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logging.Shutdown()

	logging.Logger.Info("Starting Payment service",
		zap.String("version", "1.0.0"),
		zap.Int("port", 8082),
	)

	// Initialize tracing
	if err := telemetry.InitTracing("payment-service", "1.0.0"); err != nil {
		logging.Logger.Fatal("Failed to initialize tracing", zap.Error(err))
	}
	defer telemetry.Shutdown(context.Background())

	// Initialize metrics
	if err := telemetry.InitMetrics("payment-service", "1.0.0"); err != nil {
		logging.Logger.Fatal("Failed to initialize metrics", zap.Error(err))
	}
	defer telemetry.ShutdownMetrics(context.Background())

	// Create metric instruments
	initMetrics()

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

	// Prometheus metrics endpoint
	http.Handle("/metrics", promhttp.Handler())

	logging.Logger.Info("Payment Service ready",
		zap.String("address", ":8082"),
		zap.String("metrics_endpoint", "/metrics"),
	)

	if err := http.ListenAndServe(":8082", nil); err != nil {
		logging.Logger.Fatal("Server failed", zap.Error(err))
	}
}

// initMetrics creates all metric instruments
func initMetrics() {
	meter := otel.Meter("payment-service")

	// Task 3.3: Counter Metrics
	var err error
	paymentsCounter, err = meter.Int64Counter(
		"payments_total",
		metric.WithDescription("Total number of payment attempts"),
		metric.WithUnit("{payment}"),
	)
	if err != nil {
		log.Printf("Failed to create payments counter: %v", err)
	}

	// Task 3.5: Histogram Metrics
	paymentProcessingDuration, err = meter.Float64Histogram(
		"payment_processing_duration_seconds",
		metric.WithDescription("Payment processing duration in seconds"),
		metric.WithUnit("s"),
	)
	if err != nil {
		log.Printf("Failed to create payment processing duration histogram: %v", err)
	}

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

func handleProcessPayment(w http.ResponseWriter, r *http.Request) {
	// Task 3.5: Measure request duration
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		requestDuration.Record(r.Context(), duration,
			metric.WithAttributes(
				attribute.String("method", r.Method),
				attribute.String("endpoint", "/payment/process"),
			),
		)
	}()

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

	// Task 3.5: Measure payment processing duration
	processingStart := time.Now()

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

		logging.WithTrace(r.Context()).Info("Payment approved",
			zap.String("order_id", req.OrderID),
			zap.String("transaction_id", resp.TxnID),
			zap.Float64("amount", req.Amount),
		)

		// Task 3.3: Count successful payment
		paymentsCounter.Add(r.Context(), 1,
			metric.WithAttributes(
				attribute.String("status", "success"),
			),
		)
	} else {
		resp.Success = false
		resp.Message = "Payment declined"

		span.SetAttributes(
			attribute.Bool("success", false),
		)
		span.AddEvent("payment_declined")
		span.SetStatus(codes.Error, "payment declined")

		// Task 3.3: Count declined payment
		paymentsCounter.Add(r.Context(), 1,
			metric.WithAttributes(
				attribute.String("status", "declined"),
			),
		)

		logging.WithTrace(r.Context()).Warn("Payment declined",
			zap.String("order_id", req.OrderID),
			zap.Float64("amount", req.Amount),
		)
	}

	span.SetAttributes(
		attribute.Int("processing_time_ms", int(processingDelay.Milliseconds())),
	)

	// Task 3.5: Record payment processing duration
	processingDuration := time.Since(processingStart).Seconds()
	status := "declined"
	if success {
		status = "success"
	}
	paymentProcessingDuration.Record(r.Context(), processingDuration,
		metric.WithAttributes(
			attribute.String("status", status),
		),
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
