package model

import (
	"time"

	"gorm.io/gorm"
)

// Play .
type Play struct {
	gorm.Model

	MatchID uint

	HomeTeamID uint
	AwayTeamID uint
	Status     uint16
	HomePoint  uint16
	AwayPoint  uint16
	StartedAt  *time.Time
	FinishedAt *time.Time
}
