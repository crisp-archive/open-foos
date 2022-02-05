package model

import "gorm.io/gorm"

// Model .
type Model struct {
	DB *gorm.DB
}

// NewModel .
func NewModel(db *gorm.DB) *Model {
	return &Model{DB: db}
}
