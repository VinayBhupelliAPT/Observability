# Simple Dockerfile for Inventory Service
FROM golang:alpine

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy entire services directory (includes shared code)
COPY services/ ./services/

# Build the Inventory service
RUN go build -o inventory-service ./services/inventory/main.go

# Expose port
EXPOSE 8081

# Run the service
CMD ["./inventory-service"]

