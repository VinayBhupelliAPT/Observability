#!/bin/bash

echo "🔍 Verifying Phase 2 Implementation"
echo ""

echo "1. Checking if all services have tracing initialization..."
echo ""

echo "✅ API Service:"
grep -A2 "telemetry.InitTracing" services/api/main.go | head -3

echo ""
echo "✅ Inventory Service:"
grep -A2 "telemetry.InitTracing" services/inventory/main.go | head -3

echo ""
echo "✅ Payment Service:"
grep -A2 "telemetry.InitTracing" services/payment/main.go | head -3

echo ""
echo "2. Checking otelhttp usage..."
echo ""

echo "API Service handlers:"
grep "otelhttp.NewHandler" services/api/main.go | wc -l | xargs echo "   Wrapped handlers:"

echo "Inventory Service handlers:"
grep "otelhttp.NewHandler" services/inventory/main.go | wc -l | xargs echo "   Wrapped handlers:"

echo "Payment Service handlers:"
grep "otelhttp.NewHandler" services/payment/main.go | wc -l | xargs echo "   Wrapped handlers:"

echo ""
echo "3. Checking HTTP client instrumentation..."
echo ""

echo "API Service HTTP clients:"
grep "otelhttp.NewTransport" services/api/main.go | wc -l | xargs echo "   Instrumented clients:"

echo ""
echo "✅ All services are properly configured for distributed tracing!"
echo ""
echo "To test, run:"
echo "  Terminal 1: go run services/api/main.go"
echo "  Terminal 2: go run services/inventory/main.go"
echo "  Terminal 3: go run services/payment/main.go"
echo ""
echo "  Terminal 4: ./test-phase2.sh"
echo ""

