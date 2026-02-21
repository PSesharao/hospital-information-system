package main

import (
	"log"
	"net/http"

	"hospital-information-system/config"
	"hospital-information-system/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Connect to database
	config.ConnectDatabase()

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Hospital Information System API is running",
		})
	})

	// Staff routes
	router.POST("/staff/create", handlers.CreateStaff)
	router.POST("/staff/login", handlers.LoginStaff)

	router.Run(":8080")
}
