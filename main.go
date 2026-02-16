package main

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"go-payment-api/config"
	"go-payment-api/internal/routes"
)

func main() {
	cfg := config.Load()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	routes.Setup(r)

	addr := fmt.Sprintf(":%d", cfg.Port)
	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
