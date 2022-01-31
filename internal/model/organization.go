package model

import (
	"time"

	"gorm.io/gorm"
)

// Organization .
type Organization struct {
	gorm.Model

	Name         string
	Introduction string
	Location     string
	Language     string
	CreatedAt    *time.Time
	UpdatedAt    *time.Time
}
