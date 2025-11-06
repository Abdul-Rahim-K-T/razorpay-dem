package main

import (
	"log"
	"os"
	"razorpay-demo/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	r := gin.Default()

	// ✅ Allow frontend (CORS)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.POST("/create-order", handlers.CreateOrder)
	r.POST("/verify-payment", handlers.VerifyPayment)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // fallback default
	}
	log.Println("✅ Server running on port:", port)

	r.Run(":" + port)
}
