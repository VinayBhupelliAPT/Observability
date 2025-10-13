# Dockerfile for API Service with Auto-Instrumentation Support
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy entire services directory (includes shared code)
COPY services/ ./services/
COPY init.sql ./

# Build the API service
RUN go build -o api-service ./services/api/main.go

# Runtime stage - use Alpine for minimal size
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /build/api-service .

# Expose port
EXPOSE 8080

# Run the service
CMD ["./api-service"]
