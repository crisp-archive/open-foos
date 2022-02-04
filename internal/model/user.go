package model

import "gorm.io/gorm"

// User .
type User struct {
	gorm.Model

	Email string
	Name  string
}
