package telemetry

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// MeterProvider holds the global meter provider
var MeterProvider *metric.MeterProvider

// InitMetrics initializes OpenTelemetry metrics with OTLP exporter
// This sets up the MeterProvider which creates Meters for collecting metrics
// Metrics are sent directly to Prometheus via OTLP HTTP with exemplar support
func InitMetrics(serviceName, serviceVersion string) error {
	ctx := context.Background()

	// Step 1: Create OTLP metric exporter (sends to Prometheus via HTTP)
	// Prometheus OTLP endpoint: http://prometheus:9090/api/v1/otlp/v1/metrics
	// otlpmetrichttp expects endpoint (host:port) and urlPath separately

	// Read full endpoint from environment
	fullEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT")
	if fullEndpoint == "" {
		fullEndpoint = "http://localhost:9090/api/v1/otlp/v1/metrics"
	}

	// Parse the URL to extract host and path
	parsedURL, err := url.Parse(fullEndpoint)
	if err != nil {
		return fmt.Errorf("failed to parse OTLP metrics endpoint: %w", err)
	}

	// Extract host:port and path
	endpoint := parsedURL.Host      // e.g., "prometheus:9090" or "localhost:9090"
	urlPath := parsedURL.Path       // e.g., "/api/v1/otlp/v1/metrics"

	exporter, err := otlpmetrichttp.New(
		ctx,
		otlpmetrichttp.WithEndpoint(endpoint),
		otlpmetrichttp.WithURLPath(urlPath),
		otlpmetrichttp.WithInsecure(),
	)
	if err != nil {
		return fmt.Errorf("failed to create OTLP metric exporter: %w", err)
	}

	// Step 2: Create resource with service information
	// Resource describes what service is generating the metrics
	// Same concept as tracing - identifies your service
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

	// Step 3: Create MeterProvider
	// MeterProvider is the factory for creating Meters
	// Meters create metrics (counters, gauges, histograms)
	MeterProvider = metric.NewMeterProvider(
		// WithReader: PeriodicReader pushes metrics to OTel Collector
		// Interval of 10 seconds (adjust as needed)
		metric.WithReader(metric.NewPeriodicReader(exporter,
			metric.WithInterval(10*time.Second),
		)),

		// WithResource: Adds service metadata to all metrics
		metric.WithResource(res),
	)

	// Step 4: Set as global MeterProvider
	// This allows you to get meters anywhere with otel.Meter()
	otel.SetMeterProvider(MeterProvider)

	log.Printf("✅ Metrics initialized for service: %s (version: %s)", serviceName, serviceVersion)
	log.Printf("📊 Metrics will be sent directly to Prometheus (%s) with exemplar support", fullEndpoint)

	return nil
}

// ShutdownMetrics gracefully shuts down the meter provider
// Call this when your application is shutting down
func ShutdownMetrics(ctx context.Context) error {
	if MeterProvider != nil {
		log.Println("🛑 Shutting down meter provider...")
		return MeterProvider.Shutdown(ctx)
	}
	return nil
}
