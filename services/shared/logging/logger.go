package logging

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

// InitLogger initializes the global Zap logger with JSON output
func InitLogger(serviceName string) error {
	// Create production config (outputs JSON)
	config := zap.NewProductionConfig()

	// Configure JSON keys
	config.EncoderConfig.TimeKey = "time"
	config.EncoderConfig.LevelKey = "level"
	config.EncoderConfig.MessageKey = "msg"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// Build logger
	logger, err := config.Build()
	if err != nil {
		return err
	}

	// Add service name as default field
	Logger = logger.With(
		zap.String("service", serviceName),
	)

	return nil
}

// WithTrace extracts trace context and returns logger with trace fields
func WithTrace(ctx context.Context) *zap.Logger {
	span := trace.SpanFromContext(ctx)
	if !span.SpanContext().IsValid() {
		return Logger
	}

	return Logger.With(
		zap.String("trace_id", span.SpanContext().TraceID().String()),
		zap.String("span_id", span.SpanContext().SpanID().String()),
	)
}

// Shutdown flushes any buffered log entries
func Shutdown() error {
	if Logger != nil {
		return Logger.Sync()
	}
	return nil
}
