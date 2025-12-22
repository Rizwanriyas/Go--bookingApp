package models

import "time"

type User struct {
	ID        uint   `gorm:"primarykey"`
	Name      string `gorm:"notnull"`
	Email     string `gorm:"unique;notnull"`
	Password  string `gorm:"notnull"`
	Role      string `gorm:"default:user"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
