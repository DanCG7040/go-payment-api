package models

// PaymentRequest represents the incoming payment creation request.
type PaymentRequest struct {
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
	Method   string  `json:"method" binding:"required"`
}

// PaymentResponse represents the API response for a created payment.
type PaymentResponse struct {
	PaymentID string  `json:"payment_id"`
	Status    string  `json:"status"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Method    string  `json:"method"`
	CreatedAt string  `json:"created_at"`
}
