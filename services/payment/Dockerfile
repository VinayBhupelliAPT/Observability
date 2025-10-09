# Simple Dockerfile for Payment Service
FROM golang:alpine

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy entire services directory (includes shared code)
COPY services/ ./services/

# Build the Payment service
RUN go build -o payment-service ./services/payment/main.go

# Expose port
EXPOSE 8082

# Run the service
CMD ["./payment-service"]

