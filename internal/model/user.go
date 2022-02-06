package model

import "gorm.io/gorm"

// User .
type User struct {
	gorm.Model

	UUID  string `gorm:"type:uuid;default:uuid_generate_v4()"`
	Email string `gorm:"email;size:128" json:"email"`
	Name  string `gorm:"name;size:128" json:"name"`
}
