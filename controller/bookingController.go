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
	// 1️⃣ Get user_id from context
	rawUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 🛡️ FIX: Handle float64 to uint conversion safely
	var userID uint
	switch v := rawUserID.(type) {
	case float64:
		userID = uint(v)
	case uint:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid User ID type"})
		return
	}

	// 2️⃣ Parse request body
	var input struct {
		ResourceID uint   `json:"resource_id" binding:"required"`
		Date       string `json:"date" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var resource models.Resource
	if err := config.DB.First(&resource, "id = ? AND is_active = ?", input.ResourceID, true).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Resource not found or inactive"})
		return
	}

	bookingDate, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use ISO8601"})
		return
	}

	booking := models.Booking{
		UserID:     userID, // Now safe
		ResourceID: input.ResourceID,
		Date:       bookingDate,
		Status:     "pending",
	}

	if err := config.DB.Create(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Booking created successfully", "booking": booking})
}

func ListBookings(c *gin.Context) {
	rawUserID, _ := c.Get("user_id")

	// 🛡️ FIX: Same safe conversion here
	var userID uint
	if f, ok := rawUserID.(float64); ok {
		userID = uint(f)
	} else {
		userID = rawUserID.(uint)
	}

	var bookings []models.Booking
	config.DB.Preload("Resource").Where("user_id = ?", userID).Find(&bookings)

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
