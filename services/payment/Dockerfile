# Dockerfile for Payment Service with Auto-Instrumentation Support
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy entire services directory (includes shared code)
COPY services/ ./services/

# Build the Payment service
RUN go build -o payment-service ./services/payment/main.go

# Runtime stage - use Alpine for minimal size
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /build/payment-service .

# Expose port
EXPOSE 8082

# Run the service
CMD ["./payment-service"]
