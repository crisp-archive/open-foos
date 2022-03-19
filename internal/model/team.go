package model

import "gorm.io/gorm"

// Team .
type Team struct {
	gorm.Model

	TeamType        uint8 `json:"teamType"`
	ParticipantType uint8 `json:"participantType"`
	EventID         uint  `json:"eventID"`
	Player1         uint  `json:"player1"`
	Player2         uint  `json:"player2"`
}

// Team Types
const (
	TeamTypeDYP    = iota + 1 // for monstery DYPs
	TeamTypePair              // for double games
	TeamTypeSingle            // for single games
)
