package model

import "gorm.io/gorm"

// Participants types
const (
	Single = iota + 1
	Double
	DrawYourPartner // Single person to join double
)

// Event types
const (
	SwissSystem = iota + 1
	RoundRobin
	Rounds
	MonsterDYP
	Elimination
	DoubleElimination
	LastManStanding
)

// EventParticipants pairs
var EventParticipants = map[int][]int{
	MonsterDYP: {DrawYourPartner},
}

// Event .
type Event struct {
	gorm.Model

	Status         uint8 `gorm:"status;not null" json:"status"`
	Owner          uint  `gorm:"owner;not null;index" json:"owner"`
	CreatedBy      uint  `gorm:"created_by;not null" json:"createdBy"`
	OrganizationID uint  `gorm:"organization_id;not null" json:"organizationId"` // if it's set, the event is on behalf of an organization

	Name         string `gorm:"name;not null" json:"name"`
	Introduction string `gorm:"introduction;not null" json:"introduction"`
	Location     string `gorm:"location;not null" json:"location"`

	GameMode        uint16 `gorm:"mode;not null" json:"gameMode"`
	ParticipantType uint8  `gorm:"participant_type;not null" json:"participantType"`
}
