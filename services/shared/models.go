package shared

// Order represents a customer order
type Order struct {
	ID       string  `json:"id"`
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
}

// InventoryCheckRequest for checking stock
type InventoryCheckRequest struct {
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
}

// InventoryCheckResponse from inventory service
type InventoryCheckResponse struct {
	Available bool   `json:"available"`
	Message   string `json:"message"`
}

// PaymentRequest for processing payments
type PaymentRequest struct {
	OrderID string  `json:"order_id"`
	Amount  float64 `json:"amount"`
}

// PaymentResponse from payment service
type PaymentResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	TxnID   string `json:"txn_id,omitempty"`
}
