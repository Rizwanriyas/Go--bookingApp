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

// CreateResource adds a new booking resource
func CreateResource(c *gin.Context) {
	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
	}

	// Bind and Validate JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resource := models.Resource{
		Title:       input.Title,
		Description: input.Description,
		IsActive:    true,
	}

	// Save to Database
	if err := config.DB.Create(&resource).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create resource"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Resource created successfully",
		"resource": resource,
	})
}
