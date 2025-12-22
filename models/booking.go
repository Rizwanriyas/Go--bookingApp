package models

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `json:"user_id"`                               // link to the user who booked
	ResourceID uint           `json:"resource_id"`                           // which resource is booked
	Date       time.Time      `json:"date"`                                  // booking date
	Resource   Resource       `gorm:"foreignKey:ResourceID" json:"resource"` // Add this
	Status     string         `json:"status"`                                // pending, confirmed, cancelled
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
