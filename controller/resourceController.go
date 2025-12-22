package controller

import (
	"net/http"
	"site/config"
	"site/models"

	"github.com/gin-gonic/gin"
)

// ListResources returns all active resources
func ListResources(c *gin.Context) {
	var resources []models.Resource
	config.DB.Where("is_active = ?", true).Find(&resources)
	c.JSON(http.StatusOK, gin.H{"resources": resources})
}
