package model

import "gorm.io/gorm"

// Round .
type Round struct {
	gorm.Model

	// belongs to an event
	EventID uint

	Name    string
	Round   uint
	Matches []Match
}

// CreateRound .
func (m *Model) CreateRound(round *Round) error {
	result := m.DB.Create(&round)
	return result.Error
}
