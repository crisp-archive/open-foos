package model

import "gorm.io/gorm"

// Round .
type Round struct {
	gorm.Model

	// belongs to an event
	EventID uint
	Status  uint8 `gorm:"status;not null" json:"status"`

	Name    string
	Round   uint
	Matches []Match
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
