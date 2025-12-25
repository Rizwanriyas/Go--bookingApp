package main

import (
	"log"
	"site/config"
	"site/models"
	"site/routes"
	"time"

	"github.com/gin-contrib/cors" // 1. Import the official CORS middleware
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	err := config.DB.AutoMigrate(
		&models.User{}, &models.Booking{}, &models.Resource{}, &models.Message{})

	if err != nil {
		log.Fatal("Migration failed")
	}

	log.Println("Database migrated successfully")

	r := gin.Default()

	// 2. CONFIGURE CORS MIDDLEWARE
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"}, // Your Angular URL
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 3. Your routes must come AFTER the middleware
	routes.UserRoutes(r)

	r.Run(":8080")
}
