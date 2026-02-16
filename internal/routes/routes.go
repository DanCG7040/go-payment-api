package routes

import (
	"github.com/gin-gonic/gin"

	"go-payment-api/internal/handlers"
)

// Setup configures all API routes.
func Setup(r *gin.Engine) {
	r.GET("/ping", handlers.Ping)
	r.GET("/health", handlers.Health)
	r.POST("/payments", handlers.CreatePayment)
}
