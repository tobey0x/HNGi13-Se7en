package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/tobey0x/se7en/config"
	"github.com/tobey0x/se7en/database"
	"github.com/tobey0x/se7en/handlers"
)

func main() {
	// 1. Load Config
	config.LoadConfig()

	// 2. Connect Database
	database.Connect()

	// 3. Setup Router
	r := gin.Default()

	// Auth Routes
	auth := r.Group("/auth")
	{
		auth.GET("/google", handlers.GetAuthGoogle)
		auth.GET("/google/callback", handlers.GetAuthGoogleCallback)
	}

	// Payment Routes
	payments := r.Group("/payments")
	{
		payments.POST("/paystack/initiate", handlers.InitiatePayment)
		payments.POST("/paystack/webhook", handlers.PaystackWebhook)
		payments.GET("/:reference/status", handlers.GetPaymentStatus)
	}

	// 4. Run Server
	port := config.AppConfig.Port
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
