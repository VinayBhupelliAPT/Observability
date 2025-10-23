package telemetry

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// TracerProvider holds the global tracer provider
var TracerProvider *sdktrace.TracerProvider

// InitTracing initializes OpenTelemetry tracing with OTLP exporter
// This sends traces directly to Tempo via OTLP gRPC
func InitTracing(serviceName, serviceVersion string) error {
	ctx := context.Background()

	// Step 1: Create OTLP exporter (sends to Tempo via gRPC)
	// Use environment variable or default to localhost
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")
	if endpoint == "" {
		endpoint = "localhost:4317" // Default Tempo gRPC endpoint
	}

	// Remove http:// or https:// prefix if present (gRPC doesn't use it)
	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")

	exporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithEndpoint(endpoint), // Tempo gRPC endpoint
		otlptracegrpc.WithInsecure(),         // No TLS for local dev
	)
	if err != nil {
		return fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Step 2: Create resource with service information
	// Resource describes what service is generating the traces
	res, err := resource.New(ctx,
		resource.WithAttributes(
			// Service name - identifies your service
			semconv.ServiceName(serviceName),
			// Service version - tracks which version
			semconv.ServiceVersion(serviceVersion),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// Step 3: Create TracerProvider
	// This is the factory for creating tracers
	TracerProvider = sdktrace.NewTracerProvider(
		// WithBatcher: Batches spans before exporting (more efficient)
		// Collects multiple spans and exports them together
		sdktrace.WithBatcher(exporter),

		// WithResource: Adds service metadata to all spans
		sdktrace.WithResource(res),

		// WithSampler: Decides which traces to record
		// AlwaysSample means record everything (good for learning)
		// In production, you'd use probabilistic sampling
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	// Step 4: Set as global TracerProvider
	// This allows you to get tracers anywhere with otel.Tracer()
	otel.SetTracerProvider(TracerProvider)

	// Step 5: Set global propagator for context propagation
	// This is CRITICAL for distributed tracing!
	// Without this, trace context won't be propagated via HTTP headers
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{}, // W3C Trace Context (traceparent header)
			propagation.Baggage{},      // W3C Baggage (for cross-cutting concerns)
		),
	)

	log.Printf("✅ Tracing initialized for service: %s (version: %s)", serviceName, serviceVersion)
	log.Printf("📊 Traces will be sent directly to Tempo (%s)", endpoint)
	log.Println("🔗 Trace context propagation enabled (W3C Trace Context)")

	return nil
}

// Shutdown gracefully shuts down the tracer provider
// Call this when your application is shutting down
func Shutdown(ctx context.Context) error {
	if TracerProvider != nil {
		log.Println("🛑 Shutting down tracer provider...")
		return TracerProvider.Shutdown(ctx)
	}
	return nil
}
