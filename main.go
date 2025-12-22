package main

import (
	"log"
	"site/config"
	"site/models"
	"site/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	err := config.DB.AutoMigrate(
		&models.User{}, &models.Booking{}, &models.Resource{})

	if err != nil {
		log.Fatal("Migration failed")
	}

	log.Println("Database migrated successfully")

	r := gin.Default()
	routes.UserRoutes(r)

	r.Run(":8080")
}
