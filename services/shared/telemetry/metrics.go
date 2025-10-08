package telemetry

import (
	"context"
	"fmt"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// MeterProvider holds the global meter provider
var MeterProvider *metric.MeterProvider

// InitMetrics initializes OpenTelemetry metrics with Prometheus exporter
// This sets up the MeterProvider which creates Meters for collecting metrics
// By default, includes Go runtime metrics (go_gc_*, go_goroutines, etc.)
func InitMetrics(serviceName, serviceVersion string) error {
	return InitMetricsWithConfig(serviceName, serviceVersion, true)
}

// InitMetricsWithConfig initializes metrics with option to disable Go runtime metrics
// Set disableGoMetrics=true for cleaner output during learning (only your custom metrics)
// Set disableGoMetrics=false for production (includes GC, memory, goroutine metrics)
func InitMetricsWithConfig(serviceName, serviceVersion string, disableGoMetrics bool) error {
	ctx := context.Background()

	// Step 1: Create Prometheus exporter
	// Unlike tracing (which pushes to stdout/OTLP), Prometheus PULLS from /metrics endpoint
	// The exporter creates an HTTP handler that Prometheus will scrape
	var exporter metric.Reader
	var err error

	if disableGoMetrics {
		// Disable Go runtime metrics (cleaner for learning)
		exporter, err = prometheus.New(
			prometheus.WithoutUnits(),      // Simplify output
			prometheus.WithoutScopeInfo(),  // Remove scope metadata
			prometheus.WithoutTargetInfo(), // Remove target metadata
		)
	} else {
		// Include Go runtime metrics (default, good for production)
		exporter, err = prometheus.New()
	}

	if err != nil {
		return fmt.Errorf("failed to create prometheus exporter: %w", err)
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
		// WithReader: Prometheus exporter acts as a "reader"
		// It reads metrics when Prometheus scrapes the /metrics endpoint
		metric.WithReader(exporter),

		// WithResource: Adds service metadata to all metrics
		metric.WithResource(res),
	)

	// Step 4: Set as global MeterProvider
	// This allows you to get meters anywhere with otel.Meter()
	otel.SetMeterProvider(MeterProvider)

	log.Printf("✅ Metrics initialized for service: %s (version: %s)", serviceName, serviceVersion)
	log.Println("📊 Metrics will be exposed on /metrics endpoint for Prometheus to scrape")
	if disableGoMetrics {
		log.Println("🔇 Go runtime metrics disabled (custom metrics only)")
	} else {
		log.Println("📈 Go runtime metrics enabled (includes go_gc_*, go_goroutines, etc.)")
	}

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
