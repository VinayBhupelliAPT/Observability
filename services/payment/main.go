package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"observability/services/shared"

	"github.com/google/uuid"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func main() {
	log.Println("Starting Payment service (auto-instrumented)")

	// Setup HTTP handlers - no manual instrumentation needed!
	// Auto-instrumentation will automatically trace HTTP requests
	http.HandleFunc("/payment/process", handleProcessPayment)
	http.HandleFunc("/health", handleHealth)

	log.Println("Payment Service ready on :8082 (auto-instrumented via eBPF)")

	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleProcessPayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req shared.PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Processing payment for order: %s, amount: $%.2f", req.OrderID, req.Amount)

	// Simulate processing delay (50-200ms)
	processingDelay := time.Duration(50+rng.Intn(150)) * time.Millisecond
	time.Sleep(processingDelay)

	// Simulate 90% success rate
	success := rng.Float64() < 0.9

	resp := shared.PaymentResponse{}

	if success {
		resp.Success = true
		resp.Message = "Payment processed successfully"
		resp.TxnID = uuid.New().String()

		log.Printf("Payment approved - Order: %s, TxnID: %s, Amount: $%.2f",
			req.OrderID, resp.TxnID, req.Amount)
	} else {
		resp.Success = false
		resp.Message = "Payment declined"

		log.Printf("Payment declined - Order: %s, Amount: $%.2f", req.OrderID, req.Amount)
	}

	respondJSON(w, http.StatusOK, resp)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
