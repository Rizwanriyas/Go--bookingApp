package models

import "time"

type User struct {
	ID       uint   `gorm:"primarykey"`
	Name     string `gorm:"notnull"`
	Email    string `gorm:"unique;notnull"`
	Password string `gorm:"notnull"`
	Role     string `gorm:"default:user"`
	// ADD THIS LINE
	IsVerified bool `gorm:"default:false" json:"is_verified"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
