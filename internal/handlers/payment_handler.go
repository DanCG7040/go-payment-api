package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go-payment-api/internal/models"
)

// Allowed currencies (common for LatAm payments like Yuno).
var allowedCurrencies = map[string]bool{
	"COP": true, "USD": true, "MXN": true, "BRL": true, "CLP": true, "PEN": true, "ARS": true,
}

// Allowed payment methods.
var allowedMethods = map[string]bool{
	"card": true, "transfer": true, "pix": true, "cash": true, "nequi": true, "daviplata": true,
}

// CreatePayment handles POST /payments.
func CreatePayment(c *gin.Context) {
	var req models.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": "Invalid JSON or missing required fields: amount, currency, method",
		})
		return
	}

	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": "amount must be greater than 0",
		})
		return
	}

	if !allowedCurrencies[req.Currency] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": "currency not supported. Allowed: COP, USD, MXN, BRL, CLP, PEN, ARS",
		})
		return
	}

	if !allowedMethods[req.Method] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": "method not supported. Allowed: card, transfer, pix, cash, nequi, daviplata",
		})
		return
	}

	paymentID := "pay_" + uuid.New().String()[:8]

	resp := models.PaymentResponse{
		PaymentID: paymentID,
		Status:    "approved",
		Amount:    req.Amount,
		Currency:  req.Currency,
		Method:    req.Method,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	c.JSON(http.StatusCreated, resp)
}
