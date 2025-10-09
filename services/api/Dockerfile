# Simple Dockerfile for API Service
FROM golang:alpine

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy entire services directory (includes shared code)
COPY services/ ./services/
COPY init.sql ./

# Build the API service
RUN go build -o api-service ./services/api/main.go

# Expose port
EXPOSE 8080

# Run the service
CMD ["./api-service"]

