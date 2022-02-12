package model

import "gorm.io/gorm"

// EventData .
type EventData struct {
	gorm.Model

	// belongs to an event
	EventID uint

	Status   uint8  `gorm:"status;not null" json:"status"`
	DataType string `gorm:"data_type;size:64;not null"`
	Content  string `gorm:"content;not null"`
}
