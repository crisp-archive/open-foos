package model

import "gorm.io/gorm"

// Round .
type Round struct {
	gorm.Model

	// belongs to an event
	EventID uint  `json:"eventID"`
	Status  uint8 `gorm:"status;not null" json:"status"`

	Name    string  `json:"name"`
	Round   uint    `json:"round"`
	Matches []Match `json:"matches"`
}

// RoundStatus
const (
	RoundStatusOK uint8 = iota + 1
	RoundStatusDeleted
	RoundStatusFinished
)

// CreateRound .
func (m *Model) CreateRound(round *Round) error {
	result := m.DB.Create(&round)
	return result.Error
}
