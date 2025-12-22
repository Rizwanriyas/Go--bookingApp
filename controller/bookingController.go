package controller

import (
	"net/http"
	"site/config"
	"site/models"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateBooking allows a logged-in user to make a booking
func CreateBooking(c *gin.Context) {
	// 1️⃣ Get user_id from context (from JWT)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 2️⃣ Parse request body for booking date
	var input struct {
		ResourceID uint   `json:"resource_id" binding:"required"` // which resource to book
		Date       string `json:"date" binding:"required"`        // booking date
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if the resource exists and is active
	var resource models.Resource
	if err := config.DB.First(&resource, "id = ? AND is_active = ?", input.ResourceID, true).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Resource not found or inactive"})
		return
	}

	// Convert date string to time.Time
	bookingDate, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format"})
		return
	}

	// Create booking
	booking := models.Booking{
		UserID:     userID.(uint),
		ResourceID: input.ResourceID,
		Date:       bookingDate,
		Status:     "pending",
	}

	// Save to DB
	if err := config.DB.Create(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// Return success
	c.JSON(http.StatusCreated, gin.H{
		"message": "Booking created successfully",
		"booking": booking,
	})
}

func ListBookings(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var bookings []models.Booking
	config.DB.Preload("Resource").Where("user_id = ?", userID.(uint)).Find(&bookings)

	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

func CancelBooking(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")
	var booking models.Booking
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID.(uint)).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	booking.Status = "cancelled"
	config.DB.Save(&booking)

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled", "booking": booking})
}
