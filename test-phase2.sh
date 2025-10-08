#!/bin/bash

# Test script for Phase 2 - Distributed Tracing

echo "🧪 Testing Phase 2 - Distributed Tracing"
echo ""
echo "Make sure all services are running:"
echo "  Terminal 1: go run services/api/main.go"
echo "  Terminal 2: go run services/inventory/main.go"
echo "  Terminal 3: go run services/payment/main.go"
echo ""
echo "Press Enter to continue..."
read

echo ""
echo "📊 Creating test order..."
echo ""

curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "product": "laptop",
    "quantity": 2,
    "amount": 1999.98
  }' | jq

echo ""
echo ""
echo "✅ Check your service terminals for JSON traces!"
echo ""
echo "What to look for:"
echo "  1. Same TraceID across all services"
echo "  2. API Service: Multiple spans (create_order, validate_order, check_inventory_service, etc.)"
echo "  3. Inventory Service: HTTP span for POST /inventory/check"
echo "  4. Payment Service: HTTP span for POST /payment/process"
echo "  5. HTTP metadata: method, status_code, url"
echo ""
echo "📝 Trace Structure:"
echo "  TraceID: abc123..."
echo "  ├─ POST/GET /orders (API - automatic)"
echo "  │  ├─ create_order (API - manual)"
echo "  │  │  ├─ validate_order (API - manual)"
echo "  │  │  ├─ HTTP POST → Inventory (API - automatic)"
echo "  │  │  │  └─ POST /inventory/check (Inventory - automatic)"
echo "  │  │  ├─ HTTP POST → Payment (API - automatic)"
echo "  │  │  │  └─ POST /payment/process (Payment - automatic)"
echo "  │  │  └─ save_order_to_db (API - manual)"
echo ""

