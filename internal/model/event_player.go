package model

import "gorm.io/gorm"

// EventPlayer .
type EventPlayer struct {
	gorm.Model

	EventID  uint
	Event    Event
	PlayerID uint
	Player   Player

	Status uint8 `gorm:"status;not null" json:"status"`
}

// EventPlayerStatus
const (
	EventPlayerStatusOK uint8 = iota + 1
	EventPlayerStatusDeleted
	EventPlayerDeactivated
)
