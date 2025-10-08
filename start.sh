#!/bin/bash

# Quick start script for Observability Project

echo "🚀 Starting Observability Project - Phase 1"
echo ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker Desktop and try again."
    exit 1
fi

echo "✅ Docker is running"
echo ""

# Start PostgreSQL
echo "📦 Starting PostgreSQL..."
docker-compose up -d

# Wait for PostgreSQL to be ready
echo "⏳ Waiting for PostgreSQL to be ready..."
sleep 5

# Check if PostgreSQL is ready
for i in {1..30}; do
    if docker-compose exec -T postgres pg_isready -U admin -d orders_db > /dev/null 2>&1; then
        echo "✅ PostgreSQL is ready!"
        break
    fi
    echo -n "."
    sleep 1
    if [ $i -eq 30 ]; then
        echo ""
        echo "❌ PostgreSQL failed to start. Check logs with: docker-compose logs postgres"
        exit 1
    fi
done

echo ""
echo "🎉 Setup complete!"
echo ""
echo "Now start the services in separate terminals:"
echo ""
echo "  Terminal 1: go run services/api/main.go"
echo "  Terminal 2: go run services/inventory/main.go"
echo "  Terminal 3: go run services/payment/main.go"
echo ""
echo "Then test with:"
echo "  curl -X POST http://localhost:8080/orders -H 'Content-Type: application/json' -d '{\"product\":\"laptop\",\"quantity\":2,\"amount\":1999.98}'"
echo ""
echo "See PHASE1_TESTING.md for more tests!"
echo ""

