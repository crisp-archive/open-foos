package model

import "gorm.io/gorm"

// Team .
type Team struct {
	gorm.Model

	TeamType        uint8
	ParticipantType uint8
	EventID         uint
	Player1         uint
	Player2         uint
}

// Team Types
const (
	TeamTypeDYP    = iota + 1 // for monstery DYPs
	TeamTypePair              // for double games
	TeamTypeSingle            // for single games
)
