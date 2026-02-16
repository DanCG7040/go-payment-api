package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Ping handles GET /ping - simple health check.
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

// Health handles GET /health - readiness probe.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"service": "go-payment-api",
	})
}
